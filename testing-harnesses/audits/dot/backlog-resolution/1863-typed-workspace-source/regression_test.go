package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestBacklogNativeWorkspaceTypedSource1863(t *testing.T) {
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
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Expect: tr1.Gen, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt2}}}}})
	ok(e)
	tr2, e := s.FileTreeRootAt(id, 0)
	ok(e)
	v, e := s.VolumeRootAt(id, 0)
	ok(e)
	mk := func(name, kind string, gen uint64, sum [32]byte) CaptureMember {
		return CaptureMember{Name: name, Kind: kind, ID: id, Generation: gen, Commitment: fmt.Sprintf("%x", sum)}
	}
	ms := []CaptureMember{mk("disk", "volume", v.Gen, v.commit), mk("tree-new", "tree", tr2.Gen, tr2.commit), mk("tree-old", "tree", tr1.Gen, tr1.commit), mk("tree-alias", "tree", tr2.Gen, tr2.commit)}
	// Writer-open indicators and generation commitments are type-specific.
	vw, e := s.VolumeOpenWriter(id, v.Gen)
	ok(e)
	now, e := s.captureSideNow(ms)
	ok(e)
	if !now.open[0] || now.open[1] || now.open[2] || now.open[3] {
		t.Fatalf("typed writer state %v", now.open)
	}
	if now.members[0].Commitment != fmt.Sprintf("%x", v.commit) {
		t.Fatal("volume current")
	}
	for _, m := range now.members[1:] {
		if m.Generation != tr2.Gen || m.Commitment != fmt.Sprintf("%x", tr2.commit) {
			t.Fatal("tree current", m)
		}
	}
	now.hold.close()
	ok(vw.Close())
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
	ok(e)
	verified, e := s.CaptureAt(fork.Series, 0, true)
	ok(e)
	if len(verified.Missing) != 0 || len(fork.Members) != 4 {
		t.Fatal("fork missing", verified.Missing)
	}
	d, n, o, alias := fork.Members[0], fork.Members[1], fork.Members[2], fork.Members[3]
	if d.ID == n.ID || d.ID == o.ID || n.ID == o.ID || n.ID != alias.ID || n.Commitment != alias.Commitment {
		t.Fatal("incorrect source alias", fork.Members)
	}
	readTree := func(m CaptureMember, want string) {
		t.Helper()
		r, e := s.FileTreeOpenReader(m.ID, m.Generation)
		ok(e)
		defer r.Close()
		f, e := r.Open("body")
		ok(e)
		got := make([]byte, len(want))
		n, e := f.ReadAt(got, 0)
		if n != len(got) || e != nil || string(got) != want {
			t.Fatalf("tree data %s %q %v", m.Name, got, e)
		}
	}
	readTree(n, txt2)
	readTree(o, txt)
	readTree(alias, txt2)
	vr, e := s.VolumeOpenReader(d.ID, d.Generation)
	ok(e)
	orig, e := s.VolumeOpenReader(id, v.Gen)
	ok(e)
	x, y := make([]byte, 1<<20), make([]byte, 1<<20)
	_, e = vr.ReadAt(x, 0)
	ok(e)
	_, e = orig.ReadAt(y, 0)
	ok(e)
	if !bytes.Equal(x, y) {
		t.Fatal("volume bytes")
	}
	ok(vr.Close())
	ok(orig.Close())
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("verified independent typed volume=%s tree-new=%s tree-old=%s true alias=%s", d.ID, n.ID, o.ID, alias.ID)
}
