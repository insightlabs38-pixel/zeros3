package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA615PairedExactRotation(t *testing.T) {
	base := os.Getenv("MA615_GOLD")
	if base == "" {
		t.Skip("owned golden fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	kinds := []string{"loose", "arrival", "stripe"}
	if os.Getenv("MA615_REVERSE") == "1" {
		slices.Reverse(kinds)
	}
	for _, n := range []int{512, 4096} {
		for _, kind := range kinds {
			t.Run(fmt.Sprintf("%d/%s", n, kind), func(t *testing.T) {
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(base, fmt.Sprintf("%d-%s", n, kind)))))
				s, e := openStoreWith(dir, true, true, true)
				mustOK(t, e)
				defer s.Close()
				rr, _ := df49Mark(t, s, true)
				if !rr.OK() || s.graph == nil || s.graph.mans.live != n {
					t.Fatal("golden root population is not exact")
				}
				rot := max(1, markMemoRotation)
				for range 4 * rot {
					var p MaintReport
					rr, p = df49Mark(t, s, true)
					if !rr.OK() || p.GraphMark != "delta" || p.GraphChecks != 0 {
						t.Fatal("native rotation failed to warm up")
					}
				}
				count := 512
				if n == 4096 {
					count = 256
				}
				for j := range 3 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, wall := ma483CPU(t), time.Now()
					var total int
					for range count {
						var p MaintReport
						rr, p = df49Mark(t, s, true)
						if !rr.OK() || p.GraphMark != "delta" || p.GraphChecks != 0 {
							t.Fatal("non-native rotation")
						}
						total += p.GraphReads
					}
					cpu, latency := ma483CPU(t)-start, time.Since(wall)
					runtime.ReadMemStats(&b)
					if total != n*count/rot {
						t.Fatal("each manifest must be physically read on its own prescribed schedule")
					}
					t.Logf("MA615 n=%d kind=%s rep=%d reads=%d marks=%d cpuNS=%d wallNS=%d allocB=%d", n, kind, j, total, count, cpu, latency, b.TotalAlloc-a.TotalAlloc)
				}
				df49Check(t, s, "paired exact golden tier", rr)
			})
		}
	}
}
