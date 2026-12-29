package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativePagedRemoveFault3843(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	must(w.Mkdir("/wide", 0755))
	f, e := w.OpenFile("/source", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	body := raw[:8192]
	n, e := f.WriteAt(body, 0)
	must(e)
	if n != len(body) {
		t.Fatal("source write")
	}
	must(f.Close())
	for i := range 600 {
		must(w.Clone("/source", fmt.Sprintf("/wide/f-%04d", i)))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	before, e := r.Digest()
	must(e)
	must(r.Close())
	// Deliberate normal local I/O fault injection through the actual internal page boundary.
	// A first-page refusal has no changes. A second-page refusal after 256 removals must poison the writer.
	for _, failAfter := range []int{0, 1} {
		fork, e := s.FileTreeFork(root.Tree, root.Gen)
		must(e)
		w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
		must(e)
		calls := 0
		injected := &os.PathError{Op: "read", Path: "test-page", Err: os.ErrNotExist}
		err := w.write(func() error {
			ino, typ, e := w.st.lookup("remove", "/wide")
			if e != nil {
				return e
			}
			if typ != ftDir {
				return fmt.Errorf("fixture directory")
			}
			return w.removeBelowPaged(ino, func(dir uint64, after string, ents []ftRemoveEnt) ([]ftRemoveEnt, error) {
				if calls == failAfter {
					return nil, injected
				}
				calls++
				p, e := w.removeEntriesPage(dir, after, ents)
				if len(p) != ftRemovePageEntries {
					return nil, fmt.Errorf("nonvacuous page")
				}
				return p, e
			})
		})
		if err != injected || calls != failAfter {
			t.Fatal("injected exact error", err, calls)
		}
		if failAfter == 0 {
			if w.broken != nil {
				t.Fatal("pre-mutation refusal poisoned")
			}
			if _, e = w.Stat("/wide/f-0000"); e != nil {
				t.Fatal("pre-mutation state", e)
			}
			must(w.RemoveAll("/not-present"))
		} else {
			if w.broken != injected {
				t.Fatal("late error did not poison writer")
			}
			if _, e = w.Commit(); e == nil {
				t.Fatal("incomplete recursive removal committed")
			}
		}
		must(w.Close())
		r, e = s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		d, e := r.Digest()
		must(e)
		must(r.Close())
		if d != before {
			t.Fatal("immutable source changed")
		}
	}
	// An actual open handle to an unlinked file survives the native page boundary.
	fork, e := s.FileTreeFork(root.Tree, root.Gen)
	must(e)
	w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
	must(e)
	h, e := w.OpenFile("/wide/f-0599", os.O_RDONLY, 0)
	must(e)
	must(w.RemoveAll("/wide"))
	b := make([]byte, len(body))
	n, e = h.ReadAt(b, 0)
	if e != nil && !errors.Is(e, io.EOF) {
		t.Fatal(e)
	}
	if n != len(b) || !bytes.Equal(b, body) {
		t.Fatal("open unlinked handle changed")
	}
	must(h.Close())
	next, e := w.Commit()
	must(e)
	must(w.Close())
	r, e = s.FileTreeOpenReader(next.Tree, next.Gen)
	must(e)
	if _, e = r.Stat("/wide"); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("removed scope", e)
	}
	rf, e := r.Open("/source")
	must(e)
	b = make([]byte, len(body))
	n, e = rf.ReadAt(b, 0)
	must(e)
	if n != len(b) || !bytes.Equal(b, body) {
		t.Fatal("outside retained body")
	}
	must(r.Close())
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
