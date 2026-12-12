//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestMA1852SizedPhysicalVerify(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	for _, shape := range []struct {
		width, count, packs int
		compressed          bool
	}{{4096, 96, 20, false}, {4096, 96, 20, true}, {65536, 32, 12, true}, {256 << 10, 24, 4, true}} {
		label := fmt.Sprintf("width=%d/compressed=%v", shape.width, shape.compressed)
		t.Run(label, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			type file struct {
				path string
				rows []packEntry
				hash [32]byte
			}
			var files []file
			var expectedCodec bool
			for i := range shape.packs {
				var comp *packCompressor
				if shape.compressed {
					comp = newPackCompressor()
				}
				b, e := s.newPackBuilder(tierHot, comp, shape.count)
				mustOK(t, e)
				for j := range shape.count {
					body := make([]byte, shape.width)
					off := (i*193871 + j*60103) % (len(source) - shape.width)
					copy(body, source[off:off+len(body)])
					binary.LittleEndian.PutUint64(body[:8], uint64(i*10000+j))
					b.Add(sha256.Sum256(body), body)
				}
				path, rows, e := b.Finish()
				mustOK(t, e)
				files = append(files, file{path, rows, b.sum})
				for _, p := range rows {
					expectedCodec = expectedCodec || p.codec == packCodecDeflate
				}
			}
			if expectedCodec != shape.compressed {
				t.Fatal("fixture did not select intended codec")
			}
			defer func() {
				for _, p := range files {
					os.Remove(p.path)
				}
			}()
			var recordCount int
			for _, f := range files {
				got, entries, e := verifyPackFile(f.path)
				mustOK(t, e)
				if got.id != fmt.Sprintf("%x", f.hash) || !slices.Equal(entries, f.rows) {
					t.Fatal("different physical receipt")
				}
				recordCount += len(entries)
				_, e = s.publishPack(tierHot, f.path, entries)
				mustOK(t, e)
			}
			scrub, e := scrubSealedPacks(s.root, s.formatSnapshot().StoreFormatVersion, 0, 2, "")
			mustOK(t, e)
			if scrub.IssueCount != 0 || scrub.Packs != len(files) || scrub.IndexedRecords != recordCount {
				t.Fatal("actual sealed scrub did not preserve the full receipt", scrub)
			}
			t.Logf("MA1852 row width=%d compressed=%v files=%d rows=%d",
				shape.width, shape.compressed, len(files), recordCount)
		})
	}
}
