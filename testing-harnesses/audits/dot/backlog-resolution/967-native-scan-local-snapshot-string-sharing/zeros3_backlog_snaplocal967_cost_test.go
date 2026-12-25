package main

import (
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu967() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func runSnapShareCost967(t *testing.T, full []snapshotDescriptorV1) {
	want := make([][]snapshotRoot, len(full))
	for i, d := range full {
		want[i] = snapshotRootsOf(&d)
	}
	for trial := 0; trial < 8; trial++ {
		for j := 0; j < 2; j++ {
			alt := (trial+j)%2 == 1
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, at := cpu967(), time.Now()
			var rows [][]snapshotRoot
			for rep := 0; rep < 8; rep++ {
				rows = make([][]snapshotRoot, len(full))
				for i, d := range full {
					var prev []snapshotRoot
					if i > 0 && full[i-1].SourceBucket == d.SourceBucket {
						prev = rows[i-1]
					}
					if alt {
						rows[i] = snapshotRootsSharingPrevious(&d, prev)
					} else {
						rows[i] = snapshotRootsOf(&d)
					}
				}
			}
			wall, cpu := time.Since(at), cpu967()-cpu
			runtime.ReadMemStats(&b)
			for i := range rows {
				if !slices.Equal(rows[i], want[i]) {
					t.Fatal("exact local root build", i)
				}
			}
			t.Logf("direct967 trial=%d alternate=%t reps=8 cpu_ns=%d wall=%s alloc=%d", trial, alt, cpu, wall, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
