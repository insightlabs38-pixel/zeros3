package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
)

func ma1503Config(t testing.TB) {
	oldPage, oldCache, oldGap, oldAdaptive, oldMode := remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive, ma1503SkipEmptyFill
	remotePageBytes = 4096
	remoteCacheBytes = 16 << 20
	remoteGapBytes = 0
	remoteAdaptive = false
	t.Cleanup(func() {
		remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive, ma1503SkipEmptyFill = oldPage, oldCache, oldGap, oldAdaptive, oldMode
	})
}
func ma1503Store(n int, pending bool) (*remoteStore, [][2]int64, int64) {
	r := &remoteStore{pages: make(map[remotePageKey]*remotePage)}
	r.lru.next, r.lru.prev = &r.lru, &r.lru
	size := 2 * int64(n) * remotePageBytes
	ranges := make([][2]int64, n)
	for i := range n {
		a := 2 * int64(i) * remotePageBytes
		if pending {
			r.acquire("fixture", int64(2*i), int64(2*i))
		} else {
			p := make([]byte, remotePageBytes)
			p[0] = byte(i)
			r.seed("fixture", size, a, p)
		}
		ranges[i] = [2]int64{a, a + remotePageBytes}
	}
	return r, ranges, size
}
func ma1503Drain(r *remoteStore) {
	for r.ahead.Load() != 0 {
		runtime.Gosched()
	}
}
func TestMA1503WarmPrefetchSemantics(t *testing.T) {
	ma1503Config(t)
	for _, pending := range []bool{false, true} {
		for _, fast := range []bool{false, true} {
			r, tape, size := ma1503Store(32, pending)
			ma1503SkipEmptyFill = fast
			before := r.stats.PageHits.Load()
			waits := r.stats.Waits.Load()
			misses := r.stats.PageMisses.Load()
			for range 20 {
				r.prefetch("fixture", size, slices.Clone(tape))
				ma1503Drain(r)
			}
			if len(r.pages) != 32 || r.stats.PrefetchPages.Load() != 0 || r.stats.PageMisses.Load() != misses {
				t.Fatal("warm or pending prefetch claimed a page")
			}
			if pending && r.stats.Waits.Load()-waits != 640 {
				t.Fatal("pending wait accounting differs")
			}
			if !pending && r.stats.PageHits.Load()-before != 640 {
				t.Fatal("ready hit accounting differs")
			}
			if !pending {
				old := r.lru.next
				for i := 31; i >= 0; i-- {
					if old == &r.lru || old.k.idx != int64(2*i) || old.data[0] != byte(i) {
						t.Fatal("ready LRU/data changed", i)
					}
					old = old.next
				}
				if old != &r.lru {
					t.Fatal("extra page in ready index")
				}
			}
			t.Logf("MA1503 exact pending=%t short_circuit=%t retained_pages=%d ahead=%d", pending, fast, len(r.pages), r.ahead.Load())
		}
	}
}
func BenchmarkMA1503WarmPrefetch(b *testing.B) {
	ma1503Config(b)
	for _, n := range []int{1, 8, 32} {
		for _, fast := range []bool{false, true} {
			b.Run(fmt.Sprintf("n%d/fast%t", n, fast), func(b *testing.B) {
				r, tape, size := ma1503Store(n, false)
				ma1503SkipEmptyFill = fast
				b.ReportAllocs()
				for b.Loop() {
					r.prefetch("fixture", size, tape)
					ma1503Drain(r)
				}
				if r.stats.PrefetchPages.Load() != 0 {
					b.Fatal("warm path queued a real fetch")
				}
			})
		}
	}
}
