package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func cache442Census(t *testing.T, s *Store, stage string, base uint64) {
	t.Helper()
	m, ch, w, p := s.mcache.stats(), s.ccache.stats(), s.WindowCacheStats(), s.xdprogs.stats()
	var nsBytes, nsBudget, listBytes, listBudget int64
	if c := s.ns.cache; c != nil {
		for i := range c.shards {
			sh := &c.shards[i]
			sh.mu.Lock()
			nsBytes += sh.bytes
			sh.mu.Unlock()
		}
		nsBudget = c.limit * int64(len(c.shards))
	}
	for i := range s.lists {
		sh := &s.lists[i]
		sh.mu.RLock()
		listBytes += sh.bytes
		listBudget += sh.cap
		sh.mu.RUnlock()
	}
	s.auth.cacheMu.Lock()
	authBytes, authBudget := s.auth.cacheBytes, s.auth.cacheBudget
	s.auth.cacheMu.Unlock()
	s.snapMemoMu.Lock()
	snapBytes, snapPages := s.snapRootBytes, s.snapMemoPages
	s.snapMemoMu.Unlock()
	s.prices.mu.Lock()
	priceRows := len(s.prices.cur) + len(s.prices.old)
	s.prices.mu.Unlock()
	s.sniffs.mu.Lock()
	sniffRows := len(s.sniffs.cur) + len(s.sniffs.old)
	s.sniffs.mu.Unlock()
	s.appendStates.mu.Lock()
	appendRows := len(s.appendStates.idx)
	var appendDigest int
	for _, el := range s.appendStates.idx {
		v := el.Value.(*appendState)
		appendDigest += cap(v.sha) + cap(v.md5)
	}
	s.appendStates.mu.Unlock()
	charged := m.Bytes + ch.Bytes + w.Bytes + p.Bytes + nsBytes + listBytes + authBytes
	runtime.GC()
	var mm runtime.MemStats
	runtime.ReadMemStats(&mm)
	t.Logf("stage=%s manifest=%d/%d chunk=%d/%d window=%d/%d program=%d/%d namespace=%d/%d list=%d/%d auth=%d/%d charge_total=%d charge_budget=%d snap_root_estimate=%d snap_pages=%d price_rows=%d sniff_rows=%d append_rows=%d append_digest_lower=%d live_heap=%d relative_heap=%d manifest_hits=%d chunk_hits=%d window_hits=%d span_hits=%d program_hits=%d", stage, m.Bytes, m.Budget, ch.Bytes, ch.Budget, w.Bytes, w.Budget, p.Bytes, p.Budget, nsBytes, nsBudget, listBytes, listBudget, authBytes, authBudget, charged, m.Budget+ch.Budget+w.Budget+p.Budget+nsBudget+listBudget+authBudget, snapBytes, snapPages, priceRows, sniffRows, appendRows, appendDigest, mm.HeapAlloc, int64(mm.HeapAlloc)-int64(base), m.Hits, ch.Hits, w.Hits, w.SpanHits, p.Hits)
}
func TestBacklogCacheCensus442(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}
	var data [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, budget := range []string{"2", "16", "64"} {
		t.Run(budget, func(t *testing.T) {
			for _, k := range []string{"ZEROS3_CHUNK_CACHE_MIB", "ZEROS3_MANIFEST_CACHE_MIB", "ZEROS3_WINDOW_CACHE_MIB", "ZEROS3_XD_PROG_CACHE_MIB", "ZEROS3_NS_PAGE_CACHE_MIB"} {
				t.Setenv(k, budget)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			for i, b := range data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%02d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			ent, e := s.captureSnapshotEntries("b", "v")
			if e != nil {
				t.Fatal(e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "v", Entries: ent}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true})
			if e != nil || r.Failed != 0 {
				t.Fatal(e, r.Failed)
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			base := m.HeapAlloc
			cache442Census(t, s, "reopen", base)
			for _, stage := range []string{"cold", "hot", "shift", "whole", "snapshot"} {
				var elapsed []time.Duration
				for i := range 192 {
					idx := i % len(data)
					b := data[idx]
					off := int64((i*97123 + 17) % (len(b) - 4096))
					n := int64(4096)
					if stage == "hot" {
						off = int64((i%12)*4096 + 17)
					}
					if stage == "shift" {
						off = int64((i%12)*4096 + 2<<20)
					}
					if stage == "whole" {
						if i >= 12 {
							break
						}
						off, n = 0, int64(len(b))
					}
					key := fmt.Sprintf("v/%02d", idx)
					at := time.Now()
					if stage == "snapshot" {
						sf, e := s.SnapshotOpenFile(d.SnapshotID, key)
						if e != nil {
							t.Fatal(e)
						}
						p := make([]byte, n)
						nn, e := sf.ReadAt(p, off)
						if e != nil || int64(nn) != n || !bytes.Equal(p, b[off:off+n]) {
							t.Fatal("snapshot", nn, e)
						}
					} else {
						_, m, e := s.headServed("b", key)
						if e != nil {
							t.Fatal(e)
						}
						p, e := s.readServedRange(m, off, off+n)
						if e != nil || !bytes.Equal(p, b[off:off+n]) {
							t.Fatal("native exact", e)
						}
					}
					elapsed = append(elapsed, time.Since(at))
				}
				slices.Sort(elapsed)
				t.Logf("stage=%s budget=%s n=%d p50=%s p95=%s", stage, budget, len(elapsed), elapsed[len(elapsed)/2], elapsed[len(elapsed)*95/100])
				cache442Census(t, s, stage, base)
			}
			o442Deep(t, s)
		})
	}
}
