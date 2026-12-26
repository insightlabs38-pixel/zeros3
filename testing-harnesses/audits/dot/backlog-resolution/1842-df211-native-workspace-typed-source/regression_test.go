package main

import (
	"fmt"
	"testing"
	"time"
)

func TestBacklogNativeWorkspaceTypedSource1842(t *testing.T) {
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
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Create: true, Size: 1 << 20}}})
	ok(e)
	txt := "old tree contents"
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Create: true, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt}}}}})
	ok(e)
	tr1, e := s.FileTreeRootAt(id, 0)
	ok(e)
	txt2 := "new tree contents"
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt2}}}}})
	ok(e)
	tr2, e := s.FileTreeRootAt(id, 0)
	ok(e)
	v, e := s.VolumeRootAt(id, 0)
	ok(e)
	mk := func(name, kind string, gen uint64, sum [32]byte) CaptureMember {
		return CaptureMember{Name: name, Kind: kind, ID: id, Generation: gen, Commitment: fmt.Sprintf("%x", sum)}
	}
	ms := []CaptureMember{mk("disk", "volume", v.Gen, v.commit), mk("tree-new", "tree", tr2.Gen, tr2.commit), mk("tree-old", "tree", tr1.Gen, tr1.commit), mk("tree-alias", "tree", tr2.Gen, tr2.commit)}
	// Current-side lookup is supposed to describe present state for distinct kinds.
	now, e := s.captureSideNow(ms)
	ok(e)
	defer now.hold.close()
	t.Logf("stock current side volume=%s tree=%s wanted tree=%x", now.members[0].Commitment, now.members[1].Commitment, tr2.commit)
	currentWrong := now.members[0].Commitment == now.members[1].Commitment
	// Use actual native record writer then reader and check all physical roots.
	series := newUUIDv7()
	w, e := s.fileTreeNewAs(series)
	ok(e)
	rec := CaptureRecord{Format: captureFormat, Version: captureVersion, Name: "typed-input", Series: series, Generation: 1, Operation: newUUIDv7(), Created: time.Now().UTC(), Members: ms}
	ok(rec.write(w))
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	before, e := s.CaptureAt(series, 1, true)
	ok(e)
	if len(before.Missing) != 0 {
		t.Fatal("invalid fixture", before.Missing)
	}
	fork, e := s.captureFork(t.Context(), &CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "test-fork", Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: series + "@1"}})
	if e != nil {
		t.Logf("stock explicit fork refused safely: %v", e)
		if !currentWrong {
			t.Fatal("stock current-side type collapse absent")
		}
		return
	}
	verified, e := s.CaptureAt(fork.Series, 0, true)
	ok(e)
	t.Logf("stock fork members: disk=%s new=%s old=%s alias=%s missing=%v", fork.Members[0].ID, fork.Members[1].ID, fork.Members[2].ID, fork.Members[3].ID, verified.Missing)
	if !currentWrong {
		t.Fatal("stock current-side did not collapse typed roots")
	}
	if fork.Members[0].ID != fork.Members[1].ID && fork.Members[1].ID != fork.Members[2].ID {
		t.Fatal("stock fork source deduptype/generation unexpectedly correct")
	}
	// No apply, delete, or maintenance on a possibly inconsistent derived fixture.
}
