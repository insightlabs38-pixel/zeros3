package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMA3510SignedBucketDeleteMPULifecycle(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	for _, b := range []string{"target", "foreign"} {
		mustOK(t, s.CreateBucket(b))
	}
	foreign, e := s.CreateMultipartUpload("foreign", "alternate", "application/octet-stream", nil)
	mustOK(t, e)
	local, e := s.CreateMultipartUpload("target", "upload", "application/octet-stream", nil)
	mustOK(t, e)
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	check := func(code int) {
		ts := httptest.NewServer(NewServer(s, creds, region))
		defer ts.Close()
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodDelete, "/target", nil, nil)
		defer resp.Body.Close()
		v, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		if resp.StatusCode != code {
			t.Fatalf("bucket delete status=%d expected=%d body=%s", resp.StatusCode, code, v)
		}
	}
	check(http.StatusConflict)
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	check(http.StatusConflict)
	mustOK(t, s.AbortMultipartUpload("target", "upload", local))
	check(http.StatusNoContent)
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	check(http.StatusNotFound)
	page, e := s.ListMultipartUploads("foreign", "", "", "", "", 10)
	mustOK(t, e)
	if len(page.uploads) != 1 || page.uploads[0].uploadID != foreign {
		t.Fatal("foreign upload changed")
	}
	t.Log("MA3510 exact: target upload protects bucket across reopen, foreign upload does not block delete")
}

func TestMA3510ForeignUploadBucketDeletePrice(t *testing.T) {
	useProductionLayout(t)
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	for _, n := range []int{0, 256, 4096, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			if n > 0 {
				mustOK(t, s.CreateBucket("foreign"))
			}
			// Isolate the lock scan at scale without generating tens of
			// thousands of fsyncs. The separate lifecycle test is durable.
			s.mu.Lock()
			for i := 0; i < n; i++ {
				id := fmt.Sprintf("fixture-%05d", i)
				s.uploads[id] = &multipartUpload{uploadID: id, bucket: "foreign", key: "held"}
			}
			s.mu.Unlock()
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			reps := 12
			if os.Getenv("MA3510_RACE") == "1" {
				reps = 4
			}
			for r := 0; r < reps; r++ {
				mustOK(t, s.CreateBucket("target"))
				ma3510DeleteVisits.Store(0)
				ma3510ScanNS.Store(0)
				start := time.Now()
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodDelete, "/target", nil, nil)
				body, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				ns := time.Since(start).Nanoseconds()
				if resp.StatusCode != http.StatusNoContent || len(body) != 0 {
					t.Fatal("foreign uploads blocked empty target")
				}
				if ma3510DeleteVisits.Load() != int64(n) {
					t.Fatal("full foreign roster scan not exercised")
				}
				t.Logf("MA3510 price uploads=%d r=%d requestNS=%d scanNS=%d visits=%d", n, r, ns, ma3510ScanNS.Load(), ma3510DeleteVisits.Load())
			}
			s.mu.Lock()
			clear(s.uploads)
			s.mu.Unlock()
		})
	}
	t.Log("MA3510 exact: signed empty-bucket deletion scanned all unrelated synthetic uploads")
}
