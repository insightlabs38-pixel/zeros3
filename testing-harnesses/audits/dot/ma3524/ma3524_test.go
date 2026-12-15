package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA3524WideBucketDeleteDurable(t *testing.T) {
	useProductionLayout(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	for _, k := range []string{"target", "foreign"} {
		mustOK(t, s.CreateBucket(k))
	}
	foreign, e := s.CreateMultipartUpload("foreign", "keep", "application/octet-stream", nil)
	mustOK(t, e)
	local, e := s.CreateMultipartUpload("target", "blocks", "application/octet-stream", nil)
	mustOK(t, e)
	add := func(n int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("synthetic-mpu-%05d", i)
			s.uploads[id] = &multipartUpload{uploadID: id, bucket: "foreign", key: "synthetic"}
		}
	}
	add(wideBucketDeleteUploadMin - 2)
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
			t.Fatalf("status %d != %d: %s", resp.StatusCode, code, v)
		}
	}
	check(http.StatusConflict) // at the wide guard with a real local MPU
	mustOK(t, s.AbortMultipartUpload("target", "blocks", local))
	check(http.StatusNoContent) // falls immediately below guard
	mustOK(t, s.CreateBucket("target"))
	s.mu.Lock()
	s.uploads["synthetic-mpu-extra"] = &multipartUpload{uploadID: "synthetic-mpu-extra", bucket: "foreign", key: "synthetic"}
	s.mu.Unlock()
	check(http.StatusNoContent) // negative at the wide guard
	for i := 0; i < 4; i++ {
		mustOK(t, s.CreateBucket("target"))
		type made struct {
			id string
			e  error
		}
		c := make(chan made, 1)
		d := make(chan error, 1)
		start := make(chan struct{})
		go func() {
			<-start
			id, e := s.CreateMultipartUpload("target", "race", "application/octet-stream", nil)
			c <- made{id, e}
		}()
		go func() { <-start; d <- s.DeleteBucket("target") }()
		close(start)
		a, b := <-c, <-d
		switch {
		case a.e == nil && errors.Is(b, errBucketNotEmpty):
			mustOK(t, s.AbortMultipartUpload("target", "race", a.id))
			mustOK(t, s.DeleteBucket("target"))
		case errors.Is(a.e, errNoSuchBucket) && b == nil:
		default:
			t.Fatalf("publication order broke: create=%v delete=%v", a.e, b)
		}
	}
	s.mu.Lock()
	for id := range s.uploads {
		if strings.HasPrefix(id, "synthetic-mpu-") {
			delete(s.uploads, id)
		}
	}
	s.mu.Unlock()
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	check(http.StatusNotFound)
	got, e := s.ListMultipartUploads("foreign", "", "", "", "", 10)
	mustOK(t, e)
	if len(got.uploads) != 1 || got.uploads[0].uploadID != foreign {
		t.Fatal("foreign durable upload lost")
	}
	t.Log("MA3524 exact: signed below/at wide guard, concurrent create ordering and durable unrelated uploads")
}
