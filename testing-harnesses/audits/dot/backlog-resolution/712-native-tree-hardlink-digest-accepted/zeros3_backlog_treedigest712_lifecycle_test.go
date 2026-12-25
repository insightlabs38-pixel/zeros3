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

func tree712Exact(t *testing.T, r *FileTreeReader) [32]byte {
	t.Helper()
	want, _, e := tree710Digest(r, false)
	if e != nil {
		t.Fatal(e)
	}
	got, e := r.Digest()
	if e != nil || got != want {
		t.Fatal("exact native digest", got, want, e)
	}
	if e = r.Check(); e != nil {
		t.Fatal(e)
	}
	return got
}
func TestBacklogTreeDigestLifecycle712(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store")
	s, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	data := bytes.Repeat([]byte("same inode only, not merely same bytes"), 16384)
	create := func(name string, p []byte) {
		h, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if n, e := h.WriteAt(p, 0); e != nil || n != len(p) {
			t.Fatal(n, e)
		}
		if e = h.Close(); e != nil {
			t.Fatal(e)
		}
	}
	create("a", data)
	create("equal-but-distinct", data)
	create("empty", nil)
	for i := 0; i < 16; i++ {
		if e = w.Link("a", fmt.Sprintf("linked-%02d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.Link("empty", "empty-alias"); e != nil {
		t.Fatal(e)
	}
	if e = w.Symlink("a", "symlink"); e != nil {
		t.Fatal(e)
	}
	if e = w.Link("symlink", "symlink-alias"); e != nil {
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
	sum1 := tree712Exact(t, old)
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for j := 0; j < 4; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 4; i++ {
				got, e := old.Digest()
				if e != nil || got != sum1 {
					errs <- fmt.Errorf("pinned prior generation digest %x: %v", got, e)
					return
				}
			}
		}()
	}
	h, e := w.OpenFile("linked-03", os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	edit := []byte("changed through alias")
	if n, e := h.WriteAt(edit, 11111); e != nil || n != len(edit) {
		t.Fatal(n, e)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	if e = w.Remove("a"); e != nil {
		t.Fatal(e)
	}
	if e = w.Link("linked-03", "new-alias"); e != nil {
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
	sum2 := tree712Exact(t, rd)
	if sum2 == sum1 {
		t.Fatal("generation identity unchanged")
	}
	alias, e := rd.Open("new-alias")
	if e != nil {
		t.Fatal(e)
	}
	got, e := io.ReadAll(io.NewSectionReader(alias, 0, alias.Info.Size))
	want := bytes.Clone(data)
	copy(want[11111:], edit)
	if e != nil || !bytes.Equal(got, want) {
		t.Fatal("new alias data", e)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	if tree712Exact(t, old) != sum1 {
		t.Fatal("old generation drift")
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
	s, e = OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i, r := range []*FileTreeRoot{r1, r2} {
		rdr, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if tree712Exact(t, rdr) != [][32]byte{sum1, sum2}[i] {
			t.Fatal("reopen digest")
		}
		rdr.Close()
	}
}
func TestBacklogTreeDigestBound712(t *testing.T) {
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
	if e = w.Mkdir("first", 0700); e != nil {
		t.Fatal(e)
	}
	if e = w.Mkdir("last", 0700); e != nil {
		t.Fatal(e)
	}
	// More simultaneous pending aliases than the native cap. All original names
	// appear before any second name; distinct inodes even for equal content.
	for j := 0; j < 4104; j++ {
		a, b := fmt.Sprintf("first/%05d", j), fmt.Sprintf("last/%05d", j)
		h, e := w.OpenFile(a, os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		p := []byte(fmt.Sprintf("tiny-file-%04d", j%61))
		if n, e := h.WriteAt(p, 0); e != nil || n != len(p) {
			t.Fatal(n, e)
		}
		if e = h.Close(); e != nil {
			t.Fatal(e)
		}
		if e = w.Link(a, b); e != nil {
			t.Fatal(e)
		}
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
	tree712Exact(t, rd)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
}
