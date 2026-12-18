package main

import "testing"

func TestConsolidationObjectZeroListSkipsSnapshot(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	_, err = s.PutObject("audit", "group/item", []byte("value"), "text/plain", nil)
	mustOK(t, err)
	s.mu.Lock()
	before := s.ns.objMut.epoch
	s.mu.Unlock()
	for _, limit := range []int{0, -1} {
		page, err := s.ListObjectsV2("audit", "group/", "/", "", limit)
		mustOK(t, err)
		if page.contents != nil || page.commonPrefixes != nil || page.truncated || page.lastConsumedKey != "" {
			t.Fatalf("nonempty page for limit %d", limit)
		}
	}
	s.mu.Lock()
	after := s.ns.objMut.epoch
	s.ns.damaged = errNSCorrupt
	s.mu.Unlock()
	if before != after {
		t.Fatalf("zero pages advanced overlay epoch: %d to %d", before, after)
	}
	if _, err = s.ListObjectsV2("audit", "", "", "", 0); err != errNSCorrupt {
		t.Fatalf("damaged namespace error lost: %v", err)
	}
	if _, err = s.ListObjectsV2("missing", "", "", "", 0); err != errNoSuchBucket {
		t.Fatalf("missing bucket precedence lost: %v", err)
	}
}
