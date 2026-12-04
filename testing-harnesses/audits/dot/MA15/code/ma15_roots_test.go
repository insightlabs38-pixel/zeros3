package main

import (
	"fmt"
	"testing"
)

var ma15Stat StatsResult

func BenchmarkMA15Direct(b *testing.B) {
	for _, n := range []int{128, 1536} {
		s := ma15NativeRoots(b, n)
		for _, stats := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/stats-%t", n, stats), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var e error
					if stats {
						ma15Stat, e = s.computeStats(statsScope{bucket: "audit"})
					} else {
						ma15RR, e = s.reachabilityScan(false, nil)
					}
					if e != nil {
						b.Fatal(e)
					}
				}
				if stats && ma15Stat.CurrentObjectCount != n {
					b.Fatal("stats root count", ma15Stat.CurrentObjectCount, n)
				}
				if !stats && (!ma15RR.OK() || ma15RR.CurrentRootCount != n) {
					b.Fatal("mark root count", ma15RR.Issues)
				}
			})
		}
	}
}

func TestMA15RootCallbacksAndLayout(t *testing.T) {
	s := ma15NativeRoots(t, 36)
	for _, sealed := range []bool{false, true} {
		if sealed {
			if err := s.nsConsolidate(true); err != nil {
				t.Fatal(err)
			}
		}
		count := 0
		d, e := s.reachabilityScanOpts(reachOpts{cur: func(bucket, key string, size int64, m *reachManifest, why string) {
			if bucket != "audit" || key != fmt.Sprintf("object-%07d", count) || size <= 0 || m == nil || why != "" {
				t.Fatalf("unexpected callback: %s/%s %d %v", bucket, key, size, why)
			}
			count++
		}})
		if e != nil || !d.OK() || count != 36 {
			t.Fatal(e, d.Issues, count)
		}
		seen := 0
		o, e := s.reachabilityScanOpts(reachOpts{obs: func(sc rootScope, bucket, key string, refs []chunkRef) {
			if sc != scopeCurrent {
				return
			}
			if bucket != "audit" || key != fmt.Sprintf("object-%07d", seen) || len(refs) != 1 {
				t.Fatalf("observer changed %s/%s", bucket, key)
			}
			seen++
		}})
		if e != nil || !o.OK() || seen != 36 || o.CurrentRootCount != d.CurrentRootCount || o.HistoricalRootCount != d.HistoricalRootCount || o.ChunksChecked != d.ChunksChecked {
			t.Fatal(e, o.Issues, seen)
		}
		for i, k := range d.tbl.keys {
			idx := o.tbl.find(k)
			if idx < 0 || o.tbl.lens[idx] != d.tbl.lens[i] {
				t.Fatal("lookup/no-observer changed liveness")
			}
		}
	}
}
