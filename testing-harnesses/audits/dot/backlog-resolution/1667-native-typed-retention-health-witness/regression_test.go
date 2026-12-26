package main

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestBacklogRootHeadWitness1667(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	buf, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	oldV := bytes.Clone(v.raw)
	w, e := s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	_, e = w.WriteAt(buf[:4096], 0)
	ok(e)
	v2, e := w.Commit()
	ok(e)
	ok(w.Close())
	tr, e := s.FileTreeCreate()
	ok(e)
	oldT := bytes.Clone(tr.raw)
	x, e := s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	f, e := x.OpenFile("data", os.O_RDWR|os.O_CREATE, 0600)
	ok(e)
	_, e = f.WriteAt(buf[:4096], 0)
	ok(e)
	ok(f.Close())
	t2, e := x.Commit()
	ok(e)
	ok(x.Close())
	// Actual native old selection was valid when generation2 was present.
	if v2.Gen <= v.Gen || t2.Gen <= tr.Gen {
		t.Fatal("root geometry")
	}
	ok(s.VolumeDelete(v.Volume))
	ok(s.FileTreeDelete(tr.Tree))
	// Exact real committed generation1 bytes reinstalled via existing native
	// publication, as a restored older generation may be. No mutation of it.
	ok(s.publishRoot(volumeKind, v.Volume, v.Gen, oldV, nil))
	ok(s.publishRoot(fileTreeKind, tr.Tree, tr.Gen, oldT, nil))
	for _, a := range []struct {
		k        *rootKind
		id       string
		old, new uint64
		raw      []byte
	}{{volumeKind, v.Volume, v.Gen, v2.Gen, oldV}, {fileTreeKind, tr.Tree, tr.Gen, t2.Gen, oldT}} {
		if e = s.removeRoots(a.k, a.id, []uint64{a.old}, false, a.new); !errors.Is(e, errVolumeBusy) {
			t.Fatal("stale head removal not refused", a.k, e)
		}
		if e = s.removeRoots(a.k, a.id, []uint64{a.old}, false); !errors.Is(e, errVolumeBusy) {
			t.Fatal("unwitnessed head removal not refused", e)
		}
		got, e := os.ReadFile(s.rootPath(a.k, a.id, a.old))
		ok(e)
		if !bytes.Equal(got, a.raw) {
			t.Fatal("restored root changed")
		}
	}
	// Healthy ordinary retention still removes exactly older generations.
	w, e = s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	for i := 0; i < 15; i++ {
		_, e = w.WriteAt(buf[i*4096:(i+1)*4096], 0)
		ok(e)
		_, e = w.Commit()
		ok(e)
	}
	ok(w.Close())
	x, e = s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	for i := 0; i < 15; i++ {
		f, e = x.OpenFile("data", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
		ok(e)
		_, e = f.WriteAt(buf[i*4096:(i+1)*4096], 0)
		ok(e)
		ok(f.Close())
		_, e = x.Commit()
		ok(e)
	}
	ok(x.Close())
	vg, e := s.VolumeGenerations(v.Volume)
	ok(e)
	tg, e := s.FileTreeGenerations(tr.Tree)
	ok(e)
	n, e := s.VolumeRetain(v.Volume, 2)
	ok(e)
	if n != len(vg)-2 {
		t.Fatal("volume retain", n, vg)
	}
	n, e = s.FileTreeRetain(tr.Tree, 2)
	ok(e)
	if n != len(tg)-2 {
		t.Fatal("tree retain", n, tg)
	}
	vg2, e := s.VolumeGenerations(v.Volume)
	ok(e)
	tg2, e := s.FileTreeGenerations(tr.Tree)
	ok(e)
	if !slices.Equal(vg2, vg[len(vg)-2:]) || !slices.Equal(tg2, tg[len(tg)-2:]) {
		t.Fatal("retention changed", vg2, tg2)
	}
	rep, e := s.Verify(true)
	ok(e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	t.Logf("root1667 native stale selection refused for volume and tree; ordinary kept=%v/%v exact deep", vg2, tg2)
}

func TestBacklogTypedRetentionHeadHealth1667(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	_, e = w.WriteAt(bytes.Repeat([]byte{3}, 4096), 0)
	ok(e)
	v2, e := w.Commit()
	ok(e)
	_, e = w.WriteAt(bytes.Repeat([]byte{4}, 4096), 0)
	ok(e)
	v3, e := w.Commit()
	ok(e)
	ok(w.Close())
	tr, e := s.FileTreeCreate()
	ok(e)
	tw, e := s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	f, e := tw.OpenFile("body", os.O_CREATE|os.O_RDWR, 0600)
	ok(e)
	_, e = f.WriteAt([]byte("retained body"), 0)
	ok(e)
	ok(f.Close())
	t2, e := tw.Commit()
	ok(e)
	f, e = tw.OpenFile("body", os.O_RDWR|os.O_TRUNC, 0600)
	ok(e)
	_, e = f.WriteAt([]byte("new head body"), 0)
	ok(e)
	ok(f.Close())
	t3, e := tw.Commit()
	ok(e)
	ok(tw.Close())
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	for _, arm := range []struct {
		kind      *rootKind
		id        string
		old, head uint64
		retain    func(string, int) (int, error)
		list      func(string) ([]uint64, error)
		validate  func() error
	}{
		{volumeKind, v.Volume, v2.Gen, v3.Gen, s.VolumeRetain, s.VolumeGenerations, func() error { _, e := s.VolumeRootAt(v.Volume, v3.Gen); return e }},
		{fileTreeKind, tr.Tree, t2.Gen, t3.Gen, s.FileTreeRetain, s.FileTreeGenerations, func() error { _, e := s.FileTreeRootAt(tr.Tree, t3.Gen); return e }},
	} {
		path := s.rootPath(arm.kind, arm.id, arm.head)
		original, e := os.ReadFile(path)
		ok(e)
		// Controlled local media-damage fixture, not an external attack. The
		// source inode remains a regular file with an invalid root checksum.
		bad := bytes.Clone(original)
		bad[len(bad)-1] ^= 1
		ok(os.WriteFile(path, bad, 0600))
		if arm.validate() == nil {
			t.Fatal("control damaged root was valid")
		}
		removed, err := arm.retain(arm.id, 1)
		live, e := arm.list(arm.id)
		ok(e)
		ok(os.WriteFile(path, original, 0600))
		ok(arm.validate())
		t.Logf("health1667 kind=%s prior=%d head=%d removed=%d retained=%v err=%v", arm.kind.dir, arm.old, arm.head, removed, live, err)
		if err == nil || removed != 0 || !slices.Contains(live, arm.old) || !slices.Contains(live, arm.head) {
			t.Fatal("corrupt head should preserve recoverable root", live, removed, err)
		}
		// Actual unchanged health proof reused across explicit retention calls:
		// alter the checked head between separate locked steps and recheck.
		var proof rootRetentionProof
		// First verify without removal, then mutate the metadata, and attempt
		// to remove the prior generation using the same cached proof.
		s.vols.mu.Lock()
		e = s.checkRetentionRoot(arm.kind, arm.id, arm.head, &proof)
		s.vols.mu.Unlock()
		ok(e)
		ok(os.WriteFile(path, bad, 0600))
		e = s.removeRootsWithProof(arm.kind, arm.id, []uint64{arm.old}, false, &proof, arm.head)
		ok(os.WriteFile(path, original, 0600))
		if e == nil {
			t.Fatal("stale health proof permitted removal")
		}
		live, e = arm.list(arm.id)
		ok(e)
		if !slices.Contains(live, arm.old) {
			t.Fatal("prior good generation lost")
		}
		// Successful normal retention remains possible after repair.
		removed, e = arm.retain(arm.id, 1)
		ok(e)
		if removed != 2 {
			t.Fatal("healthy retention count", removed)
		}
	}
	deep, e = s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
