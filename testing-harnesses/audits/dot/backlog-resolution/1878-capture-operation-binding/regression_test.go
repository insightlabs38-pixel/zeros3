package main

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeCaptureOperationScope1878(t *testing.T) {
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
		old := q.Members
		q.Members = []CaptureMember{{Name: "second", Kind: "tree", ID: b}}
		got, e := s.CaptureTake(q, nil)
		if !errors.Is(e, errCaptureRequestMismatch) || got != nil {
			t.Fatal("changed take", got, e)
		}
		q.Members = old
		got, e = s.CaptureTake(q, nil)
		ok(t, e)
		if !got.Present || got.Commitment != x.Commitment || got.RequestSHA == "" {
			t.Fatal("exact take after conflict")
		}
		cross, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: x.Series, Operation: x.Operation, Revert: &CaptureRevert{Generation: x.Generation}}, 1000)
		if !errors.Is(e, errCaptureRequestMismatch) || cross != nil {
			t.Fatal("cross-kind operation alias", cross, e)
		}
		// Construct an actual legacy record with no new optional receipt.
		legacy := x.CaptureRecord
		legacy.Series, legacy.Operation = newUUIDv7(), newUUIDv7()
		legacy.RequestSHA = ""
		w, e := s.fileTreeNewAs(legacy.Series)
		ok(t, e)
		ok(t, legacy.write(w))
		_, e = w.Commit()
		ok(t, e)
		ok(t, w.Close())
		q.Series, q.Operation = legacy.Series, legacy.Operation
		oldResult, e := s.CaptureTake(q, nil)
		ok(t, e)
		if !oldResult.Present || oldResult.RequestSHA != "" {
			t.Fatal("legacy exact retry")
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
		if !errors.Is(e, errCaptureRequestMismatch) || got != nil {
			t.Fatal("changed revert", got, e)
		}
		q.Revert = &CaptureRevert{Generation: first.Generation}
		got, e = s.CaptureRevert(t.Context(), q, 1000)
		ok(t, e)
		if got.Capture == nil || !got.Capture.Present || got.Capture.Commitment != res.Capture.Commitment || got.Capture.RequestSHA == "" {
			t.Fatal("exact revert after conflict")
		}
		q.Revert.DryRun = true
		again, e := s.CaptureRevert(t.Context(), q, 1000)
		if !errors.Is(e, errCaptureRequestMismatch) || again != nil {
			t.Fatal("dry run request alias", again, e)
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
		dest, a, b := base, fork("first"), fork("second")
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
		if !errors.Is(e, errCaptureRequestMismatch) || got != nil {
			t.Fatal("changed apply", got, e)
		}
		q.Apply = &CaptureApply{Of: fmt.Sprintf("%s@%d", a2.Series, a2.Generation)}
		got, e = s.CaptureApply(t.Context(), q, 1000)
		ok(t, e)
		if got.Capture == nil || !got.Capture.Present || got.Capture.Commitment != res.Capture.Commitment || got.Capture.RequestSHA == "" {
			t.Fatal("exact apply after conflict")
		}

		deep(t, s)
	})
}
