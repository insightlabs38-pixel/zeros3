//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1962CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1962ExactArchiveDigestPlanning(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1962_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	const n = 1 << 19
	pool := make([]bundleChunkDesc, n)
	for i := range n {
		var b [268]byte
		start := (i * 5477) % (len(source) - 256)
		copy(b[:], source[start:start+256])
		binary.LittleEndian.PutUint64(b[256:], uint64(i))
		pool[i] = bundleChunkDesc{sha: sha256.Sum256(b[:]), length: uint32(1 + (i*3437)%(256<<10))}
	}
	for _, shape := range []string{"unique", "sixteen-repeat", "four-hot", "late-unique", "late-repeat", "dense-prefix"} {
		t.Run(shape, func(t *testing.T) {
			desc := make([]bundleChunkDesc, n)
			for i := range desc {
				j := (i * 573791) & (n - 1)
				switch shape {
				case "sixteen-repeat":
					j &= (n / 16) - 1
				case "four-hot":
					j &= 3
				case "late-unique":
					if i < n/3 {
						j &= 255
					}
				case "late-repeat":
					if i > n/3 {
						j &= 255
					}
				}
				desc[i] = pool[j]
				if shape == "dense-prefix" {
					desc[i].sha[0] = 0x25
				}
			}
			expected, e := planBundleChunks(slices.Clone(desc))
			if e != nil {
				t.Fatal(e)
			}
			once := make([]bundleChunkDesc, len(desc))
			for rep := range 5 {
				for step := range 3 {
					mode := (rep + step) % 3
					copy(once, desc)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1962CPU(t)
					now := time.Now()
					var got []bundleChunkDesc
					var err error
					if mode == 0 {
						got, err = planBundleChunks(once)
					} else {
						got, err = ma1962Plan(once, mode)
					}
					cpu := ma1962CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					if err != nil || !slices.Equal(got, expected) {
						t.Fatal("portable order or length changed", shape, mode, err)
					}
					t.Logf("MA1962 row shape=%s mode=%d rep=%d occurrences=%d unique=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, mode, rep, len(desc), len(got), cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
