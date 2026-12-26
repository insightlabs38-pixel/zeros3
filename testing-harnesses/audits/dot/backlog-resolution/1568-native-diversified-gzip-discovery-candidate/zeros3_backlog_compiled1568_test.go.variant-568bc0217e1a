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

// The wide geometry varies verified fingerprint sets and explicitly includes
// repeated density ties. Stable dense ordering is an independent oracle.
func TestBacklogCompiledDiversifiedWide1568(t *testing.T) {
	rows := append(controlled1555(t), genuine1555(t)...)
	var seeds []item1555
	for _, r := range rows {
		k, d, _, ok := compiledGzipHint(r.raw, [32]byte{}, authWindowMin)
		if !ok {
			t.Fatal("original verified input")
		}
		seeds = append(seeds, item1555{k: k, d: d})
	}
	h := rgCompiledHints{budget: 8 << 20}
	var all []item1555
	for i := 0; i < 2048; i++ {
		x := seeds[i%len(seeds)]
		k := x.k
		k.fps = slices.Clone(k.fps)
		for j := range k.fps {
			if j%7 == i%7 {
				k.fps[j] ^= uint64(i+1) << 11
			}
		}
		if i < 8 || i%64 == 0 {
			for _, limit := range []int{2, 4, 6} {
				want := dense1555(k, x.d, all, 1)
				ranked := slices.Clone(all)
				slices.SortStableFunc(ranked, func(a, b item1555) int {
					p, q := math.Abs(math.Log(x.d/a.d)), math.Abs(math.Log(x.d/b.d))
					if p < q {
						return -1
					}
					if p > q {
						return 1
					}
					return 0
				})
				for _, v := range ranked {
					if len(want) >= limit {
						break
					}
					if !slices.Contains(want, v.v) {
						want = append(want, v.v)
					}
				}
				for rep := 0; rep < 3; rep++ {
					if got := h.diversified(k, x.d, limit); !slices.Equal(got, want) {
						t.Fatal("wide deterministic diverse", i, limit, got, want)
					}
				}
			}
		}
		if h.add(int32(i), k, x.d) {
			all = append(all, item1555{int32(i), k, x.d})
		}
		if h.used > h.budget {
			t.Fatal("cache charge")
		}
	}
	t.Logf("diverse1568 exact scaled %d charged %d", len(all), h.used)
}
