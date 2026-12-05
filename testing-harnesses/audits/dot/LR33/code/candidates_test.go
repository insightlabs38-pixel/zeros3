package main

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

const lr33Key = "b\x00history"

func lr33Case(n, k, f, shape int) *authMigrator {
	r := rand.New(rand.NewSource(int64(n*91 + shape*73 + 3129)))
	m := &authMigrator{pol: AuthPolicy{Candidates: k, MaxDepth: 3}, order: make([]*authObj, 2*n+1), byKey: map[string][]int{}, index: map[uint64][]int{}, depth: map[int]int{}}
	h := make([]int, n)
	for i := range m.order {
		key := "other"
		if i%2 == 0 {
			key = "history"
		}
		m.order[i] = &authObj{bucket: "b", key: key, man: manifestV1{TotalLength: 128111}}
		if i < n*2 && (i%17 == 7 || shape == 2 && i > n*2-521 || shape == 3) {
			m.depth[i] = 4
		}
		if i%19 == 3 {
			m.order[i].man.TotalLength = xdMaxObject + 17
		}
		if i < n*2 && i%2 == 0 {
			h[i/2] = i
		}
	}
	if shape == 4 && n > 3 {
		h[n-2], h[n-3] = h[n-3], h[n-2]
	}
	if shape == 5 && n > 3 {
		h[n/2] = h[n/2-1]
	}
	if shape == 6 && n > 3 { // all feature rows tie with the newest history until membership resolves them
		for x := 0; x < f; x++ {
			for j := max(1, 2*n-127); j < 2*n; j += 2 {
				m.index[uint64(x)] = append(m.index[uint64(x)], j)
			}
		}
	} else if shape == 7 { // likely winners early; feature ranks can eliminate an ineligible suffix
		for x := 0; x < f; x++ {
			for j := 8; j < min(n*2, 136); j += 2 {
				m.index[uint64(x)] = append(m.index[uint64(x)], j)
			}
		}
		for j := n; j < n*2; j++ {
			m.depth[j] = 4
		}
	} else if n != 0 {
		for x := 0; x < f; x++ {
			seen := map[int]bool{}
			for len(seen) < min(64, 2*n) {
				j := r.Intn(2 * n)
				if seen[j] {
					continue
				}
				seen[j] = true
				m.index[uint64(x)] = append(m.index[uint64(x)], j)
			}
		}
	}
	m.byKey[lr33Key] = h
	return m
}
func lr33Features(n int) []uint64 {
	v := make([]uint64, n)
	for j := range v {
		v[j] = uint64(j)
	}
	return v
}

type lr33Score struct{ pos, score int }

func lr33Oracle(m *authMigrator, feats []uint64, extra map[int]int, w bool) []int {
	rows := make([]lr33Score, 0)
	// Independent per-position calculation. It neither builds a map from ranking
	// inputs nor uses the engine's candidate eligibility helper.
	historyHits := make([]int, len(m.order))
	postingHits := make([]int, len(m.order))
	for _, j := range m.byKey[lr33Key] {
		historyHits[j]++
	}
	for _, h := range feats {
		for _, j := range m.index[h] {
			postingHits[j]++
		}
	}
	for j := range m.order {
		n := historyHits[j] + postingHits[j] + extra[j]
		if n > 0 && m.depth[j] < m.pol.MaxDepth && (w || m.order[j].man.TotalLength <= xdMaxObject) {
			rows = append(rows, lr33Score{j, n})
		}
	}
	slices.SortFunc(rows, func(a, b lr33Score) int { return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(b.pos, a.pos)) })
	if m.pol.Candidates >= 0 {
		rows = rows[:min(len(rows), m.pol.Candidates)]
	}
	var out []int
	for _, row := range rows {
		out = append(out, row.pos)
	}
	return out
}
func TestLR33Order(t *testing.T) {
	h := sha256.New()
	c, total := 0, 0
	for _, n := range []int{0, 1, 17, 511, 512, 513, 1024, 4093, 65536} {
		for _, f := range []int{0, 1, 16} {
			for s := 0; s <= 7; s++ {
				if n == 65536 && (s == 4 || s == 5 || s == 6) {
					continue
				}
				m := lr33Case(n, 1, f, s)
				feats := lr33Features(f)
				for _, k := range []int{-1, 0, 1, 2, 8, 23} {
					for _, w := range []bool{false, true} {
						m.pol.Candidates = k
						got, want := m.candidates(n*2, feats, w), lr33Oracle(m, feats, nil, w)
						if !slices.Equal(got, want) || (got == nil) != (want == nil) {
							t.Fatalf("n=%d f=%d s=%d k=%d windowed=%t got=%v want=%v", n, f, s, k, w, got[:min(12, len(got))], want[:min(12, len(want))])
						}
						c++
						total += len(got)
						if k >= 0 {
							fmt.Fprintf(h, "%d/%d/%d/%d/%t=%v\n", n, f, s, k, w, got)
						}
					}
				}
			}
		}
	}
	t.Logf("LR33ORDER queries=%d rows=%d digest=%x", c, total, h.Sum(nil))
}

var lr33Sink []int

func BenchmarkLR33(b *testing.B) {
	for _, tc := range []struct{ n, f, s int }{{17, 1, 0}, {511, 16, 0}, {512, 16, 0}, {512, 1, 0}, {1024, 16, 0}, {8192, 16, 0}, {65536, 16, 0}, {65536, 0, 0}, {65536, 1, 2}, {65536, 1, 3}, {65536, 16, 7}, {8192, 16, 4}, {8192, 16, 5}, {8192, 16, 6}} {
		for _, k := range []int{2, 8} {
			b.Run(fmt.Sprintf("N%d/F%d/S%d/K%d", tc.n, tc.f, tc.s, k), func(b *testing.B) {
				m := lr33Case(tc.n, k, tc.f, tc.s)
				f := lr33Features(tc.f)
				b.ReportAllocs()
				for b.Loop() {
					lr33Sink = m.candidates(tc.n*2, f, false)
				}
			})
		}
	}
}
