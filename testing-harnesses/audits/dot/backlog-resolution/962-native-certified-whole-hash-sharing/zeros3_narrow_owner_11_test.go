package main

// Exact owner test helper declarations extracted from zeros3_p3_test.go.
import (
	"fmt"
	"testing"
	"time"
)

func p3Fixture(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	big := genRandomBytes(11, 3<<20)
	for i := 0; i < 24; i++ {
		mustPutObject(t, s, "b", fmt.Sprintf("small/%02d", i), genRandomBytes(int64(100+i), 500+i*37), "text/plain", nil)
	}
	mustPutObject(t, s, "b", "dup/a", big, "application/octet-stream", map[string]string{"k": "v"})
	mustPutObject(t, s, "b", "dup/b", big, "application/octet-stream", nil)
	for r := 0; r < 4; r++ { // history
		mustPutObject(t, s, "b", "rev", genRandomBytes(int64(900+r), 70_000+r*1000), "application/octet-stream", nil)
	}
	mustPutObject(t, s, "b", "gone", genRandomBytes(5, 9000), "application/octet-stream", nil)
	if err := s.DeleteObject("b", "gone"); err != nil {
		t.Fatal(err)
	}
	entries, err := s.captureSnapshotEntries("b", "small")
	if err != nil {
		t.Fatal(err)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	if err := s.publishSnapshot(d); err != nil {
		t.Fatal(err)
	}
	mustPutObject(t, s, "b", "small/00", genRandomBytes(1234, 800), "text/plain", nil) // the snapshot now holds the old one
	id, err := s.CreateMultipartUpload("b", "mp", "application/octet-stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UploadPart("b", "mp", id, 1, genRandomBytes(77, 300_000)); err != nil {
		t.Fatal(err)
	}
	s.sealSegments()
	return s
}
