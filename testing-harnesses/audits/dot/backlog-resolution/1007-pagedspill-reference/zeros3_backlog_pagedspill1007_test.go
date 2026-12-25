package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Healthy ordinary current/history/snapshot reference only, not a GC producer.
// Reuse exact verified root loader, decoder and native node traversal. No
// persistent index, no change to existing root or chunk verification.
func pagedSpill1007(s *Store, sink *sink1005) (int, int, int, error) {
	seen := map[string][32]byte{}
	nodes := 0
	refs := 0
	paged := 0
	h := &packHandles{}
	defer h.close()
	emit := func(sum [32]byte, n int64) error { refs++; return sink.add(rec1005{sum, n}) }
	add := func(uuid string, sum [32]byte) error {
		if old, ok := seen[uuid]; ok {
			if old != sum {
				return fmt.Errorf("root mismatch")
			}
			return nil
		}
		data, proven, e := s.loadManifestBytesV(uuid, sum, h)
		if e != nil {
			return e
		}
		if !proven && sha256.Sum256(data) != sum {
			return fmt.Errorf("root digest mismatch")
		}
		if !isPagedManifest(data) {
			m, e := s.readVerifiedManifestH(uuid, sum, h, true)
			if e != nil {
				return e
			}
			for _, r := range m.Chunks {
				d, e := decodeHexSHA256(r.SHA256)
				if e != nil {
					return e
				}
				if e = emit(d, r.Length); e != nil {
					return e
				}
			}
		} else {
			m, tail, e := decodePagedManifest(data, false, false, nil)
			if e != nil {
				return e
			}
			paged++
			var first error
			rows := func(b []byte) {
				if first != nil {
					return
				}
				listRowsEach(b, func(d [32]byte, n int64) bool { first = emit(d, n); return first == nil })
			}
			l := &m.pages.list
			e = listWalk(l, 0, 0, l.bytes, s.listNodeStored(h), func(r *listRef, _ []byte, b []byte, _ int64, err error) {
				if first != nil {
					return
				}
				if err != nil {
					first = err
					return
				}
				nodes++
				first = emit(r.sum, int64(r.n))
				if first == nil && r.level == 0 {
					rows(b)
				}
			})
			if e != nil {
				return e
			}
			if first != nil {
				return first
			}
			rows(tail)
			if first != nil {
				return first
			}
		}
		seen[uuid] = sum
		return nil
	}
	e := s.nsEachRoot(nil, func(_ bool, _, uuid []byte, sha [32]byte) error { return add(string(uuid), sha) })
	if e != nil {
		return paged, nodes, refs, e
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) != 0 {
		return paged, nodes, refs, fmt.Errorf("snapshot scan: %v", issues)
	}
	for _, sn := range snaps {
		for _, r := range sn.Entries {
			sum, e := decodeHexSHA256(r.ManifestSHA256)
			if e != nil {
				return paged, nodes, refs, e
			}
			if e = add(r.ManifestUUID, sum); e != nil {
				return paged, nodes, refs, e
			}
		}
	}
	return paged, nodes, refs, nil
}

func TestBacklogPagedSpill1007(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1007_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for ep := 0; ep < 2; ep++ {
		for i := 0; i < 20; i++ {
			if ep == 1 && i%3 != 0 {
				continue
			}
			sz := 16 << 10
			if i < 4 {
				sz = 64 << 20
			}
			b := make([]byte, sz)
			off := (i*104857 + ep*7919) % len(raw)
			for j := 0; j < sz; {
				j += copy(b[j:], raw[off:])
				off = 0
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(sz), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", fmt.Sprintf("key/%03d", i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if ep == 0 {
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("original deep", e, vr.Issues)
	}
	for _, capn := range []int{64, 256, 1024} {
		for trial := 0; trial < 3; trial++ {
			scratch := t.TempDir()
			sink := &sink1005{dir: scratch, buf: make([]rec1005, 0, capn)}
			var a, b, c, d runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			at := time.Now()
			paged, nodes, refs, e := pagedSpill1007(s, sink)
			if e != nil {
				t.Fatal(e)
			}
			r, passes, e := sink.finish()
			if e != nil {
				t.Fatal(e)
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&b)
			runtime.GC()
			runtime.ReadMemStats(&c)
			at = time.Now()
			rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
			baseline := time.Since(at)
			runtime.ReadMemStats(&d)
			if e != nil || !rr.ok() || rr.tbl.len() != r.n || rr.listNodes == nil || rr.listNodes.len() == 0 || paged == 0 {
				t.Fatal("native geometry", e, rr.Issues, r.n, paged, nodes)
			}
			rd, e := open1005(r)
			if e != nil {
				t.Fatal(e)
			}
			count := 0
			for {
				x, ok, e := rd.next()
				if e != nil {
					t.Fatal(e)
				}
				if !ok {
					break
				}
				pos := rr.tbl.find(x.sum)
				if pos < 0 || rr.tbl.lens[pos] != x.n {
					t.Fatal("native exact digest/length", count)
				}
				count++
			}
			rd.f.Close()
			if count != rr.tbl.len() {
				t.Fatal("count")
			}
			t.Logf("pagedspill1007 cap=%d trial=%d paged=%d visited_nodes=%d native_nodes=%d refs=%d unique=%d passes=%d written=%d direct_alloc=%d native_alloc=%d direct_ns=%d native_ns=%d sha=%x", capn, trial, paged, nodes, rr.listNodes.len(), refs, count, passes, sink.written, b.TotalAlloc-a.TotalAlloc, d.TotalAlloc-c.TotalAlloc, wall.Nanoseconds(), baseline.Nanoseconds(), r.sum)
			if e = os.RemoveAll(scratch); e != nil {
				t.Fatal(e)
			}
		}
	}
}
