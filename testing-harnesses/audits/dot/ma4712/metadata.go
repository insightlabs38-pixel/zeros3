package main

import (
	"reflect"
	"testing"
)

func TestMA4712KeepInlineManifestCold(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 12, 1200000)
	df22Init(t, dir, r, "ma4712/inline-binding")
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	fence := []byte("the metadata-residency witness")
	if _, e = s.PutObject("b", "manifest-fence", fence, "text/plain", nil); e != nil {
		t.Fatal(e)
	}
	s.Close()
	if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
		closeRemoteStore(dir)
	}()
	rr, e := s.reachabilityScan(false, func(rootScope, string, string, []chunkRef) {})
	if e != nil || !rr.OK() {
		t.Fatalf("unavailable placement roots: %+v %v", rr.Issues, e)
	}
	binary := s.packUsagesLive(rr.liveSet())
	rr.materializeChunkMaps()
	if old := s.packUsages(rr.live()); !reflect.DeepEqual(binary, old) {
		t.Fatal("binary live usage differs from stock")
	}
	expectMetadata := map[string]bool{}
	for _, u := range binary {
		if u.LiveManifestRecords > 0 {
			expectMetadata[u.ID] = true
		}
	}
	if !reflect.DeepEqual(expectMetadata, offloadMetadataDirectMA4712(s.packSnap(), rr.manTbl)) {
		t.Fatal("metadata presence differs")
	}
	hits := 0
	for _, u := range binary {
		if u.tier == tierCold && u.LiveManifestRecords > 0 {
			hits++
		}
	}
	if hits == 0 {
		t.Fatal("holdout did not create a cold live inline manifest")
	}
	o := DefaultRemoteOffloadOptions()
	o.Apply = true
	a, e := s.remoteOffloadDirectMA4712(o, nil)
	if e != nil || a.Packs == 0 || a.KeptMetadata != hits || a.VerifyBytes != a.ObjectBytes {
		t.Fatalf("metadata residency failed: %d %+v %v", hits, a, e)
	}
	s.Close()
	s = nil
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	bodies["manifest-fence"] = fence
	df22ReadAll(t, s, bodies)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatalf("verify after offload %+v %v", v, e)
	}
}
