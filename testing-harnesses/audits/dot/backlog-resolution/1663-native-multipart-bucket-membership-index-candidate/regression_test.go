package main

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

type listCase1663 struct {
	prefix, delimiter, key, id string
	max                        int
}

func pageCases1663(s *Store, bucket string) []listCase1663 {
	page, _ := s.listMultipartUploadsStock1663(bucket, "", "", "", "", 10)
	q := []listCase1663{{"", "", "", "", 3}, {"paths/", "/", "", "", 5}, {"", "", "", "", 1000}, {"paths/", "", "", "", 7}, {"unicode/", "/", "", "", 1}}
	if page.truncated {
		q = append(q, listCase1663{"", "", page.nextKeyMarker, page.nextUploadIDMarker, 10})
	}
	return q
}
func verifyIndex1663(t *testing.T, s *Store) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uploadBucketIndex == nil {
		t.Fatal("expected indexed workload")
	}
	n := 0
	for b, m := range s.uploadBucketIndex {
		for id, u := range m {
			n++
			if u.bucket != b || u.uploadID != id || s.uploads[id] != u {
				t.Fatal("derived index differs")
			}
		}
	}
	if n != len(s.uploads) {
		t.Fatal("missing authoritative uploads", n, len(s.uploads))
	}
}
func TestBacklogUploadBucketIndex1663(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	now := time.Now().UTC()
	const buckets = 32
	names := make([]string, buckets)
	for i := 0; i < buckets; i++ {
		b := fmt.Sprintf("bucket-%02d", i)
		names[i] = b
		ok(s.CreateBucket(b))
		for j := 0; j < 128; j++ {
			key := fmt.Sprintf("paths/%02d/file-%03d", j%9, j/3)
			if j%13 == 0 {
				key = fmt.Sprintf("unicode/路径/%02d", j/3)
			}
			created := now
			if j%2 == 0 {
				created = now.AddDate(0, 0, -10)
			}
			_, e = s.createMultipartUpload(b, key, "", nil, created)
			ok(e)
		}
	}
	var mem0, mem1 runtime.MemStats
	runtime.ReadMemStats(&mem0)
	start := time.Now()
	_, e = s.ListMultipartUploads(names[0], "", "", "", "", 3)
	ok(e)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&mem1)
	t.Logf("uploads1663 cold actual uploads=%d buckets=%d elapsed_ns=%d alloc=%d", 4096, buckets, elapsed.Nanoseconds(), mem1.TotalAlloc-mem0.TotalAlloc)
	verifyIndex1663(t, s)
	cases := make(map[string][]listCase1663)
	for _, b := range names {
		cases[b] = pageCases1663(s, b)
	}
	check := func(s *Store) {
		for _, b := range names {
			for _, q := range cases[b] {
				a, e := s.listMultipartUploadsStock1663(b, q.prefix, q.delimiter, q.key, q.id, q.max)
				ok(e)
				z, e := s.ListMultipartUploads(b, q.prefix, q.delimiter, q.key, q.id, q.max)
				ok(e)
				if !reflect.DeepEqual(a, z) {
					t.Fatal("native exact list page", b, q)
				}
			}
		}
	}
	check(s)
	run := func(stock bool) (time.Duration, uint64) {
		var a, z runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		for rep := 0; rep < 2; rep++ {
			for _, b := range names {
				for _, q := range cases[b] {
					var e error
					if stock {
						_, e = s.listMultipartUploadsStock1663(b, q.prefix, q.delimiter, q.key, q.id, q.max)
					} else {
						_, e = s.ListMultipartUploads(b, q.prefix, q.delimiter, q.key, q.id, q.max)
					}
					ok(e)
				}
			}
		}
		d := time.Since(start)
		runtime.ReadMemStats(&z)
		return d, z.TotalAlloc - a.TotalAlloc
	}
	for i, stock := range []bool{true, false, false, true, true, false} {
		d, m := run(stock)
		t.Logf("uploads1663 trial=%d stock=%v wall_ns=%d allocation=%d", i, stock, d.Nanoseconds(), m)
	}
	// Native lifecycle and configured maintenance cutoff agree on exact IDs.
	rule := &multipartExpiryRule{Bucket: names[7], Prefix: "paths/", Days: 1}
	due := s.eligibleMultipartExpiry(rule, now, 4096)
	var want, got []string
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -rule.Days)
	s.mu.Lock()
	for id, u := range s.uploads {
		if u.bucket == rule.Bucket && len(u.key) >= len(rule.Prefix) && u.key[:len(rule.Prefix)] == rule.Prefix && u.createdAt.Before(cutoff) {
			want = append(want, id)
		}
	}
	s.mu.Unlock()
	for _, u := range due {
		got = append(got, u.uploadID)
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) || len(got) == 0 {
		t.Fatal("expiry exact IDs")
	}
	prefix := "paths/"
	days := 1
	l, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "abort", Status: "Enabled", Prefix: &prefix, Abort: &lifecycleAbortUpload{Days: &days}}}})
	ok(e)
	ok(s.SetLifecycle(names[7], l))
	dry, e := s.runLifecycle(t.Context(), names[7], l, now, true, nil)
	ok(e)
	actual, e := s.runLifecycle(t.Context(), names[7], l, now, false, nil)
	ok(e)
	if dry.Rules[0].Uploads != int64(len(want)) || actual.Rules[0].Uploads != int64(len(want)) {
		t.Fatal("native lifecycle counts", dry, actual)
	}
	verifyIndex1663(t, s)
	if e = s.DeleteBucket(names[0]); !errors.Is(e, errBucketNotEmpty) {
		t.Fatal("active bucket accepted deletion", e)
	}
	ok(s.CreateBucket("empty-control"))
	ok(s.DeleteBucket("empty-control"))
	x, e := s.scopeNow(names[8], "paths")
	ok(e)
	var seen int
	for _, u := range s.ownUploads(names[8]) {
		if len(u.key) >= 6 && u.key[:6] == "paths/" {
			seen++
		}
	}
	if x.leftOut == nil || x.leftOut.Uploads != seen {
		t.Fatal("scope/owner upload count")
	}
	// Actual complete/abort membership and signed native body proof.
	id, e := s.CreateMultipartUpload(names[5], "completed", "", nil)
	ok(e)
	body := []byte("native multipart completion")
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
	ok(e)
	tag, e := s.commitPart(names[5], "completed", id, 1, ing)
	ok(e)
	_, _, e = s.CompleteMultipartUpload(names[5], "completed", id, []completedPart{{PartNumber: 1, ETag: tag}})
	ok(e)
	_, out, e := s.GetObject(names[5], "completed")
	ok(e)
	if !bytes.Equal(out, body) {
		t.Fatal("complete body")
	}
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if _, e := s.ListMultipartUploads(names[(i+j)%buckets], "paths/", "/", "", "", 5); e != nil {
					errs <- e
					return
				}
			}
		}(i)
	}
	for i := 0; i < 24; i++ {
		id, e := s.CreateMultipartUpload(names[i%buckets], fmt.Sprintf("transient/%d", i), "", nil)
		ok(e)
		ok(s.AbortMultipartUpload(names[i%buckets], fmt.Sprintf("transient/%d", i), id))
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		ok(e)
	}
	verifyIndex1663(t, s)
	check(s)
	ok(s.nsPublishNow(0))
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
	check(s)
	verifyIndex1663(t, s)
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("uploads1663 actual lifecycle removed=%d native checkpoint/reopen exact; concurrent list/create/abort and complete exact", len(want))
}
func TestBacklogUploadBucketSparse1663(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("only"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 300; i++ {
		if _, e = s.CreateMultipartUpload("only", fmt.Sprint(i), "", nil); e != nil {
			t.Fatal(e)
		}
	}
	a, e := s.listMultipartUploadsStock1663("only", "", "", "", "", 30)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.ListMultipartUploads("only", "", "", "", "", 30)
	if e != nil || !reflect.DeepEqual(a, b) || s.uploadBucketIndex != nil {
		t.Fatal("single bucket fallback", e)
	}
}
