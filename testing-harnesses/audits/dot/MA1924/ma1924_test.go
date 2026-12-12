//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1924OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1924CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1924OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1924RunDirectoryLifetime(t *testing.T) {
	defer func() { ma1924Mode = 0 }()
	for _, n := range []int{16, 4096, 65536, 262144} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "run.zsr")
			f, e := os.Create(path)
			ma1924OK(t, e)
			entries := make([]authSimilarityEntry, n)
			for i := range n {
				// Odd multiplication spreads inputs over the full feature window
				// without ever creating duplicate feature values in this fixture.
				entries[i] = authSimilarityEntry{uint64(i+1) * 0x9e3779b97f4a7c15, uint32(i + 1)}
			}
			ma1924OK(t, writeAuthSimilarityRun(f, 1024, entries))
			ma1924OK(t, f.Sync())
			ma1924OK(t, f.Close())
			f, e = os.Open(path)
			ma1924OK(t, e)
			defer f.Close()
			st, e := f.Stat()
			ma1924OK(t, e)
			want, e := openAuthSimilarityRun(f, st.Size())
			ma1924OK(t, e)
			features := [...]uint64{entries[0].feature, entries[len(entries)/2].feature, entries[len(entries)-1].feature, 0}
			expected := make([][]uint32, len(features))
			for i, k := range features {
				expected[i], e = want.lookup(k, 8)
				ma1924OK(t, e)
			}
			cycles := max(3, min(128, 131072/n))
			for rep := range 4 {
				for step := range 4 {
					mode := (rep + step) % 4
					ma1924Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := ma1924CPU(t)
					var got *authSimilarityRun
					for range cycles {
						got, e = ma1924Open(f, st.Size())
						ma1924OK(t, e)
						if got.highestID != want.highestID || got.count != want.count || got.generation != want.generation || got.digest != want.digest {
							t.Fatal("verified run receipt differed")
						}
					}
					cpu = ma1924CPU(t) - cpu
					wall := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if (len(got.directory) != 0) != (mode&2 == 0) {
						t.Fatal("directory lifetime policy differed")
					}
					for i, k := range features {
						actual, e := got.lookup(k, 8)
						ma1924OK(t, e)
						if !slices.Equal(actual, expected[i]) {
							t.Fatal("bounded lookup differed", k)
						}
					}
					t.Logf("MA1924 row entries=%d prefix=%d mode=%d rep=%d cycles=%d alloc=%d cpu_ns=%d wall_ns=%d", n, want.prefix, mode, rep, cycles, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
