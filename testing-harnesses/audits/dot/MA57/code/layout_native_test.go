package main

import (
	"fmt"
	"os"
	"testing"
)

func ma57NativeLayout(n, density int) (*rgGraph, *rgEval, []int32, []int32) {
	g, sel := ma57Graph(n, false)
	g.pol.JointPlacement = true
	for i := range g.ext {
		g.ext[i] = 0
	}
	for i := range g.nodes {
		g.nodes[i].live = false
		g.nodes[i].extDep = 0
	}
	g.buildLayoutRank()
	e := newRGEval(g, sel)
	var full, empty []int32
	for c := range e.ref {
		if c%100 < density {
			e.addComps(&rgOpt{comps: []int32{int32(c)}}, 1)
			full = append(full, int32(c))
		} else {
			empty = append(empty, int32(c))
		}
	}
	return g, e, full, empty
}
func TestMA57NativeLayoutBits(t *testing.T) {
	for _, n := range []int{4096, 10024} {
		for _, d := range []int{1, 4, 21, 24, 25, 76} {
			_, e, on, off := ma57NativeLayout(n, d)
			if len(e.layoutBits) == 0 || e.layoutActive != len(on) {
				t.Fatal("did not initialize layout index")
			}
			for q := 0; q < 35; q++ {
				i, j := q%len(on), q%len(off)
				a, b := on[i], off[j]
				e.addComps(&rgOpt{comps: []int32{a}}, -1)
				e.addComps(&rgOpt{comps: []int32{b}}, 1)
				on[i], off[j] = b, a
				if e.layoutActive != len(on) {
					t.Fatal("transition active count drift")
				}
				p, r := e.projectedPackBytes()
				saved := e.layoutBits
				e.layoutBits = nil
				e.layoutValid = false
				x, y := e.projectedPackBytes()
				e.layoutBits = saved
				e.layoutValid = false
				if p != x || r != y {
					t.Fatalf("engine sparse projection mismatch %d/%d at move %d", n, d, q)
				}
				for c, ref := range e.ref {
					rank := e.g.layoutRank[c]
					mark := e.layoutBits[rank/64]&(uint64(1)<<uint(rank%64)) != 0
					if mark != (ref != 0) {
						t.Fatalf("active rank mismatch %d/%d", c, rank)
					}
				}
			}
		}
	}
	t.Logf("MA57ENGINE_LAYOUT exact 420 native transitions at both sides of sparse admission")
}
func BenchmarkMA57NativeLayout(b *testing.B) {
	mode := os.Getenv("MA57_LAYOUT_NATIVE")
	for _, d := range []int{1, 10, 75} {
		b.Run(fmt.Sprint(d), func(b *testing.B) {
			_, e, on, off := ma57NativeLayout(65536, d)
			if mode == "reference" {
				e.layoutBits = nil
			}
			k := 0
			b.ReportAllocs()
			for b.Loop() {
				k = (k + 1) % min(len(on), len(off))
				a, z := on[k], off[k]
				e.addComps(&rgOpt{comps: []int32{a}}, -1)
				e.addComps(&rgOpt{comps: []int32{z}}, 1)
				on[k], off[k] = z, a
				p, r := e.projectedPackBytes()
				ma57FloatSink = float64(p ^ r)
			}
		})
	}
}
