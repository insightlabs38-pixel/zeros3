package main

import (
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeCaptureOperationScope1856(t *testing.T) {
	ok := func(t *testing.T, e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	deep := func(t *testing.T, s *Store) {
		v, e := s.Verify(true)
		ok(t, e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	newTree := func(t *testing.T, s *Store) string { r, e := s.FileTreeCreate(); ok(t, e); return r.Tree }
	edit := func(t *testing.T, s *Store, id, name string) {
		w, e := s.FileTreeOpen(id, 0)
		ok(t, e)
		f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
		ok(t, e)
		_, e = f.WriteAt([]byte("local native "+name), 0)
		ok(t, e)
		ok(t, f.Close())
		_, e = w.Commit()
		ok(t, e)
		ok(t, w.Close())
	}
	t.Run("take", func(t *testing.T) {
		s, e := OpenStore(t.TempDir())
		ok(t, e)
		defer s.Close()
		a, b := newTree(t, s), newTree(t, s)
		q := CaptureRequest{Version: captureVersion, New: true, Name: "take", Series: newUUIDv7(), Operation: newUUIDv7(), Members: []CaptureMember{{Name: "first", Kind: "tree", ID: a}}}
		x, e := s.CaptureTake(q, nil)
		ok(t, e)
		again, e := s.CaptureTake(q, nil)
		ok(t, e)
		if !again.Present || again.Commitment != x.Commitment {
			t.Fatal("exact take retry")
		}
		q.Members = []CaptureMember{{Name: "second", Kind: "tree", ID: b}}
		got, e := s.CaptureTake(q, nil)
		ok(t, e)
		t.Logf("changed take requested=second returned=%s present=%v same=%v", got.Members[0].Name, got.Present, got.Commitment == x.Commitment)
		if !got.Present || got.Commitment != x.Commitment || got.Members[0].Name != "first" {
			t.Fatal("stock changed take not observed")
		}
		deep(t, s)
	})
	t.Run("revert", func(t *testing.T) {
		s, e := OpenStore(t.TempDir())
		ok(t, e)
		defer s.Close()
		id := newTree(t, s)
		series := newUUIDv7()
		first, e := s.CaptureTake(CaptureRequest{Version: captureVersion, New: true, Name: "rev", Series: series, Operation: newUUIDv7(), Members: []CaptureMember{{Name: "filetree", Kind: "tree", ID: id}}}, nil)
		ok(t, e)
		edit(t, s, id, "file")
		second, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, nil)
		ok(t, e)
		q := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: first.Generation}}
		res, e := s.CaptureRevert(t.Context(), q, 1000)
		ok(t, e)
		if res.Capture == nil || res.Capture.Generation <= second.Generation {
			t.Fatal(res)
		}
		same, e := s.CaptureRevert(t.Context(), q, 1000)
		ok(t, e)
		if same.Capture == nil || !same.Capture.Present || same.Capture.Commitment != res.Capture.Commitment {
			t.Fatal("exact revert retry")
		}
		q.Revert = &CaptureRevert{Generation: second.Generation}
		got, e := s.CaptureRevert(t.Context(), q, 1000)
		ok(t, e)
		t.Logf("changed revert requested=%d returned=%s present=%v same=%v", second.Generation, got.Restores, got.Capture.Present, got.Capture.Commitment == res.Capture.Commitment)
		if !got.Capture.Present || got.Capture.Commitment != res.Capture.Commitment || got.Restores != res.Restores {
			t.Fatal("stock changed revert not observed")
		}
		deep(t, s)
	})
	t.Run("apply", func(t *testing.T) {
		s, e := OpenStore(t.TempDir())
		ok(t, e)
		defer s.Close()
		id := newTree(t, s)
		base, e := s.CaptureTake(CaptureRequest{Version: captureVersion, New: true, Name: "base", Series: newUUIDv7(), Operation: newUUIDv7(), Members: []CaptureMember{{Name: "files", Kind: "tree", ID: id}}}, nil)
		ok(t, e)
		of := fmt.Sprintf("%s@%d", base.Series, base.Generation)
		fork := func(name string) *CaptureResult {
			c, e := s.captureFork(t.Context(), &CaptureRequest{Version: captureVersion, New: true, Name: name, Series: newUUIDv7(), Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: of}})
			ok(t, e)
			return c
		}
		dest, a, b := fork("dest"), fork("first"), fork("second")
		edit(t, s, a.Members[0].ID, "first")
		edit(t, s, b.Members[0].ID, "second")
		a2, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: a.Series, Operation: newUUIDv7()}, nil)
		ok(t, e)
		b2, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: b.Series, Operation: newUUIDv7()}, nil)
		ok(t, e)
		q := CaptureRequest{Version: captureVersion, Series: dest.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: fmt.Sprintf("%s@%d", a2.Series, a2.Generation)}}
		res, e := s.CaptureApply(t.Context(), q, 1000)
		ok(t, e)
		if res.Capture == nil || res.Refused != "" {
			t.Fatal("native apply", res)
		}
		same, e := s.CaptureApply(t.Context(), q, 1000)
		ok(t, e)
		if same.Capture == nil || !same.Capture.Present || same.Capture.Commitment != res.Capture.Commitment {
			t.Fatal("exact apply retry")
		}
		q.Apply = &CaptureApply{Of: fmt.Sprintf("%s@%d", b2.Series, b2.Generation)}
		got, e := s.CaptureApply(t.Context(), q, 1000)
		ok(t, e)
		t.Logf("changed apply requested=%s returned=%s present=%v same=%v", q.Apply.Of, got.Applied, got.Capture.Present, got.Capture.Commitment == res.Capture.Commitment)
		if !got.Capture.Present || got.Capture.Commitment != res.Capture.Commitment || got.Applied != res.Applied {
			t.Fatal("stock changed apply not observed")
		}
		deep(t, s)
	})
}
