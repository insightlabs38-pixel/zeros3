package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMA341ZeroDigestIsAKey(t *testing.T) {
	r := reachabilityResult{ManifestSHA: map[string][32]byte{"present": {}}}
	if !r.referencesManifest341("present") || r.referencesManifest341("absent") {
		t.Fatal("map membership inspected its digest value")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for k, b := range map[string][]byte{"present.json": []byte("four"), "absent.json": []byte("seven!")} {
		if e = os.WriteFile(filepath.Join(dir, "manifests", k), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	got, e := s.scanManifestFiles(r.ManifestSHA)
	if e != nil || got.totalCount != 2 || got.totalBytes != 10 || got.unreachableCount != 1 || got.unreachableBytes != 6 {
		t.Fatal(got, e)
	}
}
