package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestMA3220SignedOverlayMembership(t *testing.T) {
	defer ma3220Enabled.Store(false)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	s.auditMA3220 = &ma3216View{source: s, cap: 32}
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	for _, b := range []string{"b", "other"} {
		mustOK(t, doCreateBucket(t, ts.Client(), ts.URL, signer, b))
	}
	exact := func(path string) []byte {
		var prior []byte
		for a := 0; a < 3; a++ {
			ma3220Enabled.Store(a > 0)
			r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, path, nil, nil)
			v, e := io.ReadAll(r.Body)
			r.Body.Close()
			mustOK(t, e)
			if r.StatusCode != http.StatusOK {
				t.Fatalf("list status %d: %s", r.StatusCode, v)
			}
			if a == 0 {
				prior = v
			} else if !bytes.Equal(prior, v) {
				t.Fatalf("roster differs for %s", path)
			}
		}
		return prior
	}
	flat := "/b?uploads&max-uploads=1000"
	same1 := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "same")
	same2 := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "same")
	stay := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "under/stay")
	if z := exact(flat); !bytes.Contains(z, []byte(same1)) || !bytes.Contains(z, []byte(same2)) {
		t.Fatal("same-key missing")
	}
	exact("/b?uploads&key-marker=same&upload-id-marker=" + url.QueryEscape(same1) + "&max-uploads=1")
	exact("/b?uploads&prefix=under%2F&delimiter=%2F&max-uploads=1")
	state := func() (uint64, int, int, bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		v := s.auditMA3220
		return v.version, v.warms, v.count, v.base == nil
	}
	oldRev, _, _, _ := state()
	_ = doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "other", "unrelated")
	_, status, _ := doUploadPart(t, ts.Client(), ts.URL, signer, "b", "same", same2, 1, []byte("first"))
	if status != 200 {
		t.Fatal(status)
	}
	etag, status, _ := doUploadPart(t, ts.Client(), ts.URL, signer, "b", "same", same2, 1, []byte("replacement"))
	if nowRev, _, _, _ := state(); status != 200 || nowRev != oldRev {
		t.Fatal("non-membership edit touched view")
	}
	r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodDelete, "/b/same?uploadId="+url.QueryEscape(same1), nil, nil)
	r.Body.Close()
	if r.StatusCode != http.StatusNoContent {
		t.Fatal(r.StatusCode)
	}
	if bytes.Contains(exact(flat), []byte(same1)) {
		t.Fatal("stale aborted upload")
	}
	_, status, body := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "same", same2, []completedPartXML{{PartNumber: 1, ETag: etag}})
	if status != 200 {
		t.Fatalf("complete %d: %s", status, body)
	}
	got := exact(flat)
	if bytes.Contains(got, []byte(same2)) || !bytes.Contains(got, []byte(stay)) {
		t.Fatal("completion stale")
	}
	if _, warm, n, _ := state(); warm != 1 || n != 2 {
		t.Fatal("valid membership edits rebuilt early")
	}
	for i := 0; i < 33; i++ {
		key := fmt.Sprintf("tree/%03d", i)
		_ = doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", key)
	}
	if _, _, _, absent := state(); !absent {
		t.Fatal("overflow kept stale view")
	}
	all := exact(flat)
	if _, warm, _, _ := state(); warm != 2 {
		t.Fatal("overflow did not rebuild")
	}
	exact("/b?uploads&delimiter=%2F&max-uploads=3")
	ts.Close()
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	s.auditMA3220 = &ma3216View{source: s, cap: 32}
	srv, signer = newTestServerAndSignerFor(t, s)
	ts = httptest.NewServer(srv)
	defer ts.Close()
	if !bytes.Equal(all, exact(flat)) {
		t.Fatal("journal reopened to changed signed membership")
	}
	t.Log("MA3220 exact signed mutation, overflow and reopened roster")
}

func TestMA3220DeletedBucketNeverServesCachedEmpty(t *testing.T) {
	defer ma3220Enabled.Store(false)
	srv, signer := newTestServerAndSigner(t)
	s := srv.store
	s.auditMA3220 = &ma3216View{source: s, cap: 32}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	c := ts.Client()
	call := func(method, path string) (int, []byte) {
		r := doSignedRequest(t, c, ts.URL, signer, method, path, nil, nil)
		b, e := io.ReadAll(r.Body)
		r.Body.Close()
		mustOK(t, e)
		return r.StatusCode, b
	}
	mustOK(t, doCreateBucket(t, c, ts.URL, signer, "b"))
	ma3220Enabled.Store(true)
	if code, _ := call(http.MethodGet, "/b?uploads"); code != 200 {
		t.Fatal("initial list", code)
	}
	if code, _ := call(http.MethodDelete, "/b"); code != 204 {
		t.Fatal("delete bucket", code)
	}
	if code, v := call(http.MethodGet, "/b?uploads"); code != 404 || !bytes.Contains(v, []byte("NoSuchBucket")) {
		t.Fatal("stale empty cached listing", code, string(v))
	}
	mustOK(t, doCreateBucket(t, c, ts.URL, signer, "b"))
	code, x := call(http.MethodGet, "/b?uploads")
	ma3220Enabled.Store(false)
	code2, y := call(http.MethodGet, "/b?uploads")
	if code != 200 || code2 != 200 || !bytes.Equal(x, y) {
		t.Fatal("recreated bucket disagreed", code, code2)
	}
	t.Log("MA3220 exact delete and recreate status")
}
