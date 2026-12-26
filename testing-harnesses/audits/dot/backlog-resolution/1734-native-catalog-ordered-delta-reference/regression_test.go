package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func fileBytes1734(root string) (int64, error) {
	var n int64
	e := filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			x, e := d.Info()
			if e != nil {
				return e
			}
			if x.Mode().IsRegular() {
				n += x.Size()
			}
		}
		return nil
	})
	return n, e
}
func catalogDelta1734(s *Store, base *snapCatalog, d snapshotDescriptorV1) (*snapCatalog, int, error) {
	var rows []ftRow
	var buf []byte
	i := 0
	add := func(e *snapshotEntryV1) error {
		sum, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil {
			return err
		}
		row, ok := snapRowOf(&buf, e.Key, e.ManifestUUID, sum, e.Size, e.ETag, e.ContentType)
		if !ok {
			return fmt.Errorf("catalog row")
		}
		rows = append(rows, row)
		return nil
	}
	err := s.snapRows(base, func(k string, r *snapRow) error {
		for i < len(d.Entries) && d.Entries[i].Key < k {
			if e := add(&d.Entries[i]); e != nil {
				return e
			}
			i++
		}
		if i >= len(d.Entries) || d.Entries[i].Key > k {
			rows = append(rows, ftRow{key: k})
			return nil
		}
		e := &d.Entries[i]
		i++
		id, ok := nsParseUUID(e.ManifestUUID)
		sha, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil || !ok {
			return fmt.Errorf("descriptor row")
		}
		if r.man == id && r.sha == sha && r.size == e.Size && r.etag == e.ETag && r.ctype == e.ContentType {
			return nil
		}
		return add(e)
	})
	if err != nil {
		return nil, 0, err
	}
	for i < len(d.Entries) {
		if err = add(&d.Entries[i]); err != nil {
			return nil, 0, err
		}
		i++
	}
	n := len(rows)
	c, e := s.snapCommit(d, base, rows)
	return c, n, e
}
func TestBacklogNativeCatalogOrderedDelta1734(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, count := range []int{512, 8192} {
		for _, mode := range []string{"full", "delta"} {
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			s.writeSnapCatalogs = true
			ok(s.CreateBucket("fixture"))
			key := func(i int) string { return fmt.Sprintf("dir/key-%05d", i) }
			for i := range count {
				off := (i % 512) * 4096
				_, e = s.PutObject("fixture", key(i), src[off:off+4096], "", nil)
				ok(e)
			}
			baseID := newUUIDv7()
			ok(s.publishSnapshotOf(baseID, "fixture"))
			base, e := s.snapCatalogAt(baseID)
			ok(e)
			if base == nil {
				t.Fatal("catalog")
			}
			for i := range 16 {
				k := i * (count / 16)
				off := (512 + i) * 4096
				_, e = s.PutObject("fixture", key(k), src[off:off+4096], "", nil)
				ok(e)
			}
			for i := range 4 {
				ok(s.DeleteObject("fixture", key(i*(count/4)+1)))
				_, e = s.PutObject("fixture", key(count+i), src[(544+i)*4096:(545+i)*4096], "", nil)
				ok(e)
			}
			entries, e := s.captureSnapshotEntries("fixture", "")
			ok(e)
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC().Round(0), SourceBucket: "fixture", Entries: entries}
			frame, e := encodeSnapshotDescriptor(d)
			ok(e)
			s.sealSegments()
			before, e := fileBytes1734(root)
			ok(e)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var c *snapCatalog
			changed := len(entries)
			if mode == "full" {
				_, c, e = s.snapshotForm(d, frame)
			} else {
				c, changed, e = catalogDelta1734(s, base, d)
			}
			ok(e)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if c == nil {
				t.Fatal("catalog build")
			}
			if mode == "delta" && changed != 24 {
				t.Fatal("exact delta rows", changed)
			}
			ok(s.publishImportedSnapshot(d.SnapshotID, c.raw))
			s.sealSegments()
			after, e := fileBytes1734(root)
			ok(e)
			_, got, e := s.readSnapshotFrame(d.SnapshotID)
			ok(e)
			if !bytes.Equal(got, frame) {
				t.Fatal("portable frame")
			}
			for i := range 16 {
				k := i * (count / 16)
				f, e := s.SnapshotOpenFile(d.SnapshotID, key(k))
				ok(e)
				p := make([]byte, 4096)
				n, e := f.ReadAt(p, 0)
				off := (512 + i) * 4096
				if n != len(p) || e != nil || !bytes.Equal(p, src[off:off+4096]) {
					t.Fatal("changed body")
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
			t.Logf("catalog1734 count=%d mode=%s changed=%d elapsed_ns=%d alloc=%d raw_file_delta=%d descriptor=%d root=%x", count, mode, changed, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, after-before, len(frame), c.tree.sum)
			ok(s.Close())
		}
	}
}
