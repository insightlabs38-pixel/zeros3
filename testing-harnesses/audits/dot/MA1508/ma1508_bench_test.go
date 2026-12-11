package main

import (
	"fmt"
	"runtime"
	"testing"
)

func BenchmarkMA1508DemandAndWarmPrefetch(b *testing.B) {
	oldPage, oldCache, oldGap, oldAdaptive := remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive
	remotePageBytes = 4096
	remoteCacheBytes = 16 << 20
	remoteGapBytes = 0
	remoteAdaptive = false
	defer func() {
		remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive = oldPage, oldCache, oldGap, oldAdaptive
	}()
	const page = 4096
	data := genRandomBytes(1508, page*96)
	r := &remoteStore{pages: make(map[remotePageKey]*remotePage)}
	r.lru.next, r.lru.prev = &r.lru, &r.lru
	r.seed("fixture", int64(len(data)), 0, data)
	for _, width := range []int{4096, 65536, 131072} {
		b.Run(fmt.Sprint("demand", width), func(b *testing.B) {
			buf := make([]byte, width)
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				off := ((i * 1777) % (len(data) - width)) >> 8 << 8
				if e := r.readAt("fixture", int64(len(data)), buf, int64(off), true); e != nil {
					b.Fatal(e)
				}
				if buf[0] != data[off] || buf[width-1] != data[off+width-1] {
					b.Fatal("bytes differ")
				}
				i++
			}
		})
	}
	for _, n := range []int{1, 8, 32} {
		a := make([][2]int64, n)
		for i := range a {
			x := 2 * int64(i) * page
			a[i] = [2]int64{x, x + page}
		}
		b.Run(fmt.Sprint("warm", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r.prefetch("fixture", int64(len(data)), a)
				for r.ahead.Load() != 0 {
					runtime.Gosched()
				}
			}
		})
	}
}
