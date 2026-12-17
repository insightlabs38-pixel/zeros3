package main

import (
	"maps"
	"os"
	"testing"
	"time"
)

func TestMA4956DecisionMapExact(t *testing.T) {
	r := newDF22Remote(t)
	dir, body := df118PairStore(t, 4, .31)
	df22Init(t, dir, r, "ma4956/maps")
	cfg, e := readRemoteConfig(dir)
	mustOK(t, e)
	cfg.Cleaning = &remoteCleaning{StorageGBMonth: .02, GetPer1000: .0001, HorizonDays: 16.25, MinStorageDays: 12}
	mustOK(t, RemoteInit(dir, cfg))
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	opt.ignoreCohorts = true // DF22 arrival grouping control; writes real bundles.
	rep, e := s.remoteOffload(opt)
	mustOK(t, e)
	if rep.Bundles == 0 || rep.Packs == 0 {
		t.Fatalf("need genuine offload: %+v", rep)
	}
	mustOK(t, s.Close())
	df118DeleteA(t, dir, body)
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	st := s.packSnap()
	reach, e := s.computeReachabilityObserved(false, nil)
	mustOK(t, e)
	us := packUsagesForState(st, reach.liveSet())
	rs, e := remoteStoreFor(dir)
	mustOK(t, e)
	for pass, age := range []time.Duration{4 * 24 * time.Hour, 188 * 24 * time.Hour} {
		now := time.Now()
		for i, p := range st.packs {
			if remoteBodyAt(p.path) == nil || st.isGone(uint32(i)) {
				continue
			}
			stamp := now.Add(-age)
			if pass == 1 && i%3 == 0 {
				stamp = now.Add(-2 * 24 * time.Hour)
			}
			mustOK(t, os.Chtimes(p.path, stamp, stamp))
		}
		var wantR, gotR MaintReport
		before := rs.snapshot()
		want := s.ma4956StockRemoteCleanSelect(st, us, &wantR)
		got := s.remoteCleanSelect(st, us, &gotR)
		after := remoteStatsDelta(rs.snapshot(), before)
		if len(got) == 0 || !maps.Equal(want, got) || wantR.RemoteCleanObjects != gotR.RemoteCleanObjects || after.Gets != 0 || after.Heads != 0 || after.Lists != 0 {
			t.Fatalf("pass %d differs: map size %d vs %d; candidates %d vs %d; requests %+v", pass, len(want), len(got), wantR.RemoteCleanObjects, gotR.RemoteCleanObjects, after)
		}
		t.Logf("MA4956 pass=%d members=%d selected=%d", pass, len(got), gotR.RemoteCleanObjects)
	}
	df22ReadAll(t, s, body)
	vr, e := s.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatalf("readback verify: %+v", vr.Issues)
	}
}
