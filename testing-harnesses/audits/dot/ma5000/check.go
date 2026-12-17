package main

import (
	"slices"
	"testing"
	"time"
)

func TestMA5000DueSignedLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "ma5000/full", 8, 0)
	old := df38PayloadKeys(t, dir)
	at := time.Now().UTC()
	s, e := OpenStore(dir)
	mustOK(t, e)
	compare := func(want bool) {
		t.Helper()
		a, b := s.stockMA5000CollectDue(at), s.remoteCollectDue(at)
		if a != want || b != want {
			t.Fatalf("old=%v new=%v want=%v", a, b, want)
		}
	}
	compare(true)
	s.remoteCollected = at.Add(-remoteGrace)
	compare(false) // all sidecars still have their genuine stubs
	s.remoteCollected = at.Add(-remoteGrace + time.Nanosecond)
	compare(false) // grace short-circuits the scan
	mustOK(t, s.Close())
	df38Churn(t, dir, bodies, 3)
	s, e = OpenStore(dir)
	mustOK(t, e)
	s.remoteCollected = at.Add(-remoteGrace)
	compare(true) // real retirement marker
	cr, e := s.remoteCollect(0, true)
	mustOK(t, e)
	if len(cr.Deleted) == 0 {
		t.Fatalf("managed loopback collector removed nothing: %+v", cr)
	}
	after := df38PayloadKeys(t, dir)
	if len(after) >= len(old) || slices.Equal(after, old) {
		t.Fatalf("provider object roster did not shrink")
	}
	compare(false) // markers consumed with zero grace and registry confirmed
	mustOK(t, s.Close())
	df38Read(t, dir, bodies)
	b4Verify(t, dir, bodies)
	t.Logf("MA5000 due states exact; signed bodies=%d provider objects=%d to %d", len(bodies), len(old), len(after))
}
