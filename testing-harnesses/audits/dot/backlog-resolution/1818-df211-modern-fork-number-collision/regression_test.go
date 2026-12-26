package main

import (
	"bytes"
	"os"
	"testing"
)

func TestBacklogNativeForkNumberCollision1818(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	body := src[:4096]
	base, e := s.FileTreeCreate()
	ok(e)
	left, e := s.FileTreeFork(base.Tree, base.Gen)
	ok(e)
	right, e := s.FileTreeFork(base.Tree, base.Gen)
	ok(e)
	n := max(left.nextIno, right.nextIno) + 32
	if n < ftNumbers || n >= ftNumberEnd {
		t.Fatal("modern fixture number", n)
	}
	makeFile := func(r *FileTreeRoot, name string) *FileTreeRoot {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		ok(e)
		// A test-only skip of empty inode numbers simulates two valid modern
		// branch allocation ranges whose random offsets overlap. All actual
		// file creation, metadata and root publication use the native APIs.
		w.nextIno = n
		f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
		ok(e)
		_, e = f.WriteAt(body, 0)
		ok(e)
		ok(f.Close())
		r, e = w.Commit()
		ok(e)
		ok(w.Close())
		return r
	}
	left = makeFile(left, "left")
	right = makeFile(right, "right")
	before := func(r *FileTreeRoot, name string) FileTreeInfo {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		ok(e)
		defer rd.Close()
		x, e := rd.Stat(name)
		ok(e)
		return x
	}
	l, r := before(left, "left"), before(right, "right")
	if l.Ino != r.Ino || l.Nlink != 1 || r.Nlink != 1 || left.old() || right.old() {
		t.Fatal("not independent contemporary collision", l, r)
	}
	plan, e := s.FileTreeMerge(left.Tree, TreeMergeRequest{From: TransactionFrom{ID: right.Tree, Generation: right.Gen}, Plan: true})
	ok(e)
	t.Logf("stock collision plan status=%s conflicts=%d", plan.Status, len(plan.Conflicts))
	res, e := s.FileTreeMerge(left.Tree, TreeMergeRequest{From: TransactionFrom{ID: right.Tree, Generation: right.Gen}})
	ok(e)
	if res.Status != "merged" {
		t.Fatal("no successful native merge", res)
	}
	rd, e := s.FileTreeOpenReader(left.Tree, 0)
	ok(e)
	a, e := rd.Stat("left")
	ok(e)
	b, e := rd.Stat("right")
	ok(e)
	ok(rd.Close())
	t.Logf("after stock native merge independent names inode=%d/%d nlink=%d/%d", a.Ino, b.Ino, a.Nlink, b.Nlink)
	if a.Ino != b.Ino || a.Nlink != 2 || b.Nlink != 2 {
		t.Fatal("stock did not conflate independent same-body files", a, b)
	}
	w, e := s.FileTreeOpen(left.Tree, 0)
	ok(e)
	f, e := w.OpenFile("left", os.O_RDWR, 0)
	ok(e)
	_, e = f.WriteAt([]byte("changed"), 0)
	ok(e)
	ok(f.Close())
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	rd, e = s.FileTreeOpenReader(left.Tree, 0)
	ok(e)
	g, e := rd.Open("right")
	ok(e)
	buf := make([]byte, len(body))
	_, e = g.ReadAt(buf, 0)
	ok(e)
	ok(rd.Close())
	if !bytes.HasPrefix(buf, []byte("changed")) {
		t.Fatal("unexpected changed right behavior")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
