//go:build linux

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1937OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1937CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1937OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1938PostingWindowScratch(t *testing.T) {
	for _, shape := range []string{"uniform-mix", "repeated-deep", "sparse-miss"} {
		t.Run(shape, func(t *testing.T) {
			q := &authSimilarityQuery{}
			defer func() {
				for _, f := range q.files {
					f.Close()
				}
			}()
			root := t.TempDir()
			var keys []uint64
			for i := range 768 {
				k := uint64(33+i%223) * 0xd6e8feb86659fd93
				if i%3 == 0 {
					k ^= 1 << 19
				}
				keys = append(keys, k)
			}
			for ri := range 40 {
				count := 4096
				if ri%8 == 0 {
					count = 262144
				}
				if ri%9 == 0 {
					count = 64
				}
				entries := make([]authSimilarityEntry, count)
				for i := range entries {
					slot := i % 511
					if shape == "repeated-deep" {
						slot = i%8 + 33
					}
					if shape == "sparse-miss" {
						slot = i%12 + 80
					}
					feature := uint64(slot) * 0xd6e8feb86659fd93
					// Repeat a subset of IDs across runs to exercise exact deduplication.
					id := uint32(i + 1 + ri/2*4096)
					entries[i] = authSimilarityEntry{feature, id}
					if i%141 == 73 && ri%5 == 0 {
						q.report.retired = append(q.report.retired, id)
					}
				}
				desc, e := writeAuthSimilarityStageRun(root, 34002, entries)
				ma1937OK(t, e)
				f, e := os.Open(filepath.Join(root, desc.Name))
				ma1937OK(t, e)
				q.files = append(q.files, f)
				stat, e := f.Stat()
				ma1937OK(t, e)
				run, e := openAuthSimilarityRun(f, stat.Size())
				ma1937OK(t, e)
				if ri < 8 {
					run.directory = nil
				}
				q.runs = append(q.runs, run)
			}
			slices.Sort(q.report.retired)
			q.report.retired = slices.Compact(q.report.retired)
			limits := []int{3, 16, 64}
			expected := make([][]uint32, len(keys))
			hits := 0
			for i, k := range keys {
				ids, e := q.ma1937StockWindow(k, limits[i%len(limits)])
				ma1937OK(t, e)
				expected[i] = ids
				if len(ids) > 0 {
					hits++
				}
			}
			if hits == 0 || hits == len(keys) {
				t.Fatal("expected both hits and misses", hits)
			}
			for rep := range 6 {
				for step := range 4 {
					mode := (rep + step) % 4
					f := q.ma1937StockWindow
					switch mode {
					case 1:
						f = q.postingWindow
					case 2:
						f = q.ma1938SkipWindow
					case 3:
						f = q.ma1938MergeWindow
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1937CPU(t)
					now := time.Now()
					for i, k := range keys {
						ids, e := f(k, limits[i%len(limits)])
						ma1937OK(t, e)
						if !slices.Equal(ids, expected[i]) {
							t.Fatal("posting answers changed", i)
						}
					}
					cpu := ma1937CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("MA1938 row shape=%s mode=%d rep=%d probes=%d hits=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, mode, rep, len(keys), hits, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
