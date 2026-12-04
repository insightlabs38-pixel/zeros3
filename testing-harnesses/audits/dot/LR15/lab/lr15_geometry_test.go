package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func lr15RoundBy(n, by int) int { return (n + by - 1) &^ (by - 1) }
func TestLR15SeedGeometry(t *testing.T) {
	for _, fam := range []string{"go", "kube", "python"} {
		rows := lr15Corpus(t, fam)
		n := min(16384, len(rows))
		d := lr15Desc(rows[:n])
		whole, e := encodeSnapshotDescriptor(d)
		if e != nil {
			t.Fatal(e)
		}
		head := d
		head.Entries = nil
		h, e := encodeSnapshotDescriptor(head)
		if e != nil {
			t.Fatal(e)
		}
		for k := 0; k < 6; k++ {
			t.Run(fmt.Sprintf("%s/%d", fam, k), func(t *testing.T) {
				p := make(lr15Pages)
				seed := sha256.Sum256([]byte(fmt.Sprintf("lr15-independent-boundary-store-%d", k)))
				b := newMetadataTree(seed, func(sum [32]byte, body []byte) error { p[sum] = bytes.Clone(body); return nil })
				for _, row := range d.Entries {
					sum, e := decodeHexSHA256(row.ManifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					e = b.add([]byte(row.Key), &objectEntry{manifestUUID: row.ManifestUUID, manifestSHA256: sum, size: row.Size, etag: row.ETag, contentType: row.ContentType})
					if e != nil {
						t.Fatal(e)
					}
				}
				root, e := b.finish()
				if e != nil {
					t.Fatal(e)
				}
				idx := encodeSnapshotPageIndex(snapshotPageIndex{root: root.sum, legacy: sha256.Sum256(whole), rows: root.rows, head: h})
				pp := lr15Join(p, false)
				var c lr15Tally
				open, e := lr15OpenIndex(pp.directory, pp.root, bytes.NewReader(pp.body), len(pp.body), &c)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := lr15Full(idx, open)
				if e != nil || !bytes.Equal(raw, whole) {
					t.Fatal("independent store reconstruction mismatch", e)
				}
				plain := len(idx)
				space4 := lr15RoundBy(len(idx), 4096)
				space16 := lr15RoundBy(len(idx), 16384)
				for _, body := range p {
					plain += len(body)
					space4 += lr15RoundBy(len(body), 4096)
					space16 += lr15RoundBy(len(body), 16384)
				}
				pack := len(idx) + len(pp.directory) + 32 + len(pp.body)
				t.Logf("GEOMETRY,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d", fam, k, n, len(p), plain, pack, space4, lr15RoundBy(pack, 4096), space16, lr15RoundBy(pack, 16384))
			})
		}
	}
}
