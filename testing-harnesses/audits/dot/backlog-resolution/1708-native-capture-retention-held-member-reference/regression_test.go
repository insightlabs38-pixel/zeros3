package main

import (
	"bytes"
	"testing"
)

func TestBacklogNativeCaptureRetentionHeldMember1708(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("left"))
	ok(s.CreateBucket("right"))
	_, e = s.PutObject("left", "file", []byte("first left version"), "", nil)
	ok(e)
	_, e = s.PutObject("right", "file", []byte("first right version"), "", nil)
	ok(e)
	series := newUUIDv7()
	req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "held-member", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "left", Kind: "snapshot", Bucket: "left"}, {Name: "right", Kind: "snapshot", Bucket: "right"}}}
	old, e := s.CaptureTake(req, func() {})
	ok(e)
	_, e = s.PutObject("left", "file", []byte("second left version"), "", nil)
	ok(e)
	_, e = s.PutObject("right", "file", []byte("second right version"), "", nil)
	ok(e)
	req.New = false
	req.Operation = newUUIDv7()
	req.Members = nil
	newer, e := s.CaptureTake(req, func() {})
	ok(e)
	if len(old.Members) != 2 || len(newer.Members) != 2 || old.Generation >= newer.Generation {
		t.Fatal("actual capture")
	}
	// Ordinary reader holds only one old snapshot, while the capture itself
	// is a valid named app state. No external service or data is involved.
	held, e := s.SnapshotOpenView(old.Members[1].ID)
	ok(e)
	rep, e := s.CapturePrune(series, 1)
	ok(e)
	post, e := s.CaptureAt(series, old.Generation, true)
	ok(e)
	current, e := s.CaptureAt(series, newer.Generation, true)
	ok(e)
	if rep.Kept != 1 || len(current.Missing) != 0 {
		t.Fatal("expected held old/current", rep, current.Missing)
	}
	t.Logf("capture1708 held capture retained generation=%d report=%+v missing=%v", old.Generation, rep, post.Missing)
	if len(post.Missing) > 1 {
		t.Fatal("unexpected additional absence", post.Missing)
	}
	// Establish whether earlier ordinary member is still available, without
	// changing the characterization into an assumed implementation contract.
	f, e := s.SnapshotOpenFile(old.Members[0].ID, "file")
	if e == nil {
		buf := make([]byte, len("first left version"))
		n, e := f.ReadAt(buf, 0)
		if n != len(buf) || e != nil || !bytes.Equal(buf, []byte("first left version")) {
			t.Fatal("original bytes")
		}
		f.Close()
	}
	t.Logf("capture1708 first member open=%v", e)
	ok(held.Close())
	retry, e := s.CapturePrune(series, 1)
	ok(e)
	if _, e = s.CaptureAt(series, old.Generation, false); e == nil {
		t.Fatal("old record not retired after release")
	}
	current, e = s.CaptureAt(series, newer.Generation, true)
	ok(e)
	if len(current.Missing) != 0 {
		t.Fatal("newest capture broken")
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("capture1708 retry=%+v newest exact/deep", retry)
}
