//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"

	"reflect"
	"testing"
)

func TestMA1799BoundedMaintenanceNative(t *testing.T) {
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
	for _, k := range []int{1, 8, 16, 32, 0} {
		opts := defaultMaintOptions()
		opts.RecompressRaw = false
		opts.Compress = false
		opts.MaxLivePercent = 99
		opts.MaxSourcePacks = k
		var a, b MaintReport
		ma1799Mode = false
		want := s.maintSelectPacks(ep, rr.liveSet(), held, opts, &a)
		ma1799Mode = true
		got := s.maintSelectPacks(ep, rr.liveSet(), held, opts, &b)
		if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(a, b) {
			t.Fatalf("maintenance plans differ cap=%d", k)
		}
		if k > 0 && (len(got) != k || b.PacksDeferred < 120-k) {
			t.Fatal("bounded lane not exercised", k, len(got), b.PacksDeferred)
		}
		t.Logf("MA1799 row cap=%d selected=%d deferred=%d deferred_bytes=%d held=%d", k, len(got), b.PacksDeferred, b.DeferredSourceBytes, b.HeldPacks)
	}

}
