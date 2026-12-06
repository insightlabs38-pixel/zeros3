package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func ma178Descriptor(rows int) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "06600000-0000-7000-8000-000000000001",
		SourceBucket: "bench", CreatedAt: time.Unix(177000, 1).UTC(), Entries: make([]snapshotEntryV1, 0, rows)}
	for i := range rows {
		key := fmt.Sprintf("diary/%05d/segment-%04x", i, i%521)
		hash := sha256.Sum256([]byte(key))
		d.Entries = append(d.Entries, snapshotEntryV1{Key: key, ManifestUUID: "06600000-0000-7000-8000-" + hex.EncodeToString(hash[:6]),
			ManifestSHA256: hex.EncodeToString(hash[:]), Size: int64(i + 1), ContentType: "text/plain", ETag: hex.EncodeToString(hash[:16])})
	}
	return d
}
func BenchmarkMA178NativePublication(b *testing.B) {
	for _, rows := range []int{64, 512, 4096, 16384} {
		b.Run(fmt.Sprintf("r%d", rows), func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			if e = s.enableSnapshotPages(); e != nil {
				b.Fatal(e)
			}
			k := sha256.Sum256([]byte("MA178 paired writer fixture"))
			if e = os.WriteFile(filepath.Join(s.root, "journal", "metadata-page-key"), k[:], 0600); e != nil {
				b.Fatal(e)
			}
			d := ma178Descriptor(rows)
			if e = s.publishSnapshot(d); e != nil {
				b.Fatal(e)
			}
			want, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			for b.Loop() {
				if e = s.publishSnapshot(d); e != nil {
					b.Fatal(e)
				}
			}
			got, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
			if e != nil || !bytes.Equal(got, want) {
				b.Fatal("published index changed", e)
			}
			hash := sha256.Sum256(got)
			b.Logf("MA178INDEX %d %x", rows, hash)
			_, portable, e := s.decodeStoredSnapshot(got, nil)
			if e != nil {
				b.Fatal(e)
			}
			b.Logf("MA178PORTABLE %d %x", rows, sha256.Sum256(portable))
		})
	}
}
