//go:build backloglab && linux

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func backlogSmallBody(i, size int, text bool) []byte {
	if text {
		return backlogBudgetText(uint64(700+i), size)
	}
	r := rand.New(rand.NewPCG(uint64(1234+i), 89))
	v := make([]byte, size)
	for j := range v {
		v[j] = byte(r.Uint32())
	}
	return v
}
func TestBacklogSmallPackEconomics(t *testing.T) {
	oldSmall, oldDirect := smallObjectSegments, directPackMinBytes
	defer func() { smallObjectSegments, directPackMinBytes = oldSmall, oldDirect }()
	smallObjectSegments, directPackMinBytes = false, 0
	for _, shape := range []struct {
		name      string
		n, size   int
		textEvery int
	}{{"tiny-random", 1000, 1024, 0}, {"dense-random", 1000, 4096, 0}, {"dense-text", 1000, 4096, 1}, {"mixed", 160, 32768, 4}} {
		for _, flag := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", shape.name, flag), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				text := func(i int) bool { return shape.textEvery > 0 && i%shape.textEvery == 0 }
				for i := range shape.n {
					if _, e = backlogLabPut(s, "b", fmt.Sprintf("k/%08d", i), backlogSmallBody(i, shape.size, text(i)), "application/octet-stream"); e != nil {
						t.Fatal(e)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				before, _, e := backlogBudgetDisk(root)
				if e != nil {
					t.Fatal(e)
				}
				opt := defaultCompactOptions()
				opt.PackSmall = flag
				opt.MigrationWeight = 0.1
				start := time.Now()
				r, e := compactStore(root, opt)
				elapsed := time.Since(start)
				if e != nil {
					t.Fatal(e)
				}
				after, _, e := backlogBudgetDisk(root)
				if e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				for i := range shape.n {
					_, body, e := backlogLabGet(s, "b", fmt.Sprintf("k/%08d", i))
					if e != nil || !bytes.Equal(body, backlogSmallBody(i, shape.size, text(i))) {
						t.Fatalf("read %d: %v", i, e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatalf("verify %v", e)
				}
				t.Logf("shape=%s pack-small=%v allocated-before=%d after=%d loose=%d deferred=%d packed=%d packed-bytes=%d removed=%d elapsed=%v", shape.name, flag, before, after, r.LooseChunks, r.DeferredChunks, r.ChunksPacked, r.PackBytes, r.LooseBytesRemoved, elapsed)
			})
		}
	}
}
