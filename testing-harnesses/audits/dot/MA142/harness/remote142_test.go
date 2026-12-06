package main

import (
	"fmt"
	"testing"
)

func TestMA142RemoteCopyProof(t *testing.T) {
	facility := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1200000)
	df22Init(t, dir, facility, "stores/test-ma142-proof")
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	report, e := s.remoteOffload(opt)
	mustOK(t, e)
	if report.Packs == 0 {
		t.Fatal("no remote cold packs")
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var h packHandles
	defer h.close()
	st := s.packSnap()
	packs, records := 0, 0
	for _, p := range st.packs {
		if p.open || p.tier != tierCold || remoteBodyAt(p.path) == nil {
			continue
		}
		_, entries, e := loadPackFile(p.path)
		mustOK(t, e)
		if len(entries) == 0 {
			continue
		}
		packs++
		for _, r := range entries[:min(len(entries), 8)] {
			mustOK(t, s.copyAtTier(r.sha, tierCold, nil))
			mustOK(t, s.copyAtTierH(r.sha, tierCold, nil, &h))
			if h.st != st || h.f == nil || h.f.body == nil {
				t.Fatal("not an actual remote-overlay proof", p.id)
			}
			records++
		}
		if packs >= 4 {
			break
		}
	}
	if packs < 2 || records < 8 {
		t.Fatal("need multiple remote packs", packs, records)
	}
	df22ReadAll(t, s, bodies)
	fmt.Printf("REMOTE142\t%d\t%d\t%d\n", report.Packs, packs, records)
}
