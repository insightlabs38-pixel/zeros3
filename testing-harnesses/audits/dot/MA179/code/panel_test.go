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

func TestMA179NativeColdPanel(t *testing.T) {
	for _, rows := range []int{512, 8192} {
		for _, shape := range []string{"same", "one", "spread", "cold"} {
			t.Run(fmt.Sprintf("%d-%s", rows, shape), func(t *testing.T) {
				for rep := range 7 {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					if e = s.enableSnapshotPages(); e != nil {
						t.Fatal(e)
					}
					key := sha256.Sum256([]byte("MA179 exact test page boundaries"))
					if e = os.WriteFile(filepath.Join(s.root, "journal", "metadata-page-key"), key[:], 0600); e != nil {
						t.Fatal(e)
					}
					d := ma178Descriptor(rows)
					if shape != "cold" {
						if e = s.publishSnapshot(d); e != nil {
							t.Fatal(e)
						}
					}
					d.SnapshotID = "06600000-0000-7000-8000-000000000002"
					for i := range d.Entries {
						if (shape == "one" && i == rows/2) || (shape == "spread" && i%127 == 0) {
							h := sha256.Sum256([]byte("changed " + d.Entries[i].Key))
							d.Entries[i].ManifestSHA256 = hex.EncodeToString(h[:])
							d.Entries[i].ETag = hex.EncodeToString(h[:16])
						}
					}
					at := time.Now()
					e = s.publishSnapshot(d)
					elapsed := time.Since(at)
					if e != nil {
						t.Fatal(e)
					}
					raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
					if e != nil {
						t.Fatal(e)
					}
					_, got, e := s.decodeStoredSnapshot(raw, nil)
					want, we := encodeSnapshotDescriptor(d)
					if e != nil || we != nil || !bytes.Equal(got, want) {
						t.Fatal("bad published identity", e, we)
					}
					fmt.Printf("MA179PUB %d %s %d %d %x %x\n", rows, shape, rep, elapsed.Nanoseconds(), sha256.Sum256(raw), sha256.Sum256(want))
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			})
		}
	}
}
