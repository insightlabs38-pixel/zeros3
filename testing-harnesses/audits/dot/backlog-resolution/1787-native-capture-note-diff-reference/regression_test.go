package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestBacklogNativeCaptureVolumeNoteDiff1787(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(2<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("fixed native content"), 0)
	ok(e)
	a, e := w.CommitNote([]byte(`{"state":"first"}`))
	ok(e)
	ok(w.Close())
	series := newUUIDv7()
	one, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "notes", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: v.Volume}}}, func() {})
	ok(e)
	w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
	ok(e)
	b, e := w.CommitNote([]byte(`{"state":"second"}`))
	ok(e)
	ok(w.Close())
	two, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
	ok(e)
	aa, _, e := s.VolumeDigest(v.Volume, a.Gen)
	ok(e)
	bb, _, e := s.VolumeDigest(v.Volume, b.Gen)
	ok(e)
	if aa != bb || a.commit == b.commit || bytes.Equal(a.Note, b.Note) {
		t.Fatal("not note-only")
	}
	for _, lim := range []int{0, 8} {
		for _, pair := range [][2]uint64{{one.Generation, two.Generation}, {two.Generation, one.Generation}} {
			d, e := s.CaptureDiff(series, pair[0], fmt.Sprint(pair[1]), lim)
			ok(e)
			if len(d.Members) != 1 {
				t.Fatal(d)
			}
			m := d.Members[0]
			if m.Differ != 0 || m.Changed != 0 || m.Resized || len(m.Ranges) != 0 {
				t.Fatal(m)
			}
			t.Logf("noteDiff1787 from=%d to=%d limit=%d equal=%t status=%s needs=%d bytes=%d", pair[0], pair[1], lim, d.Equal, m.Status, d.Needs, d.NeedsBytes)
			if !d.Equal || m.Status != "equal" {
				t.Fatal("stock note-only equality characterization changed", d)
			}
		}
	}
	dry, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, DryRun: true}}, 0)
	ok(e)
	if dry.Changes == nil {
		t.Fatal(dry)
	}
	t.Logf("noteDiff1787 stock revert dry equality=%t roots=%d", dry.Changes.Equal, dry.Roots)
	r, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, Expect: two.Generation}}, 0)
	ok(e)
	if r.Capture == nil || r.Roots != 1 {
		t.Fatal(r)
	}
	head, e := s.VolumeRootAt(v.Volume, 0)
	ok(e)
	if !bytes.Equal(head.Note, a.Note) {
		t.Fatal("actual revert note", string(head.Note), string(a.Note))
	}
	vv, e := s.Verify(true)
	ok(e)
	if !vv.OK() {
		t.Fatal(vv.Issues)
	}
	t.Log("native note-only diff reports equal while actual revert changes note; no data bytes changed")
}
