package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type extentDeleteStats3861 struct{ calls, rows, capacity int }

// Snapshot the page before mutating the native view. This deliberately copies
// the stock final-unlink scope only; other inode types and open handles stay on
// the ordinary implementation.
func extentPage3861(v *ftView, ino uint64, off int64, page []ftExt, limit int) ([]ftExt, error) {
	it := v.iter(ftExtentKey(ino, off+1))
	prefix := ftKey(ino, ftKindExtent)
	for len(page) < limit && it.next() && strings.HasPrefix(it.key, prefix) {
		e, err := ftDecodeExtent(it.key, it.val)
		if err != nil {
			return nil, err
		}
		page = append(page, e)
	}
	return page, it.err()
}
func (t *FileTree) removeFinal3861(path string, limit int, z *extentDeleteStats3861) error {
	return t.write(func() error {
		dir, name, e := t.parent("remove", path)
		if e != nil {
			return e
		}
		typ, ino, ok, e := t.st.entry(dir, name)
		if e != nil {
			return e
		}
		if !ok {
			return fmt.Errorf("missing test target")
		}
		in, e := t.st.inode(ino)
		if e != nil {
			return e
		}
		if typ != ftFile || in.nlink != 1 || (t.st.open[ino] != nil && t.st.open[ino].handles > 0) {
			return t.unlink(dir, name, ino)
		}
		if e = t.touch(dir); e != nil {
			return e
		}
		delta := t.st.view.delta
		delta.set(ftEntryKey(dir, name), nil)
		t.counts.Files--
		t.counts.Bytes -= in.size
		f := t.st.open[ino]
		var page []ftExt
		for off := int64(0); ; {
			z.calls++
			if limit == 0 {
				page, e = t.st.view.extents(ino, off, ftMaxFile)
			} else {
				page, e = extentPage3861(&t.st.view, ino, off, page[:0], limit)
			}
			if e != nil {
				t.broken = e
				return e
			}
			z.capacity = max(z.capacity, cap(page))
			z.rows += len(page)
			for i := range page {
				delta.set(ftExtentKey(ino, page[i].end), nil)
				t.dead += page[i].n
			}
			if limit == 0 || len(page) < limit {
				break
			}
			off = page[len(page)-1].end
			clear(page)
		}
		if t.meta {
			xs, e := t.st.view.xattrs(ino)
			if e != nil {
				t.broken = e
				return e
			}
			for _, x := range xs {
				delta.set(ftXattrKey(ino, x.Name), nil)
			}
		}
		if f != nil {
			t.forget(f)
		}
		delta.set(ftKey(ino, ftKindInode), nil)
		return nil
	})
}

func TestBacklogNativeFinalExtentPage3861(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, count := range []int{31, 4096, 8192} {
		w, e := s.fileTreeNew()
		must(e)
		h, e := w.OpenFile("/fragmented", os.O_CREATE|os.O_RDWR, 0600)
		must(e)
		const stride = int64(65536)
		for i := 0; i < count; i++ {
			at := i * 4096 % (len(body) - 4096)
			n := 4096
			if i%17 == 0 {
				n = 37
			}
			got, e := h.WriteAt(body[at:at+n], int64(i)*stride)
			must(e)
			if got != n {
				t.Fatal("source write")
			}
		}
		must(h.Truncate(int64(count)*stride + 13))
		must(h.Close())
		must(w.SetXattr("/fragmented", "user.origin", []byte("genuine owner source")))
		must(w.Link("/fragmented", "/alias"))
		keep, e := w.OpenFile("/keep", os.O_CREATE|os.O_RDWR, 0600)
		must(e)
		_, e = keep.WriteAt(body[:4096], 0)
		must(e)
		must(keep.Close())
		root, e := w.Commit()
		must(e)
		must(w.Close())
		oldClock := ftNow
		defer func() { ftNow = oldClock }()
		ftNow = func() time.Time { return time.Unix(1798500010, 0) }
		var wantDigest [32]byte
		var wantDead int64
		for arm, page := range []int{-1, 0, 128, 256, 1024} {
			fork, e := s.FileTreeFork(root.Tree, root.Gen)
			must(e)
			w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
			must(e)
			must(w.Remove("/alias")) // nonfinal hardlink stays stock
			bodyAt := func(i int) []byte {
				at := i * 4096 % (len(body) - 4096)
				n := 4096
				if i%17 == 0 {
					n = 37
				}
				return body[at : at+n]
			}
			live, e := w.OpenFile("/fragmented", os.O_RDONLY, 0)
			must(e)
			for _, i := range []int{0, count / 2, count - 1} {
				b := make([]byte, len(bodyAt(i)))
				n, e := live.ReadAt(b, int64(i)*stride)
				must(e)
				if n != len(b) || !bytes.Equal(b, bodyAt(i)) {
					t.Fatal("nonfinal hardlink content", i)
				}
			}
			must(live.Close())
			beforeDead := w.dead
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var z extentDeleteStats3861
			if page < 0 {
				must(w.Remove("/fragmented"))
			} else {
				must(w.removeFinal3861("/fragmented", page, &z))
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			removedDead := w.dead - beforeDead
			if arm == 0 {
				wantDead = removedDead
			} else if removedDead != wantDead {
				t.Fatal("extent byte accounting", page, removedDead, wantDead)
			}
			next, e := w.Commit()
			must(e)
			must(w.Close())
			r, e := s.FileTreeOpenReader(next.Tree, next.Gen)
			must(e)
			sha, e := r.Digest()
			must(e)
			if arm == 0 {
				wantDigest = sha
			} else if sha != wantDigest {
				t.Fatal("exact retained root", count, page)
			}
			for _, path := range []string{"/fragmented", "/alias"} {
				if _, e = r.Stat(path); !errors.Is(e, os.ErrNotExist) {
					t.Fatal("retired name", path, e)
				}
			}
			f, e := r.Open("/keep")
			must(e)
			p := make([]byte, 4096)
			n, e := f.ReadAt(p, 0)
			must(e)
			if n != len(p) || !bytes.Equal(p, body[:4096]) {
				t.Fatal("unrelated contents")
			}
			must(r.Close())
			t.Logf("actual fragmented source count=%d page=%d rows=%d calls=%d descriptor-capacity=%d dead=%d alloc=%d wall=%v digest=%x", count, page, z.rows, z.calls, uintptr(z.capacity)*unsafe.Sizeof(ftExt{}), removedDead, b.TotalAlloc-a.TotalAlloc, elapsed, sha)
		}
		ftNow = oldClock
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		f, e := r.Open("/alias")
		must(e)
		p := make([]byte, 37)
		n, e := f.ReadAt(p, 0)
		must(e)
		if n != 37 || !bytes.Equal(p, body[:37]) {
			t.Fatal("source root mutated")
		}
		must(r.Close())
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
