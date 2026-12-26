package main

import (
	"errors"
	"testing"
)

func TestBacklogNativeLiveSessionTransactionBoundary1761(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var s *Store
	var h *volHandle
	var e error
	armed, fired := false, false
	testHook = func(p string) {
		if armed && !fired && p == hookCaptureMembers {
			fired = true
			_, e = h.sess.WriteAt([]byte("late"), 8192)
			ok(e)
		}
	}
	root := t.TempDir()
	s, e = OpenStore(root)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	ok(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "key", []byte("original"), "", nil)
	ok(e)
	v, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	h, e = s.volHandleOpen(volOpenRequest{Volume: v.Volume, Mode: "write", Generation: v.Gen})
	ok(e)
	_, e = h.sess.WriteAt([]byte("flushed"), 0)
	ok(e)
	ok(h.sess.Flush())
	_, e = h.sess.WriteAt([]byte("pending"), 4096)
	ok(e)
	tree := newUUIDv7()
	text := "application tree"
	q := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://fixture/key", Base64: []byte("transaction")}}, Roots: []TransactionRoot{{Volume: v.Volume, Expect: v.Gen, Write: []TransactionWrite{{Offset: 12288, Ranges: []RootRange{{Data: []byte("txn")}}}}}, {Tree: tree, Create: true, Do: []FileTreeOp{{Op: "put", Path: "state", Text: &text}}}}}
	if _, e = s.Transact(t.Context(), q); !errors.Is(e, errVolumeBusy) {
		t.Fatal("live writer must refuse", e)
	}
	_, body, e := s.GetObject("fixture", "key")
	ok(e)
	if string(body) != "original" {
		t.Fatal(body)
	}
	if _, e = s.FileTreeRootAt(tree, 0); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal(e)
	}
	series := newUUIDv7()
	armed = true
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "live", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: v.Volume}}}, func() {})
	ok(e)
	armed = false
	if !fired {
		t.Fatal("late edit not made")
	}
	var g uint64
	for _, m := range cap.Members {
		if m.Kind == "volume" {
			g = m.Generation
		}
	}
	if g <= v.Gen {
		t.Fatal("capture did not publish live checkpoint")
	}
	read := func(r interface {
		ReadAt([]byte, int64) (int, error)
	}, off int64, want string) {
		b := make([]byte, len(want))
		n, e := r.ReadAt(b, off)
		if n != len(want) || e != nil || string(b) != want {
			t.Fatal(off, b, e)
		}
	}
	cr, e := s.VolumeOpenReader(v.Volume, g)
	ok(e)
	read(cr, 0, "flushed")
	read(cr, 4096, "pending")
	read(cr, 8192, "\x00\x00\x00\x00")
	ok(cr.Close())
	read(h.sess, 0, "flushed")
	read(h.sess, 4096, "pending")
	read(h.sess, 8192, "late")
	ok(h.sess.Flush())
	published, seq, e := h.sess.Publish()
	ok(e)
	if published.Gen <= g || seq < 3 {
		t.Fatal(published, seq)
	}
	q.Roots[0].Expect = published.Gen
	if _, e = s.Transact(t.Context(), q); !errors.Is(e, errVolumeBusy) {
		t.Fatal("published but live handle must refuse", e)
	}
	closed, closedSeq, e := s.volHandles.close(h)
	ok(e)
	if closed.Gen != published.Gen || closedSeq != seq {
		t.Fatal(closed, closedSeq)
	}
	res, e := s.Transact(t.Context(), q)
	ok(e)
	if len(res.Roots) != 2 || res.Roots[0].Generation != published.Gen+1 {
		t.Fatal(res)
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	cr, e = s.VolumeOpenReader(v.Volume, g)
	ok(e)
	read(cr, 0, "flushed")
	read(cr, 4096, "pending")
	read(cr, 8192, "\x00\x00\x00\x00")
	ok(cr.Close())
	latest, e := s.VolumeOpenReader(v.Volume, 0)
	ok(e)
	defer latest.Close()
	read(latest, 0, "flushed")
	read(latest, 4096, "pending")
	read(latest, 8192, "late")
	read(latest, 12288, "txn")
	_, body, e = s.GetObject("fixture", "key")
	ok(e)
	if string(body) != "transaction" {
		t.Fatal(body)
	}
	treader, e := s.FileTreeOpenReader(tree, 0)
	ok(e)
	defer treader.Close()
	f, e := treader.Open("state")
	ok(e)
	read(f, 0, text)
	got, e := s.CaptureAt(series, cap.Generation, true)
	ok(e)
	if len(got.Missing) != 0 || got.Commitment != cap.Commitment {
		t.Fatal(got)
	}
	verify, e := s.Verify(true)
	ok(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("live1761 capture gen=%d later session gen=%d seq=%d atomic after close gen=%d", g, published.Gen, seq, res.Roots[0].Generation)
}
