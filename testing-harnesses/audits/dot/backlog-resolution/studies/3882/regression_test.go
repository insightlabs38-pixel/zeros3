package main

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestBacklogNativeClosedExtentDeletion3882(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	const count = 700
	const stride = int64(65536)
	const block = 4096
	h, e := w.OpenFile("/fragmented", os.O_CREATE|os.O_RDWR, 0600)
	must(e)
	for i := 0; i < count; i++ {
		at := i * block % (len(raw) - block)
		n, e := h.WriteAt(raw[at:at+block], int64(i)*stride)
		must(e)
		if n != block {
			t.Fatal("source write")
		}
	}
	must(h.Truncate(count*stride + 19))
	must(h.Close())
	must(w.SetXattr("/fragmented", "user.keep", []byte("exact")))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	prior, e := r.Digest()
	must(e)
	must(r.Close())
	for _, failAt := range []int{1, 2} {
		fork, e := s.FileTreeFork(root.Tree, root.Gen)
		must(e)
		w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
		must(e)
		calls := 0
		fault := &os.PathError{Op: "private page read", Path: "owned fixture", Err: os.ErrNotExist}
		e = w.write(func() error {
			dir, name, e := w.parent("remove", "/fragmented")
			if e != nil {
				return e
			}
			_, ino, ok, e := w.st.entry(dir, name)
			if e != nil {
				return e
			}
			if !ok {
				return os.ErrNotExist
			}
			if e = w.touch(dir); e != nil {
				return e
			}
			w.st.view.delta.set(ftEntryKey(dir, name), nil)
			return w.dropExtentPaged(ino, func(ino uint64, off int64, page []ftExt) ([]ftExt, error) {
				calls++
				if calls == failAt {
					return nil, fault
				}
				return w.readDeleteExtentPage(ino, off, page)
			})
		})
		if !errors.Is(e, os.ErrNotExist) || w.broken == nil || calls != failAt {
			t.Fatal("late deletion refusal", failAt, e, w.broken, calls)
		}
		if _, e = w.Commit(); e == nil {
			t.Fatal("partial deletion published")
		}
		must(w.Close())
		after, e := s.FileTreeRootAt(fork.Tree, 0)
		must(e)
		if after.commit != fork.commit {
			t.Fatal("changed published root on refusal")
		}
		r, e := s.FileTreeOpenReader(fork.Tree, fork.Gen)
		must(e)
		got, e := r.Digest()
		must(e)
		must(r.Close())
		if got != prior {
			t.Fatal("old root changed")
		}
	}
	// Open handle takes original full lost-view path, including after new commit.
	fork, e := s.FileTreeFork(root.Tree, root.Gen)
	must(e)
	w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
	must(e)
	h, e = w.OpenFile("/fragmented", os.O_RDONLY, 0)
	must(e)
	must(w.Remove("/fragmented"))
	next, e := w.Commit()
	must(e)
	for _, i := range []int{0, 256, 699} {
		at := i * block % (len(raw) - block)
		b := make([]byte, block)
		n, e := h.ReadAt(b, int64(i)*stride)
		must(e)
		if n != len(b) || !bytes.Equal(b, raw[at:at+block]) {
			t.Fatal("old open handle exact", i)
		}
	}
	must(h.Close())
	must(w.Close())
	r, e = s.FileTreeOpenReader(next.Tree, next.Gen)
	must(e)
	if _, e = r.Stat("/fragmented"); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("open unlink name remains")
	}
	must(r.Close())
	// Rename over a closed fragmented target calls the new final-unlink path.
	fork, e = s.FileTreeFork(root.Tree, root.Gen)
	must(e)
	w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
	must(e)
	h, e = w.OpenFile("/replacement", os.O_CREATE|os.O_RDWR, 0600)
	must(e)
	_, e = h.WriteAt(raw[:block], 0)
	must(e)
	must(h.Close())
	must(w.Rename("/replacement", "/fragmented"))
	next, e = w.Commit()
	must(e)
	must(w.Close())
	r, e = s.FileTreeOpenReader(next.Tree, next.Gen)
	must(e)
	f, e := r.Open("/fragmented")
	must(e)
	b := make([]byte, block)
	n, e := f.ReadAt(b, 0)
	must(e)
	if n != block || !bytes.Equal(b, raw[:block]) {
		t.Fatal("replacement body")
	}
	xs, e := r.Xattrs("/fragmented")
	must(e)
	if len(xs) != 0 {
		t.Fatal("retired target xattrs")
	}
	must(r.Close())
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
