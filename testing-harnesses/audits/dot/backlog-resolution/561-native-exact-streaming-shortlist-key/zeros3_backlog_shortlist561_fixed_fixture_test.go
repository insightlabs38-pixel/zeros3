package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func fixed561Dir(t *testing.T) string {
	t.Helper()
	p := os.Getenv("ZEROS3_BACKLOG_FIXED_ROOT")
	if !strings.HasPrefix(p, "/tmp/zs-shortlist561-fixed-") {
		t.Fatal("explicit owned scratch fixture required")
	}
	return p
}
func TestBacklogShortlist561Fixture(t *testing.T) {
	p := fixed561Dir(t)
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
		m := ts528Load(t, v)
		keys := make([]string, 0, len(m))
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
			count++
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native base fixture proof", e, v.Issues)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	t.Logf("closed identical fixture records=%d", count)
}
func TestBacklogShortlist561FixedPlan(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	s, e := OpenStore(fixed561Dir(t))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, analyze: true}
	var prev [32]byte
	for i := 0; i < 2; i++ {
		r, e := s.AuthorityOptimize(t.Context(), pol)
		if e != nil || r.Failed != 0 {
			t.Fatal(e)
		}
		sem, e := json.Marshal(map[string]any{"current": r.Current, "planned": r.Planned, "options": r.Options, "partitions": r.Partitions, "changes": r.Changes})
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(sem)
		if i > 0 && h != prev {
			t.Fatal("same exact fixture cold/warm semantic mismatch", fmt.Sprintf("%x", h), fmt.Sprintf("%x", prev))
		}
		prev = h
		t.Logf("FIXED_GOLDEN rep=%d semantic=%x options=%d planned=%d evals=%d", i, h, r.Options, r.Planned.Bytes, r.Evals)
	}
}
