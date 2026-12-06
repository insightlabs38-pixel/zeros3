package main

import (
	"fmt"
	"testing"
)

func TestLR88OrdinaryReachTrace(t *testing.T) {
	for _, remote := range []bool{false, true} {
		t.Run(fmt.Sprint(remote), func(t *testing.T) {
			dir, _ := df22Store(t, 12, 1200000)
			if remote {
				r := newDF22Remote(t)
				df22Init(t, dir, r, "stores/lr88-probe")
				s, e := OpenStore(dir)
				mustOK(t, e)
				o := DefaultRemoteOffloadOptions()
				o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
				result, e := s.remoteOffload(o)
				mustOK(t, e)
				if result.Packs < 2 {
					t.Fatal("no realistic cold stubs", result.Packs)
				}
				mustOK(t, s.Close())
			}
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			rr, e := s.reachabilityScanOpts(reachOpts{})
			mustOK(t, e)
			if len(rr.invalidChunks) != 0 {
				t.Fatal("invalid reachability fixture")
			}
			st := s.packSnap()
			ks := make([]lr88Need, 0, rr.tbl.len())
			for i := 0; i < rr.tbl.len(); i++ {
				k := rr.tbl.keys[i]
				loc, ok := st.lookup(k)
				if !ok || st.packs[loc.pack].open || int64(loc.logical) != rr.tbl.lens[i] {
					continue
				}
				if remote && remoteBodyAt(st.packs[loc.pack].path) == nil {
					continue
				}
				ks = append(ks, lr88Need{k, loc})
			}
			if len(ks) < 70 {
				t.Fatal("too few ordinary pack locators", len(ks))
			}
			fmt.Printf("TRACE88\t%t\t%d\t%d\n", remote, rr.tbl.len(), len(ks))
			run88(t, s, st, ks, "ordinary", fmt.Sprint(remote))
		})
	}
}
