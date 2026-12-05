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
