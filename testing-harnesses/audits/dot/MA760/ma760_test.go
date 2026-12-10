package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestMA760OwnedScratchPages(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i := range 512 {
		_, e = s.PutObject("b", fmt.Sprintf("path/with/repeated/prefix/%05d", i), p1cBody(i, 153), "application/x-test", nil)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	k := sha256.Sum256([]byte("MA760 page ownership fixture"))
	mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
	s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer s.Close()
	es, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	id := "0190a000-0000-7000-8000-000000000760"
	original := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000, 0).UTC(), Entries: es}
	mustOK(t, s.publishSnapshot(original))
	d, raw, e := s.readSnapshotFrame(id)
	mustOK(t, e)
	expected, e := encodeSnapshotDescriptor(original)
	mustOK(t, e)
	if !reflect.DeepEqual(d, original) || !bytes.Equal(raw, expected) {
		t.Fatal("portable snapshot differs")
	}
	scanned, issues := s.scanSnapshots()
	if len(issues) != 0 || len(scanned) != 1 || !reflect.DeepEqual(scanned[0], original) {
		t.Fatal("verified descriptor differs")
	}
	dir := filepath.Join(root, snapshotPagesDir)
	files, e := os.ReadDir(dir)
	mustOK(t, e)
	leaves, branches := 0, 0
	for _, f := range files {
		body, e := os.ReadFile(filepath.Join(dir, f.Name()))
		mustOK(t, e)
		k, ref, e := decodeMetadataPage(bytes.Clone(body))
		mustOK(t, e)
		l, x, e := decodeMetadataPage(body)
		mustOK(t, e)
		clear(body)
		if k != l || !reflect.DeepEqual(ref, x) {
			t.Fatal("decoded page did not own data")
		}
		if l == 0 {
			leaves++
		} else {
			branches++
		}
	}
	if leaves == 0 || branches == 0 {
		t.Fatal("missing native leaf or branch fixture")
	}
}
