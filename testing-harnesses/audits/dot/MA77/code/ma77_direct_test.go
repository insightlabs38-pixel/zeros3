// Compile only with candidate affine, fused histogram and encoder table helpers.
package main

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestMA77DirectScores(t *testing.T) {
	rr := rand.New(rand.NewSource(333785))
	for _, d := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16, ncNumcoreDF32} {
		w := d.Width()
		for _, s := range []string{"affine", "rank", "edges", "identical"} {
			b, tg := ma77Tensor(t, s, 83, 151, d)
			n := len(tg) / d.Width()
			for i := 0; i < 512; i++ {
				a := rr.Intn(n)
				z := min(n, a+rr.Intn(1024))
				step := rr.Intn(7) + 1
				choices := [4]ncNumcore_affChoice{{1, 0}, {float32(rr.NormFloat64()), float32(rr.NormFloat64())}, {0, 0}, {0, math.Float32frombits(0x80000000)}}
				if i%2 == 0 {
					choices[2] = choices[0]
				}
				got := ncNumcore_affCosts(d, b, tg, a, z, step, choices)
				for j, c := range choices {
					exp := ncNumcore_groupCost(d, b, tg, a, z, step, c.a, c.c)
					if got[j] != exp {
						t.Fatalf("aff score %v/%s/%d: %v vs %v", d, s, j, got[j], exp)
					}
				}
			}
			for i := 0; i < 128; i++ {
				k := i * 13
				r := ncNumcoreMakeResidual(ncNumcoreRKey, w, tg[:k*w], b.Data[:k*w])
				ex, _ := ncNumcoreExps(d, b.Data[:k*w])
				got := ncNumcore_nrcEstimates(w, r, ex, k)
				for j, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
					want := ncNumcore_nrcEstimate(c, w, r, ex, k)
					if math.Float64bits(got[j]) != math.Float64bits(want) {
						t.Fatalf("NRC score changed %v/%s/%d/%d", d, s, k, j)
					}
				}
			}
		}
	}
	for i := 0; i < 2048; i++ {
		a := make([]uint32, 1+i%122)
		for j := range a {
			if (i+j)%4 > 0 {
				a[j] = uint32(rr.Intn(20000))
			}
		}
		f := ncNumcore_normFreqs(a)
		switch i % 6 {
		case 0:
			f[0]++
		case 1:
			if f[0] > 0 {
				f[0]--
			}
		}
		dec, e := ncNumcore_newTab(f)
		enc, e2 := ncNumcore_newEncodeTab(f)
		if (e == nil) != (e2 == nil) {
			t.Fatalf("table acceptance changes %v %v", e, e2)
		}
		if e == nil && (!reflect.DeepEqual(dec.freq, enc.freq) || !reflect.DeepEqual(dec.start, enc.start) || enc.dec != nil) {
			t.Fatalf("encode book metadata differs at case %d", i)
		}
	}
}
