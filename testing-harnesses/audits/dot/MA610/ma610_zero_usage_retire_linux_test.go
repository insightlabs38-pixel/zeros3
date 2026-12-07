package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestMA610UsageRetirementExact(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	for _, liveRetire := range []bool{false, true} {
		t.Run(fmt.Sprint(liveRetire), func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			x, y, z := b4Body(610000, 4096), b4Body(610001, 4096), b4Body(610002, 4096)
			put := func(k string, p []byte) {
				_, e := s.PutObject("b", k, p, "application/octet-stream", nil)
				mustOK(t, e)
			}
			put("base", y)
			if liveRetire {
				put("x", x)
			}
			primary, _ := fb07AddRawPack(t, s, x, z)
			second, _ := fb07AddRawPack(t, s, x)
			fb07AddRawPack(t, s, y)
			rr, _ := df49Mark(t, s, true)
			if !rr.OK() || s.graph == nil {
				t.Fatal("first scan did not install genuine graph")
			}
			// The installation pass returns its native full-scan result;
			// the next mark is the first graph-backed census to cache.
			rr, _ = df49Mark(t, s, true)
			if !rr.OK() || s.usage == nil {
				t.Fatal("missing initial actual cached counts")
			}
			st := s.packSnap()
			i := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == primary.id })
			j := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == second.id })
			if i < 0 || j < 0 || i == j {
				t.Fatal("need distinct packed copies")
			}
			wantPrior := 0
			if liveRetire {
				wantPrior = 1
			}
			if s.usage.counts[i].rec != wantPrior || s.usage.counts[j].rec != 0 {
				t.Fatal("prior counts not shaped")
			}
			if !liveRetire {
				put("x", x)
			} // a real change after the cached census
			before := graphUsageDeltas.Load()
			s.packMu.Lock()
			s.packSt.Store(st.withoutPacks([]int32{int32(i)}))
			s.packMu.Unlock()
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() || rep.GraphMark != "delta" || rep.GraphChecks != 2 || s.usage.counts[j].rec != 1 {
				t.Fatalf("correct surviving contribution and original physical proof missing: %+v", rep)
			}
			want := int64(1)
			if liveRetire {
				want = 0
			}
			if a := graphUsageDeltas.Load() - before; a != want {
				t.Fatalf("got %d incremental census operations; want %d", a, want)
			}
			df49Check(t, s, "after independent usage walk", rr)
		})
	}
}

func TestMA610RetiredShapeGuard(t *testing.T) {
	for _, x := range []struct {
		name          string
		before, after []uint64
		p             []packInfo
		counts        []usageCount
		ok            bool
	}{
		{"zero", nil, []uint64{1}, []packInfo{{}}, []usageCount{{}}, true},
		{"resurrection", []uint64{1}, []uint64{0}, []packInfo{{}}, []usageCount{{}}, false},
		{"dictionary", nil, []uint64{1}, []packInfo{{dicts: 2}}, []usageCount{{}}, false},
		{"past old census", nil, []uint64{2}, []packInfo{{}}, []usageCount{{}}, false},
		{"implicit accounting removal", []uint64{1}, nil, []packInfo{{}}, []usageCount{{}}, false},
		{"nonzero", nil, []uint64{1}, []packInfo{{}}, []usageCount{{rec: 1, stored: 4096, logical: 4096}}, false},
	} {
		t.Run(x.name, func(t *testing.T) {
			c := &usageCache{st: &packState{packs: x.p, gone: x.before}, counts: x.counts}
			if a := usageGoneZero(c, &packState{gone: x.after}); a != x.ok {
				t.Fatal(a)
			}
		})
	}
}
