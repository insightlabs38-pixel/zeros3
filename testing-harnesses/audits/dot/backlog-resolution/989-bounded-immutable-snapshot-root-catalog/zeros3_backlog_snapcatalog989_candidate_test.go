package main

import "testing"

func scanViews989(s *Store) ([]view989, []VerifyIssue) {
	v, i := s.scanSnapshotRootViews()
	out := make([]view989, len(v))
	for j, p := range v {
		out[j] = view989{p.id, p.bucket, p.fp, p.n(), p.root}
	}
	return out, i
}
func account989(t *testing.T, s *Store) (int64, int, int) {
	t.Helper()
	s.snapMemoMu.Lock()
	defer s.snapMemoMu.Unlock()
	cats := map[*snapRootCatalog]int{}
	var cost int64
	packed := 0
	for _, m := range s.snapMemo {
		cost += m.rootBytes
		if m.packed != nil {
			if m.roots != nil {
				t.Fatal("two retained representations")
			}
			packed++
			cats[m.packed.cat]++
		}
	}
	for c, n := range cats {
		if c.refs != n || n < 1 {
			t.Fatal("exact catalog references", c.refs, n)
		}
		cost += c.charge
	}
	if cost != s.snapRootBytes || cost > snapshotMemoMaxRootBytes || cost < 0 {
		t.Fatal("exact native retained memo accounting", cost, s.snapRootBytes, snapshotMemoMaxRootBytes)
	}
	return cost, len(cats), packed
}
