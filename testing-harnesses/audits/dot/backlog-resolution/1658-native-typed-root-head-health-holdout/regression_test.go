package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestBacklogTypedRetentionHeadHealth1658(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	_, e = w.WriteAt(bytes.Repeat([]byte{3}, 4096), 0)
	ok(e)
	v2, e := w.Commit()
	ok(e)
	_, e = w.WriteAt(bytes.Repeat([]byte{4}, 4096), 0)
	ok(e)
	v3, e := w.Commit()
	ok(e)
	ok(w.Close())
	tr, e := s.FileTreeCreate()
	ok(e)
	tw, e := s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	f, e := tw.OpenFile("body", os.O_CREATE|os.O_RDWR, 0600)
	ok(e)
	_, e = f.WriteAt([]byte("retained body"), 0)
	ok(e)
	ok(f.Close())
	t2, e := tw.Commit()
	ok(e)
	f, e = tw.OpenFile("body", os.O_RDWR|os.O_TRUNC, 0600)
	ok(e)
	_, e = f.WriteAt([]byte("new head body"), 0)
	ok(e)
	ok(f.Close())
	t3, e := tw.Commit()
	ok(e)
	ok(tw.Close())
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	for _, arm := range []struct {
		kind      *rootKind
		id        string
		old, head uint64
		retain    func(string, int) (int, error)
		list      func(string) ([]uint64, error)
		validate  func() error
	}{
		{volumeKind, v.Volume, v2.Gen, v3.Gen, s.VolumeRetain, s.VolumeGenerations, func() error { _, e := s.VolumeRootAt(v.Volume, v3.Gen); return e }},
		{fileTreeKind, tr.Tree, t2.Gen, t3.Gen, s.FileTreeRetain, s.FileTreeGenerations, func() error { _, e := s.FileTreeRootAt(tr.Tree, t3.Gen); return e }},
	} {
		path := s.rootPath(arm.kind, arm.id, arm.head)
		original, e := os.ReadFile(path)
		ok(e)
		// Controlled local media-damage fixture, not an external attack. The
		// source inode remains a regular file with an invalid root checksum.
		bad := bytes.Clone(original)
		bad[len(bad)-1] ^= 1
		ok(os.WriteFile(path, bad, 0600))
		if arm.validate() == nil {
			t.Fatal("control damaged root was valid")
		}
		removed, err := arm.retain(arm.id, 1)
		live, e := arm.list(arm.id)
		ok(e)
		ok(os.WriteFile(path, original, 0600))
		ok(arm.validate())
		t.Logf("health1658 kind=%s prior=%d head=%d removed=%d retained=%v err=%v", arm.kind.dir, arm.old, arm.head, removed, live, err)
		// Characterization, do not assume intended retention API behavior. Both
		// possible outcomes are explicit; at least the head identity remains.
		if len(live) == 0 || live[len(live)-1] != arm.head {
			t.Fatal(fmt.Sprint("head disappeared", live))
		}
	}
	deep, e = s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
