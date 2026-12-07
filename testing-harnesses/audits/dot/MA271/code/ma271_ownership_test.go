package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA271OwnedPackAndUUIDFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	m := buildManifestV1FromRefs([]chunkRef{{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("body"))), Length: 4}}, 4, sha256.Sum256([]byte("body")), "tag", "application/octet-stream", nil)
	id, sum, e := s.publishManifest(m)
	if e != nil {
		t.Fatal(e)
	}
	proof := false
	good, e := s.loadManifestBytesProof271(id, sum, nil, &proof)
	if e != nil || !proof {
		t.Fatal("need packed manifest", proof, e)
	}
	var handles packHandles
	eligible := true
	borrowed, e := s.loadManifestBytesProof271(id, sum, &handles, &eligible)
	handles.close()
	if e != nil || eligible || sha256.Sum256(borrowed) != sum {
		t.Fatal("borrowed return had proof", eligible, e)
	}
	loc, ok := s.packLookup(sum)
	if !ok {
		t.Fatal("missing packed path")
	}
	f, e := os.OpenFile(s.packSnap().packs[loc.pack].path, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	var prev [1]byte
	if _, e = f.ReadAt(prev[:], int64(loc.off)); e != nil {
		_ = f.Close()
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte{prev[0] ^ 1}, int64(loc.off)); e != nil {
		_ = f.Close()
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(s.root, "manifests", id+".json")
	if e = os.WriteFile(path, good, 0600); e != nil {
		t.Fatal(e)
	}
	proof = true
	raw, e := s.loadManifestBytesProof271(id, sum, nil, &proof)
	if e != nil || proof || sha256.Sum256(raw) != sum {
		t.Fatal("valid UUID fallback", proof, e)
	}
	if _, e = s.loadServedManifest(id, sum); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.loadServedManifest(id, sum); !errors.Is(e, errManifestUnavailable) {
		t.Fatal("fallback bypassed SHA", e)
	}
}
