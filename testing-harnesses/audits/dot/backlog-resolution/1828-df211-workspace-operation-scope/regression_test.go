package main

import (
	"fmt"
	"testing"
)

func TestBacklogNativeWorkspaceOperationScope1828(t *testing.T) {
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
	req.Fork = &CaptureForkRequest{Of: req.Fork.Of, Only: []string{"second"}}
	other, e := s.captureFork(t.Context(), &req)
	ok(e)
	t.Logf("actual changed workspace retry present=%v requested=second returned=%s same_commit=%v", other.Present, other.Members[0].Name, other.Commitment == x.Commitment)
	if !other.Present || other.Commitment != x.Commitment || len(other.Members) != 1 || other.Members[0].Name != "first" {
		t.Fatal("changed retry did not expose expected scope mismatch", other)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
