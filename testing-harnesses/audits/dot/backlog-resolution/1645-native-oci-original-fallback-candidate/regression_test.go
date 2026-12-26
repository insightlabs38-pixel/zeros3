package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogOCIRawFallback1645(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1596_FIXTURES"), "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"))
	ok(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff" {
		t.Fatal("actual original")
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	tree, e := s.FileTreeCreate()
	ok(e)
	var files []ociFile
	add := func(path string, b []byte) {
		f, e := os.CreateTemp(t.TempDir(), "input")
		ok(e)
		defer f.Close()
		_, e = f.Write(b)
		ok(e)
		got, src, e := ociCut(f, int64(len(b)), sha256.Sum256(b), path)
		ok(e)
		for id, x := range src {
			body, e := x.read(f)
			ok(e)
			if sha256.Sum256(body) != id {
				t.Fatal("input proof")
			}
			_, e = s.casWriteSum(id, body)
			ok(e)
		}
		files = append(files, got)
	}
	digest := sha256.Sum256(raw)
	id := fmt.Sprintf("%x", digest)
	add(ociBlobDir+id, raw)
	add(ociReplayDir+id, []byte("unsupported local reference envelope"))
	missing := sha256.Sum256([]byte("no original here"))
	add(ociReplayDir+fmt.Sprintf("%x", missing), []byte("unsupported local reference envelope"))
	// Actual admitted native gzip recipe-only reference for ordinary success.
	plain, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1596_FIXTURES"), "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar"))
	ok(e)
	var gz bytes.Buffer
	g := gzip.NewWriter(&gz)
	_, e = g.Write(plain)
	ok(e)
	ok(g.Close())
	var got bytes.Buffer
	r, e := ociAnalyze(bytes.NewReader(gz.Bytes()), int64(gz.Len()), &got, 2)
	ok(e)
	if r == nil || !bytes.Equal(got.Bytes(), plain) {
		t.Fatal("actual admitted gzip recipe")
	}
	gid := sha256.Sum256(gz.Bytes())
	add(ociReplayDir+fmt.Sprintf("%x", gid), r.encode())
	add(ociLayerDir+fmt.Sprintf("%x", r.diff)+".tar", plain)
	res, e := s.ociCommit(tree.Tree, &ociSet{gen: tree.Gen, commit: tree.commit, files: files}, 0)
	ok(e)
	if res.Status != "committed" {
		t.Fatal(res.Status)
	}
	cred := Credentials{AccessKeyID: "LOCAL1645", SecretAccessKey: "OwnedOCIRawFallback"}
	server := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer server.Close()
	c, e := newOCIClient(ociConfig{Peer: syncClientConfig{Endpoint: server.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}, Tree: tree.Tree, Dir: t.TempDir(), Mbit: 1, CacheBytes: 16 << 20, Log: io.Discard})
	ok(e)
	b, e := c.blob(t.Context(), 0, digest, false)
	ok(e)
	if b.file == nil || b.replay != nil || c.stats.RecipeFallbacks != 1 {
		t.Fatal("native original fallback path")
	}
	var actual bytes.Buffer
	ok(b.write(t.Context(), 0, b.size, &actual))
	b.close()
	if !bytes.Equal(actual.Bytes(), raw) {
		t.Fatal("full raw proof")
	}
	if _, e = c.blob(t.Context(), 0, missing, false); e == nil {
		t.Fatal("recipe-only invalid succeeded")
	}
	if c.stats.RecipeFallbacks != 1 {
		t.Fatal("invalid recipe-only failure counted as fallback")
	}
	b, e = c.blob(t.Context(), 0, gid, false)
	ok(e)
	if b.replay == nil || b.file != nil {
		t.Fatal("valid replay-only")
	}
	actual.Reset()
	ok(b.write(t.Context(), 0, b.size, &actual))
	b.close()
	if !bytes.Equal(actual.Bytes(), gz.Bytes()) || c.stats.RecipeFallbacks != 1 {
		t.Fatal("native replay exact")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
