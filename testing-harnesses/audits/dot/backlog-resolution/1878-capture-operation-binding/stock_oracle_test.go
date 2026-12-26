package main

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeWorkspaceOperationScope1878(t *testing.T) {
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
	a, e := s.FileTreeCreate()
	ok(e)
	b, e := s.FileTreeCreate()
	ok(e)
	series, work, op := newUUIDv7(), newUUIDv7(), newUUIDv7()
	base, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "base", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "first", Kind: "tree", ID: a.Tree}, {Name: "second", Kind: "tree", ID: b.Tree}}}, func() {})
	ok(e)
	req := CaptureRequest{Version: captureVersion, Series: work, New: true, Name: "branch", Operation: op, Fork: &CaptureForkRequest{Of: fmt.Sprintf("%s@%d", series, base.Generation), Only: []string{"first"}}}
	x, e := s.captureFork(t.Context(), &req)
	ok(e)
	if len(x.Members) != 1 || x.Members[0].Name != "first" {
		t.Fatal("first fork", x)
	}
	same, e := s.captureFork(t.Context(), &req)
	ok(e)
	if !same.Present || same.Commitment != x.Commitment {
		t.Fatal("exact retry", same)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	same, e = s.captureFork(t.Context(), &req)
	ok(e)
	if !same.Present || same.Commitment != x.Commitment || same.RequestSHA == "" {
		t.Fatal("durable exact request receipt", same)
	}
	old := req.Fork
	req.Fork = &CaptureForkRequest{Of: old.Of, Only: []string{"second"}}
	other, e := s.captureFork(t.Context(), &req)
	if !errors.Is(e, errTransactionCond) || other != nil {
		t.Fatal("changed request not refused", other, e)
	}
	req.Fork = old
	same, e = s.captureFork(t.Context(), &req)
	ok(e)
	if !same.Present || same.Commitment != x.Commitment {
		t.Fatal("exact retry changed")
	}
	t.Log("durable exact fork request receipt rejects changed member selection")
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestBacklogNativeWorkspaceRequestReceiptLifecycle1878(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	a, e := s.FileTreeCreate()
	ok(e)
	b, e := s.FileTreeCreate()
	ok(e)
	base, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "base", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "first", Kind: "tree", ID: a.Tree}, {Name: "second", Kind: "tree", ID: b.Tree}}}, nil)
	ok(e)
	of := fmt.Sprintf("%s@%d", base.Series, base.Generation)
	fork := func(name string) (CaptureRequest, *CaptureResult) {
		q := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: name, Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: of, Only: []string{"first", "second"}}}
		f, e := s.captureFork(t.Context(), &q)
		ok(e)
		if f.RequestSHA == "" || len(f.Members) != 2 {
			t.Fatal("initial receipt")
		}
		return q, f
	}
	q, f := fork("first-branch")
	equiv := q
	equiv.Fork = &CaptureForkRequest{Of: of, Only: []string{"second", "first", "second"}}
	retry, e := s.captureFork(t.Context(), &equiv)
	ok(e)
	if !retry.Present || retry.Commitment != f.Commitment {
		t.Fatal("same set", retry)
	}
	keep, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "kept", Operation: newUUIDv7(), Of: f.Series + "@1"}, nil)
	ok(e)
	if keep.RequestSHA == "" || keep.RequestSHA == f.RequestSHA || keep.Fork != nil {
		t.Fatal("keep inherited unrelated receipt", keep)
	}
	rv, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: f.Series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 1}}, 1000)
	ok(e)
	if rv.Capture == nil || rv.Capture.Generation != 2 || rv.Capture.RequestSHA == "" || rv.Capture.RequestSHA == f.RequestSHA {
		t.Fatal("revert inherited initial receipt", rv)
	}
	later := q
	later.Operation = rv.Capture.Operation
	old, e := s.captureFork(t.Context(), &later)
	if !errors.Is(e, errTransactionCond) || old != nil {
		t.Fatal("later operation was not fork", old, e)
	}
	_, dest := fork("destination")
	savedOf := of
	of = fmt.Sprintf("%s@%d", dest.Series, dest.Generation)
	_, from := fork("source")
	of = savedOf
	// Actual direct fork has one changed ordinary file, destination unchanged.
	m := from.Members[0]
	if m.Name != "first" {
		t.Fatal("unexpected order", m)
	}
	w, e := s.FileTreeOpen(m.ID, 0)
	ok(e)
	file, e := w.OpenFile("new-body", os.O_CREATE|os.O_RDWR, 0644)
	ok(e)
	_, e = file.WriteAt([]byte("new sibling file"), 0)
	ok(e)
	ok(file.Close())
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	from2, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: from.Series, Operation: newUUIDv7()}, nil)
	ok(e)
	applied, e := s.captureApply(t.Context(), &CaptureRequest{Version: captureVersion, Series: dest.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: fmt.Sprintf("%s@%d", from2.Series, from2.Generation)}}, 1000)
	ok(e)
	if applied.Capture == nil || applied.Refused != "" || applied.Capture.RequestSHA == "" || applied.Capture.RequestSHA == dest.RequestSHA {
		t.Fatal("apply inherited initial receipt", applied)
	}
	// Actual native writer/parser of a legacy initial fork record. Distinct
	// series and op, no request hash, same recorded source and native members.
	legacy := f.CaptureRecord
	legacy.Series, legacy.Operation = newUUIDv7(), newUUIDv7()
	legacy.RequestSHA = ""
	legacyTree, e := s.fileTreeNewAs(legacy.Series)
	ok(e)
	ok(legacy.write(legacyTree))
	_, e = legacyTree.Commit()
	ok(e)
	ok(legacyTree.Close())
	legacyQ := q
	legacyQ.Series, legacyQ.Operation = legacy.Series, legacy.Operation
	prior, e := s.captureFork(t.Context(), &legacyQ)
	ok(e)
	if !prior.Present || prior.RequestSHA != "" {
		t.Fatal("legacy initial receipt", prior)
	}
	for _, x := range []*CaptureResult{keep, rv.Capture, applied.Capture, prior} {
		got, e := s.CaptureAt(x.Series, x.Generation, true)
		ok(e)
		if len(got.Missing) != 0 || got.RequestSHA != x.RequestSHA {
			t.Fatal("native persisted lifecycle", got)
		}
	}
	verified, e := s.Verify(true)
	ok(e)
	if !verified.OK() {
		t.Fatal(verified.Issues)
	}
	t.Log("exact equivalent set, keep, revert, sibling apply, later operation refusal, legacy initial receipt and deep")
}
