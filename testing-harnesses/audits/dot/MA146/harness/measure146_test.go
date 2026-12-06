package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA146VerifyRemoteGrid(t *testing.T) {
	endpoint := newDF22Remote(t)
	dir, _ := df22Store(t, 8, 1200000)
	df22Init(t, dir, endpoint, "stores/ma146-verify")
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	r, e := s.remoteOffload(opt)
	mustOK(t, e)
	if r.Packs < 2 {
		t.Fatal("missing cold stubs", r.Packs)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	rs, e := remoteStoreFor(s.root)
	mustOK(t, e)
	objects := map[string]int64{}
	for _, v := range s.packSnap().packs {
		if b := remoteBodyAt(v.path); b != nil {
			objects[b.side.Key] = b.side.ObjectSize
		}
	}
	if len(objects) == 0 {
		t.Fatal("missing remote object map")
	}
	prior := remoteCacheBytes
	defer func() { remoteCacheBytes = prior }()
	var exact [32]byte
	for _, budget := range []int64{0, 64 << 20} {
		remoteCacheBytes = budget
		for i := 0; i < 6; i++ {
			for key, n := range objects {
				rs.invalidateSized(key, n, 0, n)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			net0 := rs.snapshot()
			t0 := time.Now()
			report, e := s.Verify(true)
			mustOK(t, e)
			us := time.Since(t0).Microseconds()
			net1 := rs.snapshot()
			runtime.ReadMemStats(&b)
			if !report.OK() || report.ChunksChecked < 80 {
				t.Fatal("remote verify failed", report)
			}
			dat, e := json.Marshal(report)
			mustOK(t, e)
			h := sha256.Sum256(dat)
			if budget == 0 && i == 0 {
				exact = h
			} else if exact != h {
				t.Fatal("non-identical Verify report")
			}
			fmt.Printf("MA146R\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", budget, i, report.ChunksChecked, net1.Gets-net0.Gets, net1.GetBytes-net0.GetBytes, b.TotalAlloc-a.TotalAlloc, us, h)
		}
	}
}
