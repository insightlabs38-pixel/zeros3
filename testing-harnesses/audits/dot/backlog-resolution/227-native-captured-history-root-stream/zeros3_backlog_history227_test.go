package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestBacklogHistory227CaptureDelta(t *testing.T) {
	for _, cfg := range []struct{ keys, depth int }{{64, 64}, {32, 256}} {
		t.Run(fmt.Sprintf("%d-%d", cfg.keys, cfg.depth), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for k := 0; k < cfg.keys; k++ {
				key := fmt.Sprintf("archive/%04d", k)
				for v := 0; v <= cfg.depth; v++ {
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("key %d version %d", k, v)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			rr, rep := df49Mark(t, s, true)
			if !rr.OK() {
				t.Fatal(rep, rr.Issues)
			}
			df49Check(t, s, "base", rr)
			for epoch := 0; epoch < 4; epoch++ {
				for k := 0; k < cfg.keys; k++ {
					key := fmt.Sprintf("archive/%04d", k)
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("key %d epoch %d updated", k, epoch)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
				keep := cfg.depth
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "archive/", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				if e = s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				// Both generations captured by the graph compare exact archived roots,
				// including history retirement; do not accept a full fallback as a
				// measured incremental improvement.
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				rr, rep = df49Mark(t, s, true)
				wall := time.Since(at)
				if rep.GraphMark != "delta" {
					t.Fatal("expected incremental graph mark", rep.GraphMark)
				}
				runtime.ReadMemStats(&z)
				if !rr.OK() {
					t.Fatal(rep, rr.Issues)
				}
				df49Check(t, s, fmt.Sprintf("epoch%d", epoch), rr)
				t.Logf("keys=%d depth=%d epoch=%d mark=%s wall=%s alloc=%d mallocs=%d pruned=%d graph=%s", cfg.keys, cfg.depth, epoch, rep.GraphMark, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, pr.VersionsPruned, rep.GraphMark)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
		})
	}
}
