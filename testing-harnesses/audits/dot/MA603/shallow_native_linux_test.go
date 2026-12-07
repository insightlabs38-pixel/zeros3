package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA603NativeProofOrder(t *testing.T) {
	for _, n := range []int{0, 1, 128, 4096, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			tab := newDigestTable(n)
			if n > 0 {
				b, e := s.newPackBuilder(tierHot, nil, n)
				mustOK(t, e)
				for i := range n {
					raw := make([]byte, 64)
					binary.LittleEndian.PutUint64(raw, uint64(i))
					d := sha256.Sum256(raw)
					tab.put(d, int64(len(raw)))
					b.Add(d, raw)
				}
				path, v, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPackExact(tierHot, path, v, &b.sum)
				mustOK(t, e)
			}
			var a atomic.Int64
			prev := testHook
			testHook = func(point string) {
				if point == hookReachChunkCheck {
					a.Add(1)
				}
			}
			res := s.checkChunksParallel(tab, false)
			testHook = prev
			if len(res) != 0 || int(a.Load()) != n {
				t.Fatalf("physical shallow proof not all performed: %d failures and %d checks", len(res), a.Load())
			}
			for cycle := range 6 {
				runtime.GC()
				var prev, after runtime.MemStats
				runtime.ReadMemStats(&prev)
				p, w := ma483CPU(t), time.Now()
				const batch = 12
				for range batch {
					if x := s.checkChunksParallel(tab, false); len(x) > 0 {
						t.Fatal("healthy check failed")
					}
				}
				cpu, wall := ma483CPU(t)-p, time.Since(w)
				runtime.ReadMemStats(&after)
				t.Logf("MA603 packed=%d cycle=%d batch=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", n, cycle, batch, cpu.Nanoseconds()/batch, wall.Nanoseconds()/batch, (after.TotalAlloc-prev.TotalAlloc)/batch, (after.Mallocs-prev.Mallocs)/batch)
			}
			// Deep and shallow failure positions/messages must match the original
			// one-record operation regardless of pack traversal order.
			for _, deep := range []bool{false, true} {
				bad := newDigestTable(8)
				bad.put(sha256.Sum256([]byte("absent-first")), 13)
				if n > 0 {
					bad.put(tab.keys[0], 64)
				}
				bad.put(sha256.Sum256([]byte("absent-last")), 31)
				var want []chunkFailure
				h := &packHandles{}
				for i, key := range bad.keys {
					k, d := s.checkChunk(key, bad.lens[i], deep, h)
					if k != "" {
						want = append(want, chunkFailure{uint32(i), k, d})
					}
				}
				h.close()
				if got := s.checkChunksParallel(bad, deep); !slices.Equal(got, want) {
					t.Fatalf("wrong exact ordered failures: %v vs %v (deep %v)", got, want, deep)
				}
			}
		})
	}
}
