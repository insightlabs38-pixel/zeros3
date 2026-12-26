package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestBacklogNativeWorkspaceOperationScope1829(t *testing.T) {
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
