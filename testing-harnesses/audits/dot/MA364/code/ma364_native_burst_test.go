package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestMA364NativeRemoteBurst(t *testing.T) {
	g1CDCSpecific(t, "layout")
	oldp := runtime.GOMAXPROCS(4)
	defer runtime.GOMAXPROCS(oldp)
	oldSmall, oldCache := smallObjectSegments, chunkCacheDefaultBytes
	smallObjectSegments, chunkCacheDefaultBytes = false, 0
	defer func() { smallObjectSegments, chunkCacheDefaultBytes = oldSmall, oldCache }()
	t.Cleanup(func() { ma364BypassShare.Store(false) })
	server := newDF22Remote(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := b5Text(364, 3<<20)
	b5PutAll(t, s, map[string][]byte{"body": body})
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{BlockLog: 14})
	if _, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	s = df23Offload(t, dir, server, "")
	defer s.Close()
	_, man, err := s.headServed("b", "body")
	if err != nil {
		t.Fatal(err)
	}
	st := s.packSnap()
	var lo, width int64
	var path string
	var rb *remoteBody
	for i := 0; i < man.chunkCount(); i++ {
		n := man.length(i)
		l, ok := packPrimary(s, st, nil, man.sum(i), n)
		if !ok || !isBlockedCodec(l.codec) || n < 8192 {
			continue
		}
		p := st.packs[l.pack].path
		b := remoteBodyAt(p)
		if b != nil && b.side.ReadIndexBytes != 0 {
			lo = man.start(i) + 73
			width = n - 73
			path = p
			rb = b
			break
		}
	}
	if rb == nil {
		t.Fatal("no indexed blocked span")
	}
	read := func(at int64) error {
		_, _, got, e := s.GetObjectRange("b", "body", byteRange{at, at + 4095})
		if e != nil {
			return e
		}
		if !bytes.Equal(got, body[at:at+4096]) {
			return fmt.Errorf("inexact range")
		}
		return nil
	}
	if e := read(lo); e != nil {
		t.Fatal(e)
	}
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, shape := range []string{"same", "varied"} {
		address := func(i int) int64 {
			if shape == "same" {
				return lo
			}
			return lo + int64((i*8191+31))%(width-4095)
		}
		for i := 0; i < 64; i++ {
			if e := read(address(i)); e != nil {
				t.Fatal(e)
			}
		}
		for _, n := range []int{1, 4, 16, 64} {
			for round := 0; round < 16; round++ {
				bypass := round%4 == 0 || round%4 == 3
				ma364BypassShare.Store(bypass)
				c := &remoteReadIndexes
				key := remoteReadIndexKey{path, rb.side.ReadIndexSHA256}
				c.Lock()
				if v := c.m[key]; v != nil {
					c.used -= v.index.bytes
					c.unlink(v)
					delete(c.m, key)
				}
				c.Unlock()
				before := ma364StubReads.Load()
				remote := rs.snapshot()
				var wg sync.WaitGroup
				done := make(chan struct{})
				result := make([]error, n)
				for i := range result {
					wg.Go(func() { <-done; result[i] = read(address(i)) })
				}
				start := time.Now()
				close(done)
				wg.Wait()
				wall := time.Since(start)
				for _, e := range result {
					if e != nil {
						t.Fatal(e)
					}
				}
				delta := remoteStatsDelta(rs.snapshot(), remote)
				reads := ma364StubReads.Load() - before
				if !bypass && reads != 1 {
					t.Fatal("share did not coalesce indexed span", n, round, reads)
				}
				fmt.Printf("MA364 %s %d %t %d %d %d %d %d\n", shape, n, bypass, round, reads, wall.Microseconds(), delta.Gets, delta.GetBytes)
			}
		}
	}
}
