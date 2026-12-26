package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"
)

func epoch1622OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestBacklogLifecycleEpoch1622(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	epoch1622OK(t, e)
	defer s.Close()
	prefix := ""
	days := 100
	newer := 2
	l, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "r", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}, Noncurrent: &lifecycleNoncurrent{Days: &days, Newer: &newer}, Abort: &lifecycleAbortUpload{Days: &days}}}})
	epoch1622OK(t, e)
	now := time.Now().UTC()
	for i := range 32 {
		name := fmt.Sprintf("b%02d", i)
		epoch1622OK(t, s.CreateBucket(name))
		epoch1622OK(t, s.SetLifecycle(name, l))
		_, e = s.PutObject(name, "key", []byte(name), "", nil)
		epoch1622OK(t, e)
	}
	// Drive the actual scheduler without a background wall-clock goroutine.
	r := &lifecycleRunner{s: s, now: func() time.Time { return now }, seen: map[string]*lifecycleSeen{}}
	names, rules, _ := r.due()
	if len(names) != 32 {
		t.Fatal("initial scan", names)
	}
	scan := func(names []string, rules map[string]*lifecycle) {
		for _, name := range names {
			epoch := s.lifecycleEpoch(name)
			rep, e := s.runLifecycle(t.Context(), name, rules[name], now, true, nil)
			epoch1622OK(t, e)
			r.seen[name] = &lifecycleSeen{rules[name], rep, epoch, lifecycleMidnight(now, 0)}
		}
	}
	scan(names, rules)
	wantDue := func(want ...string) {
		names, rules, _ := r.due()
		if !slices.Equal(names, want) {
			t.Fatalf("due %v want %v", names, want)
		}
		scan(names, rules)
	}
	now = now.AddDate(0, 0, 1)
	wantDue()
	// An unrelated bucket's mutation used to rescan all 32 at the
	// next midnight. Exact scoped dirty witness leaves them idle.
	epoch1622OK(t, s.CreateBucket("outside"))
	_, e = s.PutObject("outside", "x", []byte("unrelated"), "", nil)
	epoch1622OK(t, e)
	now = now.AddDate(0, 0, 1)
	wantDue()
	_, e = s.PutObject("b00", "key", []byte("new"), "", nil)
	epoch1622OK(t, e)
	// Daily scheduling remains the same.
	wantDue()
	now = now.AddDate(0, 0, 1)
	wantDue("b00")
	// A version-only prune, a new upload, and enabling versioning are
	// each relevant to their own bucket even without a current PUT.
	epoch1622OK(t, s.KeepVersions("b01"))
	_, e = s.PutObject("b01", "key", []byte("second"), "", nil)
	epoch1622OK(t, e)
	old, _, e2 := s.ListVersions("b01", "key")
	epoch1622OK(t, e2)
	if len(old) != 1 {
		t.Fatal("retained")
	}
	now = now.AddDate(0, 0, 1)
	wantDue("b01")
	rdel := &rootCommitReq{bucket: "b01", key: "key", deleteRoot: true, version: old[0].manifestUUID}
	s.submitRootCommit(rdel)
	epoch1622OK(t, rdel.err)
	id, e := s.CreateMultipartUpload("b02", "upload", "", nil)
	epoch1622OK(t, e)
	epoch1622OK(t, s.KeepVersions("b03"))
	now = now.AddDate(0, 0, 1)
	wantDue("b01", "b02", "b03")
	epoch1622OK(t, s.AbortMultipartUpload("b02", "upload", id))
	now = now.AddDate(0, 0, 1)
	wantDue("b02")
	// Actual completed multipart is an object mutation; part replacement alone
	// does not change upload age or eligibility.
	mp, e := s.CreateMultipartUpload("b05", "multipart", "", nil)
	epoch1622OK(t, e)
	now = now.AddDate(0, 0, 1)
	wantDue("b05")
	body := []byte("completed native part")
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
	epoch1622OK(t, e)
	etag, e := s.commitPart("b05", "multipart", mp, 1, ing)
	epoch1622OK(t, e)
	now = now.AddDate(0, 0, 1)
	wantDue()
	_, _, e = s.CompleteMultipartUpload("b05", "multipart", mp, []completedPart{{PartNumber: 1, ETag: etag}})
	epoch1622OK(t, e)
	now = now.AddDate(0, 0, 1)
	wantDue("b05")
	_, got, e := s.GetObject("b05", "multipart")
	epoch1622OK(t, e)
	if !bytes.Equal(got, body) {
		t.Fatal("complete body")
	}
	// Simulate a mutation after a dry pass but before it records its result.
	// A witness captured before scanning must not forget that late writer.
	oldEpoch := s.lifecycleEpoch("b06")
	rep0, e := s.runLifecycle(t.Context(), "b06", l, now, true, nil)
	epoch1622OK(t, e)
	_, e = s.PutObject("b06", "late", []byte("after pass"), "", nil)
	epoch1622OK(t, e)
	r.seen["b06"] = &lifecycleSeen{l, rep0, oldEpoch, lifecycleMidnight(now, 0)}
	now = now.AddDate(0, 0, 1)
	wantDue("b06")
	// Config pointer changes and explicitly requested all-bucket passes
	// continue to work, independently of mutation epochs.
	days2 := 110
	l2, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "r2", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days2}}}})
	epoch1622OK(t, e)
	epoch1622OK(t, s.SetLifecycle("b04", l2))
	wantDue("b04")
	r.all = true
	names, rules, _ = r.due()
	if len(names) != 32 {
		t.Fatal("explicit all", names)
	}
	scan(names, rules)
	// A genuine future deadline is still honored without dirty writes.
	now = now.AddDate(0, 0, 120)
	names, _, _ = r.due()
	if len(names) != 32 {
		t.Fatal("future deadlines", names)
	}
	rep, e := s.Verify(true)
	epoch1622OK(t, e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	t.Log("epoch1622 actual 32 lifecycle buckets, unrelated writes zero passes, scoped writes/prune/upload/versioning/config/manual/future decisions exact")
	// Direct API callers can reuse an immutable lifecycle pointer. If a
	// bucket disappeared and was recreated between runner observations,
	// the new bucket must not inherit the old bucket's clean decision.
	z, e := OpenStore(t.TempDir())
	epoch1622OK(t, e)
	defer z.Close()
	epoch1622OK(t, z.CreateBucket("reuse"))
	epoch1622OK(t, z.SetLifecycle("reuse", l))
	r2 := &lifecycleRunner{s: z, now: func() time.Time { return now }, seen: map[string]*lifecycleSeen{}}
	nm, rl, _ := r2.due()
	if !slices.Equal(nm, []string{"reuse"}) {
		t.Fatal(nm)
	}
	oldStamp := z.lifecycleEpoch("reuse")
	rr, e := z.runLifecycle(t.Context(), "reuse", rl["reuse"], now, true, nil)
	epoch1622OK(t, e)
	r2.seen["reuse"] = &lifecycleSeen{rl["reuse"], rr, oldStamp, lifecycleMidnight(now, 0)}
	epoch1622OK(t, z.DeleteBucket("reuse"))
	epoch1622OK(t, z.CreateBucket("reuse"))
	_, e = z.PutObject("reuse", "new", []byte("new incarnation"), "", nil)
	epoch1622OK(t, e)
	epoch1622OK(t, z.SetLifecycle("reuse", l))
	now = now.AddDate(0, 0, 1)
	nm, _, _ = r2.due()
	if !slices.Equal(nm, []string{"reuse"}) {
		t.Fatalf("recreated bucket not reconsidered: stamp old=%d new=%d due=%v", oldStamp, z.lifecycleEpoch("reuse"), nm)
	}
}
