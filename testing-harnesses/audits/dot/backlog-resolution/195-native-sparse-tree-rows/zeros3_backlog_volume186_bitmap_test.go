package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBacklogVolume186Bitmap(t *testing.T) {
	r := rand.New(rand.NewPCG(19, 72))
	for _, fan := range []int{16, 32, 64, 128, 256, 512, 1024} {
		for trial := 0; trial < 2048; trial++ {
			a, b := make([]byte, fan/8), make([]byte, fan/8)
			for i := range fan {
				if r.IntN(5) == 0 {
					volSetBit(a, i)
				}
				if r.IntN(7) == 0 {
					volSetBit(b, i)
				}
			}
			lo := r.IntN(fan + 1)
			hi := lo + r.IntN(fan-lo+1)
			if trial%3 == 0 {
				b = nil
			}
			var want, got []int
			for i := lo; i < hi; i++ {
				if volBit(a, i) || (b != nil && volBit(b, i)) {
					want = append(want, i)
				}
			}
			it := newVolBitIter(a, b, lo, hi)
			for i, ok := it.next(); ok; i, ok = it.next() {
				got = append(got, i)
			}
			if !slices.Equal(got, want) {
				t.Fatal(fan, lo, hi, got, want)
			}
		}
	}
}
