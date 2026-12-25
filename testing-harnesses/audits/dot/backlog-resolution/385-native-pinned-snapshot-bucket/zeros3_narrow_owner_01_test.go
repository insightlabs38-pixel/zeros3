package main

// Exact owner test helper declarations extracted from zeros3_df140_test.go.
import (
	"path/filepath"
	"encoding/hex"
	"encoding/json"
	"os"
	"crypto/sha256"
	"strings"
	"testing"
	"time"
)

func df140Damage(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	if loc, ok := s.packLookup(sum); ok {
		p := s.packSnap().packs[loc.pack].path
		b, err := os.ReadFile(p)
		mustOK(t, err)
		b[int(loc.off)+int(loc.stored)/2] ^= 0x40
		mustOK(t, os.WriteFile(p, b, 0o644))
		return
	}
	mustOK(t, os.Remove(s.chunkPath(sum)))
}

func df140Files(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	mustOK(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			fi, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			if rel, _ := filepath.Rel(dir, p); strings.HasPrefix(rel, "packs") || strings.HasPrefix(rel, "chunks") || strings.HasPrefix(rel, "volumes") {
				out[rel] = fi.Size()
			}
		}
		return err
	}))
	return out
}

func df140Snap(t *testing.T, s *Store, bucket string) string {
	t.Helper()
	entries, err := s.captureSnapshotEntries(bucket, "")
	if err != nil {
		t.Fatal(err)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, Entries: entries}
	if err := s.publishSnapshot(d); err != nil {
		t.Fatal(err)
	}
	return d.SnapshotID
}

func df140ViewRestore(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, snapViewMeta, snapViewCatalogName))
	if err != nil {
		t.Fatal(err)
	}
	var cat snapViewCatalog
	if err := json.Unmarshal(b, &cat); err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, r := range cat.Rows {
		var data []byte
		switch {
		case r.Dir:
			if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(r.Path))); err != nil || !fi.IsDir() {
				t.Fatalf("%q: directory missing", r.Key)
			}
		case r.Path != "":
			data, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(r.Path)))
		default:
			data, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(r.Object)))
		}
		if err != nil {
			t.Fatalf("%q: %v", r.Key, err)
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != r.SHA256 || int64(len(data)) != r.Size {
			t.Fatalf("%q: exported bytes do not match the catalog", r.Key)
		}
		out[r.Key] = data
	}
	return out
}
