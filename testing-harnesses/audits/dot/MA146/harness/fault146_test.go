package main

import "testing"

func TestMA146HintFallbackAndTrace(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	sums := pack145(t, s, tierWarm, 4900, 8, 4096, nil)
	st := s.packSnap()
	loc, ok := st.lookup(sums[0])
	if !ok {
		t.Fatal("missing primary")
	}
	loc1, ok := st.lookup(sums[1])
	if !ok || loc.pack != loc1.pack {
		t.Fatal("wrong fixture")
	}
	h := &packHandles{}
	defer h.close()
	begin := int64(loc.off) - packRecordHeaderSize
	end := int64(loc1.off) + int64(loc1.stored)
	h.proofWindowLoad(st, loc.pack, begin, end, 2)
	if h.proof == nil || h.proof.window == nil || h.proof.window.st != st {
		t.Fatal("hint not loaded")
	}
	h.proof.window.data[packRecordHeaderSize] ^= 0x80 // fake a damaged copy of the first record only
	mustOK(t, s.casProofH(sums[0], nil, h))
	mustOK(t, s.casProofH(sums[1], nil, h))
	// Existing record tracing must see each proof once, in ordinary mode.
	var calls int
	s.packTrace = &packTrace{OnRecord: func(*[32]byte, int32, int64, uint32, uint32, byte, int64, int64) { calls++ }}
	tbl := newDigestTable(len(sums))
	for _, sum := range sums {
		tbl.put(sum, 4096)
	}
	if got := s.checkChunksParallel(tbl, true); len(got) != 0 || calls != len(sums) {
		t.Fatal("reported proof is not exact", calls, got)
	}
	s.packTrace = nil
	// A stale window is ineligible after reloading the same packed files.
	mustOK(t, s.reloadPacks())
	if s.packSnap() == st {
		t.Fatal("fixture did not refresh")
	}
	mustOK(t, s.casProofH(sums[0], nil, h))
}
