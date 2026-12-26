package main

import (
	"math"
	"slices"
	"testing"
)

func TestBacklogCompiledDiversified1568(t *testing.T) {
	h := rgCompiledHints{budget: 8 << 20}
	var all []item1555
	rows := append(controlled1555(t), genuine1555(t)...)
	for i, r := range rows {
		k, d, _, ok := compiledGzipHint(r.raw, [32]byte{}, authWindowMin)
		if !ok {
			t.Fatal("valid hint", r.name)
		}
		for _, limit := range []int{2, 4, 6} {
			want := dense1555(k, d, all, 1)
			ranked := slices.Clone(all)
			slices.SortStableFunc(ranked, func(a, b item1555) int {
				x, y := math.Abs(math.Log(d/a.d)), math.Abs(math.Log(d/b.d))
				if x < y {
					return -1
				}
				if x > y {
					return 1
				}
				return 0
			})
			for _, x := range ranked {
				if len(want) >= limit {
					break
				}
				if !slices.Contains(want, x.v) {
					want = append(want, x.v)
				}
			}
			if got := h.diversified(k, d, limit); !slices.Equal(got, want) {
				t.Fatal("bounded diverse exact", i, limit, got, want)
			}
		}
		if h.add(int32(i), k, d) {
			all = append(all, item1555{int32(i), k, d})
		}
	}
}
