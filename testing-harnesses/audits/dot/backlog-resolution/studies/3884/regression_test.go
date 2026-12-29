package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestBacklogNativePathHistoryHints3884(t *testing.T) {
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
		case 6:
			must(w.Rename(path(1, 0), path(2, 0)))
		case 9:
			must(w.Remove(path(3, 1)))
		case 12:
			write(w, path(3, 1), N+g)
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
	paths = append(paths, "/alias", "/no-such-file")
	type state struct {
		yes         bool
		sum         [32]byte
		inode       uint64
		links, mode uint32
	}
	snapshots := make([][]state, len(roots))
	deps := make([][][]uint64, len(roots))
	for g, root := range roots {
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		snapshots[g] = make([]state, len(paths))
		deps[g] = make([][]uint64, len(paths))
		for i, p := range paths {
			// Resolve the existing ancestor chain even for absent terminal paths.
			seg := strings.Split(strings.TrimPrefix(p, "/"), "/")
			parent := "/"
			info, e := rd.Stat(parent)
			must(e)
			deps[g][i] = append(deps[g][i], info.Ino)
			for _, name := range seg {
				if parent == "/" {
					parent += name
				} else {
					parent += "/" + name
				}
				info, e = rd.Stat(parent)
				if e != nil {
					if !os.IsNotExist(e) {
						t.Fatal(parent, e)
					}
					break
				}
				deps[g][i] = append(deps[g][i], info.Ino)
			}
			if e != nil {
				continue
			}
			f, e := rd.Open(p)
			must(e)
			b, e := io.ReadAll(io.NewSectionReader(f, 0, info.Size))
			must(e)
			snapshots[g][i] = state{true, sha256.Sum256(b), info.Ino, info.Nlink, info.Mode}
		}
		must(rd.Close())
	}
	contains := func(a, b string) bool {
		a = "/" + strings.Trim(a, "/")
		b = "/" + strings.Trim(b, "/")
		return a == "/" || b == a || strings.HasPrefix(b, a+"/")
	}
	total, changed, exactCandidates, prefixCandidates, rawCandidates, exactMiss, prefixMiss, rawMiss := 0, 0, 0, 0, 0, 0, 0, 0
	for g := 1; g < len(roots); g++ {
		a, b := roots[g-1], roots[g]
		d, e := s.FileTreeDiff(TransactionFrom{ID: a.Tree, Generation: a.Gen}, TransactionFrom{ID: b.Tree, Generation: b.Gen}, false, 10000)
		must(e)
		if d.More {
			t.Fatal("truncated diff")
		}
		keys, e := s.ftDiffKeys(a, b)
		must(e)
		ids := map[uint64]bool{}
		for _, k := range keys {
			ids[ftKeyIno(k)] = true
		}
		em, pm, rm, actual := 0, 0, 0, 0
		for i, p := range paths {
			diff := snapshots[g-1][i] != snapshots[g][i]
			exact, prefix, raw := false, false, false
			for _, c := range d.Changes {
				for _, q := range []string{c.Path, c.Was} {
					if q == "" {
						continue
					}
					if "/"+strings.Trim(q, "/") == p {
						exact = true
					}
					if contains(q, p) {
						prefix = true
					}
				}
			}
			for _, ks := range [][]uint64{deps[g-1][i], deps[g][i]} {
				for _, id := range ks {
					if ids[id] {
						raw = true
					}
				}
			}
			total++
			if diff {
				changed++
				actual++
			}
			if exact {
				exactCandidates++
			}
			if prefix {
				prefixCandidates++
			}
			if raw {
				rawCandidates++
			}
			if diff && !exact {
				exactMiss++
				em++
			}
			if diff && !prefix {
				prefixMiss++
				pm++
			}
			if diff && !raw {
				rawMiss++
				rm++
			}
		}
		t.Logf("edge=%d listed=%d nativeRawKeys=%d actualChanged=%d exactMiss=%d prefixMiss=%d dependencyMiss=%d", g, len(d.Changes), len(keys), actual, em, pm, rm)
	}
	if changed == 0 || exactMiss == 0 {
		t.Fatal("nonvacuous nested rename control", changed, exactMiss)
	}
	if rawMiss != 0 {
		t.Fatal("raw dependency false negatives", rawMiss)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual source paths=%d roots=%d point-comparisons=%d changes=%d candidates exact/prefix/dependency=%d/%d/%d missed=%d/%d/%d", len(paths), len(roots), total, changed, exactCandidates, prefixCandidates, rawCandidates, exactMiss, prefixMiss, rawMiss)
}
