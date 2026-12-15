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

func ma3528Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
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
	for i := 0; i < n; i++ {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(-time.Minute))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}
func ma3528Inspect(t *testing.T, s *Store, ids map[string]string) int {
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

func TestMA3536CancelBetweenCommittedGroups(t *testing.T) {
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
			ids, rule := ma3528Fixture(t, s, now, 33)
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
			if n != 16 || !errors.Is(e, context.Canceled) || ma3528Inspect(t, s, ids) != 16 {
				t.Fatalf("canceled turn persisted wrong group: %d %v", n, e)
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			if ma3528Inspect(t, s, ids) != 16 {
				t.Fatal("already committed group missing after cancellation")
			}
			n, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if n != 17 || ma3528Inspect(t, s, ids) != 33 {
				t.Fatal("canceled expiry did not converge on retry")
			}
		})
	}
	t.Log("MA3536 exact: cancellation between durable groups and exact retry")
}

func TestMA3536BoundedDurableExpiry(t *testing.T) {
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
			ids, rule := ma3528Fixture(t, s, now, 147)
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
			if count != 128 || syncs != 8 || ma3528Inspect(t, s, ids) != 128 {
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
			count, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if count != 19 || ma3528Inspect(t, s, ids) != 147 {
				t.Fatal("durable second expiry did not converge")
			}
		})
	}
	t.Log("MA3536 exact bounded expiry, signed remaining roster and durable retry")
}
