package main

import (
	"io"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestMA470FixedCPU(t *testing.T) {
	t.Setenv("ZEROS3_PQ_WORKERS", "1")
	for _, f := range ma465Files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			_, raw, get, lim, _ := ma465Prepare(t, f)
			const n = 8 // bound live allocation even on the native Zstd cases
			for copy := 0; copy < 6; copy++ {
				runtime.GC()
				restore := debug.SetGCPercent(-1)
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				begin := ma470CPU(t)
				for i := 0; i < n; i++ {
					if e := repPQDecode(io.Discard, raw, get, lim); e != nil {
						debug.SetGCPercent(restore)
						t.Fatal(e)
					}
				}
				cpu := ma470CPU(t) - begin
				runtime.ReadMemStats(&b)
				debug.SetGCPercent(restore)
				if a.NumGC != b.NumGC {
					t.Fatal("bounded sample triggered GC")
				}
				t.Logf("MA470CPU fixture=%s repeat=%d n=%d cpu_per_ns=%d alloc_per_B=%d malloc_per_n=%d", filepath.Base(f), copy, n, cpu/n, (b.TotalAlloc-a.TotalAlloc)/n, (b.Mallocs-a.Mallocs)/n)
			}
		})
	}
}
