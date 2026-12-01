//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// DF17 prices the lifecycle a selection lives through. The incumbent
// research planner (DF15/DF16, archive order) minimizes the visible
// retained set; after older versions retire, the survivor can still pin
// a superseded base. The production order instead forbids survivor
// deltas outright. Lanes:
//
//	cdc      no planner
//	oldest   DF15/DF16 delta policy: visible objective only (incumbent)
//	forbid   survivors keep CDC (the newest-order rule on the survivor set)
//	wN       survivor horizon priced at SurvivorWeight N (w0.25, w1, ...)
//	local    the independent per-object planner (B5 emulation), visible only
//
// Every non-CDC lane reports the exact oracle of its own objective
// (one partition under joint placement; skipped above 2^20 selections).
func df17Policy(t *testing.T, lane string) OptimizePolicy {
	p := df15DeltaPolicy()
	p.Oracle = true
	p.SurvivorKeep = 1
	switch {
	case lane == "oldest":
	case lane == "forbid":
		p.survivorCDC = true
	case lane == "local":
		p.Algorithm = "local"
	case strings.HasPrefix(lane, "w"):
		w, err := strconv.ParseFloat(lane[1:], 64)
		mustOK(t, err)
		p.SurvivorWeight = w
	default:
		t.Fatalf("unknown DF17 lane %q", lane)
	}
	return p
}

// df17Families: development families (DF15/DF16 data) by structure.
var df17Families = []struct {
	dir, name string
	files     []string
}{
	{"dev", "mdn-json", []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"}},
	{"dev", "m4-tar", []string{"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}},
	{"dev", "busybox", []string{"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"}},
	{"df15", "emoji-json", []string{"emoji-16.0.3.json", "emoji-17.0.0.json", "emoji-18.0.0.json"}},
	{"df15", "grep-tar", []string{"grep-3.9.tar", "grep-3.10.tar", "grep-3.11.tar"}},
	{"df15", "sqlite-so", []string{"libsqlite3-3.34.1.so", "libsqlite3-3.40.1.so", "libsqlite3-3.46.1.so"}},
	{"df15", "emoji-db", []string{"emoji-16.0.3.db", "emoji-17.0.0.db", "emoji-18.0.0.db"}},
	{"df15", "rfc-docs", []string{"rfc9110.txt", "rfc9111.txt", "rfc9112.txt", "rfc9113.txt", "rfc9114.txt"}},
	{"df15", "grep-xz", []string{"grep-3.9.tar.xz", "grep-3.10.tar.xz", "grep-3.11.tar.xz"}},
	{"df15", "pythia-ckpt", []string{"pythia-14m-step141000.safetensors", "pythia-14m-step142000.safetensors", "pythia-14m-step143000.safetensors"}},
}

// df17Panel returns (family, objects) for ZEROS3_DF17_ROOT (dev families)
// or ZEROS3_DF17_CONFIRM with ZEROS3_DF17_FIXTURES (frozen held-out set).
// ZEROS3_DF17_FAMILY filters; ZEROS3_DF17_REVERSE=1 reverses the order.
func df17Panel(t *testing.T) (names []string, load func(*testing.T, string) []df0Object) {
	filter := os.Getenv("ZEROS3_DF17_FAMILY")
	keep := func(n string) bool { return filter == "" || slices.Contains(strings.Split(filter, ","), n) }
	if dir := os.Getenv("ZEROS3_DF17_CONFIRM"); dir != "" {
		t.Setenv("ZEROS3_DF16_FIXTURES", os.Getenv("ZEROS3_DF17_FIXTURES"))
		order, by := df16ConfFamilies(t)
		for _, n := range order {
			if keep(n) {
				names = append(names, n)
			}
		}
		load = func(t *testing.T, n string) []df0Object { return df15Objects(t, dir, by[n]) }
	} else {
		root := os.Getenv("ZEROS3_DF17_ROOT")
		if root == "" {
			t.Skip("set ZEROS3_DF17_ROOT or ZEROS3_DF17_CONFIRM")
		}
		for _, f := range df17Families {
			if keep(f.name) {
				names = append(names, f.name)
			}
		}
		load = func(t *testing.T, n string) []df0Object {
			for _, f := range df17Families {
				if f.name == n {
					return df15Objects(t, filepath.Join(root, f.dir), f.files)
				}
			}
			t.Fatalf("unknown family %s", n)
			return nil
		}
	}
	if os.Getenv("ZEROS3_DF17_REVERSE") == "1" {
		slices.Reverse(names)
	}
	return names, load
}

// df17Graph builds and analyzes one planning graph exactly as AuthorityOptimize does before search.
func df17Graph(ctx context.Context, t *testing.T, s *Store, pol OptimizePolicy) *rgGraph {
	g, err := s.rgBuild(ctx, pol.norm())
	mustOK(t, err)
	mustOK(t, g.generate(ctx))
	g.markSurvivors()
	g.partition()
	return g
}

// TestDF17Frontier plans each family once (no publication) and sweeps the
// survivor weight for the joint search, the independent planner and the
// exact oracle (and the joint search without its exhaustive small-partition
// pass, "heuristic", and with survivors kept CDC, "forbid"), with joint placement (the retained set) and per family
// partitions (ZEROS3_DF17_STORE=1: all selected families in one store). It
// reports predicted visible allocation, survivor closure,
// modeled reads, regret against the oracle, and planning cost.
func TestDF17Frontier(t *testing.T) {
	names, load := df17Panel(t)
	weights := []float64{0, 0.1, 0.25, 0.5, 1, 2, 4}
	// Read weights (retained bytes per modeled µs): the archive, DF15/16 default, mixed and hot operating
	// points of rgProfiles, without the hot profile's budgets so only the price changes.
	readWeights := []float64{2}
	if os.Getenv("ZEROS3_DF17_READ_SWEEP") == "1" {
		readWeights = []float64{0, 2, 20, 400}
	}
	type panel struct {
		name    string
		objects func(t *testing.T) []df0Object
	}
	var panels []panel
	for _, fam := range names {
		panels = append(panels, panel{fam, func(t *testing.T) []df0Object { return load(t, fam) }})
	}
	if os.Getenv("ZEROS3_DF17_STORE") == "1" { // every selected family in one store: the complete retained set
		panels = []panel{{"store", func(t *testing.T) []df0Object {
			var all []df0Object
			for _, fam := range names {
				for _, o := range load(t, fam) {
					all = append(all, df0Object{key: fam + "/" + o.key, raw: o.raw})
				}
			}
			return all
		}}}
	}
	for _, pn := range panels {
		fam := pn.name
		t.Run(fam, func(t *testing.T) {
			objects := pn.objects(t)
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			mustOK(t, l.s.ensureFeature(agFeature))
			for _, o := range objects {
				l.put(o.key, o.raw)
			}
			for _, joint := range []bool{true, false} {
				pol := df17Policy(t, "oldest")
				pol.JointPlacement = joint
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Minute)
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start, cpu := time.Now(), fb13CPU()
				g := df17Graph(ctx, t, l.s, pol)
				build, buildCPU := time.Since(start), fb13CPU()-cpu
				runtime.ReadMemStats(&m1)
				var opts int
				for _, nd := range g.nodes {
					opts += len(nd.opts)
				}
				for _, rw := range readWeights {
					for _, w := range weights {
						g.pol.SurvivorWeight, g.pol.ReadWeight = w, rw
						row := map[string]any{"family": fam, "joint": joint, "weight": w, "read_weight": rw, "nodes": len(g.nodes), "options": opts,
							"partitions": len(g.parts), "build_ns": build.Nanoseconds(), "build_cpu_ns": buildCPU.Nanoseconds(),
							"build_alloc_bytes": m1.TotalAlloc - m0.TotalAlloc}
						for _, alg := range []string{"global", "heuristic", "forbid", "local", "oracle"} {
							t0, c0 := time.Now(), fb13CPU()
							// heuristic: the joint search without its exhaustive pass over small partitions;
							// forbid: the joint search with survivors kept CDC
							g.pol.B7Search, g.pol.survivorCDC = alg == "heuristic", alg == "forbid"
							solver := alg
							if alg == "heuristic" || alg == "forbid" {
								solver = "global"
							}
							e, solved := g.solve(solver, g.pol.ReadWeight)
							g.pol.B7Search, g.pol.survivorCDC = false, false
							st := e.state(alg, false)
							row[alg] = st
							row[alg+"_ns"] = time.Since(t0).Nanoseconds()
							row[alg+"_cpu_ns"] = (fb13CPU() - c0).Nanoseconds()
							if alg == "oracle" {
								row["oracle_parts"] = solved
							}
						}
						df0Log(t, "DF17_FRONTIER", row)
					}
				}
				g.close()
				cancel()
			}
		})
	}
}

// TestDF17Native runs lanes (ZEROS3_DF17_LANES) through DF8's lifecycle:
// visible, snapshot-pinned, pruned survivor with signed reads, and then
// (ZEROS3_DF17_REPLAN=1) a separate store that is pruned and replanned.
func TestDF17Native(t *testing.T) {
	names, load := df17Panel(t)
	lanes := []string{"cdc", "oldest", "forbid", "w0.25", "w1"}
	if v := os.Getenv("ZEROS3_DF17_LANES"); v != "" {
		lanes = strings.Split(v, ",")
	}
	if os.Getenv("ZEROS3_DF17_REVERSE") == "1" {
		slices.Reverse(lanes)
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	for _, fam := range names {
		t.Run(fam, func(t *testing.T) {
			objects := load(t, fam)
			for _, lane := range lanes {
				t.Run(lane, func(t *testing.T) {
					if os.Getenv("ZEROS3_DF17_REPLAN") == "1" {
						if lane != "cdc" {
							df17Replan(t, fam, objects, lane)
						}
						return
					}
					df17Lifecycle(t, fam, objects, lane)
				})
			}
		})
	}
}

func df17Lifecycle(t *testing.T, family string, objects []df0Object, lane string) {
	mode := "custom-detached"
	var install func(context.Context, *authLab)
	if lane == "cdc" {
		mode = "cdc"
	} else {
		p := df17Policy(t, lane)
		install = func(ctx context.Context, l *authLab) {
			df3OptimizeWithin(t, l, family, lane, "visible", p, 20*time.Minute)
			df16ReadWork(t, l, family, lane, "visible", objects[len(objects)-1])
		}
	}
	t.Setenv("ZEROS3_DF8_HEAP", "1")
	t.Setenv("ZEROS3_DF9_READ_TRACE", "1")
	t.Setenv("ZEROS3_DF9_SURVIVOR_READS", "1")
	if os.Getenv("ZEROS3_DF17_COLD") == "1" {
		t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	stop, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(stop, peak)
	start := time.Now()
	df8NativeHistoryWithMode(t, family, lane, mode, objects, install)
	close(stop)
	df0Log(t, "DF17_LANE", map[string]any{"family": family, "lane": lane, "elapsed_ns": time.Since(start).Nanoseconds(),
		"heap_start": m.HeapAlloc, "heap_peak": <-peak})
}

// df17Replan: visible, the retained survivor after older versions retire,
// and the survivor after replanning with the same policy (writes and CPU).
func df17Replan(t *testing.T, family string, objects []df0Object, lane string) {
	p := df17Policy(t, lane)
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	df3OptimizeWithin(t, l, family, lane, "visible", p, 20*time.Minute)
	alloc := func(state string, cpu time.Duration, io map[string]int64) {
		l.offline(func() {})
		l.verifyOK("DF17 replan " + state)
		total, packs, _ := fb13Allocation(t, l.dir)
		rec, err := l.s.authLoad(sha256.Sum256(objects[len(objects)-1].raw))
		mustOK(t, err)
		form := "cdc"
		if rec != nil {
			form = authFormName(rec.Form)
		}
		df0Log(t, "DF17_REPLAN", map[string]any{"family": family, "lane": lane, "state": state, "alloc": total, "packs": packs, "form": form,
			"cpu_ns": cpu.Nanoseconds(), "io": io})
	}
	alloc("visible", 0, nil)
	for _, o := range objects[:len(objects)-1] {
		mustOK(t, l.s.DeleteObject("b", o.key))
		delete(l.want, o.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	alloc("retained", 0, nil)
	before := gf8WriteAccounting(t)
	start := fb13CPU()
	df3OptimizeWithin(t, l, family, lane, "replan", p, 20*time.Minute)
	cpu := fb13CPU() - start
	after := gf8WriteAccounting(t)
	for k := range after {
		after[k] -= before[k]
	}
	alloc("replanned", cpu, after)
	l.exact("DF17 replanned survivor")
}

// TestDF17Store runs lanes over every selected family in one store (the
// complete retained set): visible, every family pruned to its newest
// release, and the survivors replanned, with allocation, exactness, planner
// CPU and device writes.
func TestDF17Store(t *testing.T) {
	names, load := df17Panel(t)
	lanes := []string{"cdc", "oldest", "forbid", "w0.5", "w1"}
	if v := os.Getenv("ZEROS3_DF17_LANES"); v != "" {
		lanes = strings.Split(v, ",")
	}
	if os.Getenv("ZEROS3_DF17_REVERSE") == "1" {
		slices.Reverse(lanes)
	}
	fams := map[string][]df0Object{}
	for _, fam := range names {
		for _, o := range load(t, fam) {
			fams[fam] = append(fams[fam], df0Object{key: fam + "/" + o.key, raw: o.raw})
		}
	}
	for _, lane := range lanes {
		t.Run(lane, func(t *testing.T) {
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			mustOK(t, l.s.ensureFeature(agFeature))
			for _, fam := range names {
				for _, o := range fams[fam] {
					l.put(o.key, o.raw)
					time.Sleep(time.Millisecond) // creation time orders each history
				}
			}
			ctx := t.Context()
			measure := func(state string, cpu time.Duration, io map[string]int64) {
				_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
				mustOK(t, err)
				l.offline(func() {})
				l.verifyOK("DF17 store " + state)
				l.exact("DF17 store " + state)
				total, packs, _ := fb13Allocation(t, l.dir)
				df0Log(t, "DF17_STORE", map[string]any{"lane": lane, "state": state, "alloc": total, "packs": packs,
					"families": len(names), "cpu_ns": cpu.Nanoseconds(), "io": io})
			}
			optimize := func(state string) (time.Duration, map[string]int64) {
				if lane == "cdc" {
					return 0, nil
				}
				before, cpu := gf8WriteAccounting(t), fb13CPU()
				df3OptimizeWithin(t, l, "store", lane, state, df17Policy(t, lane), 60*time.Minute)
				d, after := fb13CPU()-cpu, gf8WriteAccounting(t)
				for k := range after {
					after[k] -= before[k]
				}
				return d, after
			}
			cpu, io := optimize("visible")
			measure("visible", cpu, io)
			for _, fam := range names {
				objs := fams[fam]
				for _, o := range objs[:len(objs)-1] {
					mustOK(t, l.s.DeleteObject("b", o.key))
					delete(l.want, o.key)
				}
			}
			l.offline(func() {
				_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
				mustOK(t, err)
			})
			measure("pruned", 0, nil)
			cpu, io = optimize("replan")
			measure("replanned", cpu, io)
		})
	}
}

// ---- engine tests (fast, CI) ------------------------------------------------------

// df17History stores three related versions under distinct keys, the way release histories arrive.
func df17History(t *testing.T) (*authLab, []df0Object) {
	r := rand.New(rand.NewPCG(17, 1))
	base := make([]byte, 384<<10)
	for i := range base {
		base[i] = byte('a' + r.IntN(20)) // compressible, but not trivially
	}
	var objs []df0Object
	cur := slices.Clone(base)
	for v := range 3 {
		for k := 0; k < 24; k++ { // scattered edits: each version is a good delta of its neighbours
			off := r.IntN(len(cur) - 256)
			for j := range 64 {
				cur[off+j] = byte('A' + r.IntN(26))
			}
		}
		cur = append(cur, fmt.Appendf(nil, "release %d\n", v)...)
		objs = append(objs, df0Object{key: fmt.Sprintf("rel/%c", 'a'+v), raw: slices.Clone(cur)})
	}
	l := newAuthLab(t)
	for _, o := range objs {
		l.put(o.key, o.raw)
		time.Sleep(2 * time.Millisecond) // distinct creation times order the history
	}
	return l, objs
}

// TestDF17SurvivorFamilies: survivor families are candidate-linked contents
// under one key prefix; unlinked contents form one family per prefix.
func TestDF17SurvivorFamilies(t *testing.T) {
	l, objs := df17History(t)
	r := rand.New(rand.NewPCG(17, 9))
	for i := range 2 { // incompressible, unrelated: no candidate links
		b := make([]byte, 64<<10)
		for k := range b {
			b[k] = byte(r.Uint32())
		}
		l.put(fmt.Sprintf("noise/%d", i), b)
		time.Sleep(2 * time.Millisecond)
	}
	for _, o := range objs[:2] { // the same history again under another prefix
		l.put("copy/"+o.key, append(slices.Clone(o.raw), 'x'))
		time.Sleep(2 * time.Millisecond)
	}
	pol := df15DeltaPolicy()
	pol.Apply, pol.SurvivorKeep = false, 1
	g := df17Graph(t.Context(), t, l.s, pol)
	defer g.close()
	var got []string
	for i, nd := range g.nodes {
		if g.survives[i] {
			got = append(got, nd.obj.key)
		}
	}
	slices.Sort(got)
	want := []string{"copy/rel/b", "noise/1", "rel/c"}
	if !slices.Equal(got, want) {
		t.Fatalf("survivors %v, want %v", got, want)
	}
}

// TestDF17SurvivorShadow checks the incremental survivor closure against a
// from-scratch evaluation after random moves, and that pricing the horizon
// never raises the planned survivor closure.
func TestDF17SurvivorShadow(t *testing.T) {
	l, objs := df17History(t)
	pol := df15DeltaPolicy()
	pol.Apply, pol.SurvivorKeep, pol.SurvivorWeight = false, 1, 1
	g := df17Graph(t.Context(), t, l.s, pol)
	defer g.close()
	var survivors int
	for i, nd := range g.nodes {
		if g.survives[i] {
			survivors++
			if nd.obj.key != objs[len(objs)-1].key {
				t.Fatalf("survivor %s, want the newest release", nd.obj.key)
			}
		}
	}
	if survivors != 1 {
		t.Fatalf("%d survivors, want 1", survivors)
	}
	e := newRGEval(g, g.currentSel())
	if e.surv == nil {
		t.Fatal("no survivor shadow")
	}
	r := rand.New(rand.NewPCG(17, 2))
	var deltas int
	for step := 0; step < 400; step++ {
		v := int32(r.IntN(len(g.nodes)))
		o := int32(r.IntN(len(g.nodes[v].opts)))
		if g.nodes[v].opts[o].kind == rgDelta {
			deltas++
		}
		e.set(v, o)
		if step%20 == 0 {
			fresh := newRGEvalLive(g, e.sel, g.survives)
			if fresh.bytes != e.surv.bytes || fresh.meta != e.surv.meta {
				t.Fatalf("step %d: incremental survivor closure %d/%d, from scratch %d/%d", step, e.surv.bytes, e.surv.meta, fresh.bytes, fresh.meta)
			}
		}
	}
	if deltas == 0 {
		t.Fatal("the history generated no delta options")
	}
	var survW [2]int64
	var visW [2]int64
	for k, w := range []float64{0, 1} {
		g.pol.SurvivorWeight = w
		e, _ := g.solve("global", g.pol.ReadWeight)
		st := e.state("global", false)
		survW[k], visW[k] = st.SurvivorBytes, st.Bytes
		oe, n := g.solve("oracle", g.pol.ReadWeight)
		if n != 1 {
			t.Fatalf("oracle solved %d partitions", n)
		}
		if os := oe.state("oracle", false); os.Objective > st.Objective+1e-6 {
			t.Fatalf("w=%g: oracle objective %.0f above the search's %.0f", w, os.Objective, st.Objective)
		}
	}
	if survW[1] > survW[0] {
		t.Fatalf("pricing the horizon raised the survivor closure: %d -> %d", survW[0], survW[1])
	}
	t.Logf("survivor closure %d -> %d, visible %d -> %d", survW[0], survW[1], visW[0], visW[1])
}

// TestDF17ReadMemoExact: memoized read costs equal a fresh evaluation of
// the read model for every live content after random selection moves.
func TestDF17ReadMemoExact(t *testing.T) {
	l, _ := df17History(t)
	pol := df15DeltaPolicy()
	pol.Apply = false
	g := df17Graph(t.Context(), t, l.s, pol)
	defer g.close()
	e := newRGEval(g, g.currentSel())
	r := rand.New(rand.NewPCG(17, 3))
	for step := 0; step < 300; step++ {
		v := int32(r.IntN(len(g.nodes)))
		e.set(v, int32(r.IntN(len(g.nodes[v].opts))))
		for x, nd := range g.nodes {
			if !nd.live || e.depth(int32(x)) < 0 {
				continue
			}
			got, gotW := e.readCost(int32(x)), e.wholeRead(int32(x))
			want, wantW := g.sparseCost(e, int32(x)), g.wholeCost(e, int32(x))
			if got != want || gotW != wantW {
				t.Fatalf("step %d node %d: memo %.3f/%.3f, model %.3f/%.3f", step, x, got, gotW, want, wantW)
			}
		}
	}
	if g.readMemo.hits == 0 {
		t.Fatal("the memo never hit")
	}
	t.Logf("memo hits %d misses %d", g.readMemo.hits, g.readMemo.miss)
}

// TestDF17SurvivorMaskCoversClosure: rgBuild closes over record bases no
// live manifest names after sizing survives; a state of such a graph, with
// or without markSurvivors, must cover them (a full-suite B10 regression).
func TestDF17SurvivorMaskCoversClosure(t *testing.T) {
	l, objs := df17History(t)
	pol := df15DeltaPolicy()
	pol.Apply = true
	if _, err := l.s.AuthorityOptimize(t.Context(), pol); err != nil {
		t.Fatal(err)
	}
	var based bool
	for _, o := range objs {
		if rec, _ := l.s.authLoad(sha256.Sum256(o.raw)); rec != nil && len(rec.Bases) > 0 {
			based = true
		}
	}
	if !based {
		t.Fatal("no delta records to close over")
	}
	for _, o := range objs[:len(objs)-1] {
		mustOK(t, l.s.DeleteObject("b", o.key))
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	g, err := l.s.rgBuild(t.Context(), pol.norm())
	mustOK(t, err)
	defer g.close()
	if len(g.survives) >= len(g.nodes) {
		t.Fatalf("no closure nodes after sizing: %d survives, %d nodes", len(g.survives), len(g.nodes))
	}
	g.partition()
	st := newRGEval(g, g.currentSel()).state("closure", false)
	if st.Survivors != 1 || st.SurvivorBytes <= 0 {
		t.Fatalf("survivor report over a closed graph: %+v", st)
	}
}

// TestDF17DefaultPlanUnchanged: without a survivor weight the planner's
// selection and objective are those of the visible objective, and the
// newest-order rule still keeps the newest version of a versioned key CDC.
func TestDF17DefaultPlanUnchanged(t *testing.T) {
	l, _ := df17History(t)
	pol := df15DeltaPolicy()
	pol.Apply = false
	plan := func(p OptimizePolicy) OptimizeReport {
		rep, err := l.s.AuthorityOptimize(t.Context(), p)
		mustOK(t, err)
		return rep
	}
	a := plan(pol)
	pol.SurvivorKeep = 1 // marks survivors for reporting only
	b := plan(pol)
	if a.Planned.Objective != b.Planned.Objective || a.Planned.Bytes != b.Planned.Bytes || len(a.Changes) != len(b.Changes) {
		t.Fatalf("survivor reporting changed the plan: %+v vs %+v", a.Planned, b.Planned)
	}
	if b.Planned.SurvivorBytes <= 0 || b.Planned.Survivors != 1 {
		t.Fatalf("survivor report: %+v", b.Planned)
	}
	// Versioned key: the newest version is a survivor without SurvivorKeep and stays CDC under "newest".
	v := newAuthLab(t)
	_, objs := df17History(t)
	for _, o := range objs {
		v.put("same", o.raw)
		time.Sleep(2 * time.Millisecond)
	}
	np := df15DeltaPolicy()
	np.Apply, np.Order = false, "newest"
	rep, err := v.s.AuthorityOptimize(t.Context(), np)
	mustOK(t, err)
	if rep.Planned.Survivors != 1 {
		t.Fatalf("versioned key: %d survivors", rep.Planned.Survivors)
	}
	newest := sha256.Sum256(objs[len(objs)-1].raw)
	for _, ch := range rep.Changes {
		if ch.SHA == fmt.Sprintf("%x", newest) && ch.To != "cdc" {
			t.Fatalf("newest version planned as %s under the newest order", ch.To)
		}
	}
}
