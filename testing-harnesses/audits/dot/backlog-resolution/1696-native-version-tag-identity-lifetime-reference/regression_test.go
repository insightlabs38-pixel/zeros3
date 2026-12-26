package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeTagIdentity1696(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(e)
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	a, b := source[:128<<10], source[128<<10:256<<10]
	ok(s.CreateBucket("source"))
	ok(s.KeepVersions("source"))
	v1, e := s.PutObject("source", "key", a, "", nil)
	ok(e)
	v2, e := s.PutObject("source", "key", b, "", nil)
	ok(e)
	cur, marker, e := s.objectVersion("source", "key", v1.manifestUUID)
	ok(e)
	if marker || cur.manifestUUID != v1.manifestUUID || cur.manifestSHA256 != v1.manifestSHA256 {
		t.Fatal("retained identity")
	}
	ok(s.CreateBucket("other"))
	ok(s.KeepVersions("other"))
	cp, m, e := s.CopyObject(CopyObjectRequest{SrcBucket: "source", SrcKey: "key", SrcVersion: v1.manifestUUID, DstBucket: "other", DstKey: "copy", Directive: metadataDirectiveCopy})
	ok(e)
	restored, rm, e := s.RestoreObjectVersion("source", "key", v1.manifestUUID)
	ok(e)
	if cp.manifestUUID == v1.manifestUUID || restored.manifestUUID == v1.manifestUUID || cp.manifestUUID == restored.manifestUUID || m.ObjectSHA256 != rm.ObjectSHA256 || m.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(a)) {
		t.Fatal("new logical identities")
	}
	// Non-versioned restore has a different contract: it reuses an exact
	// old manifest rather than minting a new visible logical version.
	ok(s.CreateBucket("plain"))
	p1, e := s.PutObject("plain", "key", a, "", nil)
	ok(e)
	_, e = s.PutObject("plain", "key", b, "", nil)
	ok(e)
	rows, _, e := s.ListVersions("plain", "key")
	ok(e)
	if len(rows) != 1 {
		t.Fatal("history")
	}
	pr, eMan, e := s.RestoreObjectVersion("plain", "key", rows[0].versionID)
	ok(e)
	if pr.manifestUUID != p1.manifestUUID || eMan.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(a)) {
		t.Fatal("plain restore identity")
	}
	// Native scope transfers preserve exact IDs, unlike ordinary copy/restore.
	x, e := s.scopeNow("source", "")
	ok(e)
	rep, e := s.HistoryImport(context.Background(), x.in("imported"), false)
	ok(e)
	if rep.Scope == nil || !rep.Scope.Exact {
		t.Fatal("scope identity")
	}
	imported, im, e := s.HeadObject("imported", "key")
	ok(e)
	if imported.manifestUUID != restored.manifestUUID || imported.manifestSHA256 != restored.manifestSHA256 || im.ObjectSHA256 != rm.ObjectSHA256 {
		t.Fatal("scope ID")
	}
	ok(s.KeepVersions("imported"))
	iv1, mark, e := s.objectVersion("imported", "key", v1.manifestUUID)
	ok(e)
	if mark || iv1.manifestUUID != v1.manifestUUID {
		t.Fatal("imported retained ID")
	}
	// A simple current-manifest key would conflate the two buckets and a
	// create/delete incarnation can repeat the complete (bucket,key,ID).
	ok(s.CreateBucket("single"))
	one, e := s.PutObject("single", "key", a, "", nil)
	ok(e)
	only, e := s.scopeNow("single", "")
	ok(e)
	rep, e = s.HistoryImport(context.Background(), only.in("reused"), false)
	ok(e)
	if rep.Scope == nil || !rep.Scope.Exact {
		t.Fatal("initial reused cut")
	}
	old, _, e := s.HeadObject("reused", "key")
	ok(e)
	s.mu.Lock()
	oldAt := s.buckets["reused"].createdAt
	oldSince := s.buckets["reused"].since
	s.mu.Unlock()
	ok(s.DeleteObject("reused", "key"))
	keep := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "reused", KeepLast: &keep})
	ok(e)
	ok(s.ApplyHistoryPrune(&plan))
	ok(s.DeleteBucket("reused"))
	rep, e = s.HistoryImport(context.Background(), only.in("reused"), false)
	ok(e)
	if rep.Scope == nil || !rep.Scope.Exact {
		t.Fatal("second reused cut")
	}
	fresh, _, e := s.HeadObject("reused", "key")
	ok(e)
	s.mu.Lock()
	newAt := s.buckets["reused"].createdAt
	newSince := s.buckets["reused"].since
	s.mu.Unlock()
	if fresh.manifestUUID != old.manifestUUID || fresh.manifestUUID != one.manifestUUID || fresh.seq == old.seq {
		t.Fatal("recreated ID/root sequence")
	}
	t.Logf("tag1696 actual source old=%s second=%s copy=%s restored=%s plain=%s imported=%s reused=%s root_seq=%d->%d bucket_created=%s->%s bucket_since=%d->%d",
		v1.manifestUUID, v2.manifestUUID, cp.manifestUUID, restored.manifestUUID, pr.manifestUUID, imported.manifestUUID, fresh.manifestUUID, old.seq, fresh.seq, oldAt, newAt, oldSince, newSince)
	// Independent reopen and deep check: logical IDs and original bytes must
	// remain exact; journal seq is not by itself a persisted bucket identity.
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
	for _, v := range []struct {
		bucket, key, id string
		want            []byte
	}{{"source", "key", restored.manifestUUID, a}, {"other", "copy", cp.manifestUUID, a}, {"plain", "key", p1.manifestUUID, a}, {"imported", "key", imported.manifestUUID, a}, {"reused", "key", fresh.manifestUUID, a}} {
		h, m, e := s.HeadObject(v.bucket, v.key)
		ok(e)
		_, body, e := s.GetObject(v.bucket, v.key)
		ok(e)
		if h.manifestUUID != v.id || !bytes.Equal(body, v.want) || m.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(v.want)) {
			t.Fatal("native reopen exact", v.bucket)
		}
	}
	s.mu.Lock()
	since := s.buckets["reused"].since
	created := s.buckets["reused"].createdAt
	s.mu.Unlock()
	t.Logf("tag1696 reopened bucket since=%d created=%s original=%s", since, created, newAt)
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	// Write an ordinary local receipt for the experimental identity matrix;
	// no tag state is written to native store and no deletion policy is changed.
}
