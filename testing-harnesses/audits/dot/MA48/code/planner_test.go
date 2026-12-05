package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func ma48CandidateCase(n, k int, shape string) *authMigrator {
	m := &authMigrator{
		pol:   AuthPolicy{Candidates: k, MaxDepth: 3},
		order: make([]*authObj, n+1), index: map[uint64][]int{}, byKey: map[string][]int{}, depth: map[int]int{},
	}
	for i := 0; i <= n; i++ {
		size := int64(105290 + i)
		if i%11 == 1 {
			size = xdMaxObject + 1
		}
		m.order[i] = &authObj{bucket: "bucket", key: "history", man: manifestV1{TotalLength: size}}
		if i%13 == 0 {
			m.depth[i] = 4
		}
		if i < n && (shape == "history" || shape == "ties" || shape == "mixed" && i%3 == 0) {
			m.byKey["bucket\x00history"] = append(m.byKey["bucket\x00history"], i)
		}
	}
	if shape != "ties" {
		r := rand.New(rand.NewSource(480091))
		for f := uint64(0); f < 16; f++ {
			seen := map[int]bool{}
			for len(m.index[f]) < min(n, 64) {
				i := r.Intn(n)
				if !seen[i] {
					seen[i] = true
					m.index[f] = append(m.index[f], i)
				}
			}
		}
	}
	return m
}
func ma48Features() []uint64 {
	v := make([]uint64, 16)
	for i := range v {
		v[i] = uint64(i)
	}
	return v
}
func ma48CandidateOracle(m *authMigrator, features []uint64, w bool) []int {
	score := make([]int, len(m.order))
	i := len(m.order) - 1
	for _, h := range features {
		for _, j := range m.index[h] {
			score[j]++
		}
	}
	for _, j := range m.byKey[m.order[i].bucket+"\x00"+m.order[i].key] {
		score[j]++
	}
	var rows []int
	for j, v := range score {
		if v > 0 && m.depth[j] < m.pol.MaxDepth && (w || m.order[j].man.TotalLength <= xdMaxObject) {
			rows = append(rows, j)
		}
	}
	// Reverse original history index for tie order, then stable only by score.
	slices.Reverse(rows)
	slices.SortStableFunc(rows, func(a, b int) int { return score[b] - score[a] })
	if m.pol.Candidates >= 0 && len(rows) > m.pol.Candidates {
		rows = rows[:m.pol.Candidates]
	}
	return rows
}
func TestMA48OrderExact(t *testing.T) {
	for _, shape := range []string{"sparse", "mixed", "history", "ties"} {
		for _, n := range []int{1, 17, 823, 16001} {
			u := ma48Features()
			h := sha256.New()
			var checks int
			for _, k := range []int{-1, 0, 1, 4, 8, 23} {
				for _, w := range []bool{false, true} {
					m := ma48CandidateCase(n, k, shape)
					got, want := m.candidates(n, u, w), ma48CandidateOracle(m, u, w)
					if !slices.Equal(got, want) {
						t.Fatalf("candidate order mismatch shape=%s n=%d k=%d windowed=%t got=%v want=%v", shape, n, k, w, got[:min(12, len(got))], want[:min(12, len(want))])
					}
					var z [8]byte
					binary.LittleEndian.PutUint64(z[:], uint64(len(got)))
					h.Write(z[:])
					for _, i := range got {
						binary.LittleEndian.PutUint64(z[:], uint64(i))
						h.Write(z[:])
						checks++
					}
				}
			}
			t.Logf("MA48ORDER shape=%s n=%d checked=%d sha=%x", shape, n, checks, h.Sum(nil))
		}
	}
}

func ma48Group(n, width int) (*authMigrator, []int, map[[32]byte]int, int64, int64) {
	r := rand.New(rand.NewSource(480716))
	m := &authMigrator{order: make([]*authObj, n), refs: map[[32]byte]int{}, phys: map[[32]byte]int64{}, pol: AuthPolicy{PriceCurrentStorage: true}}
	counts := map[[32]byte]int{}
	var sum, all int64
	hashes := make([][32]byte, max(1, n*width/3))
	s := make([]string, len(hashes))
	for i := range hashes {
		a := binary.LittleEndian.AppendUint64(nil, uint64(i))
		hashes[i] = sha256.Sum256(a)
		s[i] = hex.EncodeToString(hashes[i][:])
		m.phys[hashes[i]] = int64(303 + i%37)
	}
	idxs := make([]int, n)
	for i := range m.order {
		idxs[i] = i
		p := make([]chunkRef, width)
		seen := map[int]bool{}
		for j := range p {
			k := r.Intn(len(hashes))
			if j > 0 && j%3 != 0 {
				k = int(p[j-1].Length) - 1000
			}
			p[j] = chunkRef{SHA256: s[k], Length: int64(1000 + k)}
			if !seen[k] {
				seen[k] = true
				counts[hashes[k]]++
			}
		}
		m.order[i] = &authObj{man: manifestV1{Chunks: p}}
	}
	for i, h := range hashes {
		n := counts[h]
		if n == 0 {
			continue
		}
		m.refs[h] = n
		all += m.phys[h]
		if i%9 == 2 {
			m.refs[h]++
		} else {
			sum += m.phys[h]
		}
	}
	return m, idxs, counts, sum, all
}
func TestMA48GroupExact(t *testing.T) {
	for _, n := range []int{1, 8, 47, 128} {
		m, indices, want, reclaim, all := ma48Group(n, 37)
		got := m.groupCDCRefs(indices)
		if len(got) != len(want) {
			t.Fatalf("union n=%d", n)
		}
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("reference mismatch n=%d", n)
			}
		}
		a, b := ma48FastGroup(m, indices), m.groupChunkBytes(indices)
		if reference := m.groupReclaimable(indices, got); reference != a {
			t.Fatalf("planner group route %d != %d", a, reference)
		}
		if a != reclaim || b != all {
			t.Fatalf("n=%d got %d/%d wanted %d/%d", n, a, b, reclaim, all)
		}
		t.Logf("MA48GROUP members=%d unique=%d reclaim=%d all=%d", n, len(got), a, b)
	}
}

var ma48OrderSink []int
var ma48CostSink int64

func BenchmarkMA48Candidates(b *testing.B) {
	for _, n := range []int{128, 4096, 65536} {
		for _, shape := range []string{"sparse", "history", "ties"} {
			m := ma48CandidateCase(n, 8, shape)
			f := ma48Features()
			b.Run(fmt.Sprintf("%s/%d", shape, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma48OrderSink = m.candidates(n, f, false)
				}
			})
		}
	}
}
func BenchmarkMA48Group(b *testing.B) {
	for _, s := range [][2]int{{24, 13}, {128, 37}, {512, 270}} {
		m, ix, _, _, _ := ma48Group(s[0], s[1])
		b.Run(fmt.Sprintf("%d/%d", s[0], s[1]), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma48CostSink = ma48FastGroup(m, ix)
			}
		})
	}
}
