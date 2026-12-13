package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMA2491LargeSignedCommitExactEncoding(t *testing.T) {
	_, src, _, dst, creds, region := newReplicateTestServerPair(t)
	mustCreateReplicateBucket(t, src, "src")
	mustCreateReplicateBucket(t, dst, "dst")
	chunk := b4Body(2491, 8192)
	sum, e := src.store.casWrite(chunk)
	mustOK(t, e)
	const count = 1024
	body := bytes.Repeat(chunk, count)
	objSHA := sha256.Sum256(body)
	refs := make([]chunkRef, count)
	for i := range refs {
		refs[i] = chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))}
	}
	meta := map[string]string{"sample": "value", "title": "literal \"chunks\":[]"}
	m := buildManifestV1FromRefs(refs, int64(len(body)), objSHA, "input-etag", "application/octet-stream", meta)
	uuid, manifest, e := src.store.publishManifest(m)
	mustOK(t, e)
	_, e = src.store.commitObjectRoot("src", "large.bin", uuid, manifest, m)
	mustOK(t, e)
	a := httptest.NewServer(v1OnlyHandler(src))
	defer a.Close()
	var commits atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == zeros3SyncCommitPath {
			raw, e := io.ReadAll(r.Body)
			r.Body.Close()
			if e != nil {
				t.Errorf("inspect commit: %v", e)
				w.WriteHeader(500)
				return
			}
			var req syncCommitRequest
			if e = json.Unmarshal(raw, &req); e != nil {
				t.Errorf("decode commit: %v", e)
				w.WriteHeader(500)
				return
			}
			baseline, e := json.Marshal(req)
			if e != nil || len(req.Chunks) != count || !bytes.Equal(raw, baseline) {
				t.Errorf("signed request body is not exact encoding: refs=%d", len(req.Chunks))
				w.WriteHeader(500)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			commits.Add(1)
		}
		v1OnlyHandler(dst).ServeHTTP(w, r)
	})
	b := httptest.NewServer(handler)
	defer b.Close()
	cfg := replicateConfig{
		Source: syncClientConfig{Endpoint: a.URL, Bucket: "src", Key: "large.bin", Creds: creds, Region: region, HTTPClient: a.Client()},
		Dest:   syncClientConfig{Endpoint: b.URL, Bucket: "dst", Key: "large.bin", Creds: creds, Region: region, HTTPClient: b.Client()},
	}
	got, e := replicateObject(cfg)
	mustOK(t, e)
	if commits.Load() != 1 || got.TotalChunks != count || got.UniqueChunksUploaded != 1 || got.UploadedBytes != int64(len(chunk)) {
		t.Fatalf("wrong counts: %+v", got)
	}
	_, restored, e := dst.store.GetObject("dst", "large.bin")
	mustOK(t, e)
	if !bytes.Equal(body, restored) {
		t.Fatal("restored bytes changed")
	}
}
