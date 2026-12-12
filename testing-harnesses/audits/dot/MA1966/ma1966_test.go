//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1966CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma1966Receipt(v []bundleChunkDesc) [32]byte {
	h := sha256.New()
	var b [36]byte
	for _, x := range v {
		copy(b[:32], x.sha[:])
		binary.LittleEndian.PutUint32(b[32:], x.length)
		h.Write(b[:])
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}
func TestMA1966RetainedPlanPair(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1966_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	const rows = 1 << 19
	pool := make([]bundleChunkDesc, rows)
	for i := range rows {
		var b [264]byte
		off := (i * 71791) % (len(source) - 256)
		copy(b[:], source[off:off+256])
		binary.LittleEndian.PutUint64(b[256:], uint64(i))
		pool[i] = bundleChunkDesc{sha: sha256.Sum256(b[:]), length: uint32(1 + (i*7919)%(256<<10))}
	}
	for _, shape := range []struct {
		name  string
		count int
	}{
		{"unique", rows}, {"repeat4", rows / 4}, {"repeat16", rows / 16}, {"four-hot", 4},
	} {
		t.Run(shape.name, func(t *testing.T) {
			build := func(i, mode int) []bundleChunkDesc {
				items := make([]bundleChunkDesc, rows)
				for k := range items {
					items[k] = pool[(k*71617+i*25939)&(shape.count-1)]
				}
				plan, e := planBundleChunks(items)
				if e != nil {
					t.Fatal(e)
				}
				if mode == 1 && cap(plan) >= 1<<16 && len(plan) <= cap(plan)/4 {
					cp := make([]bundleChunkDesc, len(plan))
					copy(cp, plan)
					return cp
				}
				return plan
			}
			expected := [2][32]byte{ma1966Receipt(build(0, 0)), ma1966Receipt(build(1, 0))}
			for rep := range 5 {
				for step := range 2 {
					mode := (rep + step) % 2
					runtime.GC()
					var before, postFirst, postBoth, total runtime.MemStats
					runtime.ReadMemStats(&before)
					c := ma1966CPU(t)
					now := time.Now()
					base := build(0, mode)
					firstCPU := ma1966CPU(t) - c
					runtime.GC()
					runtime.ReadMemStats(&postFirst)
					c = ma1966CPU(t)
					target := build(1, mode)
					cpu := firstCPU + ma1966CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&total)
					runtime.GC()
					runtime.ReadMemStats(&postBoth)
					if ma1966Receipt(base) != expected[0] || ma1966Receipt(target) != expected[1] || len(base) != shape.count || len(target) != shape.count {
						t.Fatal("exact descriptor order changed")
					}
					t.Logf("MA1966 row shape=%s mode=%d rep=%d unique=%d one_live=%d pair_live=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.name, mode, rep, len(base), int64(postFirst.HeapAlloc)-int64(before.HeapAlloc), int64(postBoth.HeapAlloc)-int64(before.HeapAlloc), total.TotalAlloc-before.TotalAlloc, cpu, wall.Nanoseconds())
					runtime.KeepAlive(base)
					runtime.KeepAlive(target)
				}
			}
		})
	}
	runtime.KeepAlive(pool)
}
