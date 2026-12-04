package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"maps"
	"os"
	"slices"
	"testing"
)

func ma17Digest(i int) [32]byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(i))
	return sha256.Sum256(b[:])
}
func ma17Selection(n int) (*reconPlan, []packUsage, []packUsage) {
	p := &reconPlan{packs: make(map[int32]bool)}
	us := make([]packUsage, n)
	var sel []packUsage
	for i := range us {
		us[i].idx = int32(i) * 3
		if i%2 == 0 {
			p.packs[us[i].idx] = true
		}
		if i%3 == 0 {
			sel = append(sel, us[i])
		}
	}
	if n >= 2 {
		us[len(us)-1] = us[0]
	}
	return p, us, sel
}
func ma17Family(n, probes int) (*Store, *reconFamily) {
	s := &Store{}
	f := &reconFamily{pieces: make(map[[32]byte]*reconPiece)}
	var st packState
	var at int
	var list []packEntry
	add := func() {
		id := fmt.Sprintf("%064x", at)
		q, e := st.withPack(packInfo{id: id, tier: tierHot}, list)
		if e != nil {
			panic(e)
		}
		s.packSt.Store(q)
	}
	rec1, rec2 := &authRecord{Form: authFormPin}, &authRecord{Form: authFormDelta, Depth: 1}
	f.recs = []*authRecord{rec1, rec2}
	for i := range n {
		id := ma17Digest(i)
		coord := int64(i * 30071)
		rec := rec1
		if i%3 == 0 {
			coord = -1
			rec = rec2
		}
		rec.Pieces = append(rec.Pieces, authPiece{SHA: id, Len: 4096})
		f.pieces[id] = &reconPiece{coord: coord, depth: int(rec.Depth), size: 4096, of: rec, anchors: []int64{int64(i % 71 * 17071), int64(i % 73 * 18771), int64(i % 61 * 15071)}, probesOfBody: 12, reads: i % 15}
		f.order = append(f.order, id)
		if i%53 != 0 {
			list = append(list, packEntry{sha: id, off: uint64(128 + at*20063), stored: uint32(512 + i%25000), logical: uint32(19000 + i%50000)})
			at++
		}
	}
	add()
	for p := range probes {
		var row [][32]byte
		for j := range min(77, n) {
			row = append(row, f.order[(p*63+j*19)%n])
		}
		if len(row) > 0 {
			row = append(row, row[0], ma17Digest(n+1))
		}
		f.probes = append(f.probes, row)
	}
	return s, f
}
func ma17Packs(n int) *packState {
	st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
	for i := range st.packs {
		st.packs[i] = packInfo{id: fmt.Sprintf("%064x", i), tier: tier(i % 3), open: i%9 == 0}
		if i%7 == 0 {
			st.gone[i/64] |= 1 << (i % 64)
		}
	}
	return st
}
func ma17Mark(t testing.TB, n int) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.packSt.Store(nil); s.Close() })
	s.packSt.Store(ma17Packs(n))
	return s
}
func ma17Weights(rows []packUsage) {
	for i := range rows {
		h := ma17Digest(i)
		rows[i].Reclaimable = int64(h[0]) // many stable ties
	}
}
func ma17Sort(sel []packUsage, k int) []packUsage {
	slices.SortStableFunc(sel, func(a, b packUsage) int { return cmp.Compare(b.Reclaimable, a.Reclaimable) })
	return sel[:k]
}

func TestMA17Equality(t *testing.T) {
	for _, n := range []int{1, 31, 256, 4096} {
		p, us, sel := ma17Selection(n)
		ma17Weights(us)
		for _, k := range []int{1, 2, 8, 32, 64, 65} {
			if k >= len(us) {
				continue
			}
			a := ma17Sort(slices.Clone(us), k)
			b := boundedRepackPacksMA17(slices.Clone(us), k)
			if !slices.EqualFunc(a, b, func(a, b packUsage) bool { return a.idx == b.idx && a.Reclaimable == b.Reclaimable }) {
				t.Fatal("top k", n, k)
			}
		}

		want := p.selectPacks(us, slices.Clone(sel))
		got := p.selectPacksMA17(us, slices.Clone(sel))
		dense := p.selectBitsMA17(us, slices.Clone(sel))
		eq := func(a, b packUsage) bool { return a.idx == b.idx }
		if !slices.EqualFunc(want, got, eq) || !slices.EqualFunc(want, dense, eq) {
			t.Fatal("pack selection", n)
		}
		if !slices.EqualFunc(p.selectPacks(us, nil), p.selectBitsMA17(us, nil), eq) {
			t.Fatal("empty prefix", n)
		}
		if n > 3 {
			p.packs[us[1].idx] = false
			us[2].idx = 2147483647
			p.packs[us[2].idx] = true
			us[3].idx = -2147483648
			p.packs[us[3].idx] = true
			if !slices.EqualFunc(p.selectPacks(us, nil), p.selectBitsMA17(us, nil), eq) {
				t.Fatal("sparse prefix", n)
			}
		}
		s, f := ma17Family(n, 48)
		for _, mode := range []int{reconPinsApart, reconInterleave} {
			first := f.layoutAs(mode, reconCluster)
			second := f.layoutMA17(mode, reconCluster)
			if !slices.Equal(first, second) || !slices.Equal(first, f.layoutDenseMA17(mode, reconCluster)) {
				t.Fatal("layout", n, mode)
			}
			wa, wb := s.reconEstimate(f, first)
			a, b := s.reconEstimateMA17(f, second)
			if a != wa || b != wb {
				t.Fatal("windows", n, mode, a, b, wa, wb)
			}
		}
		a, b := f.crossCluster()
		c, d := f.crossClusterMA17()
		if a != c || b != d {
			t.Fatal("clusters", n)
		}
		ss := ma17Mark(t, n)
		x, e := ss.maintBegin()
		if e != nil {
			t.Fatal(e)
		}
		ss.maintEnd(x)
		y, e := ss.maintBeginMA17()
		if e != nil {
			t.Fatal(e)
		}
		ss.maintEnd(y)
		if !x.idle.same(y.idle) || !maps.Equal(x.packs0, y.packs0) {
			t.Fatal("mark packs", n)
		}
	}
	for _, name := range []string{"", "0000", "名字\x01", "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"} {
		for _, v := range []tier{tierHot, tierWarm, tierCold} {
			h := fnv.New64a()
			fmt.Fprintf(h, "%s/%s", v.String(), name)
			if sealedPackKey(v, name) != h.Sum64() {
				t.Fatal("FNV", v, name)
			}
		}
	}
}

var ma17_sink int

func BenchmarkMA17(b *testing.B) {
	newPath := os.Getenv("MA17_VARIANT") != "base"
	densePath := os.Getenv("MA17_VARIANT") == "dense"
	for _, n := range []int{32, 4096, 16384} {
		p, us, sel := ma17Selection(n)
		ma17Weights(us)
		// Both write to their own identical input copy. Do not time the fixture copy.
		b.Run(fmt.Sprintf("topk-%d", n), func(b *testing.B) {
			m := ma17Sort
			if newPath {
				m = boundedRepackPacksMA17
			}
			in := slices.Clone(us)
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				b.StopTimer()
				copy(in, us)
				b.StartTimer()
				ma17_sink = len(m(in, 8))
			}
		})

		b.Run(fmt.Sprintf("selection-%d", n), func(b *testing.B) {
			m := p.selectPacks
			if newPath {
				m = p.selectPacksMA17
			}
			if densePath {
				m = p.selectBitsMA17
			}
			// Each iteration gets its own output slice but not a fresh input prefix allocation.
			out := make([]packUsage, len(sel), len(us)+len(sel))
			copy(out, sel)
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				ma17_sink = len(m(us, out[:len(sel)]))
			}
		})
		if n == 16384 {
			continue
		}
		s, f := ma17Family(n, 64)
		b.Run(fmt.Sprintf("layout-%d", n), func(b *testing.B) {
			m := f.layoutAs
			if newPath {
				m = f.layoutMA17
			}
			if densePath {
				m = f.layoutDenseMA17
			}
			b.ReportAllocs()
			for range b.N {
				ma17_sink = len(m(reconPinsApart, reconCluster))
			}
		})
		b.Run(fmt.Sprintf("estimate-%d", n), func(b *testing.B) {
			m := s.reconEstimate
			if newPath {
				m = s.reconEstimateMA17
			}
			b.ReportAllocs()
			for range b.N {
				a, z := m(f, f.order)
				ma17_sink = int(a + z)
			}
		})
		b.Run(fmt.Sprintf("clusters-%d", n), func(b *testing.B) {
			m := f.crossCluster
			if newPath {
				m = f.crossClusterMA17
			}
			b.ReportAllocs()
			for range b.N {
				a, z := m()
				ma17_sink = a + z
			}
		})
		ss := ma17Mark(b, n)
		b.Run(fmt.Sprintf("mark-%d", n), func(b *testing.B) {
			m := ss.maintBegin
			if newPath {
				m = ss.maintBeginMA17
			}
			b.ReportAllocs()
			for range b.N {
				ep, e := m()
				if e != nil {
					b.Fatal(e)
				}
				ma17_sink = len(ep.packs0)
				ss.maintEnd(ep)
			}
		})
	}
}
