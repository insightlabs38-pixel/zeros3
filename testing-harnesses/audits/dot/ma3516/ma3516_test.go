package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

func ma3516Invariant(t *testing.T, s *Store) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ma3516Counts == nil {
		t.Fatal("count index absent")
	}
	want := map[string]int{}
	for _, u := range s.uploads {
		want[u.bucket]++
	}
	if !reflect.DeepEqual(want, s.ma3516Counts) {
		t.Fatalf("count index differs: got %v want %v", s.ma3516Counts, want)
	}
}

func TestMA3516LiveAndRecoveryCounts(t *testing.T) {
	useProductionLayout(t)
	defer ma3516Enabled.Store(false)
	defer ma3516TestHigh.Store(0)
	ma3516Enabled.Store(true)
	ma3516TestHigh.Store(2)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	for _, b := range []string{"source", "target", "seed"} {
		mustOK(t, s.CreateBucket(b))
	}
	x, e := s.CreateMultipartUpload("source", "held1", "application/octet-stream", nil)
	mustOK(t, e)
	y, e := s.CreateMultipartUpload("source", "held2", "application/octet-stream", nil)
	mustOK(t, e)
	cold, e := s.CreateMultipartUpload("target", "cold-matching", "application/octet-stream", nil)
	mustOK(t, e)
	if err := s.DeleteBucket("target"); !errors.Is(err, errBucketNotEmpty) || s.ma3516Counts != nil {
		t.Fatalf("cold blocked delete built unneeded hint or changed refusal: %v", err)
	}
	mustOK(t, s.AbortMultipartUpload("target", "cold-matching", cold))
	mustOK(t, s.DeleteBucket("seed"))
	ma3516Invariant(t, s)
	u, e := s.CreateMultipartUpload("target", "holder", "application/octet-stream", nil)
	mustOK(t, e)
	ma3516Invariant(t, s)
	if err := s.DeleteBucket("target"); !errors.Is(err, errBucketNotEmpty) {
		t.Fatalf("active receipt did not protect target: %v", err)
	}
	et, e := s.UploadPart("target", "holder", u, 1, []byte("raw verified multipart result"))
	mustOK(t, e)
	_, _, e = s.CompleteMultipartUpload("target", "holder", u, []completedPart{{1, et}})
	mustOK(t, e)
	ma3516Invariant(t, s)
	mustOK(t, s.DeleteObject("target", "holder"))
	mustOK(t, s.DeleteBucket("target"))
	mustOK(t, s.CreateBucket("target"))
	u, e = s.CreateMultipartUpload("target", "hold-after-reopen", "application/octet-stream", nil)
	mustOK(t, e)
	ma3516Invariant(t, s)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	if s.ns.gen == nil || s.CheckpointFallback() != nil {
		t.Fatal("V4 checkpoint was not used on reopen")
	}
	if s.ma3516Counts != nil {
		t.Fatal("derived counts were accidentally persisted")
	}
	mustOK(t, s.CreateBucket("seed"))
	mustOK(t, s.DeleteBucket("seed"))
	ma3516Invariant(t, s)
	if err := s.DeleteBucket("target"); !errors.Is(err, errBucketNotEmpty) {
		t.Fatalf("reopened active upload not protected: %v", err)
	}
	mustOK(t, s.AbortMultipartUpload("target", "hold-after-reopen", u))
	ma3516Invariant(t, s)
	mustOK(t, s.DeleteBucket("target"))
	mustOK(t, s.AbortMultipartUpload("source", "held1", x))
	mustOK(t, s.AbortMultipartUpload("source", "held2", y))
	if s.ma3516Counts != nil {
		t.Fatal("empty workload retained count index")
	}
	mustOK(t, s.DeleteBucket("source"))
	t.Log("MA3516 exact: live create/complete/abort, V4 recovery and shrinking derived counts")
}

func TestMA3516SignedIndexedDeletePrice(t *testing.T) {
	useProductionLayout(t)
	defer ma3516Enabled.Store(false)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	const n = 65536
	s.mu.Lock()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("held-%05d", i)
		s.uploads[id] = &multipartUpload{uploadID: id, bucket: fmt.Sprintf("foreign-%03d", i%512)}
	}
	s.mu.Unlock()
	defer func() { s.mu.Lock(); clear(s.uploads); s.ma3516Counts = nil; s.mu.Unlock() }()
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	trial := func() (int64, int64) {
		mustOK(t, s.CreateBucket("target"))
		ma3510DeleteVisits.Store(0)
		started := time.Now()
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodDelete, "/target", nil, nil)
		v, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		ns := time.Since(started).Nanoseconds()
		mustOK(t, e)
		if resp.StatusCode != http.StatusNoContent || !bytes.Equal(v, nil) {
			t.Fatalf("signed delete result %d %s", resp.StatusCode, v)
		}
		return ns, ma3510DeleteVisits.Load()
	}
	ma3516Builds.Store(0)
	ma3516Enabled.Store(true)
	ns, c := trial()
	if c != n || ma3516Builds.Load() != 1 {
		t.Fatal("cold hint not built")
	}
	t.Logf("MA3516 cold ns=%d visits=%d", ns, c)
	rounds := 10
	if os.Getenv("MA3516_RACE") == "1" {
		rounds = 3
	}
	for r := 0; r < rounds; r++ {
		for _, arm := range []int{r % 2, 1 - r%2} {
			ma3516Enabled.Store(arm == 1)
			ns, c := trial()
			if arm == 0 && c != n || arm == 1 && c != 0 {
				t.Fatal("missing scan control or hint still scans")
			}
			t.Logf("MA3516 price r=%d mode=%d ns=%d visits=%d", r, arm, ns, c)
		}
	}
	ma3516Invariant(t, s)
	t.Log("MA3516 exact: cold indexed once, true foreign roster retained, warm signed responses matched")
}
