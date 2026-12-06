package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
	"time"
)

func TestMA145ProofParity(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	h := &packHandles{}
	defer h.close()
	loose := bytes.Repeat([]byte("loose repair"), 4096)
	l := sha256.Sum256(loose)
	mustOK(t, s.casRepairPublish(l, loose))
	k := pack145(t, s, tierWarm, 3, 3, 4096, loose)
	skip := map[int32]bool{s.packSnap().appendLocs(nil, k[0])[0].pack: true}
	for _, trial := range []struct {
		k    [32]byte
		skip map[int32]bool
	}{{l, nil}, {k[0], nil}, {k[0], skip}, {sha256.Sum256([]byte("missing")), nil}} {
		_, want := s.casReadH(trial.k, trial.skip, h)
		got := s.casProofH(trial.k, trial.skip, h)
		compare145(t, want, got)
	}
	first, e := s.casReadH(k[0], nil, h)
	mustOK(t, e)
	mustOK(t, s.casProofH(k[1], nil, h))
	if sha256.Sum256(first) != k[0] {
		t.Fatal("discard touched an escaped result")
	}
	// A corrupt warm copy followed by a surviving duplicate must keep the established fallback.
	pack145(t, s, tierWarm, 3, 4, 4096, loose)
	firstLoc := s.packSnap().appendLocs(nil, k[0])[0]
	flipPackedByte(t, s, k[0])
	for _, q := range []map[int32]bool{nil, {firstLoc.pack: true}} {
		_, want := s.casReadH(k[0], q, h)
		compare145(t, want, s.casProofH(k[0], q, h))
	}
}

func TestMA145WaitsForLoosePublication(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	data := bytes.Repeat([]byte("publication proof"), 8192)
	key := sha256.Sum256(data)
	mustOK(t, s.casRepairPublish(key, data))
	claim, ok := s.pub.tryClaim(key)
	if !ok {
		t.Fatal("expected new claim")
	}
	released := false
	defer func() {
		if !released {
			s.pub.release(key, claim)
		}
	}()
	// Proof must not accept bytes observed before the held publication completed.
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() { h := &packHandles{}; defer h.close(); close(started); result <- s.casProofH(key, nil, h) }()
	<-started
	select {
	case err := <-result:
		t.Fatal("returned while publication pending", err)
	case <-time.After(20 * time.Millisecond):
	}
	mustOK(t, os.Remove(s.chunkPath(key)))
	s.pub.release(key, claim)
	released = true
	select {
	case err := <-result:
		_, want := s.casRead(key)
		if !os.IsNotExist(err) {
			t.Fatal("disappeared file accepted after publication", err)
		}
		compare145(t, want, err)
	case <-time.After(2 * time.Second):
		t.Fatal("proof failed to resume after publication")
	}
}
