package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func lr113Catalog(t *testing.T, s *Store, layout string, ns, rows int) {
	t.Helper()
	const bucket = "catalog"
	if e := s.CreateBucket(bucket); e != nil {
		t.Fatal(e)
	}
	if _, e := s.PutObject(bucket, "origin", []byte("ordinary authenticated fixture source"), "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	for i := range rows - 1 {
		_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: bucket, SrcKey: "origin", DstBucket: bucket, DstKey: fmt.Sprintf("obj-%05d", i)})
		if e != nil {
			t.Fatal(e)
		}
	}
	if layout != "flat" {
		if e := s.enableSnapshotPages(); e != nil {
			t.Fatal(e)
		}
	}
	entries, e := s.captureSnapshotEntries(bucket, "")
	if e != nil || len(entries) != rows {
		t.Fatal(e, len(entries))
	}
	for i := range ns {
		s.writeSnapshotPages = layout == "paged" || layout == "mixed" && i%2 == 0
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
			SourceBucket: bucket, CreatedAt: time.Unix(113000+int64(i), 0).UTC(), Entries: entries}); e != nil {
			t.Fatal(e)
		}
	}
}
func lr113Summaries(valid []snapshotDescriptorV1) []snapshotSummary {
	s := make([]snapshotSummary, len(valid))
	for i, d := range valid {
		s[i] = summarizeSnapshot(d)
	}
	return s
}
func TestLR113SnapshotCatalog(t *testing.T) {
	for _, layout := range []string{"flat", "paged", "mixed"} {
		for _, shape := range []struct{ count, rows int }{{8, 128}, {40, 1024}} {
			t.Run(fmt.Sprintf("%s-%d", layout, shape.count), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				lr113Catalog(t, s, layout, shape.count, shape.rows)
				valid, issues := s.scanSnapshots()
				if len(issues) > 0 || len(valid) != shape.count {
					t.Fatal(len(valid), issues)
				}
				truth := lr113Summaries(valid)
				valid = nil
				pages := map[[32]byte]bool{}
				visits := 0
				_, issue := s.scanSnapshotsVisitor113(func(x [32]byte) { pages[x] = true; visits++ }, func(snapshotDescriptorV1) {})
				if len(issue) != 0 || layout == "flat" && visits != 0 || layout != "flat" && visits == 0 {
					t.Fatal(visits, issue)
				}
				fmt.Printf("LR113SHAPE %s %d %d %d %d\n", layout, shape.count, shape.rows, visits, len(pages))
				for rep := range 6 {
					for off := range 5 {
						mode := (rep + off) % 5
						runtime.GC()
						var a, b, c runtime.MemStats
						runtime.ReadMemStats(&a)
						now := time.Now()
						var summary []snapshotSummary
						var pinned []snapshotDescriptorV1
						if mode == 0 {
							var e error
							pinned, e = s.listSnapshots()
							if e != nil {
								t.Fatal(e)
							}
							summary = lr113Summaries(pinned)
						} else {
							s.snapshotMu.RLock()
							_, iss := s.scanSnapshotsWork113(nil, func(d snapshotDescriptorV1) { summary = append(summary, summarizeSnapshot(d)) }, mode >= 2, mode >= 3, mode == 4)
							s.snapshotMu.RUnlock()
							if len(iss) > 0 {
								t.Fatal(iss)
							}
						}
						duration := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&b)
						runtime.GC()
						runtime.ReadMemStats(&c)
						runtime.KeepAlive(pinned)
						runtime.KeepAlive(summary)
						if !reflect.DeepEqual(summary, truth) {
							t.Fatal("catalog summary changed", mode)
						}
						fmt.Printf("LR113MEM %s %d %d %d %d %d %d %d\n", layout, shape.count, shape.rows, rep, mode, duration, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc))
					}
				}
				if e = os.WriteFile(filepath.Join(s.root, "snapshots", "unexpected-fixture"), []byte("unexpected"), 0600); e != nil {
					t.Fatal(e)
				}
				if _, e = s.listSnapshots(); e == nil {
					t.Fatal("baseline did not refuse unexpected catalog entry")
				}
				var collected []snapshotSummary
				_, is := s.scanSnapshotsVisitor113(nil, func(d snapshotDescriptorV1) { collected = append(collected, summarizeSnapshot(d)) })
				if len(is) != 1 || len(collected) != shape.count {
					t.Fatal(is, len(collected))
				}
			})
		}
	}
}
