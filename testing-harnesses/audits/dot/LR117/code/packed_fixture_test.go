package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestLR117PackedReadPanel(t *testing.T) {
	for _, shape := range []string{"small", "stable", "tail", "spread", "rotate"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			k := sha256.Sum256([]byte("LR117 native footprint fixture"))
			if e = os.WriteFile(filepath.Join(s.root, "journal", "metadata-page-key"), k[:], 0600); e != nil {
				t.Fatal(e)
			}
			rows, count := 4096, 12
			if shape == "small" {
				rows, count = 128, 12
			}
			d := ma178Descriptor(rows)
			pages := filepath.Join(s.root, snapshotPagesDir)
			var raws [][]byte
			var visits [][32]byte
			for version := range count {
				if version > 0 {
					for j := range d.Entries {
						edit := false
						switch shape {
						case "small", "stable":
							edit = j == rows/2
						case "tail":
							edit = j > rows-1-rows/16
						case "spread":
							edit = j%109 == version%109
						case "rotate":
							edit = true
						}
						if edit {
							h := sha256.Sum256([]byte(fmt.Sprintf("v%d\x00%s", version, d.Entries[j].Key)))
							d.Entries[j].ManifestSHA256 = hex.EncodeToString(h[:])
							d.Entries[j].ETag = hex.EncodeToString(h[:16])
						}
					}
				}
				d.SnapshotID = fmt.Sprintf("06600000-0000-7000-8000-%012d", version+1)
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
				if e != nil {
					t.Fatal(e)
				}
				raws = append(raws, raw)
				idx, e := decodeSnapshotPageIndex(raw)
				if e != nil {
					t.Fatal(e)
				}
				n, _, e := walkMetadataTree(idx.root, func(sum [32]byte) ([]byte, error) {
					visits = append(visits, sum)
					digest := hex.EncodeToString(sum[:])
					fp := filepath.Join(pages, digest)
					b, e := os.ReadFile(fp)
					if e != nil {
						return nil, e
					}
					var st syscall.Stat_t
					if e = syscall.Stat(fp, &st); e != nil {
						return nil, e
					}

					return b, nil
				}, func(_ []byte, _ *objectEntry) error { return nil })
				if e != nil || int(n) != rows {
					t.Fatal(e, n)
				}
			}
			var st syscall.Stat_t
			if e = syscall.Stat(pages, &st); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("LR117DIR %s %d\n", shape, st.Blocks*512)
			lr117Measure(t, s, shape, raws, visits)
		})
	}
}
