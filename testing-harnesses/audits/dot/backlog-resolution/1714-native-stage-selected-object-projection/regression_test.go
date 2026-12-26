package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
)

func TestBacklogNativeStageSelectedProjection1714(t *testing.T) {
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
	body := func(i int) []byte { return bytes.Repeat([]byte(fmt.Sprintf("projection-fixture-%04d/", i)), 1024) }
	put := func(bucket, k string, i int) { t.Helper(); _, e := s.PutObject(bucket, k, body(i), "", nil); ok(e) }
	ok(s.CreateBucket("scope"))
	for i, k := range []string{"keep", "write", "delete", "unrelated", "both"} {
		put("scope", "prefix/"+k, i)
	}
	// A large genuine catalog, plus a key beyond scope.
	for i := range 520 {
		put("scope", fmt.Sprintf("prefix/inventory-%04d", i), i%13)
	}
	put("scope", "outside", 10)
	id := newStageID()
	cr, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://scope/prefix"}})
	ok(e)
	_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "edit", Stage: id, Delete: []string{"s3://scope/prefix/delete", "s3://scope/prefix/both"}})
	ok(e)
	put(cr.Bucket, "scope/prefix/write", 20)
	put(cr.Bucket, "scope/prefix/new", 21)
	put(cr.Bucket, "scope/prefix/both", 22)
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	names := []StagePreviewName{}
	for _, k := range []string{"keep", "write", "delete", "new", "unrelated", "both", "absent", "inventory-0519", "write"} {
		names = append(names, StagePreviewName{"scope", "prefix/" + k})
	}
	got, e := s.StagePreviewObjects(t.Context(), id, names)
	ok(e)
	if len(got) != len(names) {
		t.Fatal("length")
	}
	expected := []string{"keep", "write", "delete", "write", "keep", "write", "keep", "keep", "write"}
	for i, x := range got {
		if x.Name != names[i] || x.Change != expected[i] || x.Conflict {
			t.Fatal(i, x)
		}
	}
	if got[2].Projected != nil || got[3].Base != nil || got[6].Projected != nil || *got[1].Projected != *got[8].Projected {
		t.Fatal("presence or duplicate")
	}
	checkEntry := func(x *snapshotEntryV1, b, k string) {
		t.Helper()
		o, e := s.lookupObject(b, k)
		ok(e)
		if x == nil || x.ManifestUUID != o.manifestUUID || x.ManifestSHA256 != hex.EncodeToString(o.manifestSHA256[:]) || x.Size != o.size || x.ETag != o.etag || x.ContentType != o.contentType {
			t.Fatal("identity", k, x)
		}
	}
	checkEntry(got[1].Projected, cr.Bucket, "scope/prefix/write")
	checkEntry(got[5].Projected, cr.Bucket, "scope/prefix/both")
	checkEntry(got[0].Projected, "scope", "prefix/keep")
	put("scope", "prefix/unrelated", 30)
	got, e = s.StagePreviewObjects(t.Context(), id, names)
	ok(e)
	if got[4].Conflict || got[4].Base.ManifestSHA256 == got[4].Projected.ManifestSHA256 {
		t.Fatal("partial projection must merge unrelated live")
	}
	checkEntry(got[4].Projected, "scope", "prefix/unrelated")
	_, e = s.StagePreviewObjects(t.Context(), id, []StagePreviewName{{"scope", "outside"}})
	if e == nil {
		t.Fatal("out of scope")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, e = s.StagePreviewObjects(ctx, id, names)
	if !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
	checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
	ok(e)
	if !checked.Ready {
		t.Fatal(checked.Refused)
	}
	_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
	ok(e)
	for _, x := range got {
		if x.Projected == nil {
			if _, e = s.lookupObject(x.Name.Bucket, x.Name.Key); !errors.Is(e, errNoSuchKey) {
				t.Fatal("expected absent", x.Name, e)
			}
			continue
		}
		checkEntry(x.Projected, x.Name.Bucket, x.Name.Key)
	}
	for k, i := range map[string]int{"write": 20, "new": 21, "both": 22, "unrelated": 30} {
		_, b, e := s.GetObject("scope", "prefix/"+k)
		ok(e)
		if sha256.Sum256(b) != sha256.Sum256(body(i)) {
			t.Fatal("body", k)
		}
	}
	_, e = s.StagePreviewObjects(t.Context(), id, names)
	if e == nil {
		t.Fatal("committed stage")
	}
	id2 := newStageID()
	cr, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id2, Scopes: []string{"s3://scope/prefix"}})
	ok(e)
	_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "edit", Stage: id2, Whole: "s3://scope/prefix"})
	ok(e)
	put(cr.Bucket, "scope/prefix/write", 23)
	put("scope", "prefix/unrelated", 31)
	got, e = s.StagePreviewObjects(t.Context(), id2, names)
	ok(e)
	if !got[4].Conflict || got[1].Conflict {
		t.Fatal("whole selected conflicts", got[4], got[1])
	}
	checked, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id2})
	ok(e)
	if checked.Ready {
		t.Fatal("whole ready despite unrelated change")
	}
	// A changed selected staged key conflicts even under a partial scope.
	id3 := newStageID()
	cr, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id3, Scopes: []string{"s3://scope/prefix"}})
	ok(e)
	put(cr.Bucket, "scope/prefix/write", 24)
	put("scope", "prefix/write", 25)
	got, e = s.StagePreviewObjects(t.Context(), id3, names)
	ok(e)
	if !got[1].Conflict || got[4].Conflict {
		t.Fatal("partial selected conflict")
	}
	for _, id := range []string{id, id2, id3} {
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "discard", Stage: id})
		ok(e)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("stage1714 exact selected base/live/staged identities, 520 catalog entries, partial commit body equality, selected whole and partial conflicts, reopen, cancellation, deep")
}
