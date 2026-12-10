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

func TestMA759EmptyAndNonemptyPagedCapacity(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	key := sha256.Sum256([]byte("scratch MA759 metadata key"))
	mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), key[:], 0600))
	s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer s.Close()
	for _, count := range []int{0, 48} {
		for i := range count {
			_, e = s.PutObject("b", fmt.Sprintf("root/j/%04d", i), p1cBody(i, 88), "", nil)
			mustOK(t, e)
		}
		x, e := s.captureSnapshotEntries("b", "")
		mustOK(t, e)
		id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7590+count)
		expected := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(count), 0).UTC(), Entries: x}
		mustOK(t, s.publishSnapshot(expected))
		raw, e := os.ReadFile(s.snapshotPath(id))
		mustOK(t, e)
		if !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
			t.Fatal("not paged")
		}
		want, e := encodeSnapshotDescriptor(expected)
		mustOK(t, e)
		d, portable, e := s.readSnapshotFrame(id)
		mustOK(t, e)
		if !bytes.Equal(portable, want) || !reflect.DeepEqual(d, expected) {
			t.Fatal("materialized identity differs")
		}
		d, skipped, e := s.decodeStoredSnapshotMode(raw, nil, false)
		mustOK(t, e)
		if skipped != nil || !reflect.DeepEqual(d, expected) {
			t.Fatal("digest-only identity differs")
		}
	}
}
