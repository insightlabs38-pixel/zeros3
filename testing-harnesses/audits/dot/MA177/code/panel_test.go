package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func lr114Build(t *testing.T, s *Store, mode string, count, rows int) {
	t.Helper()
	const b = "paged"
	if e := s.CreateBucket(b); e != nil {
		t.Fatal(e)
	}
	if _, e := s.PutObject(b, "key-constant", []byte("first immutable body"), "text/plain", nil); e != nil {
		t.Fatal(e)
	}
	for i := range rows - 1 {
		_, _, e := s.CopyObject(CopyObjectRequest{SrcBucket: b, SrcKey: "key-constant", DstBucket: b, DstKey: fmt.Sprintf("copy-%04d", i)})
		if e != nil {
			t.Fatal(e)
		}
	}
	if e := s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	capture := func() []snapshotEntryV1 {
		e, err := s.captureSnapshotEntries(b, "")
		if err != nil || len(e) != rows {
			t.Fatal(err, len(e))
		}
		return e
	}
	first := capture()
	var second []snapshotEntryV1
	if mode == "alternating" {
		if _, e := s.PutObject(b, "key-constant", []byte("second real version"), "text/plain", nil); e != nil {
			t.Fatal(e)
		}
		second = capture()
	}
	for i := range count {
		entries := first
		if mode == "alternating" && i%2 != 0 {
			entries = second
		}
		if mode == "rotate" {
			for _, row := range first {
				if _, e := s.PutObject(b, row.Key, []byte(fmt.Sprintf("real new root %d/%s", i, row.Key)), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
			entries = capture()
		}
		if mode == "drift" {
			if _, e := s.PutObject(b, "key-constant", []byte(fmt.Sprintf("drift %05d", i)), "text/plain", nil); e != nil {
				t.Fatal(e)
			}
			entries = capture()
		}
		e := s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
			SnapshotID: newUUIDv7(), SourceBucket: b, CreatedAt: time.Unix(114000+int64(i), 0).UTC(), Entries: entries})
		if e != nil {
			t.Fatal(e)
		}
	}
}

func TestMA177PagedCatalogPanel(t *testing.T) {
	for _, shape := range []string{"same", "alternating", "drift", "rotate"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			count, rows := 32, 1024
			if shape == "rotate" {
				count, rows = 16, 384
			}
			lr114Build(t, s, shape, count, rows)
			old, e := s.listSnapshots()
			if e != nil || len(old) != count {
				t.Fatal(e, len(old))
			}
			want := make([]snapshotSummary, len(old))
			for i, d := range old {
				want[i] = summarizeSnapshot(d)
			}
			old = nil
			for rep := range 5 {
				for step := range 2 {
					mode := (rep + step) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var got []snapshotSummary
					if mode == 0 {
						desc, e := s.listSnapshots()
						if e != nil {
							t.Fatal(e)
						}
						got = make([]snapshotSummary, 0, count)
						for _, d := range desc {
							got = append(got, summarizeSnapshot(d))
						}
					} else {
						got, e = s.listSnapshotSummaries176()
						if e != nil {
							t.Fatal(e)
						}
					}
					elapsed := time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got, want) {
						t.Fatal("summary changed", mode)
					}
					fmt.Printf("MA177CAT %s %d %d %d %d %d %d\n", shape, count, rows, rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
