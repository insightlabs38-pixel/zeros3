package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA617PackedSizingGate(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, dir := df49LooseStore(t)
	defer s.Close()
	const n = 320
	for i := range n {
		_, e := s.PutObject("b", fmt.Sprint(i), b4Body(617000+i, 1024), "application/octet-stream", nil)
		mustOK(t, e)
	}
	entries, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	var sums [][32]byte
	var raws [][]byte
	for _, e := range entries {
		raw, e := os.ReadFile(filepath.Join(dir, "manifests", e.ManifestUUID+".json"))
		mustOK(t, e)
		sums = append(sums, sha256.Sum256(raw))
		raws = append(raws, raw)
	}
	at := func(i int) *[32]byte { return &sums[i] }
	if s.rotationMayReusePacked617(n, at) {
		t.Fatal("all-loose should use the exact original worker")
	}
	for i := 0; i < n; i += 32 {
		fb07AddRawPack(t, s, raws[i:i+32]...)
	}
	if !s.rotationMayReusePacked617(n, at) || s.rotationMayReusePacked617(128, at) {
		t.Fatal("sample or small-cutoff differs")
	}
	st := s.packSnap()
	first, second := st.best(at(0)), st.best(at(40))
	if first == nil || second == nil || first.packIdx() == second.packIdx() {
		t.Fatal("need two actual distinct sample packs")
	}
	s.packMu.Lock()
	s.packSt.Store(st.withoutPacks([]int32{int32(first.packIdx()), int32(second.packIdx())}))
	s.packMu.Unlock()
	if s.rotationMayReusePacked617(n, at) {
		t.Fatal("two actual misses should preserve original worker")
	}
	rr, e := s.computeReachability(true)
	mustOK(t, e)
	if !rr.OK() {
		t.Fatal("original proof no longer matches owned manifest fallbacks")
	}
}
