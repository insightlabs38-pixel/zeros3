package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogPackRankSameStore676(t *testing.T) {
	path := os.Getenv("ZEROS3_BACKLOG_676_SHARED")
	if path == "" {
		t.Fatal("explicit scratch shared fixture path required")
	}
	mode := os.Getenv("ZEROS3_BACKLOG_676_MODE")
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	if mode == "init" {
		if _, e := os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("scratch fixture must not already exist")
		}
		s, e := OpenStore(path)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
			m := pack673Load(t, v)
			var keys []string
			for k := range m {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for _, k := range keys {
				p := m[k]
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(p.data), true, ingestOptions{size: int64(len(p.data)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
			t.Fatal(e)
		}
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		t.Log("exact shared native current/history setup")
		return
	}
	if mode != "analyze" {
		t.Fatal("unknown fixture mode", mode)
	}
	s, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, JointPlacement: true, analyze: true}
	reps := 3
	if os.Getenv("ZEROS3_BACKLOG_676_REPS") == "1" {
		reps = 1
	}
	for rep := 0; rep < reps; rep++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at, ct := time.Now(), rank676CPU()
		r, e := s.AuthorityOptimize(t.Context(), pol)
		if e != nil || r.Failed != 0 {
			t.Fatal(e)
		}
		wall, cpu := time.Since(at), rank676CPU()-ct
		runtime.ReadMemStats(&b)
		// Same persisted store and source IDs. Compare exact serialized plan changes, current and planned costs/options.
		plan, e := json.Marshal(struct {
			Current, Planned any
			Options          int
			Changes          any
		}{r.Current, r.Planned, r.Options, r.Changes})
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("same_store_rank rep=%d exact_plan_sha=%x planned_bytes=%d options=%d search_seconds=%.6f wall=%s cpu=%s alloc=%d", rep, sha256.Sum256(plan), r.Planned.Bytes, r.Options, r.SearchSeconds, wall, cpu, b.TotalAlloc-a.TotalAlloc)
		if out := os.Getenv("ZEROS3_BACKLOG_676_PLAN_OUT"); out != "" && rep == reps-1 {
			if e = os.WriteFile(out, plan, 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
