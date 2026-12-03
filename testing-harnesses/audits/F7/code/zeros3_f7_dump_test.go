package main

// F7: writes the deterministic fixtures of the HTTP signed-range test (code/http_ranges.sh) to $F7_DUMP.
// Relocated-code pairs (DF25 residual targets) and text histories (DF16 primed targets), several sizes.

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestF7DumpFixtures(t *testing.T) {
	dir := os.Getenv("F7_DUMP")
	if dir == "" {
		t.Skip("F7_DUMP not set")
	}
	mustOK(t, os.MkdirAll(dir, 0o755))
	w := func(name string, b []byte) { mustOK(t, os.WriteFile(filepath.Join(dir, name), b, 0o644)) }
	for i, n := range []int{3 << 20, 1 << 20} {
		seed := uint64(41 + i)
		v0, v1 := df25Reloc(seed, n)
		v2 := append([]byte(nil), v1...)
		for k := 1000; k < len(v2); k += 9973 {
			v2[k] ^= 0x5a
		}
		w(fmt.Sprintf("reloc%d-v0", i), v0)
		w(fmt.Sprintf("reloc%d-v1", i), v1)
		w(fmt.Sprintf("reloc%d-v2", i), v2)
		older, base, target := df16History(seed, n/2)
		w(fmt.Sprintf("text%d-v0", i), older)
		w(fmt.Sprintf("text%d-v1", i), base)
		w(fmt.Sprintf("text%d-v2", i), target)
	}
}

// TestF7StoreVersions counts the delta envelope versions of the authority records of the store at
// $F7_STORE (offline: the server must be stopped). Used by http_ranges.sh to show what the ranges exercised.
func TestF7StoreVersions(t *testing.T) {
	dir := os.Getenv("F7_STORE")
	if dir == "" {
		t.Skip("F7_STORE not set")
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	files, err := s.authFiles()
	mustOK(t, err)
	forms, vers := map[string]int{}, map[string]int{}
	for _, sha := range files {
		rec, err := s.authLoad(sha)
		mustOK(t, err)
		if rec == nil {
			continue
		}
		forms[fmt.Sprint(rec.Form)]++
		if rec.Form == authFormDelta && len(rec.Pieces) > 0 {
			hdr := make([]byte, 5)
			if _, err := newPieceSeq(s.newAuthCtx(), rec.Pieces).ReadAt(hdr, 0); err == nil {
				vers[fmt.Sprintf("%q/%d", hdr[:4], hdr[4])]++
			}
		}
	}
	fmt.Printf("F7STORE records=%d forms=%v delta_headers=%v\n", len(files), forms, vers)
}
