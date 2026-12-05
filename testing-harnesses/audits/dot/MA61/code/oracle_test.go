package main

import (
	"crypto/sha256"
	"encoding/json"
	"slices"
	"testing"
)

func ma61OracleGraph(n, movable int) *rgGraph {
	g := &rgGraph{nodes: make([]*rgNode, n), cphys: make([]int64, 3*n+1), ext: make([]int32, 3*n+1),
		pol: OptimizePolicy{Profile: "archive", MaxEvals: 1000}.norm(), model: rgDefaultModel, block: 4096}
	g.pol.ReadWeight, g.pol.WholeWeight, g.pol.ReadBudget, g.pol.WholeBudget = 0, 0, 0, 0
	g.cphys[0] = 193
	for i := range n {
		a, b, c := int32(1+i*3), int32(2+i*3), int32(3+i*3)
		g.cphys[a], g.cphys[b], g.cphys[c] = 833, 658, 691
		o := []*rgOpt{{kind: rgCDC, cur: true, comps: []int32{0, a}}}
		if i < movable {
			o = append(o, &rgOpt{kind: rgRep, comps: []int32{b}}, &rgOpt{kind: rgRep, comps: []int32{c}})
		}
		g.nodes[i] = &rgNode{live: true, opts: o}
	}
	return g
}
func TestMA61OracleFixedChoices(t *testing.T) {
	type c struct {
		name  string
		n, m  int
		limit int64
	}
	h := sha256.New()
	for _, s := range []c{
		{"fixed", 2000, 0, 1}, {"mostly-fixed", 4096, 4, 81}, {"blocked-limit", 4096, 4, 80},
		{"narrow", 16, 5, 243}, {"small-frontier", 572, 5, 243}, {"budget-0", 12, 0, 0},
		{"forced-different-option", 17, 4, 81}, {"zero-allowed", 17, 4, 81},
	} {
		t.Run(s.name, func(t *testing.T) {
			g := ma61OracleGraph(s.n, s.m)
			part := make([]int32, s.n)
			for i := range part {
				part[i] = int32(i)
			}
			if s.name == "forced-different-option" || s.name == "zero-allowed" {
				k := g.nodes[3]
				k.fixed = true
				k.opts[0].cur = false
				if s.name != "zero-allowed" {
					k.opts[1].cur = true
				}
			}
			e := newRGEval(g, g.currentSel())
			before := e.objective()
			ok := e.oracle(part, s.limit)
			after := e.objective()
			if !e.feasibleAll(part) || after > before {
				t.Fatal("oracle left a bad incumbent")
			}
			if !ok && !slices.Equal(e.sel, g.currentSel()) {
				t.Fatal("too-large oracle mutated plan")
			}
			b, err := json.Marshal(e.sel)
			mustOK(t, err)
			h.Write(b)
			t.Logf("MA61ORACLE case=%s completed=%t transitions=%d before=%.0f after=%.0f sel=%x", s.name, ok, e.evals, before, after, sha256.Sum256(b))
		})
	}
	t.Logf("MA61ORACLE sum=%x", h.Sum(nil))
}
func BenchmarkMA61Oracle(b *testing.B) {
	for _, c := range []struct {
		name            string
		n, active, part int
	}{
		{"wide-sparse-graph", 32768, 3, 3}, {"fixed-tail", 3000, 4, 3000}, {"narrow", 16, 5, 16},
	} {
		g := ma61OracleGraph(c.n, c.active)
		original := g.currentSel()
		part := make([]int32, c.part)
		for i := range part {
			part[i] = int32(i)
		}
		e := newRGEval(g, original)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, v := range part[:min(c.active, len(part))] {
					e.set(v, original[v])
				}
				if !e.oracle(part, 1<<20) {
					b.Fatal("fixture exceeded limit")
				}
			}
		})
	}
}
