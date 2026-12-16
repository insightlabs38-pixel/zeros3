package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

var root4532 *repReadCache

func TestMA4532RetainedRootQueueMemory(t *testing.T) {
	for trial := 0; trial < 5; trial++ {
		// Age and payload changes are explicit. This is not wall time of signed S3.
		for _, mode := range []int{0, 1, 2} {
			runtime.GC()
			var prior, after runtime.MemStats
			runtime.ReadMemStats(&prior)
			c := newRepReadCache(8 << 20)
			t0 := time.Now()
			const n = 65_536
			sig := repFileSignature{ino: 120}
			switch mode {
			case 0:
				for i := 0; i < n; i++ {
					v := fmt.Sprintf("leased-object-root-%08d", i)
					c.putRoot(&repRoot{ManifestUUID: v}, 80, sig)
					c.dropRoot(v)
				}
			case 1:
				r := &repRoot{ManifestUUID: "same-exact-manifest"}
				for i := 0; i < n; i++ {
					c.putRoot(r, 80, sig)
				}
			case 2:
				for i := 0; i < 2048; i++ {
					v := fmt.Sprintf("resident-root-%04d", i)
					c.putRoot(&repRoot{ManifestUUID: v}, 80, sig)
				}
				for i := 0; i < n; i++ {
					v := fmt.Sprintf("departed-root-%08d", i)
					c.putRoot(&repRoot{ManifestUUID: v}, 80, sig)
					c.dropRoot(v)
				}
			}
			wall := time.Since(t0)
			root4532 = c
			runtime.GC()
			runtime.ReadMemStats(&after)
			t.Logf("MA4532 trial=%d mode=%d live=%d queued=%d cap=%d charged=%d retained_heap=%d kernel_ns=%d", trial, mode, len(c.roots), len(c.order), cap(c.order), c.cost, int64(after.HeapAlloc)-int64(prior.HeapAlloc), wall.Nanoseconds())
			runtime.KeepAlive(c)
			root4532 = nil
		}
	}
}
