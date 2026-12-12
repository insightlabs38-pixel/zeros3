//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"

	"cmp"
	"reflect"
	"slices"
	"testing"
)

func TestMA1806BoundedMaintenanceNative(t *testing.T) {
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
		sizes := s.maintPackUsages(s.packSnap(), rr.liveSet())
		var chosen []packUsage
		for _, u := range sizes {
			if s.packSnap().packs[u.idx].open || !ep.packs0[[2]string{u.Tier, u.ID}] ||
				!(u.fullyDead() || u.partiallyDead() && u.Utilization*100 < float64(opts.MaxLivePercent)) {
				continue
			}
			if held[[2]string{u.Tier, u.ID}] && !u.fullyDead() {
				a.HeldPacks++
				continue
			}
			chosen = append(chosen, u)
		}
		a.CandidatePacks = len(chosen)
		if k > 0 && len(chosen) > k {
			slices.SortStableFunc(chosen, func(u, v packUsage) int {
				return cmp.Or(cmp.Compare(btoi(v.fullyDead()), btoi(u.fullyDead())), cmp.Compare(v.benefit(), u.benefit()))
			})
			a.PacksDeferred = len(chosen) - k
			for _, u := range chosen[k:] {
				a.DeferredSourceBytes += u.Size
			}
			chosen = chosen[:k]
		}
		want := s.maintFitSpace(chosen, &a)

		got := s.maintSelectPacks(ep, rr.liveSet(), held, opts, &b)
		if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(a, b) {
			t.Fatalf("maintenance plans differ cap=%d", k)
		}
		if k > 0 && (len(got) != k || b.PacksDeferred < 120-k) {
			t.Fatal("bounded lane not exercised", k, len(got), b.PacksDeferred)
		}
		t.Logf("MA1806 row cap=%d selected=%d deferred=%d deferred_bytes=%d held=%d", k, len(got), b.PacksDeferred, b.DeferredSourceBytes, b.HeldPacks)
	}

}
