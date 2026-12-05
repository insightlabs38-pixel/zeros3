package main

import (
	"fmt"
	"os"
	"testing"
)

func ma60BudgetGraph(n, alts int, joint bool) *rgGraph {
	g := &rgGraph{pol: OptimizePolicy{Profile: "archive", MaxEvals: 1}.norm(), model: rgDefaultModel, block: 4096,
		nodes: make([]*rgNode, n), ext: make([]int32, n+1), cphys: make([]int64, n+1)}
	g.pol.ReadWeight, g.pol.WholeWeight, g.pol.MigrationWeight = 0, 0, 0
	if joint {
		g.cphys[0] = 1 << 20
	}
	for i := range g.nodes {
		kind := rgCDC
		if joint {
			kind = rgRep
		}
		o := &rgOpt{kind: rgCDC, meta: int64(4*alts + 32), cur: true}
		if joint {
			o.comps = []int32{0}
		}
		nd := &rgNode{live: true, opts: []*rgOpt{o}}
		for j := 0; j < alts; j++ {
			nd.opts = append(nd.opts, &rgOpt{kind: kind, meta: int64(4*(alts-j) + 8)})
		}
		g.nodes[i] = nd
	}
	g.partition()
	return g
}

// This characterizes the baseline's unit of work rather than asserting future overshoot.
func TestMA60SearchBudgetProbe(t *testing.T) {
	for _, budget := range []int64{1, 4, 16} {
		for _, alts := range []int{8, 64, 256} {
			g := ma60BudgetGraph(1, alts, false)
			e := newRGEval(g, g.currentSel())
			e.single = true
			before := e.objective()
			e.localSearch(g.parts[0], budget)
			after := e.objective()
			if after > before || !e.feasibleAll(g.parts[0]) {
				t.Fatal("invalid local outcome")
			}
			t.Logf("MA60BUDGET lane=local budget=%d options=%d transitions=%d selected=%d before=%.0f after=%.0f", budget, alts, e.evals, e.sel[0], before, after)
		}
	}
	for _, members := range []int{4, 16, 32} {
		for _, budget := range []int64{1, 16} {
			g := ma60BudgetGraph(members, 12, true)
			e := newRGEval(g, g.currentSel())
			before := e.objective()
			moved := e.jointMoves(g.parts[0], budget)
			after := e.objective()
			if after > before || !e.feasibleAll(g.parts[0]) {
				t.Fatal("invalid joint outcome")
			}
			t.Logf("MA60BUDGET lane=joint budget=%d members=%d options=12 transitions=%d changed=%t before=%.0f after=%.0f", budget, members, e.evals, moved, before, after)
		}
	}
}
func BenchmarkMA60HolderKeyBaseline(b *testing.B) {
	for _, n := range []int{4, 16, 64} {
		v := make([]int32, n)
		for i := range v {
			v[i] = int32(i * 94743)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma60KeySink = fmt.Sprint(v)
			}
		})
	}
}

var ma60KeySink string

func TestMA60NativeSingleBudgetProbe(t *testing.T) {
	l := df24Lab(t)
	for _, budget := range []int64{1, 8, 128} {
		p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "single", MaxEvals: budget})
		g := df24Graph(t, l.s, p)
		g.partition()
		e := newRGEval(g, g.currentSel())
		e.single = true
		moves, worst := 0, int64(0)
		for _, part := range g.parts {
			start := e.evals
			e.localSearch(part, budget)
			n := e.evals - start
			if n > 0 {
				moves++
			}
			worst = max(worst, n)
			if !e.feasibleAll(part) {
				t.Fatal("native search found infeasible selection")
			}
		}
		strict := os.Getenv("MA60_REQUIRE_STRICT") == "1"
		if strict && worst > budget {
			t.Fatalf("strict native control exceeded transitions: budget=%d got=%d", budget, worst)
		}
		if moves == 0 && (!strict || budget >= 3) {
			t.Fatal("native control did not exercise local search")
		}
		g.close()
		t.Logf("MA60BUDGET native=true budget=%d parts=%d active=%d worst_transitions=%d all_transitions=%d", budget, len(g.parts), moves, worst, e.evals)
	}
}
