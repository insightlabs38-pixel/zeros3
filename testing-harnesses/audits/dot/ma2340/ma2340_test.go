//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestMA2340VerifiedSidecarLRU(t *testing.T) {
	oldBudget := remoteReadIndexCacheBytes
	reset := func() {
		c := &remoteReadIndexes
		c.Lock()
		c.m, c.head, c.tail, c.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, nil, 0
		c.Unlock()
	}
	defer func() { remoteReadIndexCacheBytes = oldBudget; reset() }()
	backend := newDF22Remote(t)
	dir, _ := df22Store(t, 6, 1_200_000)
	s := df23Offload(t, dir, backend, "")
	defer s.Close()
	var body *remoteBody
	var stub string
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			stub, body = p.path, b
			break
		}
	}
	if body == nil {
		t.Fatal("no real verified read index")
	}
	first := body.readIndex(stub)
	if first == nil || len(first.entries) == 0 {
		t.Fatal("no index entries")
	}
	remoteReadIndexCacheBytes = 4 * first.bytes
	names := make([]string, 12)
	tmp := t.TempDir()
	for i := range names {
		names[i] = filepath.Join(tmp, fmt.Sprintf("lru-%02d", i))
		mustOK(t, os.Link(stub, names[i]))
	}
	reset()
	var ref []string
	for _, n := range []int{0, 1, 2, 0, 3, 4, 0, 2, 5, 8, 8, 9, 5, 0, 11, 9, 8, 9, 0, 2, 1} {
		k := names[n]
		if found := slices.Index(ref, k); found >= 0 {
			ref = slices.Delete(ref, found, found+1)
		}
		ref = append(ref, k)
		if len(ref) > 4 {
			ref = ref[1:]
		}
		got := body.readIndex(k)
		if got == nil || got.bytes != first.bytes || got.entries[0].off != first.entries[0].off {
			t.Fatal("entry changed", n)
		}
		c := &remoteReadIndexes
		c.Lock()
		var order []string
		for p := c.head; p != nil && len(order) <= 4; p = p.lruNext {
			order = append(order, p.lruKey.path)
		}
		good := slices.Equal(order, ref) && c.used == int64(len(ref))*first.bytes && len(c.m) == len(ref)
		c.Unlock()
		if !good {
			t.Fatal("eviction sequence changed", n, order, ref)
		}
	}
	reset()
	const workers = 12
	var wg sync.WaitGroup
	results := make([]*remoteReadIndex, workers)
	for i := range workers {
		wg.Go(func() { results[i] = body.readIndex(names[0]) })
	}
	wg.Wait()
	for i, r := range results {
		if r == nil || r != results[0] {
			t.Fatal("duplicate concurrent insertion", i)
		}
	}
	c := &remoteReadIndexes
	c.Lock()
	good := c.head == results[0] && c.tail == results[0] && c.used == first.bytes && len(c.m) == 1
	c.Unlock()
	if !good {
		t.Fatal("duplicate LRU accounting")
	}
}
