package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMA3552IdleProbeAndTail(t *testing.T) {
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
	t.Log("MA3552 exact: one-row maintenance probe kept cheap and discarded pointers cleared")
}

func TestMA3552SignedOldestExpiry(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	now := time.Unix(1760000000, 0).UTC().Truncate(24 * time.Hour)
	cutoff := now.AddDate(0, 0, -2)
	var ids [132]string
	for i := 131; i >= 0; i-- {
		id, e := s.createMultipartUpload("b", fmt.Sprintf("tmp/old-%04d", i), "application/octet-stream", nil, cutoff.Add(time.Duration(i-132)*time.Second))
		mustOK(t, e)
		ids[i] = id
	}
	kept, e := s.createMultipartUpload("b", "tmp/boundary", "application/octet-stream", nil, cutoff)
	mustOK(t, e)
	rule := &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
	n, e := s.expireMultipart(t.Context(), rule, now)
	mustOK(t, e)
	if n != 128 {
		t.Fatalf("expiry returned %d", n)
	}
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b?uploads", nil, nil)
	v, e := io.ReadAll(resp.Body)
	resp.Body.Close()
	mustOK(t, e)
	if resp.StatusCode != http.StatusOK || bytes.Count(v, []byte("<Upload>")) != 5 || !bytes.Contains(v, []byte(kept)) {
		t.Fatal("signed boundary roster differs")
	}
	for i, id := range ids {
		if bytes.Contains(v, []byte(id)) != (i >= 128) {
			t.Fatalf("incorrect signed age selection for seed %d", i)
		}
	}
	t.Log("MA3552 exact: actual capped oldest aborts and signed boundary across reopen")
}
