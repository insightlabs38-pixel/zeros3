package main

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"
)

func TestMA365NativeCachedSpan(t *testing.T) {
	g1CDCSpecific(t, "layout")
	small := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = small }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := b5Text(365, 2<<20)
	b5PutAll(t, s, map[string][]byte{"body": body})
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{BlockLog: 14})
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, man, err := s.headServed("b", "body")
	if err != nil {
		t.Fatal(err)
	}
	st := s.packSnap()
	var sum [32]byte
	var lo int64
	for i := 0; i < man.chunkCount(); i++ {
		n := man.length(i)
		h := man.sum(i)
		if l, ok := packPrimary(s, st, nil, h, n); ok && n > 4096 && isBlockedCodec(l.codec) {
			sum = h
			lo = man.start(i) + 49
			break
		}
	}
	if lo == 0 || !s.ccache.enabled() {
		t.Fatal("blocked chunk and cache required")
	}
	payload, err := s.casRead(sum)
	if err != nil {
		t.Fatal(err)
	}
	prime := func() {
		s.ccache.purge()
		ep := s.ccache.epoch.Load()
		s.ccache.offer(&sum, payload, ep)
		s.ccache.offer(&sum, payload, ep)
	}
	read := func() ([]byte, error) {
		r := s.openServedReader(man, byteRange{lo, lo + 2047})
		defer r.close()
		data, e := r.next()
		if e != nil {
			return nil, e
		}
		if _, end := r.next(); end != io.EOF {
			return nil, fmt.Errorf("unexpected trailing read: %v", end)
		}
		return data, nil
	}
	sh := s.ccache.shard(&sum)
	for _, direct := range []bool{false, true, true, false, false, true} {
		ma365DirectCacheHit = direct
		prime()
		hits := sh.hits.Load()
		start := time.Now()
		for range 12000 {
			got, e := read()
			if e != nil || !bytes.Equal(got, body[lo:lo+2048]) {
				t.Fatal(e, "inexact cached partial")
			}
		}
		h := sh.hits.Load() - hits
		t.Logf("direct=%t logical_reads=12000 cache_hits=%d elapsed=%s", direct, h, time.Since(start))
		if (direct && h != 12000) || (!direct && h != 24000) {
			t.Fatal("unexpected warm accounting", h)
		}
	}
	defer func() { ma365DirectCacheHit = false }()
	ma365DirectCacheHit = true
	prime()
	sh.mu.Lock()
	sh.m[sum].born = cacheNow() - int64(2*cacheRevalidateAfter)
	sh.mu.Unlock()
	n := sh.revalidations.Load()
	if got, e := read(); e != nil || !bytes.Equal(got, body[lo:lo+2048]) || sh.revalidations.Load() != n+1 {
		t.Fatal(e, "expired entry not reverified")
	}
	prime()
	fence := new(sync.Map)
	fence.Store(retiredKey{s.root, sum}, true)
	saved := retiredChunks.Swap(fence)
	defer retiredChunks.Store(saved)
	if _, e := read(); e == nil {
		t.Fatal("retirement fence bypassed by cache hit")
	}
}
