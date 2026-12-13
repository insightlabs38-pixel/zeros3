package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
	"time"
)

func TestMA2503ExactPortableIdentity(t *testing.T) {
	stamp := time.Unix(1715551000, 5777000).UTC()
	for _, n := range []int{0, 1, 4096} {
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: stamp, SourceBucket: "b", SourcePrefix: "prefix<&"}
		if n > 0 {
			h := sha256.Sum256([]byte("small"))
			for i := range n {
				d.Entries = append(d.Entries, snapshotEntryV1{Key: fmt.Sprintf("key-%05d-雪", i), ManifestUUID: newUUIDv7(), ManifestSHA256: fmt.Sprintf("%x", h), Size: int64(i * 32768), ETag: "a&b", ContentType: "type "})
			}
		}
		raw, e := encodeSnapshotDescriptor(d)
		mustOK(t, e)
		a, e := snapshotPortableIdentityHash(d)
		mustOK(t, e)
		if a != sha256.Sum256(raw) {
			t.Fatal("portable frame hashes differ", n)
		}
	}
}
