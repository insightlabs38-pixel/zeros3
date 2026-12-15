package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func ma3502Reference(t *testing.T, buckets []bucketEntry) []byte {
	t.Helper()
	input := listAllMyBucketsResult{}
	for _, entry := range buckets {
		input.Buckets = append(input.Buckets, xmlBucket{Name: entry.name, CreationDate: iso8601(entry.createdAt)})
	}
	out, e := xml.Marshal(input)
	mustOK(t, e)
	return append([]byte(xml.Header), out...)
}

func TestMA3502ExactRosterXML(t *testing.T) {
	var entries []bucketEntry
	names := []string{"", "a&<>'\"\t\r\n", "é東", "a\x00\xff"}
	times := []time.Time{time.Time{}, time.Unix(1666666666, 345678901), time.Date(-10, 5, 1, 2, 3, 4, 500, time.UTC), time.Date(10000, 5, 1, 2, 3, 4, 0, time.UTC)}
	for _, n := range names {
		for _, stamp := range times {
			entries = append(entries, bucketEntry{name: n, createdAt: stamp})
		}
	}
	for _, q := range [][]bucketEntry{nil, entries} {
		if got := appendBucketRosterXML(nil, q); !bytes.Equal(got, ma3502Reference(t, q)) {
			t.Fatalf("serialized XML differs: %q", got)
		}
	}
}

func TestMA3502SignedRosterReopens(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	verify := func() {
		ts := httptest.NewServer(NewServer(s, creds, region))
		defer ts.Close()
		response := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/", nil, nil)
		defer response.Body.Close()
		got, e := io.ReadAll(response.Body)
		mustOK(t, e)
		if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/xml" || !bytes.Equal(got, ma3502Reference(t, s.ListBuckets())) {
			t.Fatalf("signed response status/type/body differs, status %d", response.StatusCode)
		}
	}
	verify()
	for i := 95; i >= 0; i-- {
		mustOK(t, s.createBucketAt(fmt.Sprintf("audit-%04d", i), time.Unix(1735689600+int64(i), 999123456).UTC()))
	}
	verify()
	mustOK(t, s.DeleteBucket("audit-0031"))
	mustOK(t, s.createBucketAt("audit-0100", time.Unix(1735689600, 1)))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	verify()
	t.Log("MA3502 exact: empty, populated and reopened signed roster type and entire XML body")
}
