package main

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

var reportReuse546 bool

func TestBacklogReport546(t *testing.T) {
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
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2"} {
		m := ts528Load(t, v)
		keys := make([]string, 0, len(m))
		for k := range m {
			if strings.HasPrefix(k, "lib/") && (strings.HasSuffix(k, ".d.ts") || k == "lib/tsc.js") {
				keys = append(keys, k)
			}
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
	for _, alg := range []string{"current", "local", "global"} {
		t.Run(alg, func(t *testing.T) {
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{32}, Algorithm: alg, analyze: true}
			reportReuse546 = false
			r, e := s.AuthorityOptimize(t.Context(), p)
			if e != nil || r.Failed != 0 || r.Reuse == nil {
				t.Fatal(e)
			}
			var prev *OptimizeReport
			for rep := 0; rep < 3; rep++ {
				for _, reuse := range []bool{rep%2 == 1, rep%2 == 0} {
					reportReuse546 = reuse
					cpu, at := ts528CPU(), time.Now()
					a, e := s.AuthorityOptimize(t.Context(), p)
					wall, spent := time.Since(at), ts528CPU()-cpu
					if e != nil || a.Failed != 0 || a.Reuse == nil || a.Reuse.Corrupt != 0 {
						t.Fatal(e)
					}
					if prev != nil && (a.CDCOnly != prev.CDCOnly || a.Current != prev.Current || a.Local != prev.Local || a.Planned != prev.Planned || a.Options != prev.Options || a.Evals != prev.Evals || a.Partitions != prev.Partitions || !reflect.DeepEqual(a.Changes, prev.Changes) || !reflect.DeepEqual(a.Blocked, prev.Blocked)) {
						t.Fatal("exact public semantic report changed", alg, reuse)
					}
					prev = &a
					t.Logf("alg=%s rep=%d reuse=%v options=%d evals=%d planned=%d search_s=%.6f read_hits=%d read_misses=%d total_cpu=%s total_wall=%s", alg, rep, reuse, a.Options, a.Evals, a.Planned.Bytes, a.SearchSeconds, a.Reuse.ReadHits, a.Reuse.ReadMisses, spent, wall)
				}
			}
		})
	}
	reportReuse546 = false
	for k, p := range cur {
		ent, m, e := s.headServed("b", k)
		if e != nil || ent.size != int64(len(p.data)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(got) != p.sum {
			t.Fatal("exact current", k, e)
		}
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
		}
		for _, n := range want {
			if n != 0 {
				t.Fatal("missing original history")
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
