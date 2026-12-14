package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMA3219EligibilityMemo(t *testing.T) {
	path := t.TempDir()
	s, e := OpenStore(path)
	mustOK(t, e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("other"))
	day := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	rule := &multipartExpiryRule{Bucket: "b", Prefix: "target/", Days: 1}
	var memo ma3219ExpiryMemo
	check := func(r *multipartExpiryRule, n time.Time, expected bool) {
		t.Helper()
		want := len(s.eligibleMultipartExpiry(r, n, 1)) > 0
		if got := memo.due(s, r, n); got != want || got != expected {
			t.Fatalf("memo=%v oracle=%v expect=%v at %s rule=%+v", got, want, expected, n, r)
		}
	}
	create := func(bucket, key string, n time.Time) string {
		u, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, n)
		mustOK(t, e)
		return u
	}
	check(nil, day, false)
	check(rule, day, false)
	create("other", "target/stale", day.Add(-48*time.Hour))
	create("b", "elsewhere/stale", day.Add(-48*time.Hour))
	check(rule, day, false)
	old := create("b", "target/same", day.Add(-24*time.Hour))
	young := create("b", "target/same", day.Add(time.Hour))
	check(rule, day, false)
	check(rule, day.Add(24*time.Hour-time.Nanosecond), false)
	check(rule, day.Add(24*time.Hour), true)
	check(rule, day, false)
	_, e = s.UploadPart("b", "target/same", young, 5, []byte("recent part must not reset initiation"))
	mustOK(t, e)
	check(rule, day.Add(24*time.Hour), true)
	n, e := s.expireMultipart(t.Context(), rule, day.Add(24*time.Hour))
	mustOK(t, e)
	if n != 1 {
		t.Fatal("expired count", n)
	}
	if _, e = s.ListPartsPage("b", "target/same", old, 0, 10); e != errNoSuchUpload {
		t.Fatal("old session survived", e)
	}
	if _, e = s.ListPartsPage("b", "target/same", young, 0, 10); e != nil {
		t.Fatal("new session retired", e)
	}
	check(rule, day.Add(24*time.Hour), false)
	check(&multipartExpiryRule{Bucket: "other", Prefix: "target/", Days: 1}, day, true)
	check(&multipartExpiryRule{Bucket: "b", Prefix: "elsewhere/", Days: 1}, day, true)
	check(rule, day.Add(24*time.Hour), false)
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(path)
	mustOK(t, e)
	check(rule, day.Add(24*time.Hour), false)
	check(rule, day.Add(48*time.Hour), true)
	mustOK(t, s.AbortMultipartUpload("b", "target/same", young))
	check(rule, day.Add(48*time.Hour), false)
	t.Log("MA3219 exact eligibility before and after midnight, actual abort and reopen")
}

var ma3219Sink bool

func BenchmarkMA3219IdleGate(b *testing.B) {
	for _, n := range []int{32, 65536} {
		for _, shape := range []string{"young", "other-bucket", "eligible"} {
			for _, mode := range []string{"stock", "cold", "warm"} {
				b.Run(fmt.Sprintf("%d/%s/%s", n, shape, mode), func(b *testing.B) {
					s, e := OpenStore(b.TempDir())
					if e != nil {
						b.Fatal(e)
					}
					b.Cleanup(func() { s.Close() })
					day := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
					rule := &multipartExpiryRule{Bucket: "b", Prefix: "target/", Days: 1}
					for i := 0; i < n; i++ {
						id := fmt.Sprintf("%08d", i)
						bucket, created := "b", day
						if shape == "other-bucket" {
							bucket = "other"
						}
						if shape == "eligible" {
							created = day.Add(-72 * time.Hour)
						}
						s.uploads[id] = &multipartUpload{bucket: bucket, key: "target/" + id, uploadID: id, createdAt: created}
					}
					var memo ma3219ExpiryMemo
					if mode == "warm" {
						memo.due(s, rule, day)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						switch mode {
						case "stock":
							ma3219Sink = len(s.eligibleMultipartExpiry(rule, day, 1)) != 0
						case "cold":
							memo.valid = false
							ma3219Sink = memo.due(s, rule, day)
						default:
							ma3219Sink = memo.due(s, rule, day)
						}
					}
				})
			}
		}
	}
}
