package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func tableBytes1000(t *digestTable) int64 {
	if t == nil {
		return 0
	}
	return 32*int64(cap(t.keys)) + 8*int64(cap(t.lens)) + 4*int64(cap(t.slots))
}
func TestBacklogMarkMem1000(t *testing.T) {
	mode := os.Getenv("ZEROS3_1000_MODE")
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1000_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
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
	count, epochs, sz := 512, 1, 128
	if mode == "history" {
		epochs = 4
	}
	if mode == "medium" {
		sz = 64 << 10
	}
	if mode == "long" {
		count = 16
		sz = 8 << 20
	}
	if mode == "paged" {
		count = 4
		sz = 64 << 20
	}
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%05d", i/64, i) }
	body := func(i, ep int) []byte {
		if mode == "long" || mode == "paged" {
			var out []byte
			out = make([]byte, sz)
			off := (i*104857 + ep*7919) % len(raw)
			for j := 0; j < len(out); {
				n := copy(out[j:], raw[off:])
				j += n
				off = 0
			}
			return out
		}
		off := (i*3731 + ep*7919) % (len(raw) - sz)
		return raw[off : off+sz]
	}
	for ep := 0; ep < epochs; ep++ {
		for i := range count {
			b := body(i, ep)
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if mode == "history" && (ep == 0 || ep == 2) {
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
		t.Fatal("fixture deep", e, vr.Issues)
	}
	for i := 0; i < count; i += max(1, count/8) {
		ent, m, e := s.headServed("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, epochs-1)) {
			t.Fatal("original current", i, e)
		}
	}
	// Isolated memory observations in same native store, no imposed limit.
	for trial := 0; trial < 4; trial++ {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		stop := make(chan struct{})
		var wg sync.WaitGroup
		var peak uint64
		samples := 0
		wg.Go(func() {
			t := time.NewTicker(250 * time.Microsecond)
			defer t.Stop()
			sample := [...]metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
			for {
				metrics.Read(sample[:])
				peak = max(peak, sample[0].Value.Uint64())
				samples++
				select {
				case <-stop:
					return
				case <-t.C:
				}
			}
		})
		at := time.Now()
		rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
		wall := time.Since(at)
		close(stop)
		wg.Wait()
		runtime.ReadMemStats(&after)
		if e != nil || !rr.ok() {
			t.Fatal("exact native pass", e, rr.Issues)
		}
		if mode == "paged" && (rr.listNodes == nil || rr.listNodes.len() == 0) {
			t.Fatal("paged list control was not actually paged")
		}
		roots := rr.CurrentRootCount + rr.HistoricalRootCount + rr.SnapshotRootCount
		structural := int64(roots)*int64(unsafe.Sizeof(reachStep{})) + tableBytes1000(rr.tbl) + tableBytes1000(rr.manTbl) + tableBytes1000(rr.listNodes)
		t.Logf("mark1000 mode=%s trial=%d current=%d history=%d snapshots=%d roots=%d manifests=%d chunks=%d listnodes=%d sampled_peak=%d before_heap=%d after_heap=%d samples=%d structural_lower=%d allocated=%d wall_ns=%d", mode, trial, rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, roots, len(rr.ReferencedManifests), rr.tbl.len(), func() int {
			if rr.listNodes == nil {
				return 0
			}
			return rr.listNodes.len()
		}(), peak, before.HeapAlloc, after.HeapAlloc, samples, structural, after.TotalAlloc-before.TotalAlloc, wall.Nanoseconds())
		runtime.KeepAlive(rr)
	}
}
