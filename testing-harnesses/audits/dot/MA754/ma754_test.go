package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestMA754PortableDigest(t *testing.T) {
	for _, n := range []int{0, 1, 63, 97} {
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "0190a000-0000-7000-8000-000000000753", SourceBucket: "b", CreatedAt: time.Unix(1810000000, 0).UTC()}
		for i := range n {
			d.Entries = append(d.Entries, snapshotEntryV1{Key: fmt.Sprintf("x/%03d/<&>/\u2028", i) + strings.Repeat("abc", i*19), ManifestUUID: d.SnapshotID, ManifestSHA256: strings.Repeat("f", 64), Size: 34, ETag: "quoted\"-and-null\x00", ContentType: "x/t"})
		}
		f, e := encodeSnapshotDescriptor(d)
		mustOK(t, e)
		sum, e := snapshotDescriptorDigest(d)
		mustOK(t, e)
		if sum != sha256.Sum256(f) {
			t.Fatal("framed digest mismatch")
		}
	}
}
