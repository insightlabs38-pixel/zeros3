package main

import (
	"bytes"
	"testing"
)

func TestBacklogNativeVersionedCaptureRestoreSemantics1750(t *testing.T) {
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
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	a, e := s.PutObject("versioned", "live", []byte("old body"), "text/plain", nil)
	ok(e)
	gone, e := s.PutObject("versioned", "gone", []byte("gone body"), "text/plain", nil)
	ok(e)
	ok(s.DeleteObject("versioned", "gone"))
	marker1 := s.versionMarkerOf("versioned", "gone")
	if marker1 == "" {
		t.Fatal("marker1 missing")
	}
	h, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	series := newUUIDv7()
	one, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "versioned", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "versioned"}, {Name: "volume", Kind: "volume", ID: h.Volume}}}, func() {})
	ok(e)
	ok(s.DeleteObject("versioned", "gone"))
	marker2 := s.versionMarkerOf("versioned", "gone")
	if marker2 == "" || marker2 == marker1 {
		t.Fatal("marker2", marker1, marker2)
	}
	x, e := s.captureSideAt(series, one.Generation)
	ok(e)
	y, e := s.captureSideNow(one.Members)
	ok(e)
	// A new visible marker leaves the captured live-object projection equal.
	if !x.same(y) {
		t.Fatal("unexpected live projection change")
	}
	x.hold.close()
	y.hold.close()
	b, e := s.PutObject("versioned", "live", []byte("new body"), "text/plain", nil)
	ok(e)
	fresh, e := s.PutObject("versioned", "new", []byte("extra body"), "text/plain", nil)
	ok(e)
	w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("new volume"), 0)
	ok(e)
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	two, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
	ok(e)
	req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, Commitment: one.Commitment, Expect: two.Generation}}
	if _, e = s.CaptureRevert(t.Context(), req, 10); e == nil {
		t.Fatal("versioned capture revert should refuse")
	}
	head, e := s.CaptureAt(series, 0, true)
	ok(e)
	if head.Commitment != two.Commitment || len(head.Missing) != 0 {
		t.Fatal(head)
	}
	vh, e := s.VolumeRootAt(h.Volume, 0)
	ok(e)
	if vh.Gen != h.Gen {
		t.Fatal(vh)
	}
	_, body, e := s.GetObject("versioned", "live")
	ok(e)
	if !bytes.Equal(body, []byte("new body")) {
		t.Fatal(body)
	}
	// Existing native per-object restoration provides the intended append-only
	// version semantics, but it cannot be substituted for atomic mixed revert.
	restored, man, e := s.RestoreObjectVersion("versioned", "live", a.manifestUUID)
	ok(e)
	if restored.manifestUUID == a.manifestUUID || restored.manifestUUID == b.manifestUUID || man.VersionID != restored.manifestUUID {
		t.Fatal("new version identity")
	}
	ok(s.DeleteObject("versioned", "new"))
	newMarker := s.versionMarkerOf("versioned", "new")
	if newMarker == "" || newMarker == fresh.manifestUUID {
		t.Fatal(newMarker)
	}
	ids := []struct {
		key, id string
		marker  bool
	}{{"live", a.manifestUUID, false}, {"live", b.manifestUUID, false}, {"live", restored.manifestUUID, false}, {"gone", gone.manifestUUID, false}, {"gone", marker1, true}, {"gone", marker2, true}, {"new", fresh.manifestUUID, false}, {"new", newMarker, true}}
	check := func() {
		for _, i := range ids {
			o, m, e := s.objectVersion("versioned", i.key, i.id)
			if e != nil || o == nil || m != i.marker {
				t.Fatal(i, o, m, e)
			}
		}
		_, body, e := s.GetObject("versioned", "live")
		ok(e)
		if string(body) != "old body" {
			t.Fatal(body)
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	check()
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	check()
	t.Logf("version1750 marker-only change invisible to live snapshot; mixed revert refused without mutation; per-object append-only restored body and all %d visible identities survive reopen", len(ids))
}
