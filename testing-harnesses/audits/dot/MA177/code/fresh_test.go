package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMA177RecertifiesPhysicalPages(t *testing.T) {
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

	var c snapshotPageCache177
	probe := func(b []byte) error { _, err := snapshotPagedSummary177(s, b, &c); return err }
	if e = probe(raw); e != nil {
		t.Fatal(e)
	}
	if len(c.pages) < 2 || len(c.fragments) == 0 || c.keptPage > 2<<20 || c.keptFragments > 2<<20 {
		t.Fatal("cache not populated or out of bounds", len(c.pages), len(c.fragments))
	}
	changed := bytes.Clone(root)
	changed[0] ^= 1
	if e = os.WriteFile(path, changed, 0600); e != nil {
		t.Fatal(e)
	}
	_, _, oldErr := s.decodeStoredSnapshot(raw, nil)
	gotErr := probe(raw)
	if oldErr == nil || !errors.Is(gotErr, errSnapshotCorrupt) || oldErr.Error() != gotErr.Error() {
		t.Fatal("cached path hid a damaged page", oldErr, gotErr)
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if e = probe(raw); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("missing page hidden by cache", e)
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
		t.Fatal("leaf failure hidden", e)
	}
	if e = os.WriteFile(leafPath, leaf, 0600); e != nil {
		t.Fatal(e)
	}
	bad := index
	bad.legacy[0] ^= 4
	if e = probe(encodeSnapshotPageIndex(bad)); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("bad portable hash accepted after page match", e)
	}
}

func TestMA177PortableEmptyAndEscapedRows(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("paged"); e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), SourceBucket: "paged"}
	for _, entries := range [][]snapshotEntryV1{nil, {}} {
		d.Entries = entries
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		checkMA177Portable(t, s, d.SnapshotID)
		d.SnapshotID = newUUIDv7()
	}
	if _, e = s.PutObject("paged", "quoted-\u2028-<>&-\"", []byte("body"), "text/x-<>&", nil); e != nil {
		t.Fatal(e)
	}
	d.Entries, e = s.captureSnapshotEntries("paged", "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	checkMA177Portable(t, s, d.SnapshotID)
}
func checkMA177Portable(t *testing.T, s *Store, id string) {
	t.Helper()
	raw, e := os.ReadFile(s.snapshotPath(id))
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
		t.Fatal("not paged")
	}
	d, _, e := s.decodeStoredSnapshot(raw, nil)
	if e != nil {
		t.Fatal(e)
	}
	var c snapshotPageCache177
	for range 2 {
		got, e := snapshotPagedSummary177(s, raw, &c)
		if e != nil || got != summarizeSnapshot(d) {
			t.Fatal("portable mismatch", got, e)
		}
	}
	idx, e := decodeSnapshotPageIndex(raw)
	if e != nil {
		t.Fatal(e)
	}
	idx.legacy[0] ^= 1
	raw = encodeSnapshotPageIndex(idx)
	_, _, want := s.decodeStoredSnapshot(raw, nil)
	_, e = snapshotPagedSummary177(s, raw, &c)
	if e == nil || want == nil || e.Error() != want.Error() {
		t.Fatal("identity error mismatch", e, want)
	}
}
