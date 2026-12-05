package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

func ma61AssemblyGraph(n, alts int) (*rgGraph, []int32) {
	g := ma61OracleGraph(n, n)
	part := make([]int32, n)
	for i, nd := range g.nodes {
		part[i] = int32(i)
		// Model many alternatives from the same few kinds of predecessor.
		// Preserve distinct option labels and real weight ties.
		for j := 0; j < alts; j++ {
			k := int32(1 + 3*i)
			x := &rgOpt{kind: rgRep, label: fmt.Sprintf("root/%d", j), comps: []int32{k}, meta: int64((j + 3) % 5)}
			if i > 0 && j%3 == 0 {
				x.kind = rgDelta
				x.bases = []int32{int32((i + j*17) % i)}
			}
			nd.opts = append(nd.opts, x)
		}
	}
	return g, part
}
func TestMA61AssemblyExact(t *testing.T) {
	for _, n := range []int{1, 3, 32, 127, 512} {
		g, part := ma61AssemblyGraph(n, 13)
		e := newRGEval(g, g.currentSel())
		e.arborescence(part)
		if !e.feasibleAll(part) {
			t.Fatal("native repair selected infeasible choice")
		}
		b, err := json.Marshal(e.sel)
		mustOK(t, err)
		t.Logf("MA61ASSEMBLE n=%d bytes=%d changes=%d selection=%x", n, e.retainedBytes(), e.evals, sha256.Sum256(b))
	}
}
func BenchmarkMA61Assembly(b *testing.B) {
	for _, n := range []int{64, 512, 2048} {
		for _, k := range []int{2, 13} {
			g, part := ma61AssemblyGraph(n, k)
			initial := g.currentSel()
			e := newRGEval(g, initial)
			b.Run(fmt.Sprintf("%d-alt%d", n, k), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					restoreSel(e, part, initial)
					e.arborescence(part)
				}
			})
		}
	}
}
