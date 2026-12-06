package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestLR88ColdTransport(t *testing.T) {
	endpoint := newDF22Remote(t)
	dir, _ := df22Store(t, 8, 1200000)
	df22Init(t, dir, endpoint, "stores/lr88-transport")
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	result, e := s.remoteOffload(opt)
	mustOK(t, e)
	if result.Packs < 2 {
		t.Fatal("no authentic stubs", result.Packs)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	rr, e := s.reachabilityScanOpts(reachOpts{})
	mustOK(t, e)
	if len(rr.invalidChunks) != 0 {
		t.Fatal("reachability invalid")
	}
	st := s.packSnap()
	rs, e := remoteStoreFor(s.root)
	mustOK(t, e)
	var needs []lr88Need
	objects := map[string]int64{}
	for i := 0; i < rr.tbl.len(); i++ {
		k := rr.tbl.keys[i]
		loc, ok := st.lookup(k)
		if !ok || st.packs[loc.pack].open {
			continue
		}
		body := remoteBodyAt(st.packs[loc.pack].path)
		if body == nil {
			continue
		}
		n := body.side.ObjectSize
		if n <= 0 {
			t.Fatal("unknown object size")
		}
		objects[body.side.Key] = n
		needs = append(needs, lr88Need{k, loc})
	}
	if len(needs) < 70 {
		t.Fatal("insufficient native demand", len(needs))
	}
	slices.SortFunc(needs, func(a, b lr88Need) int {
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
	prev := remoteCacheBytes
	defer func() { remoteCacheBytes = prev }()
	for _, cache := range []int64{0, 64 << 20} {
		remoteCacheBytes = cache
		for j := 0; j < 6; j++ {
			for k := 0; k < 3; k++ {
				mode := (j + k) % 3
				for key, n := range objects {
					rs.invalidateSized(key, n, 0, n)
				}
				a := rs.snapshot()
				t0 := time.Now()
				if mode == 0 {
					h := &packHandles{}
					for _, x := range needs {
						mustOK(t, s.copyAtTierH(x.id, x.loc.tier, nil, h))
					}
					h.close()
				} else {
					gap := int64(0)
					if mode == 2 {
						gap = 32 << 10
					}
					_, _, bad, err := readRuns88(s, st, needs, makeRuns88(needs, 256<<10, gap))
					if bad != 0 {
						t.Fatal("transport fixture fell back", bad)
					}
					for _, e := range err {
						mustOK(t, e)
					}
				}
				elapsed := time.Since(t0).Microseconds()
				b := rs.snapshot()
				if b.Gets <= a.Gets {
					t.Fatal("cold range cache was not reset")
				}
				fmt.Printf("RGET88\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", cache, j, mode, len(needs), b.Gets-a.Gets, b.GetBytes-a.GetBytes, elapsed)
			}
		}
	}
}
