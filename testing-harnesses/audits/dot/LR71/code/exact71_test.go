package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Generative, legal MethodDef-like numeric streams, independent of authentic
// heldouts. Includes missing methods, nulls, extreme offsets, repeats,
// opaque occurrences, relocations, and frame boundary changes.
func TestLR71GeneratedCoordinates(t *testing.T) {
	r := rand.New(rand.NewPCG(71, 335))
	cases := 0
	for iter := 0; iter < 64; iter++ {
		nOld := r.IntN(400) + 1
		n := r.IntN(420) + 1
		source := make([]sample71, nOld)
		target := make([]sample71, n)
		mapOld := make([]int, n)
		for j := range source {
			if r.IntN(8) == 0 {
				source[j] = sample71{Code: 2}
				continue
			}
			a := r.Uint32()
			if a == 0 {
				a = 1
			}
			source[j] = sample71{Actual: a, Pred: a, Code: uint64(r.IntN(2))}
		}
		for j := range target {
			a := r.Uint32()
			if j%71 == 0 {
				a = 0xffffffff
			}
			m := r.IntN(nOld + 8)
			if m >= nOld {
				m = -1
			}
			mapOld[j] = m
			if a == 0 || r.IntN(10) == 0 {
				target[j] = sample71{Code: 2}
				continue
			}
			v := uint32(r.IntN(90) + 1)
			rc := 2 + zig71(int64(a)-int64(v))
			target[j] = sample71{Actual: a, Pred: v, Code: rc<<1 | uint64(r.IntN(4)/3)}
		}
		prior := points71(source)
		expect := points71(target)
		encodedMap := runMap71(mapOld)
		q, e := readMap71(encodedMap, n, nOld)
		if e != nil || !slices.Equal(q, mapOld) {
			t.Fatal(iter, "map", e)
		}
		for _, v := range options71 {
			frame := r.IntN(65) + 1
			b, _, e := build71(target, prior, mapOld, v.mode, frame)
			if e != nil {
				t.Fatal(iter, v, e)
			}
			a, e := open71(b)
			if e != nil {
				t.Fatal(iter, v, e)
			}
			got, e := a.all(prior, mapOld, target)
			if e != nil || !slices.Equal(got, expect) {
				t.Fatal(iter, v, e)
			}
			cases++
		}
	}
	t.Logf("%d exact archive cases", cases)
}
