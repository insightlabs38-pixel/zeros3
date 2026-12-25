package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func clone724Exact(t *testing.T, r *FileTreeReader) [32]byte {
	t.Helper()
	expected, _, e := tree710Digest(r, false)
	if e != nil {
		t.Fatal(e)
	}
	got, e := r.Digest()
	if e != nil || got != expected {
		t.Fatal("exact stock digest", got, expected, e)
	}
	if e = r.Check(); e != nil {
		t.Fatal(e)
	}
	return got
}
func TestBacklogCloneLifecycle724(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "store")
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	body := bytes.Repeat([]byte("verified original content in an independently cloned file"), 16384)
	h, e := w.OpenFile("original", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := h.WriteAt(body, 0); e != nil || n != len(body) {
		t.Fatal(n, e)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 16; i++ {
		if e = w.Clone("original", fmt.Sprintf("clone-%02d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.Link("original", "hardlink"); e != nil {
		t.Fatal(e)
	}
	r1, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	old, e := s.FileTreeOpenReader(r1.Tree, r1.Gen)
	if e != nil {
		t.Fatal(e)
	}
	a, e := old.Stat("clone-00")
	if e != nil {
		t.Fatal(e)
	}
	b, e := old.Stat("clone-01")
	if e != nil {
		t.Fatal(e)
	}
	av, bv := old.digestExtentVector(a.Ino, a.Size), old.digestExtentVector(b.Ino, b.Size)
	if a.Ino == b.Ino || a.Nlink != 1 || b.Nlink != 1 || len(av) == 0 || !bytes.Equal(av, bv) {
		t.Fatal("distinct clone exact vectors")
	}
	sum1 := clone724Exact(t, old)
	errs := make(chan error, 4)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				got, e := old.Digest()
				if e != nil || got != sum1 {
					errs <- fmt.Errorf("pinned original %x %v", got, e)
					return
				}
			}
		}()
	}
	h, e = w.OpenFile("clone-01", os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	edit := []byte("clone change")
	if n, e := h.WriteAt(edit, 8191); e != nil || n != len(edit) {
		t.Fatal(n, e)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	if e = w.Clone("clone-01", "new-edited-clone"); e != nil {
		t.Fatal(e)
	}
	r2, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.FileTreeOpenReader(r2.Tree, r2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	x, e := rd.Stat("clone-00")
	if e != nil {
		t.Fatal(e)
	}
	y, e := rd.Stat("clone-01")
	if e != nil {
		t.Fatal(e)
	}
	cv, dv := rd.digestExtentVector(x.Ino, x.Size), rd.digestExtentVector(y.Ino, y.Size)
	if len(cv) == 0 || len(dv) == 0 || bytes.Equal(cv, dv) {
		t.Fatal("edited clone incorrectly equal")
	}
	sum2 := clone724Exact(t, rd)
	if sum2 == sum1 {
		t.Fatal("generation digest unchanged")
	}
	for _, name := range []string{"original", "hardlink", "clone-00", "clone-01", "new-edited-clone"} {
		f, e := rd.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		p, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		want := bytes.Clone(body)
		if name == "clone-01" || name == "new-edited-clone" {
			copy(want[8191:], edit)
		}
		if e != nil || !bytes.Equal(p, want) {
			t.Fatal("distinct inode exact content", name, e)
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	if clone724Exact(t, old) != sum1 {
		t.Fatal("prior root drift")
	}
	rd.Close()
	old.Close()
	w.Close()
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i, r := range []*FileTreeRoot{r1, r2} {
		d, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if clone724Exact(t, d) != [][32]byte{sum1, sum2}[i] {
			t.Fatal("reopen exact")
		}
		d.Close()
	}
}
func TestBacklogCloneBound724(t *testing.T) {
	s, e := OpenStore(filepath.Join(t.TempDir(), "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	h, e := w.OpenFile("fragmented", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if e = h.Truncate(128 << 20); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 4104; i++ {
		p := []byte(fmt.Sprintf("fragment-%04d", i))
		if n, e := h.WriteAt(p, int64(i)*(16<<10)+37); e != nil || n != len(p) {
			t.Fatal(n, e)
		}
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	if e = w.Clone("fragmented", "fragmented-copy"); e != nil {
		t.Fatal(e)
	}
	r, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	a, e := rd.Stat("fragmented")
	if e != nil {
		t.Fatal(e)
	}
	if v := rd.digestExtentVector(a.Ino, a.Size); v != nil {
		t.Fatal("expected exact vector size fallback", len(v))
	}
	clone724Exact(t, rd)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
}
