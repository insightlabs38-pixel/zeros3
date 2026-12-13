package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA2485RetainedSnapshotAndHistoryVerdicts(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func() { ma2481OnlyWhole = false; ma2481Observe = nil }()
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.enableSnapshotPages())
	const keys = 8192
	put := func(k string, b []byte) {
		_, e := s.PutObject("b", k, b, "application/octet-stream", nil)
		mustOK(t, e)
	}
	snap := func() {
		rows, e := s.captureSnapshotEntries("b", "")
		mustOK(t, e)
		if len(rows) != keys+8 {
			t.Fatal("wrong snapshot input", len(rows))
		}
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
			CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: rows}))
	}
	for i := range keys {
		k := fmt.Sprintf("small-%04d", i)
		var b []byte
		if i%9 != 0 {
			b = []byte("original-" + k)
		}
		put(k, b)
	}
	for i := range 8 {
		put(fmt.Sprintf("large-%02d", i), b4Body(248500+i, 512<<10))
	}
	snap()
	for pass := range 2 {
		for i := 0; i < keys; i += 8 {
			k := fmt.Sprintf("small-%04d", i)
			put(k, []byte(fmt.Sprintf("modified %d %s", pass, k)))
		}
		put("large-02", b4Body(248520+pass, 512<<10))
		snap()
	}
	var reference []byte
	for rep := range 4 {
		for j := range 3 {
			arm := (rep + j) % 3
			ma2481OnlyWhole = (arm == 2)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			var retained, all int
			ma2481Observe = func(rr *reachabilityResult) { retained, all = len(rr.manifests), len(rr.ReferencedManifests) }
			start := time.Now()
			got, e := s.Verify(true)
			duration := time.Since(start).Nanoseconds()
			ma2481Observe = nil
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			if !got.OK() || got.HistoricalRootCount < 1 || got.SnapshotRootCount < keys*2 {
				t.Fatalf("missing history/snapshot validation: %+v", got)
			}
			if (arm < 2 && retained != all) || (arm == 2 && (retained == 0 || retained >= all)) {
				t.Fatalf("proof count %d of %d", retained, all)
			}
			wire, e := json.Marshal(got)
			mustOK(t, e)
			if reference == nil {
				reference = wire
			} else if !bytes.Equal(reference, wire) {
				t.Fatal("full Verify changed")
			}
			t.Logf("MA2485 row rep=%d mode=%d kept=%d manifests=%d snapshot_roots=%d historical_roots=%d ns=%d bytes=%d", rep, arm, retained, all, got.SnapshotRootCount, got.HistoricalRootCount, duration, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
