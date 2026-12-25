package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type sc441 struct {
	name                  string
	keys, versions, bytes int
	snapshot              bool
}

func TestBacklogMarkBudget441(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	src = src[:8<<20]
	cases := []sc441{{"cal-small", 256, 1, 1024, false}, {"cal-many", 1024, 1, 1024, false}, {"cal-chunk-rich", 16, 1, 4 << 20, false}, {"hold-history", 128, 8, 1024, false}, {"hold-many-chunks", 32, 2, 2 << 20, false}, {"hold-snapshot", 256, 2, 4096, true}, {"hold-small", 512, 1, 4096, false}}
	var perRoot, perChunk float64
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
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
			var rows int
			unique := map[string]bool{}
			latest := make([][]byte, c.keys)
			snap := ""
			for v := range c.versions {
				for k := range c.keys {
					off := (k*97123 + v*14107) % (len(src) - c.bytes)
					b := src[off : off+c.bytes]
					// Distinct actual windows; keep exact expected current views.
					key := fmt.Sprintf("root/%05d", k)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					rows += len(ing.chunks)
					for _, r := range ing.chunks {
						unique[r.SHA256] = true
					}
					latest[k] = b
				}
				if c.snapshot && v == 0 {
					ent, e := s.captureSnapshotEntries("b", "root")
					if e != nil || len(ent) != c.keys {
						t.Fatal(e, len(ent))
					}
					d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "root", Entries: ent}
					if e = s.publishSnapshot(d); e != nil {
						t.Fatal(e)
					}
					snap = d.SnapshotID
				}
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
			for rep := range 3 {
				runtime.GC()
				var start, end runtime.MemStats
				runtime.ReadMemStats(&start)
				var high atomic.Uint64
				high.Store(start.HeapAlloc)
				done := make(chan struct{})
				finished := make(chan struct{})
				go func() {
					defer close(finished)
					tick := time.NewTicker(time.Millisecond)
					defer tick.Stop()
					for {
						select {
						case <-done:
							return
						case <-tick.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							for old := high.Load(); m.HeapAlloc > old; old = high.Load() {
								if high.CompareAndSwap(old, m.HeapAlloc) {
									break
								}
							}
						}
					}
				}()
				at := time.Now()
				rr, e := s.computeReachability(false)
				elapsed := time.Since(at)
				close(done)
				<-finished
				runtime.ReadMemStats(&end)
				if e != nil || !rr.JournalOK || !rr.issueTracker.ok() {
					t.Fatal(e, rr.Issues)
				}
				peak := max(end.HeapAlloc, high.Load()) - min(max(end.HeapAlloc, high.Load()), start.HeapAlloc)
				rootCount := rr.CurrentRootCount + rr.HistoricalRootCount + rr.SnapshotRootCount
				predicted := uint64(0)
				if i >= 3 {
					predicted = uint64(perRoot*float64(rootCount) + perChunk*float64(rows))
				}
				if i < 2 {
					perRoot = max(perRoot, float64(peak)/float64(rootCount))
				}
				if i == 2 {
					perChunk = max(perChunk, float64(peak)/float64(rows))
				}
				t.Logf("family=%s rep=%d current=%d history=%d snapshot=%d manifest_checked=%d chunks_checked=%d actual_ingest_rows=%d unique_ingest_chunks=%d heap_before=%d sampled_peak_extra=%d allocated=%d elapsed=%s calibrated_root_only=%.0f model_with_rows=%d", c.name, rep, rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, rr.ManifestsChecked, rr.ChunksChecked, rows, len(unique), start.HeapAlloc, peak, end.TotalAlloc-start.TotalAlloc, elapsed, perRoot*float64(rootCount), predicted)
				runtime.KeepAlive(rr)
			}
			for k, b := range latest {
				o441Check(t, s, fmt.Sprintf("root/%05d", k), b)
			}
			if snap != "" {
				sf, e := s.SnapshotOpenFile(snap, "root/00000")
				if e != nil {
					t.Fatal(e)
				}
				p := make([]byte, c.bytes)
				n, e := sf.ReadAt(p, 0)
				if e != nil || n != len(p) || !bytes.Equal(p, src[:c.bytes]) {
					t.Fatal("snapshot exact", n, e)
				}
			}
			o441Deep(t, s)
		})
	}
}
