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
// F17L_KEYS=distinct (versioned families: each version its own key and unit) F17L_DELETE=alternate|oldest|mask:0101.. (bit i deletes the i-th unit in manifest order)
// F17L_SCENARIO=rolling F17L_WINDOW=W F17L_EVERY=E (implies distinct keys) F17L_PINFREE=1 F17L_ORACLE=1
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
	"sync"
	"syscall"
	"testing"
	"time"
)

type f17lObj struct {
	key, file, unit, sha string
	size                 int64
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
	// a family spec "name=a+b" loads several manifest families (Track A real cold lanes: mixed packs)
	want := map[string]bool{fam: true}
	if _, list, ok := strings.Cut(fam, "="); ok {
		want = map[string]bool{}
		for _, x := range strings.Split(list, "+") {
			want[x] = true
		}
	}
	var rows [][]string
	for sc.Scan() {
		if r := strings.Split(sc.Text(), "\t"); want[r[0]] {
			rows = append(rows, r)
		}
	}
	// the Track A size guard, as zeros3_f17_ctx_test.go applies it: every k-th file in (family, name) order
	if k, _ := strconv.Atoi(os.Getenv("F17_EVERY_K")); k > 1 {
		slices.SortFunc(rows, func(a, b []string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[3], b[3])) })
		var kept [][]string
		for i, r := range rows {
			if i%k == 0 {
				kept = append(kept, r)
			}
		}
		rows = kept
	}
	var out []f17lObj
	for _, r := range rows {
		file := filepath.Join(c, r[0], r[3])
		d, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if sum := sha256.Sum256(d); hex.EncodeToString(sum[:]) != r[5] {
			t.Fatalf("%s: sha mismatch", file)
		}
		key, unit := r[3], r[3]
		if r[2] == "V" && (os.Getenv("F17L_KEYS") == "distinct" || os.Getenv("F17L_SCENARIO") == "rolling") {
			// versions as separate objects, one unit each (a mirror that keeps several releases)
		} else if r[2] == "V" {
			key, _, _ = strings.Cut(r[3], "@")
			unit = key
		} else if u, _, ok := strings.Cut(r[3], "/"); ok {
			unit = u
		}
		if len(want) > 1 {
			key = r[0] + "/" + key // several families in one store: names may repeat across families
		}
		out = append(out, f17lObj{key: key, file: file, unit: unit, sha: r[5], size: int64(len(d))})
	}
	return out
}

// f17lBreak is the store's allocation by top-level entry (plan cache included under its own name).
func f17lBreak(dir string) map[string]int64 {
	out := map[string]int64{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			rel, _ := filepath.Rel(dir, p)
			top, _, _ := strings.Cut(rel, string(filepath.Separator))
			out[top] += st.Blocks * 512
		}
		return nil
	})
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
	cross     int      // published deltas with a base of another unit
	crossKeys []string // "target-key <- base units" for each cross-unit delta
	kinds     map[string]int
}

// f17lOptimize runs one pass with the CLI's default optimize policy (flags at their defaults plus -apply).
func f17lOptimize(t *testing.T, dir string, unitOf map[string]string, unitsOfSHA map[string][]string, policy string) f17lOpt {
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
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "newest", MaxDepth: 2, MaxBases: 2, MinSaving: 0.10, Candidates: 4, AllowRep: true, AllowDelta: true,
		Workers: 2, Apply: true}, Profile: cmp.Or(os.Getenv("F17L_PROFILE"), "mixed"), Discovery: "region", Locality: []int{0, 32, 256}}
	// incumbency knobs (Track C hysteresis lane): retained-byte price of a written byte, and the partition gain bar
	if v, err := strconv.ParseFloat(os.Getenv("F17L_MIGW"), 64); err == nil {
		pol.MigrationWeight = v
	}
	if v, err := strconv.ParseFloat(os.Getenv("F17L_MINGAIN"), 64); err == nil {
		pol.MinGain = v
	}
	pol.Oracle = os.Getenv("F17L_ORACLE") == "1"
	pol.Algorithm = os.Getenv("F17L_ALG") // "" (global), or "oracle": exact selection per partition (eval-bounded)
	pol.pinFreeStart = os.Getenv("F17L_PINFREE") == "1" // research start (patches/F17-research-pinfree.patch)
	if policy == "unit" {
		pol.baseFilter = func(g *rgGraph, v, u int32) bool {
			a, b := g.nodes[v].obj, g.nodes[u].obj
			if a == nil || b == nil {
				return false // a base no live manifest names has no unit: refuse it
			}
			return unitOf[a.key] != "" && unitOf[a.key] == unitOf[b.key]
		}
	}
	// diagnostic: name every discovered node (record SHA -> key of the live object it is, or its size if none)
	var mu sync.Mutex
	nodeName := map[string]string{}
	name := func(g *rgGraph, u int32) {
		nd := g.nodes[u]
		hx := hex.EncodeToString(nd.sha[:6])
		if nd.obj != nil {
			nodeName[hx] = nd.obj.key
		} else {
			nodeName[hx] = fmt.Sprintf("record(%d B, live=%v)", nd.size, nd.live)
		}
	}
	pol.observeDiscovery = func(g *rgGraph, v int32, cs rgCandSet) {
		mu.Lock()
		defer mu.Unlock()
		name(g, v)
		for _, u := range cs.singles {
			name(g, u)
		}
		for _, set := range cs.multi {
			for _, u := range set {
				name(g, u)
			}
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
	// a published delta is cross-unit when no key holding one of its bases' content belongs to the target's unit
	out.kinds = map[string]int{}
	for _, ch := range rep.Changes {
		out.kinds[ch.From+">"+ch.To+":"+ch.Status]++
		if ch.Status != "done" || len(ch.Bases) == 0 {
			continue
		}
		u := unitOf[ch.Key]
		var bu []string
		cross := false
		for _, b := range ch.Bases {
			us := unitsOfSHA[b[:min(len(b), 12)]]
			if k, ok := nodeName[b[:min(len(b), 12)]]; ok && len(us) == 0 {
				if u2, ok := unitOf[k]; ok {
					us = []string{u2}
				} else {
					us = []string{"?" + b[:8] + "=" + k}
				}
			} else if len(us) == 0 {
				us = []string{"?" + b[:8]}
			}
			bu = append(bu, strings.Join(us, "|"))
			if !slices.Contains(us, u) {
				cross = true
			}
		}
		if cross {
			out.cross++
			out.crossKeys = append(out.crossKeys, ch.Key+" <- "+strings.Join(bu, ","))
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
		_, got, err := s.GetObject("b", o.key)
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
	// optimizer nodes are records: whole-object content and the CDC chunks puts write. A base's units are
	// the units of every object whose content or chunk list contains it. OptimizeChange.Bases carries the
	// first 6 bytes of a base's SHA-256, so the map is keyed by that prefix (12 hex digits).
	unitOf, unitsOfSHA := map[string]string{}, map[string][]string{}
	addU := func(sha, u string) {
		sha = sha[:12]
		if !slices.Contains(unitsOfSHA[sha], u) {
			unitsOfSHA[sha] = append(unitsOfSHA[sha], u)
		}
	}
	for _, o := range objs {
		unitOf[o.key] = o.unit
		addU(o.sha, o.unit)
		d, _ := os.ReadFile(o.file)
		for len(d) > 0 {
			n := findCDCBoundary(d, true)
			sum := sha256.Sum256(d[:n])
			addU(hex.EncodeToString(sum[:]), o.unit)
			d = d[n:]
		}
	}
	work := os.Getenv("F17L_WORK")
	fam := os.Getenv("F17L_FAMILY")
	policy := cmp.Or(os.Getenv("F17L_POLICY"), "all")
	base := map[string]any{"family": fam, "policy": policy, "profile": cmp.Or(os.Getenv("F17L_PROFILE"), "mixed"),
		"keys": cmp.Or(os.Getenv("F17L_KEYS"), "default"), "delete": cmp.Or(os.Getenv("F17L_DELETE"), "alternate"),
		"pinfree": os.Getenv("F17L_PINFREE") == "1", "use_oracle": os.Getenv("F17L_ORACLE") == "1", "alg": cmp.Or(os.Getenv("F17L_ALG"), "global"),
		"migw": cmp.Or(os.Getenv("F17L_MIGW"), "default"), "mingain": cmp.Or(os.Getenv("F17L_MINGAIN"), "default")}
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
	case "put": // a plain store of the family for CLI lanes (Track A real cold packs)
		name, _, _ := strings.Cut(fam, "=")
		dir := filepath.Join(work, name)
		os.RemoveAll(dir)
		f17lPut(t, dir, objs)
		econReclaim(t, dir)
		a, _ := f17lAlloc(dir)
		f17lEmit(t, row(map[string]any{"scenario": "put", "alloc": a, "objects": len(objs), "verified_reads": f17lVerify(t, dir, objs), "by_dir": f17lBreak(dir)}))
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
		if m, ok := strings.CutPrefix(os.Getenv("F17L_DELETE"), "mask:"); ok {
			// stranding screen: bit i deletes the i-th unit in manifest (release) order
			var order []string
			for _, o := range objs {
				if !slices.Contains(order, o.unit) {
					order = append(order, o.unit)
				}
			}
			if len(m) != len(order) {
				t.Fatalf("mask has %d bits, family has %d units", len(m), len(order))
			}
			for i, u := range order {
				if m[i] == '1' {
					del[u] = true
				}
			}
		}
		for i, u := range ul {
			if strings.HasPrefix(os.Getenv("F17L_DELETE"), "mask:") {
				break
			}
			switch os.Getenv("F17L_DELETE") {
			case "oldest": // the first half in sort order (retention of the newest releases)
				if i < len(ul)/2 {
					del[u] = true
				}
			default: // alternate
				if i%2 == 1 {
					del[u] = true
				}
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
		o1 := f17lOptimize(t, dir, unitOf, unitsOfSHA, policy)
		econReclaim(t, dir)
		a1, c1 := f17lAlloc(dir)
		f17lEmit(t, row(map[string]any{"step": "optimized", "alloc_cdc": a0, "alloc": a1, "plan_cache": c1, "applied": o1.rep.Applied, "written": o1.rep.Written,
			"cross_unit_deltas": o1.cross, "cpu_s": o1.cpu, "planned": o1.rep.Planned, "changes": len(o1.rep.Changes),
			"kinds": o1.kinds, "cross": o1.crossKeys, "by_dir": f17lBreak(dir), "units": len(ul), "units_deleted": len(del), "objects": len(objs)}))
		f17lDelete(t, dir, gone)
		f17lPrune(t, dir, 0)
		econReclaim(t, dir)
		a2, _ := f17lAlloc(dir)
		n2 := f17lVerify(t, dir, kept)
		f17lEmit(t, row(map[string]any{"step": "deleted", "alloc": a2, "deleted_objects": len(gone), "verified_reads": n2, "by_dir": f17lBreak(dir)}))
		o3 := f17lOptimize(t, dir, unitOf, unitsOfSHA, policy)
		econReclaim(t, dir)
		a3, _ := f17lAlloc(dir)
		n3 := f17lVerify(t, dir, kept)
		f17lEmit(t, row(map[string]any{"step": "reoptimized", "alloc": a3, "applied": o3.rep.Applied, "written": o3.rep.Written, "cpu_s": o3.cpu,
			"cross_unit_deltas": o3.cross, "verified_reads": n3, "planned": o3.rep.Planned, "kinds": o3.kinds, "by_dir": f17lBreak(dir),
			"current": o3.rep.Current, "oracle": o3.rep.Oracle, "cross": o3.crossKeys, "oracle_parts": o3.rep.OracleParts,
			"partitions": o3.rep.Partitions, "largest_partition": o3.rep.LargestPartition}))
		// clairvoyant control: the survivors alone, optimized from scratch with the same policy
		fresh := filepath.Join(work, fam+"-"+policy+"-fresh")
		os.RemoveAll(fresh)
		f17lPut(t, fresh, kept)
		econReclaim(t, fresh)
		a4c, _ := f17lAlloc(fresh)
		o4 := f17lOptimize(t, fresh, unitOf, unitsOfSHA, policy)
		econReclaim(t, fresh)
		a4, _ := f17lAlloc(fresh)
		f17lEmit(t, row(map[string]any{"step": "fresh-survivors", "alloc_cdc": a4c, "alloc": a4, "applied": o4.rep.Applied, "written": o4.rep.Written, "cpu_s": o4.cpu,
			"cross_unit_deltas": o4.cross, "kinds": o4.kinds, "cross": o4.crossKeys, "by_dir": f17lBreak(fresh), "planned": o4.rep.Planned,
			"oracle": o4.rep.Oracle, "oracle_parts": o4.rep.OracleParts, "partitions": o4.rep.Partitions, "largest_partition": o4.rep.LargestPartition}))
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
				o1 = f17lOptimize(t, dir, unitOf, unitsOfSHA, policy)
			}
			econReclaim(t, dir)
			a, _ := f17lAlloc(dir)
			n := f17lVerify(t, dir, objs[i:i+1])
			f17lEmit(t, row(map[string]any{"scenario": "series", "keep": keep, "every": every, "epoch": i, "optimized": ran, "alloc": a, "applied": o1.rep.Applied,
				"written": o1.rep.Written, "cpu_s": o1.cpu, "wall_s": time.Since(t0).Seconds(), "verified_reads": n, "logical": o.size}))
		}
	case "rolling":
		// a mirror keeping the newest W releases as separate objects: each epoch puts the next release, deletes
		// the one that left the window, optimizes (every E epochs) and reclaims; the clairvoyant control is
		// the window's releases put into an empty store and optimized from scratch.
		win, _ := strconv.Atoi(cmp.Or(os.Getenv("F17L_WINDOW"), "4"))
		every, _ := strconv.Atoi(cmp.Or(os.Getenv("F17L_EVERY"), "1"))
		dir := filepath.Join(work, fmt.Sprintf("%s-%s-w%d-e%d", fam, policy, win, every))
		os.RemoveAll(dir)
		var sumA, sumF, sumW, sumFW int64
		var sumCPU float64
		for i, o := range objs {
			f17lPut(t, dir, []f17lObj{o})
			if i >= win {
				f17lDelete(t, dir, objs[i-win:i-win+1])
				f17lPrune(t, dir, 0)
			}
			var o1 f17lOpt
			ran := (i+1)%every == 0 || i == len(objs)-1
			if ran {
				o1 = f17lOptimize(t, dir, unitOf, unitsOfSHA, policy)
			}
			econReclaim(t, dir)
			a, _ := f17lAlloc(dir)
			lo := max(0, i-win+1)
			n := f17lVerify(t, dir, objs[lo:i+1])
			fresh := dir + "-fresh"
			os.RemoveAll(fresh)
			f17lPut(t, fresh, objs[lo:i+1])
			o2 := f17lOptimize(t, fresh, unitOf, unitsOfSHA, policy)
			econReclaim(t, fresh)
			af, _ := f17lAlloc(fresh)
			bd, bf := f17lBreak(dir), f17lBreak(fresh)
			os.RemoveAll(fresh)
			sumA += a
			sumF += af
			sumW += o1.rep.Written
			sumFW += o2.rep.Written
			sumCPU += o1.cpu
			f17lEmit(t, row(map[string]any{"scenario": "rolling", "window": win, "every": every, "epoch": i, "optimized": ran, "alloc": a,
				"packs": bd["packs"], "fresh_alloc": af, "fresh_packs": bf["packs"], "applied": o1.rep.Applied, "written": o1.rep.Written,
				"cpu_s": o1.cpu, "planned_objective": o1.rep.Planned.Objective, "current_objective": o1.rep.Current.Objective,
				"fresh_objective": o2.rep.Planned.Objective, "verified_reads": n, "kinds": o1.kinds}))
		}
		f17lEmit(t, row(map[string]any{"scenario": "rolling", "window": win, "every": every, "summary": true, "sum_alloc": sumA,
			"sum_fresh_alloc": sumF, "sum_written": sumW, "sum_fresh_written": sumFW, "sum_cpu_s": sumCPU, "epochs": len(objs)}))
	default:
		t.Fatal("F17L_SCENARIO units|series|rolling")
	}
}
