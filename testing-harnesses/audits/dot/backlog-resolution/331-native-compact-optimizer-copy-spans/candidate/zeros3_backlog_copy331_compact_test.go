package main

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestBacklogCopy331Model(t *testing.T) {
	r := rand.New(rand.NewPCG(331, 95))
	packed := 0
	for round := 0; round < 600; round++ {
		g, sel := df95RandGraph(r)
		e := newRGEval(g, sel)
		var before [][2]uint64
		for v := range int32(len(g.nodes)) {
			before = append(before, [2]uint64{math.Float64bits(g.sparseCost(e, v)), math.Float64bits(g.wholeCost(e, v))})
		}
		for _, nd := range g.nodes {
			for _, o := range nd.opts {
				o.compactCopies()
				if o.copies32 != nil {
					packed++
				}
			}
		}
		e = newRGEval(g, sel)
		for v := range int32(len(g.nodes)) {
			got := [2]uint64{math.Float64bits(g.sparseCost(e, v)), math.Float64bits(g.wholeCost(e, v))}
			if got != before[v] {
				t.Fatal("exact native model", round, v, got, before[v])
			}
		}
	}
	if packed == 0 {
		t.Fatal("no compact random options")
	}
	for _, p := range []rgCopy{{tpos: 1 << 32, n: 1}, {tpos: 0, n: 1 << 32}, {tpos: 0, n: 1, off: 1 << 32}} {
		o := &rgOpt{copies: make([]rgCopy, 8)}
		for i := range o.copies {
			o.copies[i] = p
		}
		o.compactCopies()
		if o.copies32 != nil || len(o.copies) != 8 {
			t.Fatal("wide scalar fallback")
		}
	}
	// Exact widened end arithmetic across 32-bit boundary.
	o := &rgOpt{}
	for i := 0; i < 8; i++ {
		o.copies = append(o.copies, rgCopy{tpos: int64(math.MaxUint32) - int64(8-i), n: 1, off: 1 << 31})
	}
	want := rgFirstCopyFrom(o.copies, math.MaxUint32-3, 0)
	o.compactCopies()
	if got := rgFirstCopy32From(o.copies32, math.MaxUint32-3, 0); got != want {
		t.Fatal("upper boundary", got, want)
	}
	t.Logf("compacted %d randomized actual options", packed)
}
