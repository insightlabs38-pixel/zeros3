//go:build linux

package main

// F10 audit overlay (not part of the engine). Copy into a detached worktree at
// the audited source and build the package test binary. It reuses the DF20
// lifecycle primitives (df20Load, df20Schedule, newDF20Client, df15DeltaPolicy,
// df20Place, df20Maint) and adds what DF20/DF24 did not record:
//
//   - a per-directory allocation ledger after every phase (st_blocks*512 and
//     logical lengths by top-level directory, so plan-cache/ and remote-cache/
//     are separated from authoritative files);
//   - the optimizer's PlanReuse report (hits, misses, written, skipped,
//     evicted, cache bytes) for every pass;
//   - which plan-cache entries the pass touched (mtime >= pass start) versus
//     entries it never used (stale: pruned contents, superseded base lists or
//     another executable's key space);
//   - optional per-epoch retention (prune to KEEP versions, then one online
//     maintenance pass), quiet epochs after the last arrival, a store reopen,
//     and a simulated executable upgrade (rgExecSum replaced by another digest,
//     which is what a rebuilt binary does to every key).
//
// Environment:
//
//	ZEROS3_F10_ROOT      DF20 corpus directory (fetched with code/fetch_npm.py)
//	ZEROS3_F10_SET       dev | holdout (default dev)
//	ZEROS3_F10_FAMILIES  comma list of families (default: every family of the set present)
//	ZEROS3_F10_STAGGER   DF20 stagger (default 4)
//	ZEROS3_F10_KEEP      per-epoch prune to KEEP versions + maintenance (0: none; DF20 prunes once at the end)
//	ZEROS3_F10_QUIET     optimize-only epochs after the last arrival (default 0)
//	ZEROS3_F10_UPGRADE   comma list of epochs before whose optimize the executable digest changes
//	ZEROS3_F10_REOPEN    comma list of epochs after which the store is closed and reopened
//	ZEROS3_F10_OUT       JSONL output (rows are also printed with prefix F10_PHASE / F10_END)
//	ZEROS3_PLAN_CACHE    engine control: off | <MiB> budget (default 256 MiB)
import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f10Dir struct {
	Blocks  int64 `json:"blocks"` // st_blocks*512
	Logical int64 `json:"logical"`
	Files   int   `json:"files"`
}

// f10Ledger groups every regular file under root by its first path component.
func f10Ledger(t *testing.T, root string) map[string]f10Dir {
	t.Helper()
	out := map[string]f10Dir{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		top, _, _ := strings.Cut(rel, string(filepath.Separator))
		if top == rel {
			top = "."
		}
		v := out[top]
		v.Blocks += info.Sys().(*syscall.Stat_t).Blocks * 512
		v.Logical += info.Size()
		v.Files++
		out[top] = v
		return nil
	})
	mustOK(t, err)
	return out
}

// f10CacheUse splits plan-cache/ into entries touched at or after start (read
// or written by the pass) and entries the pass never used.
func f10CacheUse(root string, start time.Time) map[string]int64 {
	r := map[string]int64{}
	ents, _ := os.ReadDir(filepath.Join(root, rgPlanCacheDir))
	for _, e := range ents {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || strings.HasPrefix(e.Name(), "tmp-") {
			continue
		}
		k := "unused"
		if !info.ModTime().Before(start) {
			k = "used"
		}
		r[k+"_files"]++
		r[k+"_bytes"] += info.Size()
	}
	return r
}

func f10Ints(v string) []int {
	var out []int
	for f := range strings.SplitSeq(v, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func f10Emit(t *testing.T, kind string, row map[string]any) {
	t.Helper()
	row["kind"] = kind
	b, err := json.Marshal(row)
	mustOK(t, err)
	fmt.Println(kind, string(b))
	if out := os.Getenv("ZEROS3_F10_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		mustOK(t, err)
		_, err = f.Write(append(b, '\n'))
		mustOK(t, cmp.Or(err, f.Close()))
	}
}

func TestF10Lifecycle(t *testing.T) {
	root := os.Getenv("ZEROS3_F10_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_F10_ROOT")
	}
	set := cmp.Or(os.Getenv("ZEROS3_F10_SET"), "dev")
	var only []string
	if v := os.Getenv("ZEROS3_F10_FAMILIES"); v != "" {
		only = strings.Split(v, ",")
	}
	stagger := df19EnvInt("ZEROS3_F10_STAGGER", 4)
	keep := df19EnvInt("ZEROS3_F10_KEEP", 0)
	quiet := df19EnvInt("ZEROS3_F10_QUIET", 0)
	upgrades, reopens := f10Ints(os.Getenv("ZEROS3_F10_UPGRADE")), f10Ints(os.Getenv("ZEROS3_F10_REOPEN"))
	fams := df20Load(t, root, set, only)
	epochs := df20Schedule(fams, stagger)
	for range quiet {
		epochs = append(epochs, nil)
	}
	dir := t.TempDir()
	open := func() *Store {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		s.writeBinaryManifests = true
		return s
	}
	s := open()
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.ensureFeature(agFeature))
	c, stop := newDF20Client(t, s, 1)
	defer func() { stop() }()
	pol := df15DeltaPolicy()
	pol.AuthPolicy.Apply = true
	exe := 0

	var logical int64
	var total df20IO
	var totalCPU, optCPU time.Duration
	phase := func(epoch int, name string, fn func() any) {
		t.Helper()
		io0, cpu0, t0 := df20ReadIO(t), fb13CPU(), time.Now()
		rep := fn()
		wall, cpu, d := time.Since(t0), fb13CPU()-cpu0, df20ReadIO(t).sub(io0)
		total = df20IO{total.RChar + d.RChar, total.WChar + d.WChar, total.ReadB + d.ReadB, total.WriteB + d.WriteB, total.Cancelled + d.Cancelled, total.Syncs + d.Syncs}
		totalCPU += cpu
		if strings.HasPrefix(name, "optimize") {
			optCPU += cpu
		}
		row := map[string]any{"set": set, "keep": keep, "epoch": epoch, "phase": name, "exe": exe, "wall_ns": wall.Nanoseconds(), "cpu_ns": cpu.Nanoseconds(),
			"io": d, "ledger": f10Ledger(t, dir), "logical_in": logical, "vm_hwm": df20HWM(), "report": rep,
			"plan_cache_env": os.Getenv("ZEROS3_PLAN_CACHE")}
		if strings.HasPrefix(name, "optimize") {
			row["cache_use"] = f10CacheUse(dir, t0)
		}
		f10Emit(t, "F10_PHASE", row)
	}
	optimize := func(epoch int, name string) {
		phase(epoch, name, func() any {
			rep, err := s.AuthorityOptimize(t.Context(), pol)
			mustOK(t, err)
			if rep.Failed != 0 {
				t.Fatalf("optimizer publication failed: %+v", rep.Changes)
			}
			return map[string]any{"nodes": rep.Nodes, "changes": len(rep.Changes), "applied": rep.Applied, "candidate_s": rep.CandidateSeconds,
				"search_s": rep.SearchSeconds, "apply_s": rep.ApplySeconds, "heap_mib": rep.HeapMiB, "encodes": rep.Encodes,
				"work_bytes": rep.WorkBytes, "reuse": rep.Reuse, "written": rep.Written,
				"planned_write_bytes": rep.Planned.WriteBytes, "planned_bytes": rep.Planned.Bytes, "current_bytes": rep.Current.Bytes,
				"planned_cold_4k_us": rep.Planned.Cold4KUS, "planned_whole_us": rep.Planned.WholeUS}
		})
		phase(epoch, "place", func() any {
			fin, err := df20Place(context.Background(), s, "incremental", pol)
			mustOK(t, err)
			return fin
		})
	}
	for e, arrivals := range epochs {
		if len(arrivals) > 0 {
			phase(e, "put", func() any {
				for _, a := range arrivals {
					raw := fams[a[0]].versions[a[1]]
					mustOK(t, c.put(fmt.Sprintf("h/%s/v", fams[a[0]].name), raw, 0))
					logical += int64(len(raw))
				}
				return map[string]any{"arrivals": len(arrivals)}
			})
		}
		if slices.Contains(upgrades, e) {
			exe++
			n := exe
			rgExecSum = func() ([32]byte, error) { return sha256.Sum256([]byte(fmt.Sprint("f10 simulated executable ", n))), nil }
		}
		optimize(e, "optimize")
		if keep > 0 {
			phase(e, "prune", func() any { s.maintPruneHistory(keep); return nil })
			phase(e, "maint", func() any {
				rep, err := s.maintainOnline(t.Context(), df20Maint())
				mustOK(t, err)
				return map[string]any{"bytes_written": rep.BytesWritten, "packs_written": rep.PacksWritten, "dead_source": rep.DeadSourceBytes}
			})
		}
		if slices.Contains(reopens, e) {
			phase(e, "reopen", func() any {
				stop()
				mustOK(t, s.Close())
				s = open()
				c, stop = newDF20Client(t, s, 1)
				return nil
			})
		}
	}
	end := len(epochs)
	if keep == 0 {
		phase(end, "prune", func() any { s.maintPruneHistory(2); return nil })
		phase(end, "maint", func() any {
			rep, err := s.maintainOnline(t.Context(), df20Maint())
			mustOK(t, err)
			return map[string]any{"bytes_written": rep.BytesWritten}
		})
	}
	// One more unchanged pass after retention: what the cache holds that the
	// retained store no longer uses.
	optimize(end, "optimize-after-retention")
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
	// Every retained version reads back as an acknowledged content.
	retained := 0
	for _, f := range fams {
		vs, err := df20Versions(s, "h/"+f.name+"/v")
		mustOK(t, err)
		for _, v := range vs {
			got := df20ReadVersion(t, s, v)
			if !slices.ContainsFunc(f.versions, func(w []byte) bool { return string(w) == string(got) }) {
				t.Fatalf("%s version %v reads back no acknowledged content", f.name, v)
			}
			retained++
		}
	}
	led := f10Ledger(t, dir)
	var allBlocks, cacheBlocks int64
	for k, v := range led {
		allBlocks += v.Blocks
		if k == rgPlanCacheDir || k == remoteDiskCacheDir {
			cacheBlocks += v.Blocks
		}
	}
	f10Emit(t, "F10_END", map[string]any{"set": set, "keep": keep, "quiet": quiet, "upgrades": upgrades, "reopens": reopens, "epochs": len(epochs),
		"logical_in": logical, "retained_versions": retained, "cpu_ns": totalCPU.Nanoseconds(), "optimize_cpu_ns": optCPU.Nanoseconds(), "io": total,
		"net_write_amp": float64(total.WriteB-total.Cancelled) / float64(logical), "ledger": led, "alloc_all": allBlocks,
		"alloc_authoritative": allBlocks - cacheBlocks, "alloc_caches": cacheBlocks, "vm_hwm": df20HWM(), "plan_cache_env": os.Getenv("ZEROS3_PLAN_CACHE")})
}
