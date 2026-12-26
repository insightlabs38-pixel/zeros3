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

func TestBacklogUploadSkew1675(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, shape := range []string{"all-one-with-empty-buckets", "98pct-one"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			now := time.Now().UTC()
			names := make([]string, 8)
			for i := range names {
				names[i] = fmt.Sprintf("bucket-%02d", i)
				ok(s.CreateBucket(names[i]))
			}
			const total = 4096
			for i := 0; i < total; i++ {
				b := 0
				if shape == "98pct-one" && i >= 4014 {
					b = 1 + i%7
				}
				_, e := s.createMultipartUpload(names[b], fmt.Sprintf("paths/%02d/body-%d", i%128, i), "", nil, now)
				ok(e)
			}
			reset := func() { s.mu.Lock(); s.resetUploadBucketIndexLocked(); s.mu.Unlock() }
			measure := func(f func()) (time.Duration, uint64) {
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				f()
				d := time.Since(start)
				runtime.ReadMemStats(&b)
				return d, b.TotalAlloc - a.TotalAlloc
			}
			for _, target := range []int{0, 7} {
				for n := 0; n < 3; n++ {
					reset()
					d, a := measure(func() { _, e := s.listMultipartUploadsStock1663(names[target], "paths/03/", "", "", "", 5); ok(e) })
					t.Logf("skew1675 shape=%s cold target=%d stock=true trial=%d ns=%d alloc=%d", shape, target, n, d.Nanoseconds(), a)
					reset()
					d, a = measure(func() { _, e := s.ListMultipartUploads(names[target], "paths/03/", "", "", "", 5); ok(e) })
					t.Logf("skew1675 shape=%s cold target=%d stock=false trial=%d ns=%d alloc=%d", shape, target, n, d.Nanoseconds(), a)
				}
			}
			for _, b := range names {
				for _, prefix := range []string{"", "paths/03/", "paths/"} {
					p, e := s.ListMultipartUploads(b, prefix, "/", "", "", 10)
					ok(e)
					q, e := s.listMultipartUploadsStock1663(b, prefix, "/", "", "", 10)
					ok(e)
					if !reflect.DeepEqual(p, q) {
						t.Fatal("exact native page", b, prefix)
					}
				}
			}
			s.mu.Lock()
			if s.uploadHeavyBucket != names[0] || s.uploadHeavyN < 4014 || s.uploadBucketIndex == nil || s.uploadBucketIndex[names[0]] != nil {
				t.Fatal("dominant bypass not exact")
			}
			s.mu.Unlock()
			for _, mix := range []string{"hot", "cold", "mixed"} {
				for trial, stock := range []bool{true, false, false, true, true, false} {
					d, a := measure(func() {
						for i := 0; i < 256; i++ {
							b := 0
							if mix == "cold" {
								b = 1 + i%7
							} else if mix == "mixed" && i%4 == 0 {
								b = 1 + i%7
							}
							var e error
							if stock {
								_, e = s.listMultipartUploadsStock1663(names[b], "paths/03/", "", "", "", 5)
							} else {
								_, e = s.ListMultipartUploads(names[b], "paths/03/", "", "", "", 5)
							}
							ok(e)
						}
					})
					t.Logf("skew1675 shape=%s mix=%s stock=%v trial=%d ns=%d alloc=%d", shape, mix, stock, trial, d.Nanoseconds(), a)
				}
			}
			// Same final engine, index disabled vs populated, isolate recurring
			// membership bookkeeping during the real journaled write path.
			for trial, indexed := range []bool{false, true, true, false, false, true} {
				reset()
				if indexed {
					_, e := s.ListMultipartUploads(names[7], "", "", "", "", 1)
					ok(e)
				}
				d, a := measure(func() {
					for i := 0; i < 512; i++ {
						b := names[i%8]
						k := fmt.Sprintf("transient/%d", i)
						id, e := s.createMultipartUpload(b, k, "", nil, now)
						ok(e)
						ok(s.AbortMultipartUpload(b, k, id))
					}
				})
				s.mu.Lock()
				if (s.uploadBucketIndex != nil) != indexed || len(s.uploads) != total {
					t.Fatal("bookkeeping geometry")
				}
				s.mu.Unlock()
				t.Logf("skew1675 shape=%s mutate indexed=%v trial=%d ns=%d alloc=%d", shape, indexed, trial, d.Nanoseconds(), a)
			}
			deep, e := s.Verify(true)
			ok(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
func TestBacklogUploadDominanceTransition1675(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	now := time.Now().UTC()
	for i := 0; i < 8; i++ {
		ok(s.CreateBucket(fmt.Sprintf("bucket-%02d", i)))
	}
	type upload struct{ bucket, key, id string }
	var a, b []upload
	add := func(bucket string, i int) upload {
		k := fmt.Sprintf("body/%d", i)
		id, e := s.createMultipartUpload(bucket, k, "", nil, now)
		ok(e)
		return upload{bucket, k, id}
	}
	drop := func(u upload) { ok(s.AbortMultipartUpload(u.bucket, u.key, u.id)) }
	page := func(bucket string) {
		p, e := s.ListMultipartUploads(bucket, "", "", "", "", 10)
		ok(e)
		q, e := s.listMultipartUploadsStock1663(bucket, "", "", "", "", 10)
		ok(e)
		if !reflect.DeepEqual(p, q) {
			t.Fatal("exact transition page")
		}
	}
	for i := 0; i < 400; i++ {
		a = append(a, add("bucket-00", i))
	}
	page("bucket-00")
	s.mu.Lock()
	if s.uploadBucketIndex != nil || s.uploadHeavyBucket != "bucket-00" || s.uploadHeavyN != 400 {
		t.Fatal("hot-only bypass")
	}
	s.mu.Unlock()
	page("bucket-07")
	s.mu.Lock()
	if s.uploadBucketIndex == nil || len(s.uploadBucketIndex) != 0 {
		t.Fatal("empty scoped index")
	}
	s.mu.Unlock()
	for i := 0; i < 450; i++ {
		b = append(b, add("bucket-01", i))
	}
	page("bucket-01")
	s.mu.Lock()
	if s.uploadHeavyBucket != "" || len(s.uploadBucketIndex["bucket-00"]) != 400 || len(s.uploadBucketIndex["bucket-01"]) != 450 {
		t.Fatal("dominance cleared and index rebuilt")
	}
	s.mu.Unlock()
	for _, u := range a[:390] {
		drop(u)
	}
	page("bucket-01")
	page("bucket-00")
	s.mu.Lock()
	if s.uploadHeavyBucket != "bucket-01" || s.uploadHeavyN != 450 || s.uploadBucketIndex["bucket-01"] != nil || len(s.uploadBucketIndex["bucket-00"]) != 10 {
		t.Fatal("new dominant bucket")
	}
	s.mu.Unlock()
	for _, u := range b[:440] {
		drop(u)
	}
	page("bucket-00")
	s.mu.Lock()
	if len(s.uploads) != 20 || s.uploadHeavyBucket != "" || s.uploadBucketIndex != nil {
		t.Fatal("small fallback reset")
	}
	s.mu.Unlock()
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
