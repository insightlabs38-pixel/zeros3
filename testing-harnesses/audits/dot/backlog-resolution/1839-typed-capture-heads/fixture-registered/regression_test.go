package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestBacklogNativeTypedCapture1839(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	id := newUUIDv7()
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Create: true, Size: 1 << 20}}})
	ok(e)
	txt := "typed native tree body"
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Create: true, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt}}}}})
	ok(e)
	tr, e := s.FileTreeRootAt(id, 0)
	ok(e)
	v, e := s.VolumeRootAt(id, 0)
	ok(e)
	treeWant := fmt.Sprintf("%x", tr.commit)
	volWant := fmt.Sprintf("%x", v.commit)
	members := []CaptureMember{{Name: "disk", Kind: "volume", ID: id}, {Name: "files", Kind: "tree", ID: id}, {Name: "disk2", Kind: "volume", ID: id}, {Name: "files2", Kind: "tree", ID: id}}
	series := newUUIDv7()
	check := func(c *CaptureResult, wantVol string, made bool) {
		t.Helper()
		if len(c.Members) != 4 {
			t.Fatal(c.Members)
		}
		for _, m := range c.Members {
			want := treeWant
			wantMade := false
			if m.Kind == "volume" {
				want = wantVol
				wantMade = made
			}
			if m.Commitment != want || m.Made != wantMade {
				t.Fatal("typed capture member", m, want, wantMade)
			}
		}
	}
	for range 2 {
		h, e := s.captureHeads(members, false)
		ok(e)
		if len(h) != 2 || h[rootTxnKey(volumeKind, id)].commit != v.commit || h[rootTxnKey(fileTreeKind, id)].commit != tr.commit {
			t.Fatal("typed head census", h)
		}
		c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "typed", Operation: newUUIDv7(), Members: members}, nil)
		ok(e)
		check(c, volWant, false)
		series = c.Series
		got, e := s.CaptureAt(series, 0, true)
		ok(e)
		if len(got.Missing) != 0 {
			t.Fatal(got.Missing)
		}
		vm := make([]ViewMember, 0, 4)
		for _, m := range members {
			vm = append(vm, ViewMember{Name: m.Name, Kind: m.Kind, ID: m.ID})
		}
		view, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: vm}, nil)
		ok(e)
		for _, m := range view.Members {
			want := treeWant
			if m.Kind == "volume" {
				want = volWant
			}
			if m.Commitment != want {
				t.Fatal("typed view", m)
			}
		}
		ok(s.ViewEnd(view.View, nil))
		members[0], members[1] = members[1], members[0]
		members[2], members[3] = members[3], members[2]
	}
	h, e := s.volHandleOpen(volOpenRequest{Volume: id, Mode: "write"})
	ok(e)
	d := h.sess
	p := bytes.Repeat([]byte{0x71}, 4096)
	n, e := d.WriteAt(p, 0)
	ok(e)
	if n != len(p) {
		t.Fatal("write", n)
	}
	c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "typed-session", Operation: newUUIDv7(), Members: members}, nil)
	ok(e)
	vv, e := s.VolumeRootAt(id, 0)
	ok(e)
	check(c, fmt.Sprintf("%x", vv.commit), true)
	_, _, e = s.volHandles.close(h)
	ok(e)
	r, e := s.VolumeOpenReader(id, vv.Gen)
	ok(e)
	b := make([]byte, len(p))
	_, e = r.ReadAt(b, 0)
	ok(e)
	ok(r.Close())
	if !bytes.Equal(p, b) {
		t.Fatal("published volume bytes")
	}
	// Verify exact member commitment and body after reopen, without asserting
	// broader typed retention behavior that this patch does not change.
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	got, e := s.CaptureAt(c.Series, 0, true)
	ok(e)
	if len(got.Missing) != 0 {
		t.Fatal(got.Missing)
	}
	check(got, fmt.Sprintf("%x", vv.commit), true)
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("typed heads, two orderings with aliases, exact live views, active volume capture, distinct Made flags, reopen and deep")
}
