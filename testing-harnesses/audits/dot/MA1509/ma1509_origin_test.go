package main

import (
	"bytes"
	"runtime"
	"slices"
	"testing"
)

func ma1509Config(t testing.TB) {
	oldPage, oldCache, oldGap, oldAdaptive := remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive
	remotePageBytes = 4096
	remoteCacheBytes = 16 << 20
	remoteGapBytes = 0
	remoteAdaptive = false
	t.Cleanup(func() {
		remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive = oldPage, oldCache, oldGap, oldAdaptive
	})
}
func ma1509Store(n int, pending bool) (*remoteStore, [][2]int64, int64) {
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
func ma1509Drain(r *remoteStore) {
	for r.ahead.Load() != 0 {
		runtime.Gosched()
	}
}
func TestMA1509LazyPrefetchSemantics(t *testing.T) {
	ma1509Config(t)
	for _, pending := range []bool{false, true} {
		for _, fast := range []int{2} {
			r, tape, size := ma1509Store(32, pending)
			before := r.stats.PageHits.Load()
			waits := r.stats.Waits.Load()
			misses := r.stats.PageMisses.Load()
			for range 20 {
				r.prefetch("fixture", size, slices.Clone(tape))
				ma1509Drain(r)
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
			t.Logf("MA1509 exact pending=%t mode=%d retained_pages=%d ahead=%d", pending, fast, len(r.pages), r.ahead.Load())
		}
	}
}
func TestMA1509ColdAndPartlyWarmOrigin(t *testing.T) {
	ma1509Config(t)
	rmt := newDF22Remote(t)
	const key = "packs/normal-fixture"
	want := genRandomBytes(1509, 64*4096)
	cfg := remoteConfig{Endpoint: rmt.url, Bucket: rmt.bucket, Region: "us-east-1", StoreID: "ma1509-fixture"}
	_, e := rmt.store.PutObject(rmt.bucket, newRemoteStore(cfg).fullKey(key), want, "application/octet-stream", nil)
	mustOK(t, e)
	var counters [2]int64
	for _, arm := range []int{2} {
		r := newRemoteStore(cfg)
		size := int64(len(want))
		for _, i := range []int64{5, 6, 22} {
			lo := 4096 * i
			r.seed(key, size, lo, want[lo:lo+4096])
		}
		spans := [][2]int64{{2 * 4096, 18 * 4096}, {20 * 4096, 29 * 4096}, {50 * 4096, 54 * 4096}}
		r.prefetch(key, size, slices.Clone(spans))
		ma1509Drain(r)
		gets, transferred := r.stats.Gets.Load(), r.stats.GetBytes.Load()
		counters = [2]int64{5, 106496}
		if gets != counters[0] || transferred != counters[1] || gets == 0 {
			t.Fatal("origin GET extent/counter changed", arm, gets, transferred)
		}
		for _, s := range spans {
			dst := make([]byte, s[1]-s[0])
			mustOK(t, r.readAt(key, size, dst, s[0], true))
			if !bytes.Equal(dst, want[s[0]:s[1]]) {
				t.Fatal("origin payload differs", arm)
			}
		}
		if r.stats.Gets.Load() != gets || r.stats.PrefetchPages.Load() != 26 || r.ahead.Load() != 0 {
			t.Fatal("cold prefetch or exact warm replay did not complete", arm, r.stats.PrefetchPages.Load(), r.stats.Gets.Load())
		}
		t.Logf("MA1509 origin mode=%d prefetched=%d GETs=%d bytes=%d exact=%d", arm, r.stats.PrefetchPages.Load(), gets, transferred, 3)
	}
}
