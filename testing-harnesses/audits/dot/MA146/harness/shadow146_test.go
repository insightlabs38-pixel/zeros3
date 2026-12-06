package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestMA146LooseShadowsColdCopies(t *testing.T) {
	ept := newDF22Remote(t)
	dir, _ := df22Store(t, 8, 1200000)
	df22Init(t, dir, ept, "stores/ma146-shadow")
	s, e := OpenStore(dir)
	mustOK(t, e)
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	off, e := s.remoteOffload(o)
	mustOK(t, e)
	if off.Packs < 2 {
		t.Fatal("no remote pack fixtures")
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	rr, e := s.reachabilityScanOpts(reachOpts{})
	mustOK(t, e)
	if len(rr.invalidChunks) != 0 {
		t.Fatal("invalid fixture")
	}
	rs, e := remoteStoreFor(s.root)
	mustOK(t, e)
	st := s.packSnap()
	objectSizes := map[string]int64{}
	tbl := newDigestTable(rr.tbl.len())
	type rec struct {
		k   [32]byte
		loc packLoc
	}
	var list []rec
	for i := 0; i < rr.tbl.len(); i++ {
		key := rr.tbl.keys[i]
		l, ok := st.lookup(key)
		if !ok || st.packs[l.pack].open {
			continue
		}
		body := remoteBodyAt(st.packs[l.pack].path)
		if body == nil {
			continue
		}
		objectSizes[body.side.Key] = body.side.ObjectSize
		list = append(list, rec{key, l})
		tbl.put(key, int64(l.logical))
	}
	if len(list) < 70 {
		t.Fatal("too few shadowable chunks", len(list))
	}
	slices.SortFunc(list, func(a, b rec) int {
		if a.loc.pack < b.loc.pack {
			return -1
		}
		if a.loc.pack > b.loc.pack {
			return 1
		}
		if a.loc.off < b.loc.off {
			return -1
		}
		if a.loc.off > b.loc.off {
			return 1
		}
		return 0
	})
	for _, phase := range []string{"no-shadow", "alternating-shadow", "full-shadow"} {
		if phase != "no-shadow" {
			for i, x := range list {
				if (i%2 == 0) != (phase == "alternating-shadow") {
					continue
				}
				buf, e := s.casRead(x.k)
				mustOK(t, e)
				mustOK(t, s.casRepairPublish(x.k, buf))
			}
		}
		for j := 0; j < 6; j++ {
			for k, n := range objectSizes {
				rs.invalidateSized(k, n, 0, n)
			}
			bef := rs.snapshot()
			t0 := time.Now()
			report := s.checkChunksParallel(tbl, true)
			us := time.Since(t0).Microseconds()
			aft := rs.snapshot()
			if len(report) != 0 {
				t.Fatal("shadow changed proof result", report)
			}
			fmt.Printf("SHADOW146\t%s\t%d\t%d\t%d\t%d\t%d\n", phase, j, len(list), aft.Gets-bef.Gets, aft.GetBytes-bef.GetBytes, us)
		}
	}
}
