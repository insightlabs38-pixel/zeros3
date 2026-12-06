package main

import (
	"crypto/sha256"
	"testing"
)

func TestMA146ReturnedBytesIgnoreProofWindows(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	ks := pack145(t, s, tierWarm, 716000, 8, 4096, nil)
	st := s.packSnap()
	a, ok := st.lookup(ks[0])
	if !ok {
		t.Fatal("missing first locator")
	}
	b, ok := st.lookup(ks[1])
	if !ok || a.pack != b.pack {
		t.Fatal("missing adjacent locator")
	}
	h := &packHandles{}
	defer h.close()
	h.proofWindowLoad(st, a.pack, int64(a.off)-packRecordHeaderSize, int64(b.off)+int64(b.stored), 2)
	if h.proof == nil || h.proof.window == nil || h.proof.window.st != st {
		t.Fatal("missing hint when seeded")
	}
	h.proof.window.data[packRecordHeaderSize] ^= 1
	data, e := s.casReadH(ks[0], nil, h)
	mustOK(t, e)
	mustOK(t, s.casProofH(ks[0], nil, h))
	mustOK(t, s.casProofH(ks[1], nil, h))
	if sha256.Sum256(data) != ks[0] {
		t.Fatal("a returned record aliased the proof hint")
	}
}
