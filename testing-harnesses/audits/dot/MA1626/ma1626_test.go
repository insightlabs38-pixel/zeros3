package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Use the internal large-metadata API on a small body so the chunks really are
// buffered in the segment sink when the manifest-size check spills to a file.
func TestMA1626DeferredSegmentSpill(t *testing.T) {
	for _, tx := range []bool{false, true} {
		for _, binary := range []bool{false, true} {
			t.Run(fmt.Sprintf("txn=%v/binary=%v", tx, binary), func(t *testing.T) {
				df56Writer(t, tx)
				dir := t.TempDir()
				s, e := OpenStore(dir)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				s.writeBinaryManifests, s.writeCompactManifests = binary, binary
				body := b4Body(958920, 192<<10)
				metadata := strings.Repeat("0123456789abcdef", 4577)
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				mustOK(t, e)
				if ing.seg == nil {
					t.Fatal("missing deferred segment sink")
				}
				entry, e := s.commitIngested("b", "small-with-file-manifest", ing, "application/octet-stream", map[string]string{"description": metadata}, putCondition{})
				mustOK(t, e)
				raw, e := os.ReadFile(filepath.Join(dir, "manifests", entry.manifestUUID+".json"))
				mustOK(t, e)
				if sha256.Sum256(raw) != entry.manifestSHA256 || len(raw) <= segInlineManifestMax || isBinaryManifest(raw) != binary {
					t.Fatal("file identity mismatch")
				}
				mustOK(t, s.Close())
				s, e = OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				_, m, e := s.HeadObject("b", "small-with-file-manifest")
				mustOK(t, e)
				if len(m.Metadata) != 1 || m.Metadata[0].Key != "description" || m.Metadata[0].Value != metadata {
					t.Fatal("metadata changed")
				}
				ma1625Verify(t, s, "small-with-file-manifest", body)
				t.Logf("MA1626 file spill txn=%v binary=%v manifest_bytes=%d exact_signed=1", tx, binary, len(raw))
			})
		}
	}
}
