package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func ma3562Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("outside"))
	ids := map[string]string{}
	put := func(bucket, key string, at time.Time) {
		id, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, at)
		mustOK(t, e)
		ids[bucket+"/"+key] = id
	}
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	for i := n - 1; i >= 0; i-- {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(time.Duration(i-n)*time.Second))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}
func ma3562Inspect(t *testing.T, s *Store, ids map[string]string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	missing := 0
	for key, id := range ids {
		_, ok := s.uploads[id]
		if strings.HasPrefix(key, "b/tmp/old-") {
			if !ok {
				missing++
			}
		} else if !ok {
			t.Fatal("outside/boundary session removed")
		}
	}
	return missing
}

func ma3562CheckOldest(t *testing.T, s *Store, ids map[string]string, expected int) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := 0; i < 147; i++ {
		id := ids[fmt.Sprintf("b/tmp/old-%04d", i)]
		if id == "" {
			t.Fatal("missing test fixture row")
		}
		if _, ok := s.uploads[id]; ok != (i >= expected) {
			t.Fatalf("wrong ranked cohort at %d after %d removals", i, expected)
		}
	}
}

func TestMA3562CancelBetweenCommittedGroups(t *testing.T) {
	useProductionLayout(t)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			now := time.Unix(1760000000, 0).UTC()
			ids, rule := ma3562Fixture(t, s, now, 147)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			old := testJournalFault
			defer func() { testJournalFault = old }()
			var once sync.Once
			testJournalFault = func(point string, _ int) (int, error) {
				if point == faultJournalSync {
					once.Do(cancel)
				}
				return 0, nil
			}
			n, e := s.expireMultipart(ctx, rule, now)
			testJournalFault = old
			if n != 16 || !errors.Is(e, context.Canceled) || ma3562Inspect(t, s, ids) != 16 {
				t.Fatalf("canceled turn persisted wrong group: %d %v", n, e)
			}
			ma3562CheckOldest(t, s, ids, 16)
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			if ma3562Inspect(t, s, ids) != 16 {
				t.Fatal("already committed group missing after cancellation")
			}
			ma3562CheckOldest(t, s, ids, 16)
			n, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if n != 128 || ma3562Inspect(t, s, ids) != 144 {
				t.Fatal("canceled expiry did not resume by oldest cohort")
			}
			ma3562CheckOldest(t, s, ids, 144)
			n, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if n != 3 || ma3562Inspect(t, s, ids) != 147 {
				t.Fatal("final retry lost eligibility")
			}

		})
	}
	t.Log("MA3562 exact: cancellation between durable groups and exact retry")
}

func TestMA3562BoundedDurableExpiry(t *testing.T) {
	useProductionLayout(t)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			now := time.Unix(1760000000, 0).UTC()
			ids, rule := ma3562Fixture(t, s, now, 147)
			old := testJournalFault
			defer func() { testJournalFault = old }()
			syncs := 0
			testJournalFault = func(point string, _ int) (int, error) {
				if point == faultJournalSync {
					syncs++
				}
				return 0, nil
			}
			count, e := s.expireMultipart(t.Context(), rule, now)
			testJournalFault = old
			mustOK(t, e)
			if count != 128 || syncs != 8 || ma3562Inspect(t, s, ids) != 128 {
				t.Fatalf("bad first expiry: count=%d syncs=%d", count, syncs)
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b?uploads", nil, nil)
			v, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			mustOK(t, e)
			if resp.StatusCode != http.StatusOK || bytes.Count(v, []byte("<Upload>")) != 22 {
				t.Fatal("signed capped roster differs after restart")
			}
			ma3562CheckOldest(t, s, ids, 128)
			for key, id := range ids {
				if strings.HasPrefix(key, "outside/") {
					continue
				}
				expect := true
				if strings.HasPrefix(key, "b/tmp/old-") {
					expect = key >= "b/tmp/old-0128"
				}
				if bytes.Contains(v, []byte("<UploadId>"+id+"</UploadId>")) != expect {
					t.Fatalf("signed ranked roster differs for %s", key)
				}
			}
			count, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if count != 19 || ma3562Inspect(t, s, ids) != 147 {
				t.Fatal("durable second expiry did not converge")
			}
		})
	}
	t.Log("MA3562 exact bounded expiry, signed remaining roster and durable retry")
}

func TestMA3562IdleProbeAndTail(t *testing.T) {
	cutoff := time.Unix(1760000000, 0).UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	now := cutoff.AddDate(0, 0, 2)
	s := &Store{uploads: map[string]*multipartUpload{}}
	var rows []*multipartUpload
	for i := 511; i >= 0; i-- {
		id := fmt.Sprintf("u-%04d", i)
		v := &multipartUpload{uploadID: id, bucket: "b", key: "tmp/age", createdAt: cutoff.Add(time.Duration(i-512) * time.Second)}
		s.uploads[id] = v
		rows = append(rows, v)
	}
	rule := &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
	calls := testing.AllocsPerRun(20, func() {
		if got := s.eligibleMultipartExpiry(rule, now, 1); len(got) != 1 {
			panic("idle probe must return one witness")
		}
	})
	if calls > 1 {
		t.Fatalf("idle existence probe allocated %.2f times", calls)
	}
	got := oldestMultipartExpiry(rows, 128)
	if len(got) != 128 || cap(got) != 128 {
		t.Fatal("selected slice is not bounded")
	}
	for i, x := range got {
		if x.uploadID != fmt.Sprintf("u-%04d", i) {
			t.Fatal("oldest ranking not exact")
		}
	}
	for i := 128; i < len(rows); i++ {
		if rows[i] != nil {
			t.Fatal("unselected upload persisted in copied slice tail")
		}
	}
	t.Log("MA3562 exact: one-row maintenance probe kept cheap and discarded pointers cleared")
}
