package main

import (
	"testing"
)

func TestMA637DisabledRetainsEagerSnapshot(t *testing.T) {
	useProductionLayout(t)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("bench"))
	entry := mustPutObject(t, s, "bench", "payload", genRandomBytes(635, 512<<10), "application/octet-stream", nil)
	s.sealSegments()
	sm, err := s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
	mustOK(t, err)
	before := s.packSnap()
	r := s.newServedReader(sm, byteRange{71, 262})
	r.cc, r.admit = nil, false
	r.idx, r.offset = 1, sm.length(0)
	_, ok, initial := r.span(0, sm.sum(0), 71, 263)
	defer r.close()
	if ok || initial != nil || r.pr == nil || r.pr.st != before {
		t.Fatal("disabled-cache span did not preserve eager pack snapshot")
	}
}
