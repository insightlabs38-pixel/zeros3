package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA612RotationOrderIsHint(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, dir := df49LooseStore(t)
	defer s.Close()
	const n = 320
	for i := range n {
		_, e := s.PutObject("b", fmt.Sprint(i), b4Body(612000+i, 1024), "application/octet-stream", nil)
		mustOK(t, e)
	}
	entries, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	var sums [][32]byte
	var parts [][]byte
	for _, e := range entries {
		p, e := os.ReadFile(filepath.Join(dir, "manifests", e.ManifestUUID+".json"))
		mustOK(t, e)
		sums = append(sums, sha256.Sum256(p))
		parts = append(parts, p)
		if len(parts) == 32 {
			fb07AddRawPack(t, s, parts...)
			parts = parts[:0]
		}
	}
	if len(sums) != n {
		t.Fatal("incorrect actual packed manifest population")
	}
	at := func(k int) *[32]byte { return &sums[k] }
	order := s.graphRotationReadOrder612(n, at)
	if len(order) != n {
		t.Fatal("expected eligible hot-sealed physical order")
	}
	seen := map[uint32]bool{}
	st := s.packSnap()
	for i, j := range order {
		if seen[j.row] || j.row >= n {
			t.Fatal("job omission or duplication")
		}
		seen[j.row] = true
		hit := st.best(at(int(j.row)))
		if hit == nil || hit.packIdx() != j.pack || i > 0 && (order[i-1].pack > j.pack || order[i-1].pack == j.pack && order[i-1].row > j.row) {
			t.Fatal("not retained physical order")
		}
	}
	s.packMu.Lock()
	s.packSt.Store(st.withoutPacks([]int32{int32(order[0].pack)}))
	s.packMu.Unlock()
	if got := s.graphRotationReadOrder612(n, at); got != nil {
		t.Fatal("missing packed records should retain original scheduler")
	}
	if s.graphRotationReadOrder612(128, at) != nil {
		t.Fatal("small scans should remain original")
	}
}
