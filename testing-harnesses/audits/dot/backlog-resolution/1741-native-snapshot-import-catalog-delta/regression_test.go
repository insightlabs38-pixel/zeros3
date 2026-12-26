package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeSnapshotImportDelta1741(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	const count = 8192
	ok(s.CreateBucket("fixture"))
	key := func(i int) string { return fmt.Sprintf("dir/key-%05d", i) }
	for i := range count {
		off := (i % 512) * 4096
		_, e = s.PutObject("fixture", key(i), src[off:off+4096], "", nil)
		ok(e)
	}
	baseID := newUUIDv7()
	ok(s.publishSnapshotOf(baseID, "fixture"))
	since, e := s.SnapshotOpenView(baseID)
	ok(e)
	defer since.Close()
	old, oldFrame, e := s.readSnapshotFrame(baseID)
	ok(e)
	for i := range 16 {
		k := i * 512
		off := (512 + i) * 4096
		_, e = s.PutObject("fixture", key(k), src[off:off+4096], "", nil)
		ok(e)
	}
	for i := range 4 {
		ok(s.DeleteObject("fixture", key(i*2048+1)))
		_, e = s.PutObject("fixture", key(count+i), src[(544+i)*4096:(545+i)*4096], "", nil)
		ok(e)
	}
	entries, e := s.captureSnapshotEntries("fixture", "")
	ok(e)
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC().Round(0), SourceBucket: "fixture", Entries: entries}
	frame, e := encodeSnapshotDescriptor(d)
	ok(e)
	rows, yes := snapshotImportDeltaRows(old, d)
	if !yes || len(rows) != 24 {
		t.Fatal("sparse", yes, len(rows))
	}
	diff, e := encodeSnapDiff(&old, &d, oldFrame, frame)
	ok(e)
	next, wireFrame, e := decodeSnapDiff(diff, &old, oldFrame)
	ok(e)
	if !bytes.Equal(frame, wireFrame) {
		t.Fatal("native diff frame")
	}
	// Native differential import path with actual pinned catalog base and exact
	// verified live manifests. All selected bodies are native, not synthetic.
	res, e := s.snapshotImport(next, wireFrame, since)
	ok(e)
	if res.Status != "imported" {
		t.Fatal(res)
	}
	cat, e := s.snapCatalogAt(d.SnapshotID)
	ok(e)
	if cat == nil {
		t.Fatal("catalog")
	}
	_, got, e := s.readSnapshotFrame(d.SnapshotID)
	ok(e)
	if !bytes.Equal(frame, got) {
		t.Fatal("portable frame")
	}
	for i := range 16 {
		k := i * 512
		off := (512 + i) * 4096
		f, e := s.SnapshotOpenFile(d.SnapshotID, key(k))
		ok(e)
		b := make([]byte, 4096)
		n, e := f.ReadAt(b, 0)
		if n != len(b) || e != nil || !bytes.Equal(b, src[off:off+4096]) {
			t.Fatal("changed body", i)
		}
	}
	again, e := s.snapshotImport(next, wireFrame, since)
	ok(e)
	if again.Status != "present" {
		t.Fatal("repeat", again)
	}
	// Dense changed descriptor rejects delta selection before any catalog writes.
	dense := d
	dense.Entries = append([]snapshotEntryV1(nil), d.Entries...)
	for i := range 1024 {
		dense.Entries[i].ManifestUUID = d.Entries[4096].ManifestUUID
		dense.Entries[i].ManifestSHA256 = d.Entries[4096].ManifestSHA256
	}
	if _, ok := snapshotImportDeltaRows(old, dense); ok {
		t.Fatal("dense selected")
	}
	small := d
	small.Entries = small.Entries[:512]
	if _, ok := snapshotImportDeltaRows(old, small); ok {
		t.Fatal("small selected")
	}
	// Warm native form construction comparison: identical source bytes and
	// portable hash, previously published CAS nodes present in both arms.
	for _, mode := range []string{"full", "delta"} {
		for i := range 3 {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var c *snapCatalog
			if mode == "full" {
				_, c, e = s.snapshotForm(d, frame)
			} else {
				_, c, e = s.snapshotImportForm(d, frame, since)
			}
			ok(e)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if c == nil {
				t.Fatal("form")
			}
			desc, e := s.snapDescriptor(c)
			ok(e)
			got, e := encodeSnapshotDescriptor(desc)
			ok(e)
			if !bytes.Equal(got, frame) {
				t.Fatal("warm form")
			}
			t.Logf("delta1741 mode=%s sample=%d entries=%d changed=%d elapsed_ns=%d alloc=%d", mode, i, count, len(rows), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
