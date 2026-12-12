package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA1774FlatManifestTotalsFallback(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df56Writer(t, false)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for i := range 256 {
		_, e := s.PutObject("b", fmt.Sprintf("k-%04d", i), b5Text(uint64(55500+i), 4096+i), "application/octet-stream", nil)
		mustOK(t, e)
	}
	rr, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	if !rr.OK() || rr.CurrentRootCount != 256 {
		t.Fatal("native manifests fixture incomplete")
	}
	root := filepath.Join(s.root, "manifests")
	p := func(n string) bool { return !rr.ReferencedManifests[strings.TrimSuffix(n, ".json")] }
	assert := func(expectFast bool) {
		stock, e := walkFileBytes(root, p)
		mustOK(t, e)
		alt, ok := scanFlatManifestBytes(root, p)
		if ok != expectFast || ok && alt != stock {
			t.Fatal("file total or ordinary fallback differs")
		}
		got, e := s.scanManifestFiles(rr.ReferencedManifests)
		mustOK(t, e)
		if got != stock {
			t.Fatal("native manifest accounting differs")
		}
	}
	assert(true)
	linked := filepath.Join(t.TempDir(), "fixture-link")
	mustOK(t, os.Symlink(root, linked))
	if _, ok := scanFlatManifestBytes(linked, p); ok {
		t.Fatal("linked root should keep incumbent traversal")
	}
	nested := filepath.Join(root, "legacy-directory")
	mustOK(t, os.Mkdir(nested, 0700))
	mustOK(t, os.WriteFile(filepath.Join(nested, "known-extra"), []byte("extra"), 0600))
	assert(false)
}
