package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1344StoreOnePass(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name    string
		n, size int
	}{{"tiny-source", 4096, 1024}, {"mixed-4k", 3072, 4096}, {"pack-v1-source", 2048, 2048}} {
		t.Run(lane.name, func(t *testing.T) {
			if lane.name == "pack-v1-source" {
				t.Setenv("ZEROS3_PACK_FORMAT", "1")
			}
			s, _ := df72Segments(t, t.TempDir(), lane.n, lane.size, func(i, n int) []byte {
				if lane.name == "mixed-4k" && i%3 == 0 {
					return b4Body(i, n)
				}
				return df72Text(i, n)
			})
			defer s.Close()
			rr, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			live := rr.liveSet()
			us := s.packUsagesLive(live)
			var candidates []packUsage
			for _, u := range us {
				if u.rawCandidate() && u.LiveRecords == u.Records && u.Records >= 2048 {
					candidates = append(candidates, u)
				}
			}
			if lane.name == "pack-v1-source" {
				for _, u := range candidates {
					if u.v2 {
						t.Fatal("wanted actual V1 records")
					}
				}
			}
			if len(candidates) == 0 {
				t.Fatal("no fully live large-index raw pack")
			}
			for pair := range 7 {
				var decision [3][]string
				var reads [3]int64
				for slot := range 3 {
					mode := (pair + slot) % 3
					r := newRawSampler(s.packSnap(), live, 0)
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := time.Now()
					for _, u := range candidates {
						var f float64
						var e error
						if mode == 0 {
							f, e = r.saving(u, rawPassSampleBytes-r.read)
						}
						if mode == 1 {
							f, _, e = r.ma1343StreamSaving(u, rawPassSampleBytes-r.read)
						}
						if mode == 2 {
							f, _, e = r.ma1343OnePassSaving(u, rawPassSampleBytes-r.read)
						}
						decision[mode] = append(decision[mode], fmt.Sprintf("%g/%v", f, e))
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					reads[mode] = r.read
					r.close()
					t.Logf("MA1344 lane=%s pack_count=%d records=%d pair=%d mode=%d read=%d alloc=%d ns=%d", lane.name, len(candidates), candidates[0].Records, pair, mode, r.read, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
				}
				if reads[0] != reads[1] || reads[0] != reads[2] || !slices.Equal(decision[0], decision[1]) || !slices.Equal(decision[0], decision[2]) {
					t.Fatal("raw screening diverged", reads, decision)
				}
			}
		})
	}
}
