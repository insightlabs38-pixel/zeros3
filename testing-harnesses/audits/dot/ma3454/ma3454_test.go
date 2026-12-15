package main

import (
	"slices"
	"testing"
)

func TestMA3454ExactRank(t *testing.T) {
	for _, n := range []int{8, 16, 32, 128, 1024, 8192} {
		for _, k := range []int{1, 4, 8} {
			m := &authMigrator{
				pol:   AuthPolicy{Candidates: k, MaxDepth: 3},
				order: make([]*authObj, n+1), depth: make(map[int]int, n/8),
				index: map[uint64][]int{}, byKey: map[string][]int{},
			}
			for i := 0; i <= n; i++ {
				o := &authObj{bucket: "b", key: "current"}
				m.order[i] = o
				if i%97 == 0 {
					o.man.TotalLength = xdMaxObject + 1
				}
				if i%13 == 0 {
					m.depth[i] = 3
				}
				if i == n {
					continue
				}
				// Fixed sparse/tied/overlapping postings, the same score source in
				// both arms. Same-key adds a broader eligible history when large.
				if i%7 == 0 || n > 1024 {
					m.byKey["b\x00current"] = append(m.byKey["b\x00current"], i)
				}
				if i < 1024 {
					m.index[uint64(i/64)] = append(m.index[uint64(i/64)], i)
					if i%11 == 0 {
						m.index[uint64(16+i/64)] = append(m.index[uint64(16+i/64)], i)
					}
				}
			}
			sk := make([]uint64, 32)
			for i := range sk {
				sk[i] = uint64(i)
			}
			for _, width := range []int{16, 32} {
				use := sk[:width]
				for _, win := range []bool{false, true} {
					m.pol.Candidates = 16 // unchanged full-sort branch
					full := m.candidates(n, use, win)
					want := full[:min(k, len(full))]
					m.pol.Candidates = k
					for i := 0; i < 64; i++ {
						if got := m.candidates(n, use, win); !slices.Equal(got, want) {
							t.Fatalf("n=%d k=%d windowed=%t: %v != %v", n, k, win, got, want)
						}
					}
				}
			}
		}
	}
	t.Log("MA3454 exact: stable top results match incumbent total sort across 4,608 small and wide sketch comparisons")
}
