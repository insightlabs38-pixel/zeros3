package main

import (
	"bytes"
	"testing"
)

func TestMA635InitialSnapshotOnMiss(t *testing.T) {
	useProductionLayout(t)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("bench"))
	body := genRandomBytes(635, 512<<10)
	entry := mustPutObject(t, s, "bench", "payload", body, "application/octet-stream", nil)
	s.sealSegments()
	sm, err := s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
	mustOK(t, err)
	before := s.packSnap()
	r := s.newServedReader(sm, byteRange{71, 262})
	r.idx, r.offset = 1, sm.length(0) // state after next selects the first chunk
	_, ok, initial := r.span(0, sm.sum(0), 71, 263)
	if ok || initial != before || r.pr != nil {
		t.Fatal("raw span must pass the original snapshot to whole-chunk fallback")
	}
	s.packSt.Store(&packState{})
	defer s.packSt.Store(before)
	got, err := r.chunk(0, sm.sum(0), 0, initial)
	mustOK(t, err)
	defer r.close()
	if r.pr == nil || r.pr.st != before || !bytes.Equal(got, body[:sm.length(0)]) {
		t.Fatal("fallback did not use its captured pack snapshot")
	}
}
