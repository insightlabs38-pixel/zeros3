package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogCertifiedWorkspaceHolderEpoch2439(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	base := filepath.Join(dir, "base")
	s, e := OpenStore(base)
	must(e)
	r, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	for i := range 64 {
		f, e := w.OpenFile(fmt.Sprintf("/file-%02d", i), os.O_CREATE|os.O_WRONLY, 0644)
		must(e)
		p := raw[i*16384 : (i+1)*16384]
		n, e := f.WriteAt(p, 0)
		must(e)
		if n != len(p) {
			t.Fatal("source write")
		}
		must(f.Close())
	}
	r, e = w.Commit()
	must(e)
	must(w.Close())
	var forks []*FileTreeRoot
	for range 1024 {
		v, e := s.FileTreeFork(r.Tree, r.Gen)
		must(e)
		forks = append(forks, v)
	}
	s.sealSegments()
	must(s.Close())
	read := func(s *Store, r *FileTreeRoot) {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		defer rd.Close()
		if rd.Root().commit != r.commit {
			t.Fatal("exact retained root")
		}
		f, e := rd.Open("/file-17")
		must(e)
		b := make([]byte, 16384)
		n, e := f.ReadAt(b, 0)
		must(e)
		if n != len(b) || !bytes.Equal(b, raw[17*16384:18*16384]) {
			t.Fatal("exact retained source")
		}
	}
	for rep := range 2 {
		for j := range 2 {
			arm := (rep + j) % 2
			clone := filepath.Join(dir, fmt.Sprintf("clone-%d-%d", rep, arm))
			must(os.CopyFS(clone, os.DirFS(base)))
			s, e := OpenStore(clone)
			must(e)
			start := time.Now()
			for i := range 256 {
				id := forks[i*2].Tree
				if arm == 0 {
					gens, e := s.FileTreeGenerations(id)
					must(e)
					must(s.stockExpRemove2439(fileTreeKind, id, gens, true, func(holder string) bool { h, _ := expKeyOf(holder); return h == id }))
				} else {
					must(s.FileTreeDelete(id))
				}
			}
			elapsed := time.Since(start)
			ids, e := s.FileTrees()
			must(e)
			if len(ids) != 1025-256 {
				t.Fatal("retained inventory", len(ids))
			}
			if arm == 1 {
				s.vols.mu.Lock()
				if !s.vols.expScanned || s.vols.expScanAt != s.vols.published {
					t.Fatal("holder cache not certified")
				}
				s.vols.mu.Unlock()
			}
			read(s, r)
			read(s, forks[1023])
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			must(s.Close())
			s, e = OpenStore(clone)
			must(e)
			read(s, forks[1023])
			must(s.Close())
			t.Logf("roots_initial=1025 retired=256 rep=%d arm=%d wall=%s exact_retained=true", rep, arm, elapsed)
			must(os.RemoveAll(clone)) // private fully measured duplicate fixture only
		}
	}
	// Real capsule publication between certified scan and deletion must force recheck, not allow stale holder decisions.
	s, e = OpenStore(base)
	must(e)
	defer s.Close()
	victim := forks[0]
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	previous := testHook
	testHook = func(point string) {
		if point == "exp-remove-after-holder-scan" {
			once.Do(func() { close(entered); <-release })
		}
		if previous != nil {
			previous(point)
		}
	}
	done := make(chan error, 1)
	go func() { done <- s.FileTreeDelete(victim.Tree) }()
	<-entered
	id := newUUIDv7()
	req := CaptureRequest{Version: captureVersion, Series: id, New: true, Operation: newUUIDv7(), Name: "real-holder", Members: []CaptureMember{{Name: "material", Kind: "tree", ID: victim.Tree}}, Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "material", Role: "data"}}}}
	cap, ce := s.CaptureTake(req, nil)
	close(release)
	de := <-done
	testHook = previous
	must(ce)
	if cap == nil || !errors.Is(de, errVolumeBusy) {
		t.Fatal("capsule published during holder scan must prevent deletion", de)
	}
	read(s, victim)
	// Removal of the real holder shrinks cached evidence without adding a new generation.
	must(s.FileTreeDelete(id))
	must(s.FileTreeDelete(victim.Tree))
	if _, e = s.FileTreeRootAt(victim.Tree, victim.Gen); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("victim retirement after holder removal", e)
	}
	read(s, r)
	read(s, forks[1023])
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("actual capsule during certified scan refused deletion; removed holder permits legitimate retirement")
}
