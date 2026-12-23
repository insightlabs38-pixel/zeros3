package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type backlog194Gate struct {
	once  sync.Once
	ready chan struct{}
	goOn  chan struct{}
	tail  *bytes.Reader
}

func (g *backlog194Gate) Read(b []byte) (int, error) {
	g.once.Do(func() { close(g.ready); <-g.goOn })
	return g.tail.Read(b)
}
func TestBacklogVolume194WriterGC(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const n = 32 << 20
	s, e := openStoreWith(t.TempDir(), true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeCreate(64<<20, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	for _, commit := range []bool{true, false} {
		w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
		if e != nil {
			t.Fatal(e)
		}
		off := 0
		if !commit {
			off = n
		}
		header := fmt.Sprintf("ZS3VOLBATCH1\nwrite %d %d\n", off, n)
		tail := "commit\n"
		if !commit {
			tail = "unknown\n"
		}
		gate := &backlog194Gate{ready: make(chan struct{}), goOn: make(chan struct{}), tail: bytes.NewReader([]byte(tail))}
		done := make(chan error, 1)
		go func() {
			done <- volumeApplyStream(w, io.MultiReader(bytes.NewBufferString(header), bytes.NewReader(raw[:n]), gate))
		}()
		select {
		case <-gate.ready:
		case early := <-done:
			close(gate.goOn)
			w.Close()
			t.Fatal("batch returned early", early)
		case <-time.After(30 * time.Second):
			close(gate.goOn)
			t.Fatal("staging did not reach test gate")
		}
		rep, e := s.maintainOnline(context.Background(), MaintOptions{GC: true})
		close(gate.goOn)
		applyErr := <-done
		if e != nil || !rep.LiveSetOK {
			w.Close()
			t.Fatal("concurrent GC", e, rep.Issues)
		}
		if commit {
			if applyErr != nil {
				w.Close()
				t.Fatal(applyErr)
			}
			v, e = w.Commit()
			w.Close()
			if e != nil {
				t.Fatal(e)
			}
		} else {
			w.Close()
			if applyErr == nil {
				t.Fatal("invalid late command accepted")
			}
			h, e := s.VolumeRootAt(v.Volume, 0)
			if e != nil || h.commit != v.commit {
				t.Fatal("aborted root changed", e)
			}
		}
	}
	r, e := s.VolumeOpenReader(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	got := make([]byte, n)
	if k, e := r.ReadAt(got, 0); e != nil || k != n || !bytes.Equal(got, raw[:n]) {
		t.Fatal("committed bytes", k, e)
	}
	z := make([]byte, 4096)
	if k, e := r.ReadAt(z, n); e != nil || k != len(z) || !bytes.Equal(z, make([]byte, len(z))) {
		t.Fatal("aborted range", k, e)
	}
	r.Close()
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
}
