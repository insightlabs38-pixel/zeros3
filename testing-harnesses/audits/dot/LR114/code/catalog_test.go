package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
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

func TestLR114PagedCatalogReuse(t *testing.T) {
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
			files, e := os.ReadDir(filepath.Join(s.root, "snapshots"))
			if e != nil || len(files) != count {
				t.Fatal(e, len(files))
			}
			for rep := range 5 {
				for step := range 6 {
					mode := (rep + step) % 6
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var got []snapshotSummary
					var c lr114Cache
					if mode == 0 {
						got, e = s.listSnapshotSummaries176()
						if e != nil {
							t.Fatal(e)
						}
					} else {
						got = make([]snapshotSummary, 0, count)
						s.snapshotMu.RLock()
						func() {
							defer s.snapshotMu.RUnlock()
							for _, file := range files {
								raw, e := readBoundedFile(filepath.Join(s.root, "snapshots", file.Name()), maxSnapshotPayload+snapshotHeaderSize+4)
								if e != nil {
									t.Fatal(e)
								}
								if mode == 5 {
									summary, e := lr114LeafSummary(s, raw, &c)
									if e != nil || summary.SnapshotID != strings.TrimSuffix(file.Name(), ".snap") {
										t.Fatal(e, summary)
									}
									got = append(got, summary)
									continue
								}
								d, e := lr114Decode(s, raw, &c, mode)
								if e != nil || d.SnapshotID != strings.TrimSuffix(file.Name(), ".snap") {
									t.Fatal(e, d.SnapshotID)
								}
								got = append(got, summarizeSnapshot(d))
							}
						}()
					}
					elapsed := time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got, want) {
						t.Fatal("summary changed", mode)
					}
					fmt.Printf("LR114CAT %s %d %d %d %d %d %d %d %d %d %d %d\n", shape, count, rows, rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc, c.reads, c.rootHits, c.pageHits, c.keptRoot, c.keptPage+c.keptFragments)
				}
			}
		})
	}
}

func TestLR114NoCachedPageBypass(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	lr114Build(t, s, "same", 2, 160)
	descs, e := s.listSnapshots()
	if e != nil || len(descs) != 2 {
		t.Fatal(e, len(descs))
	}
	raw, e := os.ReadFile(s.snapshotPath(descs[0].SnapshotID))
	if e != nil {
		t.Fatal(e)
	}
	index, e := decodeSnapshotPageIndex(raw)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(index.root[:]))
	root, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var pages [][32]byte
	if _, _, e = s.decodeStoredSnapshot(raw, func(sha [32]byte) { pages = append(pages, sha) }); e != nil || len(pages) < 2 {
		t.Fatal(e, len(pages))
	}
	leafPath := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(pages[len(pages)-1][:]))
	leaf, e := os.ReadFile(leafPath)
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []int{2, 3, 4, 5} {
		var c lr114Cache
		probe := func(b []byte) error {
			if mode == 5 {
				_, err := lr114LeafSummary(s, b, &c)
				return err
			}
			_, err := lr114Decode(s, b, &c, mode)
			return err
		}
		if e = probe(raw); e != nil {
			t.Fatal(e)
		}
		if mode < 4 && len(c.roots) != 1 || mode >= 4 && len(c.pages) == 0 {
			t.Fatal("expected reusable proof")
		}
		changed := bytes.Clone(root)
		changed[0] ^= 1
		if e = os.WriteFile(path, changed, 0600); e != nil {
			t.Fatal(e)
		}
		_, oldErr := lr114Decode(s, raw, &lr114Cache{}, 1)
		gotErr := probe(raw)
		if oldErr == nil || !errors.Is(gotErr, errSnapshotCorrupt) || oldErr.Error() != gotErr.Error() {
			t.Fatal("cached path hid a damaged page", mode, oldErr, gotErr)
		}
		if e = os.Remove(path); e != nil {
			t.Fatal(e)
		}
		if e = probe(raw); !errors.Is(e, errSnapshotCorrupt) {
			t.Fatal("missing page hidden by cache", mode, e)
		}
		if e = os.WriteFile(path, root, 0600); e != nil {
			t.Fatal(e)
		}
		changed = bytes.Clone(leaf)
		changed[0] ^= 2
		if e = os.WriteFile(leafPath, changed, 0600); e != nil {
			t.Fatal(e)
		}
		if e = probe(raw); !errors.Is(e, errSnapshotCorrupt) {
			t.Fatal("leaf failure hidden", mode, e)
		}
		if e = os.WriteFile(leafPath, leaf, 0600); e != nil {
			t.Fatal(e)
		}
		bad := index
		bad.legacy[0] ^= 4
		if e = probe(encodeSnapshotPageIndex(bad)); !errors.Is(e, errSnapshotCorrupt) {
			t.Fatal("bad portable hash accepted after page match", mode, e)
		}
	}
}
