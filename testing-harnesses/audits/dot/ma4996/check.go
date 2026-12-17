package main

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestMA4996ActualMergePlan(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := b4FixturePackBytes
	b4FixturePackBytes = 64 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 160, 9<<10)
	}()
	s := b4OpenMaint(t, dir)
	st := s.packSnap()
	reach, e := s.computeReachabilityObserved(false, nil)
	mustOK(t, e)
	us := s.packUsages(reach.live())
	if len(us) < 12 {
		t.Fatalf("need at least twelve actual packs, got %d", len(us))
	}
	base := time.Now().Add(-24 * time.Hour)
	for i, p := range st.packs {
		at := base.Add(time.Duration(i%5) * time.Hour)
		mustOK(t, os.Chtimes(p.path, at, at))
	}
	for _, sel := range [][]packUsage{nil, us[:2:2], us[:len(us):len(us)]} {
		var a, b MaintReport
		x := stockMA4996MergeSmall(st, us, sel, &a)
		y := maintMergeSmall(st, us, sel, &b)
		if !slices.Equal(x, y) || a.SmallMerged != b.SmallMerged {
			t.Fatalf("planner order changed: report %d vs %d", a.SmallMerged, b.SmallMerged)
		}
		if len(sel) == 0 && a.SmallMerged != smallMergeFanIn {
			t.Fatalf("did not exercise selection, got %d", a.SmallMerged)
		}
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
	t.Logf("MA4996 exact chooser over %d real packs and %d bodies", len(us), len(want))
}
