//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"

	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1803BoundedMaintenanceProfile(t *testing.T) {
	df56Writer(t, false)
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	data := func(i int) []byte {
		p := make([]byte, 9216+(i%4)*4096)
		r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 61})
		_, e := r.Read(p)
		mustOK(t, e)
		return p
	}
	for g := range 192 {
		for k := range 2 {
			i := 2*g + k
			_, e := s.PutObject("b", fmt.Sprintf("o-%04d", i), data(i), "application/octet-stream", nil)
			mustOK(t, e)
		}
		b, e := s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
		mustOK(t, e)
		if b == 0 {
			t.Fatal("missing native pack")
		}
	}
	live := func(i int) bool { return i%2 == 0 && i%14 != 0 }
	for i := range 384 {
		if !live(i) {
			mustOK(t, s.DeleteObject("b", fmt.Sprintf("o-%04d", i)))
		}
	}
	zero := 0
	pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, e)
	mustOK(t, s.ApplyHistoryPrune(&pp))
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	if !rr.OK() {
		t.Fatal("native live set")
	}
	ep := &maintEpoch{}
	ep.packs0 = map[[2]string]bool{}
	for _, p := range s.packSnap().packs {
		ep.packs0[[2]string{p.tier.String(), p.id}] = true
	}
	held := map[[2]string]bool{}
	defer func() { ma1799Mode = false }()
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.idx%43 == 0 {
			held[[2]string{u.Tier, u.ID}] = true
		}
	}
	for _, k := range []int{8, 32} {
		opts := defaultMaintOptions()
		opts.RecompressRaw = false
		opts.Compress = false
		opts.MaxLivePercent = 99
		opts.MaxSourcePacks = k
		live := rr.liveSet()
		ma1799Mode = false
		var ref MaintReport
		exact := s.maintSelectPacks(ep, live, held, opts, &ref)
		for pair := range 7 {
			for step := range 2 {
				arm := (pair + step) % 2
				ma1799Mode = arm == 1
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				const rounds = 250
				start := time.Now()
				for range rounds {
					var rep MaintReport
					got := s.maintSelectPacks(ep, live, held, opts, &rep)
					if !reflect.DeepEqual(exact, got) || !reflect.DeepEqual(ref, rep) {
						t.Fatal("maintenance output differed")
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA1803 row cap=%d pair=%d arm=%d ns_op=%d alloc_op=%d allocs_op=%d", k, pair, arm, ns/rounds, (b.TotalAlloc-a.TotalAlloc)/rounds, (b.Mallocs-a.Mallocs)/rounds)
			}
		}
	}
}
