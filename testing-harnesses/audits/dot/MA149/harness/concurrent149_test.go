package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestMA149ConcurrentAuthenticatedInstall(t *testing.T) {
	resetRemoteIndexTest149()
	defer resetRemoteIndexTest149()
	root := t.TempDir()
	s, e := OpenStore(root)
	must147(t, e)
	defer s.Close()
	keys := native147Fixture(t, s, tierCold, 256<<10, 14, false, 3300, 2)
	first := s.packSnap().packs[0]
	f, e := os.Open(first.path)
	must147(t, e)
	in, e := f.Stat()
	must147(t, e)
	wire, e := buildRemoteReadIndex(f, in.Size(), first.id, 0)
	must147(t, e)
	must147(t, f.Close())
	if len(wire) == 0 {
		t.Fatal("missing fixture index")
	}
	body := remoteBody{root: root, side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: fmt.Sprintf("%x", sha256.Sum256(wire))}}
	header := append(append([]byte(nil), canonicalPackHeader[:]...), wire...)
	p := filepath.Join(root, "read-index.stub")
	must147(t, os.WriteFile(p, header, 0600))
	var start sync.WaitGroup
	start.Add(1)
	out := make(chan *remoteReadIndex, 32)
	for i := 0; i < 32; i++ {
		go func() { start.Wait(); out <- body.readIndex(p) }()
	}
	start.Done()
	winner := <-out
	if winner == nil || len(winner.entries) != len(keys) {
		t.Fatal("invalid authenticated install")
	}
	for i := 1; i < 32; i++ {
		if <-out != winner {
			t.Fatal("concurrent miss did not return the existing winner")
		}
	}
	old := remoteReadIndexCacheBytes
	remoteReadIndexCacheBytes = int64(len(wire))
	defer func() { remoteReadIndexCacheBytes = old }()
	other := filepath.Join(root, "other-index.stub")
	must147(t, os.WriteFile(other, header, 0600))
	if b := body.readIndex(other); b == nil || b == winner {
		t.Fatal("distinct path reused wrong cached index")
	}
	next := body.readIndex(p)
	if next == nil || next == winner || len(winner.entries) != len(next.entries) {
		t.Fatal("evicted index unreadable or not reloaded")
	}
}
