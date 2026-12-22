package main

// DF53: apply encodes selected deltas from the trial's retained program instead of rebuilding indexes.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// df53Store fills a store with versioned text and random families (deltas over one and several bases).
func df53Store(t *testing.T, seed int) (*Store, map[string][]byte) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	cur := map[string][]byte{}
	for i := range 6 {
		k := fmt.Sprintf("f%d", i)
		if i%3 == 2 {
			cur[k] = genRandomBytes(int64(seed+i), 200<<10)
		} else {
			cur[k] = b5Text(uint64(seed+i), 150<<10)
		}
		for v := range 4 {
			if v > 0 {
				cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
			}
			_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	return s, cur
}

func df53Optimize(t *testing.T, seed int, noReuse bool) (string, int64, int64) {
	t.Helper()
	s, cur := df53Store(t, seed)
	defer s.Close()
	h0, m0 := rgProgHits.Load(), rgProgMisses.Load()
	pol := defaultServeOptimizePolicy()
	pol.noProgReuse = noReuse
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if rep.Applied == 0 || rep.Failed != 0 {
		t.Fatalf("applied %d failed %d", rep.Applied, rep.Failed)
	}
	for k, want := range cur {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	return df39Outcome(t, s), rgProgHits.Load() - h0, rgProgMisses.Load() - m0
}

// TestDF53ProgramReuseExact: the optimizer with retained programs publishes exactly the records and pieces of
// the control that matches every selected delta again, and every selected delta reuses its program.
func TestDF53ProgramReuseExact(t *testing.T) {
	ref, h, _ := df53Optimize(t, 5300, true)
	if h != 0 {
		t.Fatalf("control reused %d programs", h)
	}
	got, h, m := df53Optimize(t, 5300, false)
	if got != ref {
		t.Fatalf("outcome differs:\n%s\n%s", got, ref)
	}
	if h == 0 || m != 0 {
		t.Fatalf("hits %d misses %d", h, m)
	}
}

// TestDF53TamperedProgramFallsBack: a retained program that no longer reproduces its envelope (a copy moved
// within its base, a literal turned into a copy, the tiling broken) is never published: the option is matched
// again and the outcome is the control's.
func TestDF53TamperedProgramFallsBack(t *testing.T) {
	ref, _, _ := df53Optimize(t, 5310, true)
	t.Cleanup(func() { rgProgTamper = nil })
	for name, tamper := range map[string]func([]rgProgOp){
		"shift-copy": func(p []rgProgOp) {
			for i := range p {
				if p[i].base >= 0 && p[i].off > 0 {
					p[i].off--
					return
				}
			}
		},
		"lit-to-copy": func(p []rgProgOp) {
			for i := range p {
				if p[i].base < 0 {
					p[i].base = 0
					return
				}
			}
		},
		"untiled": func(p []rgProgOp) { p[len(p)-1].n++ },
	} {
		rgProgTamper = tamper
		got, h, m := df53Optimize(t, 5310, false)
		if got != ref {
			t.Fatalf("%s: outcome differs", name)
		}
		if m == 0 && name != "untiled" {
			t.Fatalf("%s: no tampered program was refused (hits %d)", name, h)
		}
	}
}

// TestDF53ProgOpsBounds: a program is expanded only when it tiles the target exactly and every copy lies in
// a named base; literals are the target's bytes.
func TestDF53ProgOpsBounds(t *testing.T) {
	tgt, base := []byte("0123456789"), []byte("abcdefgh")
	ok := []rgProgOp{{n: 3, base: -1}, {off: 2, n: 4, base: 0}, {n: 3, base: -1}}
	ops := rgProgOps(ok, tgt, [][]byte{base})
	if len(ops) != 3 || !bytes.Equal(ops[0].Lit, tgt[:3]) || !bytes.Equal(ops[2].Lit, tgt[7:]) || ops[1].Off != 2 || ops[1].TPos != 3 || ops[2].TPos != 7 {
		t.Fatalf("expanded %+v", ops)
	}
	for name, p := range map[string][]rgProgOp{
		"short":      {{n: 9, base: -1}},
		"long":       {{n: 11, base: -1}},
		"base-range": {{n: 3, base: -1}, {off: 5, n: 4, base: 0}, {n: 3, base: -1}},
		"base-index": {{n: 3, base: -1}, {off: 0, n: 4, base: 1}, {n: 3, base: -1}},
		"neg-off":    {{n: 3, base: -1}, {off: -1, n: 4, base: 0}, {n: 3, base: -1}},
	} {
		if rgProgOps(p, tgt, [][]byte{base}) != nil {
			t.Fatalf("%s: accepted", name)
		}
	}
}

// TestDF53ProgramBudget: programs past the pass budget are not kept (the option is matched again at apply).
func TestDF53ProgramBudget(t *testing.T) {
	g := &rgGraph{progBytes: rgProgBudget - 16}
	o1, o2 := &rgOpt{}, &rgOpt{}
	ops := []dwDcoreOp{{N: 4, Base: -1, Lit: []byte("abcd")}}
	g.keepProg(o1, ops)
	g.keepProg(o2, ops)
	if o1.prog == nil || o2.prog != nil || g.progBytes != rgProgBudget {
		t.Fatalf("kept %v %v bytes %d", o1.prog != nil, o2.prog != nil, g.progBytes)
	}
}

// TestDF53PredictedTrialsExact: long rankings (more versions than Candidates) have their singles predicted and
// their trials matched base-major; the graph (every option of every node, in order) is the control's (no
// warmVerify at all) with exact, wrong and empty predictions and with a predicted-trial budget too small to hold
// any. Predicted trials the planner did not take are dropped with their targets.
func TestDF53PredictedTrialsExact(t *testing.T) {
	l := newAuthLab(t)
	for fam := range 3 {
		v := b5Text(uint64(5330+fam), 90<<10+fam*5<<10)
		if fam == 2 {
			v = genRandomBytes(5332, 100<<10)
		}
		for i := range 9 {
			l.put(fmt.Sprintf("fam%d/k", fam), v)
			v = b5Mutate(v, uint64(fam*100+i), 6)
		}
	}
	l.reclaim()
	pol := func() OptimizePolicy { return df24NoCache(OptimizePolicy{}) }
	ctl := pol()
	ctl.noWarmVerify = true
	ref := df24Graph(t, l.s, ctl)
	exact := df24Graph(t, l.s, pol())
	if df24Sig(exact) != df24Sig(ref) {
		t.Fatal("predicted trials changed the graph")
	}
	if exact.preTaken == 0 || exact.preJobs.Load() == 0 || len(exact.preOps)+len(exact.preProg) != 0 || exact.preDropped != 0 {
		t.Fatalf("taken %d jobs %d left %d/%d dropped %d", exact.preTaken, exact.preJobs.Load(), len(exact.preOps), len(exact.preProg), exact.preDropped)
	}
	t.Cleanup(func() { rgPredictTamper = nil })
	orig := rgPredictBytes
	t.Cleanup(func() { rgPredictBytes = orig })
	for name, tamper := range map[string]func(int32, []int32) []int32{
		"none": func(int32, []int32) []int32 { return nil },
		"wrong": func(v int32, us []int32) []int32 {
			return append(us[len(us)/2:], us[:len(us)/2]...)[:max(0, len(us)-1)]
		},
		"foreign": func(v int32, us []int32) []int32 { return append(us, v) },
	} {
		rgPredictTamper = tamper
		if g := df24Graph(t, l.s, pol()); df24Sig(g) != df24Sig(ref) || len(g.preOps)+len(g.preProg) != 0 {
			t.Fatalf("%s prediction: graph differs or %d/%d trials left", name, len(g.preOps), len(g.preProg))
		}
	}
	rgPredictTamper, rgPredictBytes = nil, 1
	if g := df24Graph(t, l.s, pol()); df24Sig(g) != df24Sig(ref) {
		t.Fatal("budget-limited prediction changed the graph")
	}
	// With the plan cache: a pass whose shortlists are gone but whose estimates are cached predicts from them.
	rgPredictBytes = orig
	cdir := filepath.Join(l.s.root, rgPlanCacheDir)
	small := rgPlanSmallEntry
	rgPlanSmallEntry = -1 // DF125: every entry in a file of its own, so the kinds below can be removed
	t.Cleanup(func() { rgPlanSmallEntry = small })
	os.RemoveAll(cdir)
	cref := df24Graph(t, l.s, OptimizePolicy{noWarmVerify: true})
	ds, _ := filepath.Glob(filepath.Join(cdir, "D*"))
	ps, _ := filepath.Glob(filepath.Join(cdir, "P*"))
	if len(ds) == 0 || len(ps) == 0 {
		t.Fatalf("plan cache holds %d shortlists, %d option lists", len(ds), len(ps))
	}
	for _, f := range append(ds, ps...) {
		mustOK(t, os.Remove(f))
	}
	g := df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(g) != df24Sig(cref) || g.preTaken == 0 || g.preDropped != 0 {
		t.Fatalf("cached estimates: equal=%v taken %d dropped %d", df24Sig(g) == df24Sig(cref), g.preTaken, g.preDropped)
	}
}
