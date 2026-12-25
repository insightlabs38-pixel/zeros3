package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type bm424 struct {
	mu           sync.Mutex
	m            map[[32]byte]bundleCodedChunk
	used, cap    int64
	hits, misses int
}

func (s *Store) codeBundleChunk424(m *bm424, c bundleChunkDesc, comp *packCompressor, h *packHandles, buf []byte) (bundleCodedChunk, error) {
	defer s.beginRead()()
	data, _, e := s.casReadOrVirtualH(c.sha, h)
	if e != nil {
		return bundleCodedChunk{}, e
	}
	if len(data) != int(c.length) || sha256.Sum256(data) != c.sha {
		return bundleCodedChunk{}, fmt.Errorf("reference exact verified logical chunk")
	}
	m.mu.Lock()
	old, ok := m.m[c.sha]
	if ok {
		m.hits++
		m.mu.Unlock()
		return bundleCodedChunk{payload: append(buf[:0], old.payload...), codec: old.codec}, nil
	}
	m.misses++
	m.mu.Unlock()
	p, codec := comp.encode(data)
	m.mu.Lock()
	if _, seen := m.m[c.sha]; !seen && int64(len(p))+64 <= m.cap-m.used {
		m.m[c.sha] = bundleCodedChunk{payload: bytes.Clone(p), codec: codec}
		m.used += int64(len(p)) + 64
	}
	m.mu.Unlock()
	return bundleCodedChunk{payload: append(buf[:0], p...), codec: codec}, nil
}
func TestBacklogBundleMemo424(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, family := range []string{"Go", "ELF"} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		var snaps []string
		for i, id := range ids {
			path := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
			if family == "ELF" {
				if i == 2 {
					continue
				}
				path = filepath.Join(root, "exe71", id, "zeros3")
			}
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			b = b[:min(len(b), 8<<20)]
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
			if e == nil {
				_, e = s.commitIngested("b", "object", ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(desc); e != nil {
				t.Fatal(e)
			}
			snaps = append(snaps, desc.SnapshotID)
		}
		if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
			t.Fatal(e)
		}
		for _, cap := range []int64{2 << 20, 16 << 20} {
			for rep := range 2 {
				m := &bm424{m: map[[32]byte]bundleCodedChunk{}, cap: cap}
				for i, id := range snaps {
					var a, b bytes.Buffer
					var wa, wb time.Duration
					var ax, bx uint64
					for j := range 2 {
						memo := (rep+j)%2 == 1
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						at := time.Now()
						if memo {
							_, e = s.exportBundle424(m, id, &b, true, 2)
							wb = time.Since(at)
							runtime.ReadMemStats(&y)
							bx = y.TotalAlloc - x.TotalAlloc
						} else {
							_, e = s.exportBundle(id, &a, true, 2)
							wa = time.Since(at)
							runtime.ReadMemStats(&y)
							ax = y.TotalAlloc - x.TotalAlloc
						}
						if e != nil {
							t.Fatal(e)
						}
					}
					if !bytes.Equal(a.Bytes(), b.Bytes()) {
						t.Fatal("existing native deterministic bundle bytes", family, i, cap)
					}
					dst, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					if _, e = dst.importBundle(bytes.NewReader(b.Bytes())); e != nil {
						t.Fatal(e)
					}
					if v, e := dst.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					dst.Close()
					t.Logf("family=%s cap=%d rep=%d snapshot=%d bundle_bytes=%d stock_wall=%s memo_wall=%s stock_alloc=%d memo_alloc=%d cumulative_hits=%d cumulative_misses=%d retained=%d exact=true", family, cap, rep, i, len(b.Bytes()), wa, wb, ax, bx, m.hits, m.misses, m.used)
				}
			}
		}
		s.Close()
	}
}
