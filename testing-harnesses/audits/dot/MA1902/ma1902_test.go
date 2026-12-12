//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1902CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1902DurableSimilarityWriteResources(t *testing.T) {
	defer func() { ma1902Mode = 0 }()
	for _, n := range []int{32, 4096, 524288} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			fixture := authSimilarityStageReport{Objects: uint32(4*n + 1), retired: make([]uint32, n)}
			for i := range fixture.retired {
				fixture.retired[i] = uint32(4*i + 1)
			}
			ma1902Mode = 0
			if e := writeAuthSimilarityTombstones(dir, &fixture); e != nil {
				t.Fatal(e)
			}
			path := filepath.Join(dir, "tombstones.bin")
			expect, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			want := sha256.Sum256(expect)
			if len(expect) != n*4 || fmt.Sprintf("%x", want) != fixture.TombstonesSHA {
				t.Fatal("fixture packed size or digest differs")
			}
			const cycles = 3
			for rep := range 4 {
				for step := range 3 {
					mode := (rep + step) % 3
					ma1902Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1902CPU(t)
					start := time.Now()
					var report authSimilarityStageReport
					for range cycles {
						report = authSimilarityStageReport{Objects: fixture.Objects, retired: fixture.retired}
						if e := writeAuthSimilarityTombstones(dir, &report); e != nil {
							t.Fatal(e)
						}
						if report.TombstonesSHA != fixture.TombstonesSHA || report.LiveObjects != fixture.LiveObjects {
							t.Fatal("writer report changed")
						}
					}
					wall := time.Since(start).Nanoseconds()
					cpu = ma1902CPU(t) - cpu
					runtime.ReadMemStats(&b)
					got, e := os.ReadFile(path)
					if e != nil {
						t.Fatal(e)
					}
					if sha256.Sum256(got) != want {
						t.Fatal("durable bytes changed")
					}
					report.retired = nil
					if e := readAuthSimilarityTombstones(dir, &report); e != nil {
						t.Fatal(e)
					}
					if !slices.Equal(report.retired, fixture.retired) {
						t.Fatal("retired mapping changed")
					}
					t.Logf("MA1902 row entries=%d mode=%d rep=%d cycles=%d alloc=%d cpu_ns=%d wall_ns=%d", n, mode, rep, cycles, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
