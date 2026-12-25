package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBacklogNativePendingLeafEquivalence640(t *testing.T) {
	for _, n := range []int{4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(uint64(n), 640))
			v := &volPendingLeaves{}
			var oracle []volRow
			for i := 0; i < n*2; i++ {
				pos := uint64(rng.IntN(n)) * 4
				span := uint64(rng.IntN(20) + 1)
				k := uint8(volHole)
				if i%2 == 0 {
					k = volZero
				}
				r := volRow{start: pos, n: span, kind: k}
				if i%79 == 0 {
					r.start += 1 << 34
					r.n = 1 << 32
				}
				oracle = volSplice(oracle, r)
				v.splice(r)
				if i%127 == 0 || i == n*2-1 {
					if v.n != len(oracle) || !slices.Equal(v.flat(), oracle) {
						t.Fatal("exact native pending rows", i)
					}
					for _, pair := range [][2]uint64{{pos, pos + 1}, {pos, pos + 512}, {0, uint64(n) * 4}, {r.start, r.end()}, {r.start + 1, r.end() + 1}} {
						if !slices.Equal(v.clip(pair[0], pair[1]), volClip(oracle, pair[0], pair[1])) {
							t.Fatal("exact native clip", i, pair)
						}
						expected, ok := volFind(oracle, pair[0])
						got, found := v.find(pair[0])
						if found != ok || ok && got != expected {
							t.Fatal("exact native lookup")
						}
					}
				}
			}
		})
	}
}
