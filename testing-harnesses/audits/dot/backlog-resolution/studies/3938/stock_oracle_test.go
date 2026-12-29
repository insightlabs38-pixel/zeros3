package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"syscall"
	"testing"
)

func TestBacklogNativePathHistoryAPI3899(t *testing.T) {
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
	w, e := s.fileTreeNew()
	must(e)
	const N = 64
	const B = 4096
	path := func(d, i int) string { return fmt.Sprintf("/d%d/f%02d", d, i) }
	write := func(w *FileTree, p string, ord int) {
		f, e := w.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		at := (ord * B) % (len(body) - B)
		n, e := f.WriteAt(body[at:at+B], 0)
		must(e)
		if n != B {
			t.Fatal("short")
		}
		must(f.Close())
	}
	for d := 0; d < 8; d++ {
		must(w.Mkdir(fmt.Sprintf("/d%d", d), 0700))
		for i := 0; i < 8; i++ {
			write(w, path(d, i), d*8+i)
		}
	}
	must(w.Link(path(1, 0), "/alias"))
	must(w.Symlink("/d1/f00", "/sym"))
	r, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{r}
	for g := 1; g <= 24; g++ {
		w, e = s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		switch g {
		case 3:
			must(w.Rename("/d0", "/d8"))
		case 5:
			must(w.SetXattr(path(4, 0), "user.test", []byte("one")))
		case 6:
			must(w.Rename(path(1, 0), path(2, 0)))
		case 7:
			must(w.RemoveXattr(path(4, 0), "user.test"))
		case 9:
			must(w.Remove(path(3, 1)))
		case 10:
			must(w.Rename("/sym", "/sym2"))
		case 12:
			write(w, path(3, 1), N+g)
		case 13:
			must(w.Remove("/sym2"))
			must(w.Mkdir("/sym2", 0700))
			write(w, "/sym2/a", N+g)
		case 15:
			must(w.Rename("/d8", "/d0"))
		case 18:
			write(w, "/alias", N+g)
		case 21:
			must(w.Remove("/alias"))
		case 22:
			must(w.Link(path(2, 0), "/alias"))
		default:
			write(w, path(4+g%4, g%8), N+g)
		}
		r, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, r)
	}
	var paths []string
	for d := 0; d < 9; d++ {
		for i := 0; i < 8; i++ {
			paths = append(paths, path(d, i))
		}
	}
	paths = append(paths, "/alias", "/no-such-file", "/", "/d0", "/sym", "/sym2", "/sym2/a", "/d1/f00/child")
	var want []FileTreePathHistoryEvent
	old := make([]FileTreePathHistoryEvent, len(paths))
	var gens []uint64
	var naiveBytes int64
	key := func(e FileTreePathHistoryEvent) FileTreePathHistoryEvent {
		e.Generation = 0
		e.Commitment = [32]byte{}
		return e
	}
	for g, root := range roots {
		gens = append(gens, root.Gen)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		for i, path := range paths {
			x := FileTreePathHistoryEvent{Generation: root.Gen, Commitment: root.Commitment(), Path: path}
			info, e := rd.Stat(path)
			if e != nil {
				if !os.IsNotExist(e) && !errors.Is(e, syscall.ENOTDIR) {
					t.Fatal("native lookup", path, e)
				}
			} else {
				x.Found = true
				x.Info = info
				xs, e := rd.Xattrs(path)
				must(e)
				for _, a := range xs {
					x.Xattrs = append(x.Xattrs, FileTreeXattr{Name: a.Name, Value: bytes.Clone(a.Value)})
				}
				if info.Type == 0 {
					f, e := rd.Open(path)
					must(e)
					b, e := io.ReadAll(io.NewSectionReader(f, 0, info.Size))
					must(e)
					if int64(len(b)) != info.Size {
						t.Fatal("native exact full bytes")
					}
					x.Digest = sha256.Sum256(b)
					naiveBytes += int64(len(b))
				}
			}
			if g == 0 || !reflect.DeepEqual(key(x), key(old[i])) {
				want = append(want, x)
			}
			old[i] = x
		}
		must(rd.Close())
	}
	var got []FileTreePathHistoryEvent
	stats, e := s.FileTreePathHistory(roots[0].Tree, gens, paths, naiveBytes, func(x FileTreePathHistoryEvent) error {
		y := x
		y.Xattrs = nil
		for _, a := range x.Xattrs {
			y.Xattrs = append(y.Xattrs, FileTreeXattr{Name: a.Name, Value: bytes.Clone(a.Value)})
		}
		got = append(got, y)
		// Mutation of the callback's owned result must not alter the internal cache.
		if len(x.Xattrs) > 0 && len(x.Xattrs[0].Value) > 0 {
			x.Xattrs[0].Value[0] ^= 1
		}
		return nil
	})
	must(e)
	if !reflect.DeepEqual(want, got) {
		for i := 0; i < min(len(want), len(got)); i++ {
			if !reflect.DeepEqual(want[i], got[i]) {
				t.Fatalf("event %d want=%+v got=%+v", i, want[i], got[i])
			}
		}
		t.Fatal("event count", len(want), len(got))
	}
	if stats.Events != int64(len(want)) || stats.ContentBytes >= naiveBytes/2 || stats.Refreshed >= int64(len(paths)*len(roots)) {
		t.Fatal("nonvacuous history", stats, naiveBytes)
	}
	// Explicit caller budget and partial-prefix contract, no modification to source.
	bad, e := s.FileTreePathHistory(roots[0].Tree, gens, paths, 1, func(x FileTreePathHistoryEvent) error { return nil })
	if e == nil || bad.ContentBytes != 0 {
		t.Fatal("content budget", bad, e)
	}
	gap, e := s.FileTreePathHistory(roots[0].Tree, []uint64{gens[0], gens[2]}, paths, naiveBytes, func(x FileTreePathHistoryEvent) error { return nil })
	if e == nil || gap.Events != int64(len(paths)) {
		t.Fatal("gap partial prefix", gap, e)
	}
	stop := errors.New("consumer stop")
	st, e := s.FileTreePathHistory(roots[0].Tree, gens, paths, naiveBytes, func(x FileTreePathHistoryEvent) error { return stop })
	if !errors.Is(e, stop) || st.Events != 0 {
		t.Fatal("callback stop", st, e)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual paths=%d roots=%d full scan bytes=%d incremental digest bytes=%d refreshed=%d exact events=%d", len(paths), len(roots), naiveBytes, stats.ContentBytes, stats.Refreshed, stats.Events)
}
