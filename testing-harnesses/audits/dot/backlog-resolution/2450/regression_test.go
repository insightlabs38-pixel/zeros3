package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"testing"
)

func TestBacklogCausalWorkspaceAliasClosure2450(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	r, e := s.FileTreeCreate()
	must(e)
	apply := func(r *FileTreeRoot, ops ...FileTreeOp) (*FileTreeRoot, error) {
		x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: r.Gen, Commitment: r.commit}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		return x.Root, e
	}
	base, e := apply(r,
		FileTreeOp{Op: "mkdir", Path: "/a", Mode: "0750"}, FileTreeOp{Op: "mkdir", Path: "/b", Mode: "0751"},
		FileTreeOp{Op: "put", Path: "/a/file", Data: raw[0:32768], Mode: "0640"},
		FileTreeOp{Op: "link", Path: "/a/file", To: "/a/inside"}, FileTreeOp{Op: "link", Path: "/a/file", To: "/b/alias"},
		FileTreeOp{Op: "symlink", Path: "/a/sym", Target: "file"},
		FileTreeOp{Op: "setxattr", Path: "/a/file", Name: "user.study", Data: []byte("original")},
		FileTreeOp{Op: "put", Path: "/independent", Data: raw[32768:65536], Mode: "0644"},
		FileTreeOp{Op: "setattr", Path: "/a/file", Mtime: "@1700000001"},
		FileTreeOp{Op: "setattr", Path: "/a/sym", Mtime: "@1700000002"},
		FileTreeOp{Op: "setattr", Path: "/a", Mtime: "@1700000003"}, FileTreeOp{Op: "setattr", Path: "/b", Mtime: "@1700000004"},
		FileTreeOp{Op: "setattr", Path: "/", Mtime: "@1700000005"})
	must(e)
	read := func(rd *FileTreeReader, p string) ([]byte, error) {
		f, e := rd.Open(p)
		if e != nil {
			return nil, e
		}
		return io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	}
	stat := func(rd *FileTreeReader, p string) FileTreeInfo { i, e := rd.Stat(p); must(e); return i }
	src, e := s.FileTreeOpenReader(base.Tree, base.Gen)
	must(e)
	defer src.Close()
	first := stat(src, "/a/file")
	if first.Nlink != 3 || stat(src, "/a/inside").Ino != first.Ino || stat(src, "/b/alias").Ino != first.Ino {
		t.Fatal("actual original aliases")
	}
	// Real selected mutation through an outside alias, and directory rename,
	// plus later unrelated retained work.
	changed, e := apply(base, FileTreeOp{Op: "put", Path: "/b/alias", Data: raw[65536:98304], Mode: "0600"},
		FileTreeOp{Op: "setxattr", Path: "/b/alias", Name: "user.study", Data: []byte("changed")},
		FileTreeOp{Op: "put", Path: "/a/output", Data: raw[98304:131072]},
		FileTreeOp{Op: "rename", Path: "/a", To: "/renamed"}, FileTreeOp{Op: "rename", Path: "/b/alias", To: "/b/moved"})
	must(e)
	head, e := apply(changed, FileTreeOp{Op: "put", Path: "/independent", Data: raw[131072:163840], Mode: "0604", Mtime: "@1700000050"},
		FileTreeOp{Op: "setattr", Path: "/", Mtime: "@1700000051"})
	must(e)
	current, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	must(e)
	defer current.Close()
	m := stat(current, "/b/moved")
	if m.Ino != stat(current, "/renamed/file").Ino || m.Nlink != 3 {
		t.Fatal("actual renamed aliases")
	}
	d, e := s.FileTreeDiff(TransactionFrom{ID: base.Tree, Generation: base.Gen}, TransactionFrom{ID: head.Tree, Generation: head.Gen}, false, 1000)
	must(e)
	t.Logf("actual native diff added=%d removed=%d changed=%d renamed=%d listed=%d", d.Added, d.Removed, d.Changed, d.Renamed, len(d.Changes))
	// A subtree-only rollback from a genuine previous root wrongly leaves
	// a displaced alias and loses cross-boundary identity. Demonstrate on
	// a disposable native fork, never the original working head.
	naive, e := s.FileTreeFork(head.Tree, head.Gen)
	must(e)
	subtree := FileTreeOp{Op: "compose", Path: "/a", All: true, From: &ComposeSource{Tree: base.Tree, Generation: base.Gen, Commitment: fmt.Sprintf("%x", base.commit), Path: "/a"}}
	naive, e = apply(naive, FileTreeOp{Op: "remove", Path: "/renamed", All: true}, subtree)
	must(e)
	nr, e := s.FileTreeOpenReader(naive.Tree, naive.Gen)
	must(e)
	if stat(nr, "/a/file").Nlink != 2 || stat(nr, "/b/moved").Nlink != 1 {
		t.Fatal("naive boundary not observed")
	}
	if b, e := read(nr, "/b/moved"); e != nil || !bytes.Equal(b, raw[65536:98304]) {
		t.Fatal("actual displaced alias not detected")
	}
	must(nr.Close())
	set := func(p string, i FileTreeInfo) FileTreeOp {
		return FileTreeOp{Op: "setattr", Path: p, Mode: fmt.Sprintf("%o", i.Mode), Mtime: i.Mtime.Format("2006-01-02T15:04:05.999999999Z07:00"), UID: &i.UID, GID: &i.GID}
	}
	// Exact explicit affected path/alias group: restore all names and
	// alias connectivity, traverse directory versions as a unit; preserve
	// retained root mtime and unrelated file from the actual final head.
	operations := []FileTreeOp{{Op: "remove", Path: "/renamed", All: true}, {Op: "remove", Path: "/b/moved"}, subtree,
		{Op: "link", Path: "/a/file", To: "/b/alias"},
		set("/a/file", stat(src, "/a/file")), set("/a", stat(src, "/a")), set("/b", stat(src, "/b")), set("/", stat(current, "/"))}
	restored, e := s.FileTreeFork(head.Tree, head.Gen)
	must(e)
	restored, e = apply(restored, operations...)
	must(e)
	check := func(rt *FileTreeRoot) {
		q, e := s.FileTreeOpenReader(rt.Tree, rt.Gen)
		must(e)
		defer q.Close()
		for _, p := range []string{"/a", "/a/file", "/a/inside", "/a/sym", "/b", "/b/alias", "/independent", "/"} {
			want := stat(src, p)
			which := src
			if p == "/" || p == "/independent" {
				want = stat(current, p)
				which = current
			}
			got := stat(q, p)
			if got.Mode != want.Mode || got.Type != want.Type || got.Nlink != want.Nlink || got.UID != want.UID || got.GID != want.GID || got.Size != want.Size || got.Target != want.Target || !got.Mtime.Equal(want.Mtime) {
				t.Fatal("metadata differs", p, got, want)
			}
			x, e := q.Xattrs(p)
			must(e)
			y, e := which.Xattrs(p)
			must(e)
			if !reflect.DeepEqual(x, y) {
				t.Fatal("xattrs differ", p, x, y)
			}
			if got.Type == 0 {
				a, e := read(q, p)
				must(e)
				b, e := read(which, p)
				must(e)
				if !bytes.Equal(a, b) {
					t.Fatal("content differs", p)
				}
			}
		}
		ino := stat(q, "/a/file").Ino
		if stat(q, "/a/inside").Ino != ino || stat(q, "/b/alias").Ino != ino || stat(q, "/a/file").Nlink != 3 {
			t.Fatal("exact alias relation")
		}
		for _, p := range []string{"/renamed", "/b/moved", "/a/output"} {
			if _, e = q.Stat(p); !errors.Is(e, fs.ErrNotExist) {
				t.Fatal("withdrawn name visible", p, e)
			}
		}
	}
	check(restored)
	live, e := s.FileTreeRootAt(head.Tree, 0)
	must(e)
	if live.commit != head.commit {
		t.Fatal("preview changed original")
	}
	restored, e = apply(head, operations...)
	must(e)
	check(restored)
	if restored.Gen != head.Gen+1 {
		t.Fatal("single native publication")
	}
	must(src.Close())
	must(current.Close())
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	src, e = s.FileTreeOpenReader(base.Tree, base.Gen)
	must(e)
	defer src.Close()
	current, e = s.FileTreeOpenReader(head.Tree, head.Gen)
	must(e)
	defer current.Close()
	check(restored)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("actual naive subtree rollback retained displaced alias; explicit closure restored three exact hardlink names, symlink, xattrs, affected directory metadata and retained independent file; native reopen exact")
}
