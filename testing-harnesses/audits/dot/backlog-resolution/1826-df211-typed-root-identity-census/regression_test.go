package main

import (
	"testing"
)

func TestBacklogNativeTypedIdentityCensus1826(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	id := newUUIDv7()
	// Two independently typed native roots using the same caller-supplied
	// opaque identifier. RootTxnKey explicitly distinguishes their kinds.
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Create: true, Size: 1 << 20}}})
	ok(e)
	text := "typed-tree-content"
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Create: true, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &text}}}}})
	ok(e)
	v, e := s.VolumeRootAt(id, 0)
	ok(e)
	r, e := s.FileTreeRootAt(id, 0)
	ok(e)
	if v.Volume != id || r.Tree != id || v.commit == r.commit {
		t.Fatal("native separate typed roots not established")
	}
	ms := []CaptureMember{{Name: "disk", Kind: "volume", ID: id}, {Name: "files", Kind: "tree", ID: id}}
	ok(captureCheckMembers(ms))
	heads, e := s.captureHeads(ms, false)
	ok(e)
	t.Logf("both native root kinds independently exist, validated capture member count=%d, captured head map entries=%d", len(ms), len(heads))
	if len(heads) != 1 {
		t.Fatal("no untyped key collapse", len(heads))
	}
	cap := s.captureVolumes(nil)
	n := 0
	for _, x := range cap.roots {
		if x.key == volKey(id, v.Gen) {
			n++
			t.Logf("same physical generation key kind=%s", x.kind())
		}
	}
	if v.Gen == r.Gen && n != 2 {
		t.Fatal("expected separate captured typed root records", n)
	}
	// Only inventory/lookup behavior is measured. No maintenance or user
	// store mutation beyond this disposable native fixture.
}
