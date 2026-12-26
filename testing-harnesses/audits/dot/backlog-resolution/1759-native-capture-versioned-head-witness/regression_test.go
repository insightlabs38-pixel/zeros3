package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func oracleHead1759(t *testing.T, s *Store, bucket, prefix string) string {
	t.Helper()
	x, e := s.scopeNow(bucket, prefix)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	list := prefix
	if list != "" {
		list += "/"
	}
	enc.Encode([]string{"zeros3-s3-version-head-v1", bucket, list})
	i, j := 0, 0
	for i < len(x.d.Entries) || j < len(x.rows) {
		if i < len(x.d.Entries) && (j == len(x.rows) || x.d.Entries[i].Key <= x.rows[j].Key) {
			v := x.d.Entries[i]
			enc.Encode([]string{v.Key, "object", v.ManifestUUID, v.ManifestSHA256})
			i++
			for j < len(x.rows) && x.rows[j].Key == v.Key {
				j++
			}
			continue
		}
		k := x.rows[j].Key
		var last *scopeRow
		for j < len(x.rows) && x.rows[j].Key == k {
			if x.rows[j].VersionID == x.rows[j].ManifestUUID {
				last = &x.rows[j]
			}
			j++
		}
		if last != nil {
			kind := "history-only"
			if last.Size == 0 && last.ContentType == versionMarkerType {
				kind = "marker"
			}
			enc.Encode([]string{k, kind, last.VersionID, last.ManifestSHA256})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
func TestBacklogNativeCaptureVersionHead1759(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var s *Store
	var e error
	var h *VolumeRoot
	armed, fired := false, false
	testHook = func(p string) {
		if p != hookCaptureVersionCut || !armed || fired {
			return
		}
		fired = true
		_, e = s.PutObject("versioned", "p/live", []byte("after"), "", nil)
		ok(e)
		ok(s.DeleteObject("versioned", "p/gone"))
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		ok(e)
		_, e = w.WriteAt([]byte("after"), 0)
		ok(e)
		h, e = w.Commit()
		ok(e)
		ok(w.Close())
	}
	root := t.TempDir()
	s, e = OpenStore(root)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	for i := range 128 {
		for v := range 3 {
			_, e = s.PutObject("versioned", fmt.Sprintf("p/key-%03d", i), []byte(fmt.Sprint(i, v)), "", nil)
			ok(e)
		}
		if i%16 == 0 {
			ok(s.DeleteObject("versioned", fmt.Sprintf("p/key-%03d", i)))
		}
	}
	_, e = s.PutObject("versioned", "p/live", []byte("before"), "", nil)
	ok(e)
	_, e = s.PutObject("versioned", "p/gone", []byte("gone"), "", nil)
	ok(e)
	ok(s.DeleteObject("versioned", "p/gone"))
	_, e = s.PutObject("versioned", "outside", []byte("outside"), "", nil)
	ok(e)
	_, e = s.PutObject("ordinary", "key", []byte("ordinary"), "", nil)
	ok(e)
	h, e = s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("before"), 0)
	ok(e)
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	beforeGen := h.Gen
	before := oracleHead1759(t, s, "versioned", "p")
	series := newUUIDv7()
	q := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "versioned", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "versions", Kind: "snapshot", Bucket: "versioned", Prefix: "p", VersionHead: "caller value"}, {Name: "ordinary", Kind: "snapshot", Bucket: "ordinary"}, {Name: "volume", Kind: "volume", ID: h.Volume}}}
	armed = true
	r, e := s.CaptureTake(q, func() {})
	ok(e)
	armed = false
	if !fired {
		t.Fatal("missing cut")
	}
	member := func(r *CaptureResult, name string) CaptureMember {
		for _, m := range r.Members {
			if m.Name == name {
				return m
			}
		}
		t.Fatal(name)
		return CaptureMember{}
	}
	v := member(r, "versions")
	if v.VersionHead != before || member(r, "ordinary").VersionHead != "" || member(r, "volume").VersionHead != "" || member(r, "volume").Generation != beforeGen {
		t.Fatal(r)
	}
	f, e := s.SnapshotOpenFile(v.ID, "p/live")
	ok(e)
	b := make([]byte, 6)
	_, e = f.ReadAt(b, 0)
	ok(e)
	if string(b) != "before" {
		t.Fatal(b)
	}
	vr, e := s.VolumeOpenReader(h.Volume, beforeGen)
	ok(e)
	_, e = vr.ReadAt(b, 0)
	ok(e)
	ok(vr.Close())
	if string(b) != "before" {
		t.Fatal(b)
	}
	after := oracleHead1759(t, s, "versioned", "p")
	if after == before {
		t.Fatal("witness did not change")
	}
	q.New = false
	q.Members = nil
	q.Operation = newUUIDv7()
	r2, e := s.CaptureTake(q, func() {})
	ok(e)
	if member(r2, "versions").VersionHead != after {
		t.Fatal(r2)
	}
	ok(s.DeleteObject("versioned", "p/gone"))
	markerOnly := oracleHead1759(t, s, "versioned", "p")
	if markerOnly == after {
		t.Fatal("new marker invisible")
	}
	q.Operation = newUUIDv7()
	r3, e := s.CaptureTake(q, func() {})
	ok(e)
	if member(r3, "versions").VersionHead != markerOnly {
		t.Fatal(r3)
	}
	// Existing visible-body diff semantics remain unchanged; version witness is
	// a distinct source receipt, not a new history comparison or revert policy.
	diff, e := s.CaptureDiff(series, r2.Generation, fmt.Sprint(r3.Generation), 10)
	ok(e)
	if !diff.Equal {
		t.Fatal(diff)
	}
	keep, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "kept", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
	ok(e)
	if member(keep, "versions").VersionHead != before {
		t.Fatal(keep)
	}
	// Do not relax owner refusal for versioned restore merely because a
	// current-head commitment can now be recorded.
	if _, e = s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: r.Generation, Commitment: r.Commitment, Expect: r3.Generation}}, 10); e == nil {
		t.Fatal("versioned restore still unsupported")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	for _, want := range []*CaptureResult{r, r2, r3, keep} {
		got, e := s.CaptureAt(want.Series, want.Generation, true)
		ok(e)
		if got.Commitment != want.Commitment || len(got.Missing) != 0 || member(got, "versions").VersionHead != member(want, "versions").VersionHead {
			t.Fatal(got)
		}
	}
	bad := r.CaptureRecord
	bad.Members = append([]CaptureMember(nil), bad.Members...)
	for i := range bad.Members {
		if bad.Members[i].Kind == "volume" {
			bad.Members[i].VersionHead = before
		}
	}
	raw, e := json.Marshal(bad)
	ok(e)
	if _, e = parseCaptureRecord(raw); e == nil {
		t.Fatal("typed witness accepted")
	}
	// Exact old record compatibility by omitting field, no reconstruction.
	for i := range bad.Members {
		bad.Members[i].VersionHead = ""
	}
	raw, e = json.Marshal(bad)
	ok(e)
	if _, e = parseCaptureRecord(raw); e != nil {
		t.Fatal(e)
	}
	vfy, e := s.Verify(true)
	ok(e)
	if !vfy.OK() {
		t.Fatal(vfy.Issues)
	}
	if _, e = s.CaptureAt(series, 999, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal(e)
	}
	t.Log("capture1759 versioned head witness exact across post-cut write and marker-only change, mixed typed cut, alias/reopen; old record compatible, revert refusal retained")
}
