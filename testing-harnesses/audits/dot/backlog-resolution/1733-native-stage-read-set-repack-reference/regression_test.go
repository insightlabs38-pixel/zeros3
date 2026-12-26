package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeStageReadSetRepack1733(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(s.CreateBucket("fixture"))
	for i := range 64 {
		_, e = s.PutObject("fixture", fmt.Sprintf("key-%02d", i), src[i*65536:(i+1)*65536], "application/octet-stream", nil)
		ok(e)
	}
	id := newStageID()
	cr, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
	ok(e)
	_, e = s.PutObject(cr.Bucket, "fixture/key-00", src[4<<20:5<<20], "application/octet-stream", nil)
	ok(e)
	checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
	ok(e)
	if !checked.Ready {
		t.Fatal(checked.Refused)
	}
	base, e := s.lookupObject("fixture", "key-00")
	ok(e)
	staged, e := s.lookupObject(cr.Bucket, "fixture/key-00")
	ok(e)
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	rep, e := s.repack(&rr, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	ok(e)
	t.Logf("stage1733 actual repack %+v", rep)
	if rep.PacksWritten == 0 {
		t.Fatal("physical rewrite did not occur")
	}
	cur, e := s.lookupObject("fixture", "key-00")
	ok(e)
	newStaged, e := s.lookupObject(cr.Bucket, "fixture/key-00")
	ok(e)
	if base.manifestUUID != cur.manifestUUID || base.manifestSHA256 != cur.manifestSHA256 || staged.manifestUUID != newStaged.manifestUUID || staged.manifestSHA256 != newStaged.manifestSHA256 {
		t.Fatal("root changed under physical repack")
	}
	after, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
	ok(e)
	if !after.Ready || after.Prepared != checked.Prepared {
		t.Fatal("physical repack invalidated stage")
	}
	_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: after.Prepared})
	ok(e)
	_, got, e := s.GetObject("fixture", "key-00")
	ok(e)
	if !bytes.Equal(got, src[4<<20:5<<20]) {
		t.Fatal("commit bytes")
	}
	for _, mode := range []string{"same-body", "metadata-only"} {
		id := newStageID()
		cr, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
		ok(e)
		_, e = s.PutObject(cr.Bucket, "fixture/key-01", src[5<<20:6<<20], "application/octet-stream", nil)
		ok(e)
		prev, m, e := s.HeadObject("fixture", "key-01")
		ok(e)
		ctype := "application/octet-stream"
		if mode == "metadata-only" {
			ctype = "text/plain"
		}
		_, e = s.PutObject("fixture", "key-01", src[65536:131072], ctype, nil)
		ok(e)
		next, n, e := s.HeadObject("fixture", "key-01")
		ok(e)
		if m.ObjectSHA256 != n.ObjectSHA256 || prev.manifestUUID == next.manifestUUID {
			t.Fatal("wanted same bytes different native identity", mode)
		}
		result, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if result.Ready || len(result.Conflicts) != 1 {
			t.Fatal("exact read set missed root change", mode, result)
		}
		t.Logf("stage1733 mode=%s same_body=%t same_type=%t exact_conflict=%s", mode, m.ObjectSHA256 == n.ObjectSHA256, m.ContentType == n.ContentType, result.Conflicts[0])
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "discard", Stage: id})
		ok(e)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
