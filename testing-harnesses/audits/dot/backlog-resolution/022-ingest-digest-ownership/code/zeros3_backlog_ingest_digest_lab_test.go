//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

func TestBacklogIngestDigestBatch(t *testing.T) {
	for _, p := range []struct {
		n     int
		shape string
	}{{1 << 20, "random"}, {16 << 20, "random"}, {32 << 20, "random"}, {16 << 20, "mixed"}} {
		t.Run(fmt.Sprintf("%s-%d", p.shape, p.n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			data := make([]byte, p.n)
			r := rand.New(rand.NewPCG(58, 3))
			for i := range data {
				if p.shape == "mixed" && i%8192 < 4096 {
					data[i] = byte(i % 31)
				} else {
					data[i] = byte(r.Uint32())
				}
			}
			for _, phase := range []string{"first", "repeat"} {
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				entry, e := backlogLabPut(s, "b", phase, data, "application/octet-stream")
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				if e != nil {
					t.Fatal(e)
				}
				_, body, e := backlogLabGet(s, "b", phase)
				if e != nil || !bytes.Equal(body, data) {
					t.Fatalf("readback: %v", e)
				}
				man, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				for _, ref := range man.Chunks {
					h.Write([]byte(ref.SHA256))
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(ref.Length)))
				}
				t.Logf("phase=%s shape=%s bytes=%d chunks=%d elapsed=%s allocated=%d mallocs=%d object=%s list=%x", phase, p.shape, p.n, len(man.Chunks), elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, man.ObjectSHA256, h.Sum(nil))
			}
		})
	}
}
