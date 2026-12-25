package main

import (
"testing"
"time"
)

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

