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

func TestMA766PagedReadWrapperParity(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i := range 240 {
		_, e := s.PutObject("b", fmt.Sprintf("path/%04d", i), p1cBody(i, 153), "application/x-test", nil)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	k := sha256.Sum256([]byte("MA766 paged wrappers"))
	mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
	s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer s.Close()
	es, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	id := "0190a000-0000-7000-8000-000000000766"
	want := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000, 0).UTC(), Entries: es}
	mustOK(t, s.publishSnapshot(want))
	raw, e := os.ReadFile(s.snapshotPath(id))
	mustOK(t, e)
	if !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
		t.Fatal("expected paged")
	}
	hook := fb02SnapshotDecodes(t)
	a, e := s.readSnapshot(id)
	mustOK(t, e)
	b, fi, e := s.readSnapshotStat(id)
	mustOK(t, e)
	c, frame, e := s.readSnapshotFrame(id)
	mustOK(t, e)
	f0, e := os.Stat(s.snapshotPath(id))
	mustOK(t, e)
	exact, e := encodeSnapshotDescriptor(want)
	mustOK(t, e)
	if !reflect.DeepEqual(a, want) || !reflect.DeepEqual(b, want) || !reflect.DeepEqual(c, want) || !bytes.Equal(exact, frame) || !os.SameFile(fi, f0) || !fi.ModTime().Equal(f0.ModTime()) || hook.Load() != 3 {
		t.Fatal("snapshot output/metadata/hook parity")
	}
}
