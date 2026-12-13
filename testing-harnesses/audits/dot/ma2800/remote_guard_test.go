package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestMA2800RemoteGuard(t *testing.T) {
	dir, release := os.Getenv("MA2784_FIXTURE"), os.Getenv("MA2777_ARCHIVES")
	if dir == "" || release == "" {
		t.Skip("pinned local authority fixture only")
	}
	if remoteBodyCount.Load() != 0 {
		t.Fatal("guard control needs an isolated fresh process")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	raw := ma2777SourceCorpus(t, release)
	w := ma2784Data(raw, 0)[:64]
	h := sha256.Sum256(w)
	p := authPiece{SHA: h, Len: 64}
	try := func(expected int64) {
		c := s.newAuthCtx()
		c.prefetch = true
		c.cc = nil
		q := newPieceSeq(c, []authPiece{p})
		c.prefetchPieces(q, 0, p.Len)
		c.pfwg.Wait()
		defer c.close()
		if c.st.pieceReads.Load() != expected {
			t.Fatalf("job outcome %d != %d", c.st.pieceReads.Load(), expected)
		}
		got := make([]byte, p.Len)
		n, e := q.ReadAt(got, 0)
		if e != nil || n != len(got) || !bytes.Equal(got, w) {
			t.Fatal("guard changed delivered bytes", n, e)
		}
	}
	try(0)
	// A second store's registration conservatively preserves prefetch.
	// This synthetic registry entry is not accessed as a pack.
	other := t.TempDir()
	key := filepath.Join(other, "registered.pack")
	registerRemoteBody(key, &remoteBody{root: other})
	defer unregisterRemoteBody(key)
	try(1)
	t.Log("MA2800 local demand and registered-remote prefetch both returned exact bytes")
}
