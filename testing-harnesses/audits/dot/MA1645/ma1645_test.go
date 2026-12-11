package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestMA1645SignedAbortReopen(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	body := df78Body("novel", 21775, 8<<20)
	h, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(h)
	defer ts.Close()
	id, e := s.CreateMultipartUpload("b", "discard", "", nil)
	mustOK(t, e)
	fb10UploadPartHTTP(t, ts, signer, "discard", id, 1, body, nil)
	uri, query := "/b/discard", url.Values{"uploadId": {id}}.Encode()
	q := httptest.NewRequest(http.MethodDelete, uri+"?"+query, nil)
	signTestRequest(t, q, signer, uri, query, nil, time.Now(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q)
	if w.Code != http.StatusNoContent {
		t.Fatal("signed abort", w.Code, w.Body.String())
	}
	next, e := s.CreateMultipartUpload("b", "keep", "application/octet-stream", nil)
	mustOK(t, e)
	tag := fb10UploadPartHTTP(t, ts, signer, "keep", next, 1, body, nil)
	uri, query = "/b/keep", url.Values{"uploadId": {next}}.Encode()
	xml := []byte(fmt.Sprintf("<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>", tag))
	q = httptest.NewRequest(http.MethodPost, uri+"?"+query, bytes.NewReader(xml))
	signTestRequest(t, q, signer, uri, query, xml, time.Now(), nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, q)
	if w.Code != http.StatusOK {
		t.Fatal("signed sibling completion", w.Code, w.Body.String())
	}
	ts.Close()
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	h, signer = newTestServerAndSignerFor(t, s)
	q = httptest.NewRequest(http.MethodGet, uri, nil)
	const off = 71 << 10
	q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
	signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, q)
	if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), body[off:off+4096]) {
		t.Fatal("signed sibling changed after reopen", w.Code)
	}
	t.Log("MA1645 exact: signed abort, sibling completion and reopened bytes")
}
