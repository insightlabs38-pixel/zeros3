package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA1631DryThenApply(t *testing.T) {
	for _, n := range []int{32, 512} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			defer s.Close()
			body := b4Body(32100, 24<<10)
			_, e = s.PutObject("b", "keep", body, "application/octet-stream", nil)
			mustOK(t, e)
			s.sealSegments()
			// Build valid durable-record contents for a data directory whose roots
			// were previously retired. No unrelated files or directories are touched.
			for i := range n {
				blob := []byte(fmt.Sprintf("unreferenced immutable block %08d", i))
				sum := sha256.Sum256(blob)
				path := s.chunkPath(sum)
				mustOK(t, os.MkdirAll(filepath.Dir(path), 0700))
				mustOK(t, os.WriteFile(path, blob, 0600))
				if i%4 == 0 {
					m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(blob))}}, int64(len(blob)), sum, "e", "application/octet-stream", nil)
					raw, e := s.marshalManifest(m)
					mustOK(t, e)
					mustOK(t, os.WriteFile(filepath.Join(root, "manifests", m.ManifestUUID+".json"), raw, 0600))
				}
			}
			dry, e := s.gcOffline(false)
			mustOK(t, e)
			if dry.Applied || !dry.LiveSetOK || dry.ManifestsUnreachable != n/4 || dry.ChunksUnreachable != n || dry.BytesDeleted != 0 {
				t.Fatal("unexpected dry report")
			}
			verify, e := s.gcOffline(false)
			mustOK(t, e)
			if !reflect.DeepEqual(dry, verify) {
				t.Fatal("repeat dry report changed")
			}
			got, e := s.gcOffline(true)
			mustOK(t, e)
			if got.ChunksDeleted != n || got.ManifestsDeleted != n/4 {
				t.Fatal("wrong scratch deletion counts")
			}
			ma1625Verify(t, s, "keep", body)
		})
	}
}
