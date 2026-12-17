package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4944CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4944HistorySizeCallback(t *testing.T) {
	for _, c := range []struct{ size, mode int }{{1, 0}, {24, 0}, {2048, 0}, {24, 1}, {2048, 1}} {
		t.Run(fmt.Sprintf("%d-%d", c.size, c.mode), func(t *testing.T) { ma4944Read(t, c.size, c.mode) })
	}
}
func ma4944Read(t *testing.T, n, mode int) {
	d := newNSDict([]string{"application/octet-stream", "overwritten"})
	vs := make([]*historyVersionEntry, n)
	var count int64
	for i := range vs {
		id := fmt.Sprintf("017e9950-4607-7ca9-986d-%012x", i*5+17)
		stamp := time.Unix(1639056000+int64(i*93), 0).UTC()
		if mode != 0 && i%3 == 2 {
			stamp = stamp.In(time.FixedZone("legacy", 2700))
		}
		if i%7 == 4 {
			id = fmt.Sprintf("legacy%05d", i)
		}
		hash := sha256.Sum256([]byte(id))
		size := int64(17 + i%123)
		count += size
		vs[i] = &historyVersionEntry{versionID: id, manifestUUID: id, manifestSHA256: hash, etag: "0123456789abcdef0123456789abcdef", contentType: "application/octet-stream", archivedAt: stamp, reason: "overwritten", seq: uint64(6*i + 2), size: size}
	}
	p, e := d.appendHistory(nil, vs)
	mustOK(t, e)
	noop := func([]byte, [32]byte) {}
	noops := func([]byte, [32]byte, int64) {}
	var oldsum, newsum int64
	var scratch [64]byte
	adder := func(id []byte, h [32]byte) { oldsum += int64(id[0]) + int64(h[0]) }
	addSizes := func(id []byte, h [32]byte, _ int64) { newsum += int64(id[0]) + int64(h[0]) }
	sizeCollect := func(_ []byte, _ [32]byte, size int64) { newsum += size }
	old, e := historyRoots(p, scratch[:0], d.strs, adder)
	mustOK(t, e)
	oldName := string(old)
	golden := oldsum
	for k := 0; k < len(p); k += 127 {
		_, a := historyRoots(p[:k], scratch[:0], d.strs, noop)
		_, b := historyRootsSizesMA4944(p[:k], scratch[:0], d.strs, noops)
		if a == nil || fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatal("wanted identical rejected prefix")
		}
	}
	rounds := 5
	for round := -1; round < rounds; round++ {
		for j := range 4 {
			arm := (round + j + 4) % 4
			loops := 512
			if n > 1000 {
				loops = 32
			}
			var out []byte
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := ma4944CPU(t), time.Now()
			for range loops {
				oldsum, newsum = 0, 0
				if arm == 0 || arm == 3 {
					if mode == 0 {
						out, e = historyRoots(p, scratch[:0], d.strs, noop)
					} else {
						out, e = historyRoots(p, scratch[:0], d.strs, adder)
					}
				} else if arm == 1 {
					if mode == 0 {
						out, e = historyRootsSizesMA4944(p, scratch[:0], d.strs, noops)
					} else {
						out, e = historyRootsSizesMA4944(p, scratch[:0], d.strs, addSizes)
					}
				} else {
					out, e = historyRootsSizesMA4944(p, scratch[:0], d.strs, sizeCollect)
				}
				mustOK(t, e)
			}
			ns := time.Since(start).Nanoseconds()
			cpu = ma4944CPU(t) - cpu
			runtime.ReadMemStats(&b)
			if string(out) != oldName {
				t.Fatal("last UUID cursor changed")
			}
			if arm == 2 && newsum != count || mode == 1 && arm == 1 && newsum != golden || mode == 1 && (arm == 0 || arm == 3) && oldsum != golden {
				t.Fatal("root or totals callback differs")
			}
			if round >= 0 {
				t.Logf("MA4944 shape=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d iters=%d", 10000*mode+n, round, arm, b.TotalAlloc-a.TotalAlloc, cpu, ns, loops)
			}
		}
	}
}
