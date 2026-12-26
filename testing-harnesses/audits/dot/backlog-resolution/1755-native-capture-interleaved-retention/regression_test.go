package main

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestBacklogNativeCaptureInterleavedRetention1755(t *testing.T) {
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
	h, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	tr, e := s.FileTreeCreate()
	ok(e)
	edit := func(v string) {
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
	capV, capT := h.Gen, tr.Gen
	series := newUUIDv7()
	r, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "interleaved", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: h.Volume}, {Name: "tree", Kind: "tree", ID: tr.Tree}}}, func() {})
	ok(e)
	// Warm cache before an ordinary generation is appended to the same series.
	named, _, e := s.capturedRoots()
	ok(e)
	if !named[volKey(h.Volume, capV)] || !named[volKey(tr.Tree, capT)] {
		t.Fatal(named)
	}
	edit("two")
	unV, unT := h.Gen, tr.Gen
	edit("tri")
	cw, e := s.FileTreeOpen(series, 0)
	ok(e)
	ok(cw.Remove(captureFile))
	f, e := cw.OpenFile("notes", os.O_RDWR|os.O_CREATE, 0644)
	ok(e)
	_, e = f.WriteAt([]byte("ordinary generation"), 0)
	ok(e)
	ok(f.Close())
	ordinary, e := cw.Commit()
	ok(e)
	ok(cw.Close())
	if _, e = s.CaptureAt(series, ordinary.Gen, false); !errors.Is(e, errCaptureNotSeries) || !errors.Is(e, errVolumeArgument) {
		t.Fatal(e)
	}
	n, e := s.VolumeRetain(h.Volume, 1)
	ok(e)
	if n != 2 {
		t.Fatal("volume removed", n)
	}
	n, e = s.FileTreeRetain(tr.Tree, 1)
	ok(e)
	if n != 2 {
		t.Fatal("tree removed", n)
	}
	if _, e = s.VolumeRootAt(h.Volume, unV); !errors.Is(e, errNoSuchVolume) {
		t.Fatal(e)
	}
	if _, e = s.FileTreeRootAt(tr.Tree, unT); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal(e)
	}
	check := func() {
		x, e := s.CaptureAt(series, r.Generation, true)
		ok(e)
		if x.Commitment != r.Commitment || len(x.Missing) != 0 {
			t.Fatal(x)
		}
		a, e := s.VolumeOpenReader(h.Volume, capV)
		ok(e)
		defer a.Close()
		b := make([]byte, 3)
		_, e = a.ReadAt(b, 0)
		ok(e)
		if string(b) != "one" {
			t.Fatal(b)
		}
		z, e := s.FileTreeOpenReader(tr.Tree, capT)
		ok(e)
		defer z.Close()
		f, e := z.Open("file")
		ok(e)
		_, e = f.ReadAt(b, 0)
		ok(e)
		if string(b) != "one" {
			t.Fatal(b)
		}
		roots, e := s.captureNames()
		ok(e)
		if !slices.Contains(roots[series], archiveRoot{Kind: "volume", ID: h.Volume}) || !slices.Contains(roots[series], archiveRoot{Kind: "tree", ID: tr.Tree}) {
			t.Fatal(roots)
		}
	}
	check()
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	check()
	// A malformed record with a syntactically ordinary error class cannot
	// make the inventory ignore genuine older captures or delete any root.
	bad := r.CaptureRecord
	bad.Generation = ordinary.Gen + 1
	bad.Operation = newUUIDv7()
	bad.Members = append(append([]CaptureMember(nil), bad.Members...), bad.Members[0])
	data, e := json.Marshal(bad)
	ok(e)
	cw, e = s.FileTreeOpen(series, ordinary.Gen)
	ok(e)
	f, e = cw.OpenFile(captureFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	ok(e)
	_, e = f.WriteAt(data, 0)
	ok(e)
	ok(f.Close())
	badHead, e := cw.Commit()
	ok(e)
	ok(cw.Close())
	if _, e = s.CaptureAt(series, badHead.Gen, false); !errors.Is(e, errVolumeArgument) || errors.Is(e, errCaptureNotSeries) {
		t.Fatal("invalid record classification", e)
	}
	edit("end")
	if _, e = s.VolumeRetain(h.Volume, 1); e == nil {
		t.Fatal("retention should refuse invalid capture inventory")
	}
	if _, e = s.captureNames(); e == nil {
		t.Fatal("owner inventory should refuse invalid capture")
	}
	if _, e = s.VolumeRootAt(h.Volume, capV); e != nil {
		t.Fatal("referenced root lost", e)
	}
	ok(s.FileTreeDeleteGeneration(series, ordinary.Gen)) // ordinary non-head, safe
	// Remove invalid record by making the next ordinary generation; retained
	// invalid history still refuses, so explicitly delete only that bad fixture.
	cw, e = s.FileTreeOpen(series, badHead.Gen)
	ok(e)
	ok(cw.Remove(captureFile))
	_, e = cw.Commit()
	ok(e)
	ok(cw.Close())
	ok(s.FileTreeDeleteGeneration(series, badHead.Gen))
	check()
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("interleaved capture1755 exact older native volume/tree survived warm and reopen; unreferenced generations retired; invalid-record retention refused")
}
