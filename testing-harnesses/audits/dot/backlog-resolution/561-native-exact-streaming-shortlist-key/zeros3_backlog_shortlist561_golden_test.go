package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogShortlist561Golden(t *testing.T) { shortlist561Native(t, false) }
func TestBacklogShortlist561Small(t *testing.T)  { shortlist561Native(t, true) }
func shortlist561Native(t *testing.T, small bool) {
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
	versions := []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"}
	if small {
		versions = []string{"4.3.2", "4.3.3"}
	}
	for _, v := range versions {
		m := ts528Load(t, v)
		keys := make([]string, 0, len(m))
		for k := range m {
			if small && !(k == "lib/tsc.js" || strings.HasPrefix(k, "lib/lib.es201")) {
				continue
			}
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
	if _, e = s.placeAuthorityArchive(t.Context(), 0, small && os.Getenv("ZEROS3_BACKLOG_PACKSMALL") == "1", 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, analyze: true}
	var prev OptimizeReport
	for rep := 0; rep < 2; rep++ {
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
		sem, e := json.Marshal(map[string]any{"current": r.Current, "local": r.Local, "cdc": r.CDCOnly, "planned": r.Planned, "options": r.Options, "evals": r.Evals, "partitions": r.Partitions, "changes": r.Changes})
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("GOLDEN small=%v packsmall=%v rep=%d semantic=%x options=%d planned=%d", small, os.Getenv("ZEROS3_BACKLOG_PACKSMALL") == "1", rep, sha256.Sum256(sem), r.Options, r.Planned.Bytes)
		t.Logf("rep=%d plan_options=%d actual_total_wall=%s candidate_s=%f planned=%d", rep, r.Options, wall, r.CandidateSeconds, r.Planned.Bytes)
	}
	pol.analyze = false
	pol.Apply = true
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal("native apply", e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, small && os.Getenv("ZEROS3_BACKLOG_PACKSMALL") == "1", 0, archiveMinBenefit, 0); e != nil {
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
