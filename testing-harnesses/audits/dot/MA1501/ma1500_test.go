package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
)

func ma1500ResetReadIndexesLocked() {
	c := &remoteReadIndexes
	for c.least != nil {
		c.detach(c.least)
	}
	clear(c.m)
	c.used = 0
}
func TestMA1500NativeExactIndexRecency(t *testing.T) {
	g1CDCSpecific(t, "layout")
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	objs := map[string][]byte{"a": genRandomBytes(3941, 2<<20), "b": genRandomBytes(7811, 2<<20)}
	b5PutAll(t, s, objs)
	s.sealSegments()
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	var wire []byte
	for _, pk := range s.packSnap().packs {
		f, e := os.Open(pk.path)
		mustOK(t, e)
		b, e := buildRemoteReadIndex(f, pk.size, pk.id, 0)
		mustOK(t, e)
		mustOK(t, f.Close())
		if len(b) > len(wire) {
			wire = b
		}
	}
	mustOK(t, s.Close())
	ix, e := parseRemoteReadIndex(wire)
	mustOK(t, e)
	want := ix.entries[len(ix.entries)/2]
	dir := t.TempDir()
	skeleton := filepath.Join(dir, "source")
	file := make([]byte, packHeaderSize+len(wire))
	copy(file[packHeaderSize:], wire)
	mustOK(t, os.WriteFile(skeleton, file, 0600))
	dig := sha256.Sum256(wire)
	body := &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: hex.EncodeToString(dig[:])}}
	width := int(remoteReadIndexCacheBytes) / len(wire)
	if width < 128 || width > 8192 {
		t.Fatal("unbounded test cache width", width)
	}
	paths := make([]string, width+20)
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprintf("stub-%05d", i))
		mustOK(t, os.Link(skeleton, paths[i]))
	}
	c := &remoteReadIndexes
	reset := func() { c.Lock(); ma1500ResetReadIndexesLocked(); c.Unlock() }
	reset()
	defer reset()
	expect := []string{}
	observe := func(i int) *remoteReadIndex {
		r := body.readIndex(paths[i])
		if r == nil {
			t.Fatal("no immutable verified index", i)
		}
		a, ok := r.find(want.off)
		if !ok || !bytes.Equal(a.data, want.data) || a.kind != want.kind {
			t.Fatal("wrong index entry")
		}
		return r
	}
	for i := 0; i < width; i++ {
		observe(i)
		expect = append(expect, paths[i])
	}
	saved := observe(0)
	expect = append(expect[1:], expect[0])
	for i := width; i < len(paths); i++ {
		observe(i)
		expect = append(expect[1:], paths[i])
	}
	cur := c.least
	var prev *remoteReadIndex
	for j, key := range expect {
		if cur == nil || cur.cacheKey.path != key || cur.cachePrev != prev || c.m[cur.cacheKey] != cur {
			t.Fatalf("exact LRU order differs at %d", j)
		}
		prev, cur = cur, cur.cacheNext
	}
	if prev != c.most || cur != nil || c.used > remoteReadIndexCacheBytes {
		t.Fatal("resident queue or quota mismatch")
	}
	if c.m[saved.cacheKey] != saved {
		t.Fatal("read promotion did not preserve former least-recent index")
	}
	evicted := c.least
	for i := 0; i < 4; i++ {
		observe(i)
	}
	if evicted.cachePrev != nil || evicted.cacheNext != nil || evicted.cacheKey.path != "" {
		t.Fatal("evicted value retained resident links")
	}
	// Concurrent warm entries verify independently of nondeterministic ordering.
	var wg sync.WaitGroup
	ready := make(chan struct{})
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ready
			for i := range 40 {
				x := body.readIndex(paths[width+(i+w)%20])
				if x == nil {
					t.Error("missing concurrent warm index")
					return
				}
				a, ok := x.find(want.off)
				if !ok || !bytes.Equal(a.data, want.data) {
					t.Error("wrong concurrent index")
					return
				}
			}
		}()
	}
	close(ready)
	wg.Wait()
	keys := make([]string, 0, len(c.m))
	for k := range c.m {
		keys = append(keys, k.path)
	}
	sort.Strings(keys)
	if len(keys) != width || c.used != int64(width*len(wire)) {
		t.Fatal("resident accounting differs")
	}
	t.Logf("MA1500 exact native resident=%d wire=%d verified_concurrent=320", width, len(wire))
}
