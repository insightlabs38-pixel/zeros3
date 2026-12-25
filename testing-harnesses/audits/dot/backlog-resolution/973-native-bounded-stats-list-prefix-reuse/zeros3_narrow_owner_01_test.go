package main

// Exact owner test helper declarations extracted from zeros3_df89_test.go.
import (
	"testing"
	"time"
)

func df89Snap(t *testing.T, s *Store, bucket, prefix string) string {
	t.Helper()
	entries, err := s.captureSnapshotEntries(bucket, prefix)
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: bucket, SourcePrefix: prefix, Entries: entries}))
	return id
}
