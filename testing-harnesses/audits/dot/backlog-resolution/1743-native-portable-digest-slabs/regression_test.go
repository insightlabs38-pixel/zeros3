package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func (s *Store) oldCatalogDigestBuffer1743(c *snapCatalog, head []byte, budget int) ([32]byte, error) {
	hint := int(c.objects*320 + 1024)
	if hint > budget || snapshotHeaderSize+len(head)+6 > budget {
		return [32]byte{}, errSnapshotDigestBuffer
	}
	frame := make([]byte, snapshotHeaderSize, max(hint, snapshotHeaderSize+len(head)+6))
	frame = append(frame, head...)
	scratch := make([]byte, 0, 512)
	first := true
	e := s.snapRows(c, func(k string, r *snapRow) error {
		scratch = scratch[:0]
		if !first {
			scratch = append(scratch, ',')
		}
		first = false
		scratch = appendCatalogDigestRow(scratch, k, r)
		need := len(frame) + len(scratch) + 6
		if need > budget {
			return errSnapshotDigestBuffer
		}
		if need > cap(frame) {
			grow := make([]byte, len(frame), min(budget, max(need, cap(frame)*2)))
			copy(grow, frame)
			frame = grow
		}
		frame = append(frame, scratch...)
		return nil
	})
	if e != nil {
		return [32]byte{}, e
	}
	frame = append(frame, ']', '}')
	n := len(frame) - snapshotHeaderSize
	if n > maxSnapshotPayload {
		return [32]byte{}, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", n, maxSnapshotPayload)
	}
	catalogDigestHeader(frame, int64(n))
	frame = binary.BigEndian.AppendUint32(frame, crc32.Checksum(frame, castagnoliTable))
	return sha256.Sum256(frame), nil
}
func TestBacklogNativePortableDigestSlabs1743(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, cfg := range []struct {
		count int
		long  bool
	}{{512, false}, {8192, false}, {32768, false}, {512, true}, {4096, true}} {
		bucket := fmt.Sprintf("fixture-%d-%t", cfg.count, cfg.long)
		ok(s.CreateBucket(bucket))
		for i := range cfg.count {
			k := fmt.Sprintf("dir/key-%05d", i)
			if i%31 == 0 {
				k += "<λ-&-\""
			}
			if cfg.long {
				k += strings.Repeat("long/", 160)
			}
			off := (i % 512) * 4096
			_, e = s.PutObject(bucket, k, src[off:off+4096], "application/octet-stream", nil)
			ok(e)
		}
		id := newUUIDv7()
		ok(s.publishSnapshotOf(id, bucket))
		c, e := s.snapCatalogAt(id)
		ok(e)
		if c == nil {
			t.Fatal("catalog")
		}
		_, frame, e := s.readSnapshotFrame(id)
		ok(e)
		want := sha256.Sum256(frame)
		n := len(frame)
		frame = nil
		head, e := catalogDigestHead(c)
		ok(e)
		for _, budget := range []int{64 << 10, 200 << 10, snapshotDigestFrameBudget} {
			got, e := s.catalogPortableDigest(c, budget)
			ok(e)
			if got != want {
				t.Fatal("fallback digest", cfg, budget)
			}
		}
		for trial := range 3 {
			for _, mode := range []int{trial % 2, 1 - trial%2} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var got [32]byte
				if mode == 0 {
					got, e = s.oldCatalogDigestBuffer1743(c, head, snapshotDigestFrameBudget)
				} else {
					got, e = s.catalogDigestBuffer(c, head, snapshotDigestFrameBudget)
				}
				ok(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if got != want {
					t.Fatal("direct digest", cfg, mode)
				}
				t.Logf("slabs1743 count=%d long=%t trial=%d slab=%t bytes=%d elapsed_ns=%d alloc=%d", cfg.count, cfg.long, trial, mode == 1, n, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
