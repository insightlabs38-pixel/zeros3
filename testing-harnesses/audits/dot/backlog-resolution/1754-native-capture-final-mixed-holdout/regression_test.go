package main

import (
	"errors"
	"os"
	"testing"
)

func TestBacklogNativeFinalCaptureMixedHeads1754(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("fixture"))
	h, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	tr, e := s.FileTreeCreate()
	ok(e)
	edit := func(v string) {
		_, e = s.PutObject("fixture", "file", []byte(v), "", nil)
		ok(e)
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		ok(e)
		_, e = w.WriteAt([]byte(v), 0)
		ok(e)
		h, e = w.Commit()
		ok(e)
		ok(w.Close())
		tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
		ok(e)
		f, e := tw.OpenFile("file", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
		ok(e)
		_, e = f.WriteAt([]byte(v), 0)
		ok(e)
		ok(f.Close())
		tr, e = tw.Commit()
		ok(e)
		ok(tw.Close())
	}
	edit("one")
	series := newUUIDv7()
	q := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "mixed-final", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: h.Volume}, {Name: "tree", Kind: "tree", ID: tr.Tree}}}
	one, e := s.CaptureTake(q, func() {})
	ok(e)
	edit("two")
	q.New = false
	q.Members = nil
	q.Operation = newUUIDv7()
	two, e := s.CaptureTake(q, func() {})
	ok(e)
	first, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, Commitment: one.Commitment, Expect: two.Generation}}, 10)
	ok(e)
	last, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: two.Generation, Commitment: two.Commitment, Expect: first.Capture.Generation}}, 10)
	ok(e)
	var oldV, oldT, newV, newT CaptureMember
	for _, m := range first.Capture.Members {
		if m.Kind == "volume" {
			oldV = m
		}
		if m.Kind == "tree" {
			oldT = m
		}
	}
	for _, m := range last.Capture.Members {
		if m.Kind == "volume" {
			newV = m
		}
		if m.Kind == "tree" {
			newT = m
		}
	}
	if !oldV.Made || !oldT.Made || !newV.Made || !newT.Made {
		t.Fatal("expected made roots")
	}
	vr, e := s.VolumeOpenReader(newV.ID, newV.Generation)
	ok(e)
	treader, e := s.FileTreeOpenReader(newT.ID, newT.Generation)
	ok(e)
	r, e := s.CaptureDelete(series)
	ok(e)
	if r.Captures != 4 || r.Generations != 2 || r.Pending != 0 {
		t.Fatal(r)
	}
	if _, e = s.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal(e)
	}
	if _, e = s.VolumeRootAt(oldV.ID, oldV.Generation); !errors.Is(e, errNoSuchVolume) {
		t.Fatal("old volume", e)
	}
	if _, e = s.FileTreeRootAt(oldT.ID, oldT.Generation); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("old tree", e)
	}
	check := func(vr *VolumeReader, tr *FileTreeReader) {
		b := make([]byte, 3)
		n, e := vr.ReadAt(b, 0)
		if n != 3 || e != nil || string(b) != "two" {
			t.Fatal("volume", n, e, b)
		}
		f, e := tr.Open("file")
		ok(e)
		n, e = f.ReadAt(b, 0)
		if n != 3 || e != nil || string(b) != "two" {
			t.Fatal("tree", n, e, b)
		}
	}
	check(vr, treader)
	ok(vr.Close())
	ok(treader.Close())
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	vr, e = s.VolumeOpenReader(newV.ID, 0)
	ok(e)
	defer vr.Close()
	treader, e = s.FileTreeOpenReader(newT.ID, 0)
	ok(e)
	defer treader.Close()
	check(vr, treader)
	if vr.root.Gen != newV.Generation || treader.root.Gen != newT.Generation {
		t.Fatal("head generation changed")
	}
	_, body, e := s.GetObject("fixture", "file")
	ok(e)
	if string(body) != "two" {
		t.Fatal(body)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("final mixed1754 retired captures=%d snapshot roots=%d nonhead typed=%d preserved live typed heads=2", r.Captures, r.Snapshots, r.Generations)
}
