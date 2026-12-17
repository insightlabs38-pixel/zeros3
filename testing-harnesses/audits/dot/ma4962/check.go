package main

import (
	"fmt"
	"os"
	"slices"
	"syscall"
	"testing"
)

func TestMA4962FitSpaceExact(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	for _, k := range []tier{tierHot, tierWarm, tierCold} {
		mustOK(t, os.MkdirAll(tierPackDir(root, k), 0700))
	}
	var plan []packUsage
	for i := range 712 {
		j := tier(i % 3)
		if i%7 == 3 {
			j = tier(252)
		}
		lv := i % 6
		plan = append(plan, packUsage{idx: int32(i), tier: j, ID: fmt.Sprintf("unit-%d", i), Size: (1 << 20) + int64(i*35), Records: 8, LiveRecords: lv, LiveBytes: int64(i * i), overhead: int64(i % 16)})
	}
	for _, cfg := range []int64{-1, 0, 4 << 20} {
		old := s.space.floor
		s.space.floor = cfg
		s.space.inflight.Store(1 << 20)
		n := 0
		var calls []string
		s.space.statfs = func(p string) (int64, int64, error) {
			calls = append(calls, p)
			n++
			if n%31 == 0 {
				return 0, 0, syscall.EIO
			}
			return (int64(n*15361) % (24 << 20)) + (10 << 20), 1 << 34, nil
		}
		base := MaintReport{RewriteSourceBytes: 1 << 32}
		want := s.ma4962StockFitSpace(slices.Clone(plan), &base)
		wantCalls := slices.Clone(calls)
		n = 0
		calls = nil
		gotRep := MaintReport{RewriteSourceBytes: 1 << 32}
		got := s.maintFitSpace(slices.Clone(plan), &gotRep)
		if !slices.Equal(want, got) || !slices.Equal(wantCalls, calls) || base.PacksDeferred != gotRep.PacksDeferred || base.SpaceDeferred != gotRep.SpaceDeferred || base.RewriteSourceBytes != gotRep.RewriteSourceBytes || base.DeferredSourceBytes != gotRep.DeferredSourceBytes {
			t.Fatalf("changed stock plan/report/observations: floor=%d got=%d want=%d", cfg, len(got), len(want))
		}
		if cfg != 0 && gotRep.PacksDeferred == 0 || cfg == 0 && gotRep.PacksDeferred != 0 {
			t.Fatalf("bad floor geometry: cfg=%d, deferred=%d", cfg, gotRep.PacksDeferred)
		}
		t.Logf("MA4962 floor=%d kept=%d deferrals=%d observations=%d", cfg, len(got), gotRep.SpaceDeferred, len(calls))
		s.space.floor = old
		s.space.inflight.Store(0)
		s.space.statfs = nil
	}
}
