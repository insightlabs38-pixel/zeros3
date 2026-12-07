package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA263SignedRangesBeyond4GiB(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	one := make([]byte, cdcMaxChunkSize)
	for i := range one {
		one[i] = byte(i + i/331 + i/8191)
	}
	digest, e := s.casWrite(one)
	if e != nil {
		t.Fatal(e)
	}
	tail := []byte("native final short body")
	endDigest, e := s.casWrite(tail)
	if e != nil {
		t.Fatal(e)
	}
	n := 16384
	refs := make([]chunkRef, n+1)
	ds := fmt.Sprintf("%x", digest)
	full := sha256.New()
	for i := 0; i < n; i++ {
		refs[i] = chunkRef{ds, int64(len(one))}
		_, _ = full.Write(one)
	}
	refs[n] = chunkRef{fmt.Sprintf("%x", endDigest), int64(len(tail))}
	_, _ = full.Write(tail)
	size := int64(n)*int64(len(one)) + int64(len(tail))
	var objectSum [32]byte
	full.Sum(objectSum[:0])
	m := buildManifestV1FromRefs(refs, size, objectSum, "0123456789abcdef0123456789abcdef", "application/octet-stream", map[string]string{"wide": "true"})
	id, sha, e := s.publishManifest(m)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitObjectRoot("b", "wide", id, sha, m); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	eng, e := s.loadServedManifest(id, sha)
	if e != nil || eng.rel == nil {
		t.Fatal("modular native path not active", e)
	}
	srv, signer := newTestServerAndSignerFor(t, s)
	ep := httptest.NewServer(srv)
	defer ep.Close()
	for _, bounds := range [][2]int64{{0, 31}, {(128 << 18) - 21, (128 << 18) + 25}, {(1 << 32) - 41, (1 << 32) + 12}, {(1 << 32) + 1, size - 1}, {size - 1, size - 1}} {
		req := fmt.Sprintf("bytes=%d-%d", bounds[0], bounds[1])
		resp := doSignedRequest(t, ep.Client(), ep.URL, signer, http.MethodGet, "/b/wide", nil, map[string]string{"Range": req})
		got, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		want := make([]byte, 0, len(got))
		for i := bounds[0]; i <= bounds[1]; i++ {
			if i < 1<<32 {
				want = append(want, one[i%int64(len(one))])
			} else {
				want = append(want, tail[i-(1<<32)])
			}
		}
		if e != nil || resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", bounds[0], bounds[1], size) || !bytes.Equal(got, want) {
			t.Fatal(req, resp.StatusCode, resp.Header.Get("Content-Range"), len(got), e)
		}
	}
}
