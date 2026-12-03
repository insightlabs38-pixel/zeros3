//go:build f17life

package main

// F17 track B: dependency lifetime against representation choice, on the real engine (Store API, the same
// optimizer, publication, prune and reclaim paths the CLI runs; no HTTP). Not a regression test.
//
// Scenario "units": a collection whose deletion unit is a package (key prefix up to the first '/'). The
// optimizer may delta-code a file against a similar file of another package. When that other package is
// deleted, the base cannot be reclaimed until a later pass re-encodes the dependent (a pin). The harness
// measures, on matched stores, what the cross-unit bases save before deletion, what they pin after it, what the
// next pass writes to release the pins, and the store a clairvoyant planner reaches (survivors optimized from
// scratch). Policy "unit" keeps only bases of the target's own unit (research hook baseFilter, patch
// patches/F17-research-basefilter.patch; it also disables the plan cache, so every lane runs with
// ZEROS3_PLAN_CACHE=off for a matched comparison).
//
// Scenario "series": one key, versions put oldest first, with keep-last-K history retention applied each epoch;
// eager optimize each epoch, or every E epochs. Measures realized allocation after each epoch, written bytes and
// optimize CPU (the space-time integral is summed offline).
//
// F17L_CORPUS F17L_MANIFEST F17L_FAMILY F17L_WORK F17L_OUT F17L_SCENARIO=units|series F17L_POLICY=all|unit
// F17L_PROFILE=mixed F17L_KEEP=K F17L_EVERY=E
//   go test -tags f17life -run TestF17Life -count=1 -timeout 0 .

import (
	"bufio"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

type f17lObj struct {
	key, file, unit string
	size            int64
}

func f17lLoad(t *testing.T) []f17lObj {
	c, m, fam := os.Getenv("F17L_CORPUS"), cmp.Or(os.Getenv("F17L_MANIFEST"), "manifest-dev.tsv"), os.Getenv("F17L_FAMILY")
	f, err := os.Open(filepath.Join(c, m))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan()
	var out []f17lObj
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		if r[0] != fam {
			continue
		}
		file := filepath.Join(c, r[0], r[3])
		d, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if sum := sha256.Sum256(d); hex.EncodeToString(sum[:]) != r[5] {
			t.Fatalf("%s: sha mismatch", file)
		}
		key, unit := r[3], r[3]
		if r[2] == "V" {
			key, _, _ = strings.Cut(r[3], "@")
			unit = key
		} else if u, _, ok := strings.Cut(r[3], "/"); ok {
			unit = u
		}
		out = append(out, f17lObj{key: key, file: file, unit: unit, size: int64(len(d))})
	}
	return out
}

// f17lAlloc is the store's allocation (st_blocks*512) without the disposable plan cache.
func f17lAlloc(dir string) (alloc, cache int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return nil
		}
		b := st.Blocks * 512
		if strings.Contains(p, string(filepath.Separator)+rgPlanCacheDir+string(filepath.Separator)) {
			cache += b
		} else {
			alloc += b
		}
		return nil
	})
	return
}

func f17lPut(t *testing.T, dir string, objs []f17lObj) {
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.CreateBucket("b")
	for _, o := range objs {
		d, err := os.ReadFile(o.file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.PutObject("b", o.key, d, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
}

func f17lDelete(t *testing.T, dir string, objs []f17lObj) {
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, o := range objs {
		if err := s.DeleteObject("b", o.key); err != nil {
			t.Fatal(err)
		}
	}
}

func f17lPrune(t *testing.T, dir string, keep int) {
	k := keep
	if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &k}, true); err != nil {
		t.Fatal(err)
	}
}

type f17lOpt struct {
	rep       OptimizeReport
	cpu       float64
	cross     int   // published deltas with a base of another unit
	crossKeys []string
}

func f17lOptimize(t *testing.T, dir string, unitOf map[string]string, policy string) f17lOpt {
	lock, err := acquireStoreLock(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.release()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "newest", MaxDepth: 2, MaxBases: 2, MinSaving: 0.10, MaxReadAmp: 4, MinReadRatio: 0.5, AllowDelta: true, Apply: true},
		Profile: cmp.Or(os.Getenv("F17L_PROFILE"), "mixed")}
	if policy == "unit" {
		pol.baseFilter = func(g *rgGraph, v, u int32) bool {
			a, b := g.nodes[v].obj, g.nodes[u].obj
			if a == nil || b == nil {
				return false // a base no live manifest names has no unit: refuse it
			}
			return unitOf[a.key] != "" && unitOf[a.key] == unitOf[b.key]
		}
	}
	var ru0, ru1 syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru0)
	rep, err := s.AuthorityOptimize(context.Background(), pol)
	if err != nil {
		t.Fatal(err)
	}
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru1)
	cpu := float64(ru1.Utime.Nano()+ru1.Stime.Nano()-ru0.Utime.Nano()-ru0.Stime.Nano()) / 1e9
	out := f17lOpt{rep: rep, cpu: cpu}
	// units of bases: map content SHA -> keys from the current namespace
	keysOf := map[string][]string{}
	for _, b := range []string{"b"} {
		objs, _ := s.ListObjects(b, "", "", 1<<30)
		for _, o := range objs {
			keysOf[o.SHA256] = append(keysOf[o.SHA256], o.Key)
		}
	}
	for _, ch := range rep.Changes {
		if ch.Status != "" && ch.Status != "applied" || len(ch.Bases) == 0 {
			continue
		}
		u := unitOf[ch.Key]
		for _, b := range ch.Bases {
			cross := true
			for _, k := range keysOf[b] {
				if unitOf[k] == u {
					cross = false
				}
			}
			if cross {
				out.cross++
				out.crossKeys = append(out.crossKeys, ch.Key)
				break
			}
		}
	}
	return out
}

func f17lEmit(t *testing.T, row map[string]any) {
	b, _ := json.Marshal(row)
	t.Logf("%s", b)
	if out := os.Getenv("F17L_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
}

func f17lVerify(t *testing.T, dir string, objs []f17lObj) int {
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	n := 0
	for _, o := range objs {
		want, _ := os.ReadFile(o.file)
		got, _, err := s.GetObject("b", o.key)
		if err != nil || sha256.Sum256(got) != sha256.Sum256(want) {
			t.Fatalf("read %s: %v", o.key, err)
		}
		n++
	}
	return n
}

func TestF17Life(t *testing.T) {
	if os.Getenv("F17L_CORPUS") == "" {
		t.Skip("set F17L_CORPUS")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	objs := f17lLoad(t)
	unitOf := map[string]string{}
	for _, o := range objs {
		unitOf[o.key] = o.unit
	}
	work := os.Getenv("F17L_WORK")
	fam := os.Getenv("F17L_FAMILY")
	policy := cmp.Or(os.Getenv("F17L_POLICY"), "all")
	base := map[string]any{"family": fam, "policy": policy, "profile": cmp.Or(os.Getenv("F17L_PROFILE"), "mixed")}
	row := func(extra map[string]any) map[string]any {
		r := map[string]any{}
		for k, v := range base {
			r[k] = v
		}
		for k, v := range extra {
			r[k] = v
		}
		return r
	}
	switch os.Getenv("F17L_SCENARIO") {
	case "units":
		units := map[string]bool{}
		for _, o := range objs {
			units[o.unit] = true
		}
		ul := slices.Sorted(func(y func(string) bool) {
			for u := range units {
				if !y(u) {
					return
				}
			}
		})
		del := map[string]bool{}
		for i, u := range ul {
			if i%2 == 1 {
				del[u] = true
			}
		}
		var gone, kept []f17lObj
		for _, o := range objs {
			if del[o.unit] {
				gone = append(gone, o)
			} else {
				kept = append(kept, o)
			}
		}
		dir := filepath.Join(work, fam+"-"+policy)
		os.RemoveAll(dir)
		f17lPut(t, dir, objs)
		econReclaim(t, dir)
		a0, _ := f17lAlloc(dir)
		o1 := f17lOptimize(t, dir, unitOf, policy)
		econReclaim(t, dir)
		a1, c1 := f17lAlloc(dir)
		f17lEmit(t, row(map[string]any{"step": "optimized", "alloc_cdc": a0, "alloc": a1, "plan_cache": c1, "applied": o1.rep.Applied, "written": o1.rep.Written,
			"cross_unit_deltas": o1.cross, "cpu_s": o1.cpu, "planned": o1.rep.Planned, "units": len(ul), "units_deleted": len(del), "objects": len(objs)}))
		f17lDelete(t, dir, gone)
		f17lPrune(t, dir, 0)
		econReclaim(t, dir)
		a2, _ := f17lAlloc(dir)
		n2 := f17lVerify(t, dir, kept)
		f17lEmit(t, row(map[string]any{"step": "deleted", "alloc": a2, "deleted_objects": len(gone), "verified_reads": n2}))
		o3 := f17lOptimize(t, dir, unitOf, policy)
		econReclaim(t, dir)
		a3, _ := f17lAlloc(dir)
		n3 := f17lVerify(t, dir, kept)
		f17lEmit(t, row(map[string]any{"step": "reoptimized", "alloc": a3, "applied": o3.rep.Applied, "written": o3.rep.Written, "cpu_s": o3.cpu,
			"cross_unit_deltas": o3.cross, "verified_reads": n3, "planned": o3.rep.Planned}))
		// clairvoyant control: the survivors alone, optimized from scratch with the same policy
		fresh := filepath.Join(work, fam+"-"+policy+"-fresh")
		os.RemoveAll(fresh)
		f17lPut(t, fresh, kept)
		econReclaim(t, fresh)
		a4c, _ := f17lAlloc(fresh)
		o4 := f17lOptimize(t, fresh, unitOf, policy)
		econReclaim(t, fresh)
		a4, _ := f17lAlloc(fresh)
		f17lEmit(t, row(map[string]any{"step": "fresh-survivors", "alloc_cdc": a4c, "alloc": a4, "applied": o4.rep.Applied, "written": o4.rep.Written, "cpu_s": o4.cpu,
			"cross_unit_deltas": o4.cross}))
	case "series":
		keep, _ := strconv.Atoi(cmp.Or(os.Getenv("F17L_KEEP"), "-1"))
		every, _ := strconv.Atoi(cmp.Or(os.Getenv("F17L_EVERY"), "1"))
		dir := filepath.Join(work, fmt.Sprintf("%s-%s-k%d-e%d", fam, policy, keep, every))
		os.RemoveAll(dir)
		for i, o := range objs {
			f17lPut(t, dir, []f17lObj{o})
			if keep >= 0 {
				f17lPrune(t, dir, keep)
			}
			var o1 f17lOpt
			ran := (i+1)%every == 0 || i == len(objs)-1
			t0 := time.Now()
			if ran {
				o1 = f17lOptimize(t, dir, unitOf, policy)
			}
			econReclaim(t, dir)
			a, _ := f17lAlloc(dir)
			n := f17lVerify(t, dir, objs[i:i+1])
			f17lEmit(t, row(map[string]any{"scenario": "series", "keep": keep, "every": every, "epoch": i, "optimized": ran, "alloc": a, "applied": o1.rep.Applied,
				"written": o1.rep.Written, "cpu_s": o1.cpu, "wall_s": time.Since(t0).Seconds(), "verified_reads": n, "logical": o.size}))
		}
	default:
		t.Fatal("F17L_SCENARIO units|series")
	}
}
