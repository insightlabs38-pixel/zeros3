package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogNativeIdentityAliasHistory3902(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	must(w.Mkdir("/d", 0700))
	must(w.Mkdir("/e", 0700))
	write := func(w *FileTree, p string, i int) {
		f, e := w.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(source[i*4096:(i+1)*4096], 0)
		must(e)
		if n != 4096 {
			t.Fatal("source write")
		}
		must(f.Close())
	}
	for i := 0; i < 48; i++ {
		write(w, fmt.Sprintf("/d/f%02d", i), i)
	}
	must(w.Link("/d/f00", "/e/alias"))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	base := root
	roots := []*FileTreeRoot{root}
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	i0, e := rd.Stat("/d/f00")
	must(e)
	must(rd.Close())
	var replaced uint64
	for g := 1; g <= 8; g++ {
		if g == 6 {
			req, e := revertRequest(TransactionRoot{Tree: root.Tree, Expect: root.Gen}, base.Gen)
			must(e)
			_, e = s.Transact(context.Background(), req)
			must(e)
			root, e = s.FileTreeRootAt(root.Tree, 0)
			must(e)
			roots = append(roots, root)
			continue
		}
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		switch g {
		case 1:
			must(w.Rename("/d", "/moved"))
		case 2:
			must(w.Link("/moved/f00", "/e/extra"))
			write(w, "/e/extra", 49)
		case 3:
			must(w.Remove("/e/alias"))
			must(w.Rename("/moved/f00", "/e/alias")) // same identity different alias set
		case 4:
			must(w.Remove("/e/extra"))
			must(w.Remove("/e/alias"))
		case 5:
			write(w, "/e/alias", 0) // same logical body, new inode identity
		case 7:
			write(w, "/e/new-after-revert", 50)
		case 8:
			must(w.Link("/d/f00", "/e/after-revert"))
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
		if g == 5 {
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			x, e := rd.Stat("/e/alias")
			must(e)
			replaced = x.Ino
			must(rd.Close())
			if replaced == i0.Ino {
				t.Fatal("recreated identity reused")
			}
		}
		if g == 7 {
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			x, e := rd.Stat("/e/new-after-revert")
			must(e)
			must(rd.Close())
			if x.Ino == replaced || x.Ino == i0.Ino {
				t.Fatal("revert high-water identity reused")
			}
		}
	}
	type entry struct {
		dir, ino uint64
		name     string
		typ      uint8
	}
	edges := map[string]entry{}
	rd, e = s.FileTreeOpenReader(base.Tree, base.Gen)
	must(e)
	iter := rd.st.view.iter("")
	for iter.next() {
		if iter.key[8] != ftKindEntry {
			continue
		}
		typ, ino, e := ftDecodeEntry(iter.val)
		must(e)
		edges[iter.key] = entry{ftKeyIno(iter.key), ino, iter.key[9:], typ}
	}
	must(iter.err())
	must(rd.Close())
	aliases := func() map[uint64][]string {
		dirs := map[uint64]entry{}
		for _, x := range edges {
			if x.typ == ftDir {
				if _, ok := dirs[x.ino]; ok {
					t.Fatal("multi-directory alias")
				}
				dirs[x.ino] = x
			}
		}
		out := map[uint64][]string{}
		for _, x := range edges {
			if x.typ != ftFile {
				continue
			}
			p := x.name
			dir := x.dir
			for steps := 0; dir != ftRootIno; steps++ {
				if steps > len(dirs) {
					t.Fatal("cycle")
				}
				d, ok := dirs[dir]
				if !ok {
					t.Fatal("missing directory", dir)
				}
				p = d.name + "/" + p
				dir = d.dir
			}
			out[x.ino] = append(out[x.ino], "/"+p)
		}
		for i := range out {
			slices.Sort(out[i])
		}
		return out
	}
	var previous *FileTreeRoot
	changes, total := 0, 0
	for g, r := range roots {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		if previous != nil {
			old, e := s.FileTreeOpenReader(previous.Tree, previous.Gen)
			must(e)
			keys, e := s.ftDiffKeys(previous, r)
			must(e)
			for _, k := range keys {
				if k[8] != ftKindEntry {
					continue
				}
				a, okA, e := old.st.view.get(k)
				must(e)
				b, okB, e := rd.st.view.get(k)
				must(e)
				if okA == okB && bytes.Equal(a, b) {
					continue
				}
				changes++
				if okB {
					typ, ino, e := ftDecodeEntry(b)
					must(e)
					edges[k] = entry{ftKeyIno(k), ino, k[9:], typ}
				} else {
					delete(edges, k)
				}
			}
			must(old.Close())
		}
		expected := map[uint64][]string{}
		must(rd.Walk("/", func(x FileTreeInfo) error {
			if x.Type == 0 {
				expected[x.Ino] = append(expected[x.Ino], "/"+x.Path)
			}
			return nil
		}))
		for id := range expected {
			slices.Sort(expected[id])
			total += len(expected[id])
		}
		got := aliases()
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("alias graph differs generation %d", g)
		}
		oldAliases := got[i0.Ino]
		t.Logf("actual gen=%d trackedInode=%d aliases=%v replacement=%v", r.Gen, i0.Ino, oldAliases, got[replaced])
		if g == 4 || g == 5 {
			if len(oldAliases) != 0 {
				t.Fatal("deleted identity still visible")
			}
		}
		if g == 6 {
			if !reflect.DeepEqual(oldAliases, []string{"/d/f00", "/e/alias"}) {
				t.Fatal("revert exact resurrection")
			}
		}
		must(rd.Close())
		previous = r
	}
	fork, e := s.FileTreeFork(base.Tree, base.Gen)
	must(e)
	fr, e := s.FileTreeOpenReader(fork.Tree, fork.Gen)
	must(e)
	finfo, e := fr.Stat("/d/f00")
	must(e)
	must(fr.Close())
	if fork.Tree == base.Tree || finfo.Ino != i0.Ino || fork.Origin != base.commit {
		t.Fatal("explicit fork identity boundary")
	}
	w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
	must(e)
	write(w, "/e/fork-new", 51)
	fork, e = w.Commit()
	must(e)
	must(w.Close())
	fr, e = s.FileTreeOpenReader(fork.Tree, fork.Gen)
	must(e)
	newF, e := fr.Stat("/e/fork-new")
	must(e)
	must(fr.Close())
	if newF.Ino == i0.Ino || newF.Ino == replaced {
		t.Fatal("branch new identity collision")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual same-tree generations=%d full alias incidences=%d exact edge changes=%d, inherited inode same numeric ID across verified distinct origin trees", len(roots), total, changes)
}
