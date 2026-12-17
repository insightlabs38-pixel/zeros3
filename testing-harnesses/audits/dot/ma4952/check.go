package main

import (
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

func TestMA4952RealRemoteSelector(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df118PairStore(t, 6, .40)
	df22Init(t, dir, r, "ma4952/live")
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	opt.ignoreCohorts = true // DF22 arrival grouping control; writes real bundles.
	rep, e := s.remoteOffload(opt)
	mustOK(t, e)
	if rep.Packs < 8 || rep.Bundles < 2 || rep.Objects >= rep.Packs {
		t.Fatalf("expected genuine bundles: %+v", rep)
	}
	mustOK(t, s.Close())
	df118DeleteA(t, dir, bodies)
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	st := s.packSnap()
	reach, e := s.computeReachabilityObserved(false, nil)
	mustOK(t, e)
	us := packUsagesForState(st, reach.liveSet())
	actual := make(map[string][]string)
	for i, p := range st.packs {
		if b := remoteBodyAt(p.path); b != nil && !st.isGone(uint32(i)) {
			if !isRemoteStub(p.path) {
				t.Fatalf("registered non-stub %s", p.path)
			}
			actual[b.side.Key] = append(actual[b.side.Key], p.path)
		}
	}
	wide := 0
	for _, group := range actual {
		if len(group) > 1 {
			wide++
		}
	}
	if wide < 2 {
		t.Fatalf("need two real bundles after prune: %d", wide)
	}
	rs, e := remoteStoreFor(dir)
	mustOK(t, e)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	yes, no := 0, 0
	for _, m := range []string{"old", "young-first", "young-last", "future"} {
		t.Run(m, func(t *testing.T) {
			keys := make([]string, 0, len(actual))
			for k := range actual {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for k, key := range keys {
				paths := actual[key]
				for i, p := range paths {
					a := now.Add(-182 * 24 * time.Hour)
					if k%2 == 0 && (m == "young-first" && i == 0 || m == "young-last" && i == len(paths)-1) {
						a = now.Add(-5 * 24 * time.Hour)
					}
					if m == "future" && k%2 == 0 && i == 0 {
						a = now.Add(24 * time.Hour)
					}
					mustOK(t, os.Chtimes(p, a, a))
				}
			}
			for i, c := range []*remoteCleaning{df118Standard, df118Archive, {StorageGBMonth: .02, MinStorageDays: 35, ReadGB: .012}, {StorageGBMonth: .02, HorizonDays: 6.99}} {
				before := rs.snapshot()
				var stock, base, early MaintReport
				var ns, na, nb int
				s1 := func(p string) (os.FileInfo, error) { ns++; return os.Stat(p) }
				a1 := func(p string) (os.FileInfo, error) { na++; return os.Stat(p) }
				b1 := func(p string) (os.FileInfo, error) { nb++; return os.Stat(p) }
				want := ma4950Select(c, st, us, &stock, now, s1, false)
				b := ma4950Select(c, st, us, &base, now, a1, true)
				f := ma4952Select(c, st, us, &early, now, b1, true)
				if !maps.Equal(want, b) || !maps.Equal(want, f) || stock.RemoteCleanObjects != base.RemoteCleanObjects || stock.RemoteCleanObjects != early.RemoteCleanObjects || nb > na || na > ns {
					t.Fatalf("different remote plans: %d/%d/%d, stats=%d/%d/%d", stock.RemoteCleanObjects, base.RemoteCleanObjects, early.RemoteCleanObjects, ns, na, nb)
				}
				if stock.RemoteCleanObjects > 0 {
					yes++
				}
				if stock.RemoteCleanObjects < len(actual) {
					no++
				}
				d := remoteStatsDelta(rs.snapshot(), before)
				if d.Gets != 0 || d.Heads != 0 || d.Lists != 0 {
					t.Fatalf("selector made remote requests: %+v", d)
				}
				t.Logf("MA4952 mode=%s config=%d groups=%d bundled=%d selected=%d stats=%d/%d/%d", m, i, len(actual), wide, stock.RemoteCleanObjects, ns, na, nb)
			}
		})
	}
	if yes == 0 || no == 0 {
		t.Fatalf("did not exercise both outcomes: %d/%d", yes, no)
	}
	df22ReadAll(t, s, bodies)
	vr, e := s.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatalf("remote verify failed: %+v", vr.Issues)
	}
}
