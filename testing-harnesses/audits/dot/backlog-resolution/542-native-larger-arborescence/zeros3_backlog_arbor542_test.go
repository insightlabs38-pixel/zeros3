package main

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogArbor542(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	cur := map[string]ts528Object{}
	hist := map[string][]ts528Object{}
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
		m := ts528Load(t, v)
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			p := m[k]
			if old, ok := cur[k]; ok {
				hist[k] = append(hist[k], old)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(p.data), true, ingestOptions{size: int64(len(p.data)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			cur[k] = p
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, analyze: true}
	var prev OptimizeReport
	for rep := 0; rep < 2; rep++ {
		backlogArbor491Mu.Lock()
		backlogArbor491 = nil
		backlogArbor491Mu.Unlock()
		at := time.Now()
		r, e := s.AuthorityOptimize(t.Context(), pol)
		wall := time.Since(at)
		if e != nil || r.Failed != 0 {
			t.Fatal(e)
		}
		if rep > 0 && (r.Current != prev.Current || r.Planned != prev.Planned || r.Options != prev.Options || !reflect.DeepEqual(r.Changes, prev.Changes)) {
			t.Fatal("same-state exact plan differed")
		}
		prev = r
		backlogArbor491Mu.Lock()
		ev := slices.Clone(backlogArbor491)
		backlogArbor491Mu.Unlock()
		var n, edges, levels, scans, chosen int
		var ns int64
		for _, x := range ev {
			n = max(n, x.n)
			edges = max(edges, x.edges)
			levels = max(levels, x.levels)
			scans += x.scans
			chosen += x.selected
			ns += x.ns
		}
		t.Logf("rep=%d actual_calls=%d max_n=%d max_edges=%d max_levels=%d scans=%d chosen=%d solver_ns=%d search_s=%.6f candidate_s=%.6f wall=%s partitions=%d largest=%d actual_options=%d planned=%d", rep, len(ev), n, edges, levels, scans, chosen, ns, r.SearchSeconds, r.CandidateSeconds, wall, r.Partitions, r.LargestPartition, r.Options, r.Planned.Bytes)
	}
	pol.analyze = false
	pol.Apply = true
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal("native apply", e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal("native placement", e)
	}
	count := 0
	for k, p := range cur {
		ent, m, e := s.headServed("b", k)
		if e != nil || ent.size != int64(len(p.data)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(got) != p.sum {
			t.Fatal("exact current", k, e)
		}
		count++
		hs, _, e := s.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		want := map[[32]byte]int{}
		for _, p := range hist[k] {
			want[p.sum]++
		}
		for _, v := range hs {
			m, e := s.servedManifest(v.manifestUUID, v.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			b, e := s.readServedRange(m, 0, m.man.TotalLength)
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(b)
			if want[sum] <= 0 {
				t.Fatal("exact history", k)
			}
			want[sum]--
			count++
		}
		for _, n := range want {
			if n != 0 {
				t.Fatal("missing history", k)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep proof", e, v.Issues)
	}
	t.Logf("full actual TS current+history=%d exact plan; native apply %d bytes=%d", count, r.Applied, r.Planned.Bytes)
}
