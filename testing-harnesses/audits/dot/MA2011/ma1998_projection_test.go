package main

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

func TestMA1998RemoteReadIndexBudgetAndRecency(t *testing.T) {
	var c remoteReadIndexCache
	var k [6]remoteReadIndexKey
	var v [6]*remoteReadIndex
	for i := range k {
		k[i] = remoteReadIndexKey{fmt.Sprintf("cold-%d", i), fmt.Sprintf("%064x", i)}
		v[i] = &remoteReadIndex{bytes: remoteReadIndexCacheBytes / 4}
	}
	for i := 0; i < 4; i++ {
		if c.insert(k[i], v[i]) != v[i] {
			t.Fatal("new entry not retained")
		}
	}
	if c.get(k[0]) != v[0] {
		t.Fatal("expected valid cached identity")
	}
	if c.insert(k[1], &remoteReadIndex{bytes: 1}) != v[1] {
		t.Fatal("racing insertion should not replace parsed value")
	}
	c.insert(k[4], v[4])
	if c.get(k[1]) != nil || c.get(k[0]) != v[0] || c.used != remoteReadIndexCacheBytes {
		t.Fatal("oldest or budget differed")
	}
	large := &remoteReadIndex{bytes: 2 * remoteReadIndexCacheBytes}
	if c.insert(k[5], large) != large || len(c.m) != 1 || c.used != large.bytes || c.get(k[5]) != large {
		t.Fatal("preserve one oversized index exception")
	}
}
func TestMA1998RemoteReadIndexParallelIdentity(t *testing.T) {
	resetRemoteReadIndexCacheForTest()
	defer resetRemoteReadIndexCacheForTest()
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "lru-race-valid", 8, 0)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	type input struct {
		body     *remoteBody
		path     string
		expected *remoteReadIndex
	}
	var in []input
	for _, p := range s.packSnap().packs {
		b := remoteBodyAt(p.path)
		if b == nil || b.side.ReadIndexBytes == 0 {
			continue
		}
		x := b.readIndex(p.path)
		if x == nil || len(x.starts) == 0 {
			t.Fatal("valid remote stub read index expected")
		}
		in = append(in, input{b, p.path, x})
	}
	if len(in) < 2 {
		t.Fatal("need two real parsed indices", len(in))
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 256 {
				item := in[(i+j)%len(in)]
				got := item.body.readIndex(item.path)
				if got != item.expected {
					t.Error("parsed read index identity changed")
					return
				}
				want := item.expected.entry(0)
				x, ok := got.find(want.off)
				if !ok || x.off != want.off || x.kind != want.kind || !bytes.Equal(x.data, want.data) {
					t.Error("exact cached record changed")
					return
				}
			}
		}()
	}
	wg.Wait()
}
