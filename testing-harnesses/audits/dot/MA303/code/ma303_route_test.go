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

func TestMA303SignedListPartsLargePage(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	net := httptest.NewServer(srv)
	defer net.Close()
	client := net.Client()
	if e := doCreateBucket(t, client, net.URL, signer, "b"); e != nil {
		t.Fatal(e)
	}
	const key = "abs"
	id := doCreateMultipartUpload(t, client, net.URL, signer, "b", key)
	// Set immutable metadata only. The signed HTTP path, clamp/markers and
	// authoritative page selection are unmodified; existing tests cover real
	// part commits and journal restart without this fixture shortcut.
	s := srv.store
	s.mu.Lock()
	up := s.uploads[id]
	for i := 1; i <= 10000; i++ {
		if i%7 == 0 {
			continue
		}
		up.parts[i] = &multipartPart{partNumber: i, etag: fmt.Sprintf("%032x", i), size: int64(512 * i), uploadedAt: time.Unix(int64(i), 341020004)}
	}
	s.mu.Unlock()
	for _, cell := range [][2]int{{0, 1000}, {1, 1}, {5000, 1000}, {9271, 1000}, {9999, 1}, {10000, 1000}, {89, 0}} {
		marker, k := cell[0], cell[1]
		page, e := s.ListPartsPage("b", key, id, marker, k)
		if e != nil {
			t.Fatal(e)
		}
		want := httptest.NewRecorder()
		stockListPartsPage303(want, "b", key, id, marker, k, page)
		path := fmt.Sprintf("/b/%s?uploadId=%s&part-number-marker=%d&max-parts=%d", key, id, marker, k)
		got := doSignedRequest(t, client, net.URL, signer, http.MethodGet, path, nil, nil)
		body, err := io.ReadAll(got.Body)
		got.Body.Close()
		if err != nil || got.StatusCode != want.Code || got.Header.Get("Content-Type") != want.Header().Get("Content-Type") || !bytes.Equal(body, want.Body.Bytes()) {
			t.Fatal(cell, got.StatusCode, want.Code, err, string(body[:min(len(body), 300)]))
		}
	}
}
