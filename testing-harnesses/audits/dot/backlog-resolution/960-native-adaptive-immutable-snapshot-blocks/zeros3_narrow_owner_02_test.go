package main

// Exact owner test helper declarations extracted from zeros3_df140_test.go.
import (
	"os"
	"testing"
	"time"
)

func df140Damage(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	if loc, ok := s.packLookup(sum); ok {
		p := s.packSnap().packs[loc.pack].path
		b, err := os.ReadFile(p)
		mustOK(t, err)
		b[int(loc.off)+int(loc.stored)/2] ^= 0x40
		mustOK(t, os.WriteFile(p, b, 0o644))
		return
	}
	mustOK(t, os.Remove(s.chunkPath(sum)))
}

func df140Snap(t *testing.T, s *Store, bucket string) string {
	t.Helper()
	entries, err := s.captureSnapshotEntries(bucket, "")
	if err != nil {
		t.Fatal(err)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, Entries: entries}
	if err := s.publishSnapshot(d); err != nil {
		t.Fatal(err)
	}
	return d.SnapshotID
}
