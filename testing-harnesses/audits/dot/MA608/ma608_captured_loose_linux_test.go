package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

func TestMA608CapturedLooseOrder(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, _ := df49LooseStore(t)
	defer s.Close()
	const n = 256
	var a, b [][]byte
	for i := range n {
		v := b4Body(608000+i, 4096)
		_, e := s.PutObject("b", fmt.Sprintf("fixture-%04d", i), v, "application/octet-stream", nil)
		mustOK(t, e)
		switch i % 8 {
		case 0, 1:
			a = append(a, v) // this pack retires; loose copies still exist
		case 2, 3, 4, 5:
			b = append(b, v)
		}
	}
	retire, _ := fb07AddRawPack(t, s, a...)
	fb07AddRawPack(t, s, b...)
	// Some retiring records have a second indexed copy. Their position
	// must not appear in the loose list merely because the old primary left.
	fb07AddRawPack(t, s, a[:16]...)
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || s.graph == nil || s.graph.chunks.live != n || len(s.graph.loose) != 64 {
		t.Fatalf("initial census: %+v", rep)
	}
	st := s.packSnap()
	idx := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == retire.id && p.tier == retire.tier })
	if idx < 0 {
		t.Fatal("retiring pack not found")
	}
	s.packMu.Lock()
	s.packSt.Store(st.withoutPacks([]int32{int32(idx)}))
	s.packMu.Unlock()
	rr, rep = df49Mark(t, s, true)
	if !rr.OK() || rep.GraphChecks != n || rep.GraphMark != "delta" {
		t.Fatalf("wanted mandatory full verification: %+v", rep)
	}
	st = s.packSnap()
	var want [][32]byte
	for i, k := range s.graph.chunks.keys {
		if s.graph.chunks.cnt[i] == 0 {
			t.Fatal("wanted full dense proof")
		}
		loc, ok := st.lookup(k)
		if !ok || int64(loc.logical) != s.graph.chunks.lens[i] {
			want = append(want, k)
		}
	}
	if len(want) != 112 || !slices.Equal(want, s.graph.loose) {
		t.Fatalf("ordered loose count want=%d got=%d", len(want), len(s.graph.loose))
	}
	for _, v := range a[:16] {
		if slices.Contains(s.graph.loose, sha256.Sum256(v)) {
			t.Fatal("surviving duplicate was treated as loose")
		}
	}
	df49Check(t, s, "exact-captured-mixed", rr)
}
