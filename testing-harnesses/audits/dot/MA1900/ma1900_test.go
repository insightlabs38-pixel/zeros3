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

func ma1900CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1900SimilarityTombstoneAlloc(t *testing.T) {
	defer func() { ma1900Mode = 0 }()
	for _, n := range []int{32, 4096, 131072, 524288} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			state := authSimilarityStageReport{Objects: uint32(3*n + 32), retired: make([]uint32, n)}
			for i := range state.retired {
				state.retired[i] = uint32(i*3 + 1)
			}
			if e := writeAuthSimilarityTombstones(dir, &state); e != nil {
				t.Fatal(e)
			}
			st, e := os.Stat(filepath.Join(dir, "tombstones.bin"))
			if e != nil || st.Size() != int64(n)*4 {
				t.Fatal("unexpected valid fixture size", e)
			}
			cycles := max(3, min(128, 524288/n))
			for rep := range 4 {
				for step := range 4 {
					mode := [...]int{0, 3, 4, 5}[(rep+step)%4]
					ma1900Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1900CPU(t)
					w := time.Now()
					for range cycles {
						current := state
						current.retired = nil
						if e := readAuthSimilarityTombstones(dir, &current); e != nil {
							t.Fatal(e)
						}
						if !slices.Equal(current.retired, state.retired) {
							t.Fatal("retired sequence differs")
						}
					}
					cpu := ma1900CPU(t) - c
					wall := time.Since(w).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA1900 row entries=%d cycles=%d rep=%d mode=%d alloc=%d cpu_ns=%d wall_ns=%d mallocs=%d bytes=%d", n, cycles, rep, mode, b.TotalAlloc-a.TotalAlloc, cpu, wall, b.Mallocs-a.Mallocs, st.Size())
				}
			}
		})
	}
}
