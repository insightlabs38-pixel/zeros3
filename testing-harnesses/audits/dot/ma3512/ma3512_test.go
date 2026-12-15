package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMA3512SignedRosterThreshold(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	old := time.Unix(1735689600, 0).UTC()
	for i := bucketRosterDetachMin - 2; i >= 0; i-- {
		mustOK(t, s.createBucketAt(fmt.Sprintf("audit-%05d", i), old.Add(time.Duration(i)*time.Second)))
	}
	const marker = "audit-extra"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	get := func(ts *httptest.Server) []byte {
		r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/", nil, nil)
		defer r.Body.Close()
		v, e := io.ReadAll(r.Body)
		mustOK(t, e)
		if r.StatusCode != http.StatusOK {
			t.Fatalf("signed list status %d", r.StatusCode)
		}
		return v
	}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	before := get(ts)
	if !bytes.Equal(before, ma3512Reference(t, s.ListBuckets())) {
		t.Fatal("below threshold differs from stock XML schema")
	}
	if len(s.ListBuckets()) != bucketRosterDetachMin-1 || bytes.Contains(before, []byte(marker)) {
		t.Fatal("below-threshold control not reached")
	}
	mustOK(t, s.createBucketAt(marker, old))
	wide := get(ts)
	if !bytes.Equal(wide, ma3512Reference(t, s.ListBuckets())) {
		t.Fatal("at threshold differs from stock XML schema")
	}
	if len(s.ListBuckets()) != bucketRosterDetachMin || !bytes.Contains(wide, []byte(marker)) {
		t.Fatal("wide control not reached")
	}
	if bytes.Equal(before, wide) {
		t.Fatal("mutation did not change exact signed roster")
	}
	a, b := sha256.Sum256(before), sha256.Sum256(wide)
	start, done := make(chan struct{}), make(chan error, 1)
	go func() {
		<-start
		for i := 0; i < 16; i++ {
			if e := s.DeleteBucket(marker); e != nil {
				done <- e
				return
			}
			if e := s.createBucketAt(marker, old); e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	close(start)
	bad := false
	for i := 0; i < 24; i++ {
		got := sha256.Sum256(get(ts))
		if got != a && got != b {
			bad = true
		}
	}
	mustOK(t, <-done)
	if bad {
		t.Fatal("a captured signed roster mixed two live namespace states")
	}
	if !bytes.Equal(get(ts), wide) {
		t.Fatal("wide final roster differs")
	}
	mustOK(t, s.DeleteBucket(marker))
	ts.Close()
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	rt := httptest.NewServer(NewServer(s, creds, region))
	defer rt.Close()
	if got := get(rt); !bytes.Equal(got, before) {
		t.Fatal("durable return below threshold differs")
	}
	t.Log("MA3512 exact: signed threshold crossings, concurrent same-name edits and durable reopen")
}

func ma3512Reference(t *testing.T, buckets []bucketEntry) []byte {
	t.Helper()
	input := listAllMyBucketsResult{}
	for _, entry := range buckets {
		input.Buckets = append(input.Buckets, xmlBucket{Name: entry.name, CreationDate: iso8601(entry.createdAt)})
	}
	out, e := xml.Marshal(input)
	mustOK(t, e)
	return append([]byte(xml.Header), out...)
}

func TestMA3512ExactRosterXML(t *testing.T) {
	var entries []bucketEntry
	names := []string{"", "a&<>'\"\t\r\n", "é東", "a\x00\xff"}
	times := []time.Time{time.Time{}, time.Unix(1666666666, 345678901), time.Date(-10, 5, 1, 2, 3, 4, 500, time.UTC), time.Date(10000, 5, 1, 2, 3, 4, 0, time.UTC)}
	for _, n := range names {
		for _, stamp := range times {
			entries = append(entries, bucketEntry{name: n, createdAt: stamp})
		}
	}
	for _, q := range [][]bucketEntry{nil, entries} {
		if got := appendBucketRosterXML(nil, q); !bytes.Equal(got, ma3512Reference(t, q)) {
			t.Fatalf("serialized XML differs: %q", got)
		}
	}
}
