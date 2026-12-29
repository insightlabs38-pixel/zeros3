package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

type deleteEntry3821 struct {
	name string
	typ  uint8
	ino  uint64
}

var stopDeletePage3821 = errors.New("test directory page complete")

type deleteStats3821 struct{ calls, rows, live, peak int }

func (t *FileTree) removeBelowTrack3821(dir uint64, page int, z *deleteStats3821) error {
	after := ""
	for {
		var ents []deleteEntry3821
		if page > 0 {
			ents = make([]deleteEntry3821, 0, page)
		}
		z.calls++
		err := t.st.entries(dir, after, func(n string, typ uint8, ino uint64) error {
			ents = append(ents, deleteEntry3821{n, typ, ino})
			if page > 0 && len(ents) == page {
				return stopDeletePage3821
			}
			return nil
		})
		more := err == stopDeletePage3821
		if err != nil && !more {
			return err
		}
		if len(ents) == 0 {
			return nil
		}
		z.rows += len(ents)
		z.live += cap(ents)
		z.peak = max(z.peak, z.live)
		// The iterator has returned before any change to the view.
		for _, e := range ents {
			if e.typ == ftDir {
				if err := t.removeBelowTrack3821(e.ino, page, z); err != nil {
					return err
				}
			}
			t.st.view.delta.set(ftEntryKey(dir, e.name), nil)
			if err := t.drop(e.ino); err != nil {
				return err
			}
		}
		after = ents[len(ents)-1].name
		z.live -= cap(ents)
		if !more {
			return nil
		}
	}
}
func (t *FileTree) removeTrack3821(name string, page int, z *deleteStats3821) error {
	return t.write(func() error {
		dir, n, e := t.parent("remove", name)
		if e != nil {
			return e
		}
		typ, ino, ok, e := t.st.entry(dir, n)
		if e != nil {
			return e
		}
		if !ok {
			return fmt.Errorf("missing test target")
		}
		if typ == ftDir {
			if e = t.removeBelowTrack3821(ino, page, z); e != nil {
				return e
			}
		}
		return t.unlink(dir, n, ino)
	})
}
func TestBacklogNativeWideRemove3821(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if len(body) < 128<<10 {
		t.Fatal("actual source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	must(w.MkdirAll("/wide", 0755))
	must(w.MkdirAll("/keep", 0755))
	for i := 0; i < 16; i++ {
		name := fmt.Sprintf("/keep/source-%02d", i)
		h, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		b := body[i*4096 : (i+1)*4096]
		n, e := h.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(h.Close())
		must(w.SetXattr(name, "user.origin", []byte(fmt.Sprint(i))))
	}
	for i := 0; i < 8192; i++ {
		dst := fmt.Sprintf("/wide/n-%06d", i)
		src := fmt.Sprintf("/keep/source-%02d", i%16)
		if i%127 == 0 {
			must(w.Link(src, dst))
		} else {
			must(w.Clone(src, dst))
		}
	}
	for i := 0; i < 8; i++ {
		d := fmt.Sprintf("/wide/sub-%02d", i)
		must(w.Mkdir(d, 0750))
		for j := 0; j < 129; j++ {
			must(w.Clone(fmt.Sprintf("/keep/source-%02d", j%16), fmt.Sprintf("%s/child-%04d", d, j)))
		}
		must(w.Symlink("../n-000000", d+"/symlink"))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	before, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	sha, e := before.Digest()
	must(e)
	must(before.Close())
	oldClock := ftNow
	ftNow = func() time.Time { return time.Unix(1798500000, 11) }
	defer func() { ftNow = oldClock }()
	var baseline [32]byte
	for i, page := range []int{-1, 0, 256, 512} {
		fork, e := s.FileTreeFork(root.Tree, root.Gen)
		must(e)
		w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
		must(e)
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		var z deleteStats3821
		if page < 0 {
			must(w.RemoveAll("/wide"))
		} else {
			must(w.removeTrack3821("/wide", page, &z))
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&b)
		if z.live != 0 {
			t.Fatal("live slice accounting", z)
		}
		next, e := w.Commit()
		must(e)
		must(w.Close())
		q, e := s.FileTreeOpenReader(next.Tree, next.Gen)
		must(e)
		digest, e := q.Digest()
		must(e)
		if i == 0 {
			baseline = digest
		} else if digest != baseline {
			t.Fatal("exact visible semantics", page, digest, baseline)
		}
		if _, e = q.Stat("/wide"); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("removed scope", e)
		}
		for j := 0; j < 16; j++ {
			name := fmt.Sprintf("/keep/source-%02d", j)
			f, e := q.Open(name)
			must(e)
			v, e := io.ReadAll(io.NewSectionReader(f, 0, 4096))
			must(e)
			if !bytes.Equal(v, body[j*4096:(j+1)*4096]) {
				t.Fatal("retained referenced file")
			}
		}
		must(q.Close())
		t.Logf("actual 8192 wide clones/hardlinks plus nested source-derived files page=%d enumerate calls=%d entries=%d structural peak entries=%d allocation=%d wall=%v digest=%x", page, z.calls, z.rows, z.peak, b.TotalAlloc-a.TotalAlloc, elapsed, digest)
	}
	before, e = s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	after, e := before.Digest()
	must(e)
	must(before.Close())
	if after != sha {
		t.Fatal("source root changed")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
