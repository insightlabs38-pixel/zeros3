package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeCaptureRetirementWitness1738(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "file", []byte("same exact root body"), "", nil)
	ok(e)
	id := newUUIDv7()
	ok(s.publishSnapshotOf(id, "fixture"))
	d, frame, e := s.readSnapshotFrame(id)
	ok(e)
	before := fileStampOf(s.snapshotPath(id))
	if before == (fileStamp{}) {
		t.Fatal("missing stamp")
	}
	ok(s.deleteSnapshot(id))
	offer, e := s.snapshotImport(d, frame, nil)
	ok(e)
	if offer.Status != "imported" {
		t.Fatal(offer)
	}
	after := fileStampOf(s.snapshotPath(id))
	if after == (fileStamp{}) || before == after {
		t.Fatal("snapshot incarnation not distinguished")
	}
	_, again, e := s.readSnapshotFrame(id)
	ok(e)
	if !bytes.Equal(frame, again) {
		t.Fatal("portable snapshot changed")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	if fileStampOf(s.snapshotPath(id)) != after {
		t.Fatal("snapshot stamp changed across reopen")
	}
	h, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("typed incarnation"), 0)
	ok(e)
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	p := s.rootPath(volumeKind, h.Volume, h.Gen)
	stamp := fileStampOf(p)
	if stamp == (fileStamp{}) {
		t.Fatal("typed stamp")
	}
	file := filepath.Join(dir, "volume.archive")
	f, e := os.Create(file)
	ok(e)
	_, e = writeArchive(s, nil, []archiveRoot{{Kind: "volume", ID: h.Volume, Generation: h.Gen}}, f, archiveOptions{codec: archGzip, workers: 1})
	ok(e)
	ok(f.Close())
	ok(s.VolumeDelete(h.Volume))
	arch, e := openBundles([]string{file}, true)
	ok(e)
	_, e = s.importArchives(arch, nil)
	ok(e)
	ok(closeBundles(arch))
	stamp2 := fileStampOf(p)
	if stamp2 == (fileStamp{}) || stamp2 == stamp {
		t.Fatal("typed incarnation not distinguished")
	}
	same, e := s.VolumeRootAt(h.Volume, h.Gen)
	ok(e)
	if same.commit != h.commit {
		t.Fatal("typed commitment changed")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	if fileStampOf(p) != stamp2 {
		t.Fatal("typed stamp changed across reopen")
	}
	// A capture alias published after the inventory invalidates a conditional
	// root deletion even though the exact referenced bytes remain unchanged.
	series := newUUIDv7()
	req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "old", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: h.Volume}}}
	old, e := s.CaptureTake(req, func() {})
	ok(e)
	w, e = s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("later"), 4096)
	ok(e)
	head, e := w.Commit()
	ok(e)
	ok(w.Close())
	req.New = false
	req.Operation = newUUIDv7()
	req.Members = nil
	newer, e := s.CaptureTake(req, func() {})
	ok(e)
	_, epoch, e := s.capturedRoots()
	ok(e)
	alias, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "alias", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
	ok(e)
	changed := errors.New("capture inventory changed")
	m := old.Members[0]
	if m.Generation >= head.Gen {
		t.Fatal("expected nonhead")
	}
	e = s.removeRootsIf(volumeKind, m.ID, []uint64{m.Generation}, false, func() error {
		if s.vols.published != epoch {
			return changed
		}
		return nil
	})
	if !errors.Is(e, changed) {
		t.Fatal("stale deletion fence", e)
	}
	for _, c := range []*CaptureResult{old, newer, alias} {
		x, e := s.CaptureAt(c.Series, c.Generation, true)
		ok(e)
		if len(x.Missing) != 0 {
			t.Fatal("capture damaged", x)
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("witness1738 exact snapshot and typed root reincarnation changed native stamp, reopen retained stamp, late capture alias invalidated native conditional root deletion; all captures deep")
}
