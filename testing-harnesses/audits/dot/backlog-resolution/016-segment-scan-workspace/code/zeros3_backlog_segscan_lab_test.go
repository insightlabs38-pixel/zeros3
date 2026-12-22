//go:build backloglab

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogSegScan(t *testing.T) {
	for _, p := range []struct{ n, size int }{{64, 64}, {4096, 64}, {4097, 64}, {4243, 64}, {8193, 64}, {65536, 64}, {250000, 64}, {4096, 4096}} {
		t.Run(fmt.Sprintf("%d-%d", p.n, p.size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			b := backlogPreparePack(t, s, p.n, p.size)
			staged, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = verifyPackExact(staged, entries, b.sum); e != nil {
				t.Fatal(e)
			}
			end := int64(packHeaderSize)
			for _, x := range entries {
				end = max(end, int64(x.off)+int64(x.stored))
			}
			suffix := segFileSuffix
			if entries[0].v2 {
				suffix = segFileSuffixV2
			}
			path := filepath.Join(filepath.Dir(staged), "owned-segment"+suffix)
			// Represent the writer's ordinary unsealed prefix, not a different
			// on-disk format. All record headers and payloads remain exact.
			if e = os.Truncate(staged, end); e != nil {
				t.Fatal(e)
			}
			if e = os.Rename(staged, path); e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			sc, e := scanSegmentFile(path)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&post)
			if e != nil || sc.sealed || sc.valid != end || !slices.Equal(sc.entries, entries) {
				t.Fatalf("scan mismatch %d %d %v", len(sc.entries), sc.valid, e)
			}
			h := sha256.New()
			for _, row := range sc.entries {
				h.Write(row.sha[:])
				h.Write(binary.LittleEndian.AppendUint64(nil, row.off))
			}
			t.Logf("n=%d bytes=%d elapsed=%s allocated=%d mallocs=%d capacity=%d rows=%x", p.n, end, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, cap(sc.entries), h.Sum(nil))
		})
	}
}
