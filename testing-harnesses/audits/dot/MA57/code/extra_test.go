package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"testing"
)

func TestMA57TouchLifetime(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{1, 12, 96, 256, 257, 1024} {
		g, e := ma57Wide(n)
		nv := newRGEval(g, []int32{0})
		a, b := g.wholeCost(e, 0), g.sparseCost(nv, 0)
		c, d := g.sparseCost(e, 0), g.wholeCost(nv, 0)
		if math.Float64bits(a) != math.Float64bits(d) || math.Float64bits(b) != math.Float64bits(c) {
			t.Fatal("sparse or whole scratch leaked across calls")
		}
		if len(nv.tmp.m) > 256 || len(nv.tmp.dicts) > 128 {
			t.Fatal("oversized temporary whole-read scratch retained")
		}
		fallback := &rgEval{g: g, sel: []int32{0}, dep: []int8{0}, depOK: []bool{true}}
		if v := g.wholeCost(fallback, 0); math.Float64bits(v) != math.Float64bits(a) {
			t.Fatal("lazy whole-model scratch differs")
		}
		fmt.Fprintf(h, "%d %x %x\n", n, math.Float64bits(a), math.Float64bits(b))
	}
	t.Logf("MA57TOUCH mixed call order and bounded retention six cohorts receipt=%x", h.Sum(nil))
}

func TestMA57NativePlacementOccupancy(t *testing.T) {
	l := df24Lab(t)
	p := df24Policy(OptimizePolicy{Profile: "mixed", JointPlacement: true})
	g := df24Graph(t, l.s, p)
	g.partition() // normal optimizer preparation creates digest-order placement slots
	defer g.close()
	if len(g.layoutOrder) == 0 {
		t.Fatal("fixture did not engage native pack projection")
	}
	e := newRGEval(g, g.currentSel())
	count := func() int {
		n := 0
		for _, r := range e.ref {
			if r != 0 {
				n++
			}
		}
		return n
	}
	a := count()
	minimum, maximum, trials := a, a, 0
	physical, rewrite := e.projectedPackBytes()
	for i, nd := range g.nodes {
		original := e.sel[i]
		for j := range nd.opts {
			if int32(j) == original {
				continue
			}
			e.set(int32(i), int32(j))
			if e.feasible(int32(i)) {
				n := count()
				minimum, maximum = min(minimum, n), max(maximum, n)
				e.projectedPackBytes()
				trials++
			}
			e.set(int32(i), original)
		}
	}
	n1, n2 := e.projectedPackBytes()
	if trials == 0 || n1 != physical || n2 != rewrite || count() != a {
		t.Fatal("native pack projection did not recover after trials")
	}
	t.Logf("MA57OCCUPANCY components=%d, current=%d, trial-min=%d, trial-max=%d, trials=%d, projected=%d/%d", len(e.ref), a, minimum, maximum, trials, physical, rewrite)
}
