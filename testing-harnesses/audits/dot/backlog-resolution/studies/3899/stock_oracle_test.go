package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestBacklogNativeExactPathDeps3895(t *testing.T) {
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
	entries := make([][][]string, len(roots))
	for g, root := range roots {
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		snapshots[g] = make([]state, len(paths))
		deps[g] = make([][]uint64, len(paths))
		entries[g] = make([][]string, len(paths))
		for i, p := range paths {
			// Resolve the existing ancestor chain even for absent terminal paths.
			seg := strings.Split(strings.TrimPrefix(p, "/"), "/")
			parent := "/"
			info, e := rd.Stat(parent)
			must(e)
			deps[g][i] = append(deps[g][i], info.Ino)
			for _, name := range seg {
				entries[g][i] = append(entries[g][i], ftEntryKey(info.Ino, name))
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
	type lineageState struct {
		value   state
		entries []string
		ids     []uint64
	}
	cache := make([]lineageState, len(paths))
	for i := range paths {
		cache[i] = lineageState{snapshots[0][i], entries[0][i], deps[0][i]}
	}
	total, actual, candidate, coarse, realKeys, rawKeys, refreshDeps := 0, 0, 0, 0, 0, 0, 0
	for g := 1; g < len(roots); g++ {
		a, b := roots[g-1], roots[g]
		keys, e := s.ftDiffKeys(a, b)
		must(e)
		old, e := s.FileTreeOpenReader(a.Tree, a.Gen)
		must(e)
		now, e := s.FileTreeOpenReader(b.Tree, b.Gen)
		must(e)
		changedEntry := map[string]bool{}
		changedTerminal := map[uint64]bool{}
		types := map[uint64]bool{}
		raw := map[uint64]bool{}
		for _, k := range keys {
			raw[ftKeyIno(k)] = true
			rawKeys++
			av, okA, e := old.st.view.get(k)
			must(e)
			bv, okB, e := now.st.view.get(k)
			must(e)
			if okA == okB && bytes.Equal(av, bv) {
				continue
			}
			realKeys++
			ino := ftKeyIno(k)
			switch k[8] {
			case ftKindEntry:
				changedEntry[k] = true
			case ftKindInode:
				changedTerminal[ino] = true
				if !okA || !okB {
					types[ino] = true
					continue
				}
				x, e := ftDecodeInode(av)
				must(e)
				y, e := ftDecodeInode(bv)
				must(e)
				if x.typ != y.typ {
					types[ino] = true
				}
			default:
				changedTerminal[ino] = true
			}
		}
		must(old.Close())
		must(now.Close())
		changedThis, chosenThis := 0, 0
		for i := range paths {
			x := cache[i]
			pick := false
			rawpick := false
			for _, k := range x.entries {
				if changedEntry[k] {
					pick = true
				}
			}
			for _, id := range x.ids {
				if types[id] {
					pick = true
				}
				if raw[id] {
					rawpick = true
				}
			}
			if x.value.yes && changedTerminal[x.value.inode] {
				pick = true
			}
			total++
			if rawpick {
				coarse++
			}
			if x.value != snapshots[g][i] {
				actual++
				changedThis++
				if !pick {
					t.Fatal("old-only false negative", g, paths[i])
				}
			}
			if pick {
				candidate++
				chosenThis++
				cache[i] = lineageState{snapshots[g][i], entries[g][i], deps[g][i]}
				refreshDeps++
			}
			// Never refresh a skipped path; compare retained state/dependencies to independent full native reads.
			got := cache[i]
			if got.value != snapshots[g][i] || !reflect.DeepEqual(got.entries, entries[g][i]) || !reflect.DeepEqual(got.ids, deps[g][i]) {
				t.Fatal("stale cached dependency", g, paths[i], pick)
			}
		}
		t.Logf("edge=%d actual=%d refresh=%d rawkeys=%d", g, changedThis, chosenThis, len(keys))
	}
	if actual != 58 || candidate < actual || candidate >= coarse {
		t.Fatal("nonvacuous exact candidate", actual, candidate, coarse)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual paths=%d roots=%d comparisons=%d state changes=%d old-only exact refresh=%d old-only coarse=%d raw keys=%d truly changed=%d dependency refresh=%d", len(paths), len(roots), total, actual, candidate, coarse, rawKeys, realKeys, refreshDeps)
}
