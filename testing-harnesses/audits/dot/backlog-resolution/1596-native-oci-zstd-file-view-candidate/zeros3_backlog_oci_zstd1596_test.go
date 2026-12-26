package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogOCIZstd1596(t *testing.T) {
	ctx := t.Context()
	dir := os.Getenv("ZEROS3_1596_FIXTURES")
	read := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	raw := read("0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst")
	plain := read("0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar")
	manifest := read("e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6.json")
	config := read("49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009.json")
	if ociDigest(sha256.Sum256(raw)) != "sha256:0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff" || ociDigest(sha256.Sum256(plain)) != "sha256:9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("pinned public fixture")
	}
	s, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	creds := Credentials{AccessKeyID: "LOCAL1596", SecretAccessKey: "OwnedOCIReferenceOnly"}
	peer := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer peer.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	c, e := newOCIClient(ociConfig{Peer: syncClientConfig{Endpoint: peer.URL, Bucket: "b", Key: "k", Creds: creds, Region: "us-east-1"}, Tree: root.Tree, Dir: t.TempDir(), CacheBytes: 64 << 20, RawReleases: 1, Log: io.Discard})
	if e != nil {
		t.Fatal(e)
	}
	reg, e := newOCIServer(c, false)
	if e != nil {
		t.Fatal(e)
	}
	defer reg.Close()
	server := httptest.NewServer(reg)
	defer server.Close()
	request := func(method, path string, body []byte, code int, headers ...string) (http.Header, []byte) {
		t.Helper()
		if !strings.HasPrefix(path, "http") {
			path = server.URL + path
		}
		q, e := http.NewRequest(method, path, bytes.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < len(headers); i += 2 {
			q.Header.Set(headers[i], headers[i+1])
		}
		r, e := http.DefaultClient.Do(q)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		b, e := io.ReadAll(r.Body)
		if e != nil || r.StatusCode != code {
			t.Fatalf("%s %s code %d want %d: %.200s %v", method, path, r.StatusCode, code, b, e)
		}
		return r.Header, b
	}
	upload := func(b []byte) {
		h, _ := request("POST", "/v2/app/blobs/uploads/", nil, 202)
		loc := h.Get("Location")
		h, _ = request("PATCH", loc, b, 202)
		loc = h.Get("Location")
		request("PUT", loc+"?digest="+url.QueryEscape(ociDigest(sha256.Sum256(b))), nil, 201)
	}
	upload(config)
	upload(raw)
	request("PUT", "/v2/app/manifests/actual", manifest, 201, "Content-Type", ociImageType)
	// The unchanged original gzip-only fallback still rejects this authentic zstd blob.
	f := &ociFile{path: "inline", how: ociInline, size: int64(len(raw)), data: raw}
	if _, e = c.inflate(ctx, f); e == nil {
		t.Fatal("old path unexpectedly accepted zstd")
	}
	// Actual native signed backing + registry HTTP original digest and full compressed bytes.
	_, got := request("GET", "/v2/app/blobs/"+ociDigest(sha256.Sum256(raw)), nil, 200)
	if !bytes.Equal(got, raw) {
		t.Fatal("exact original registry blob")
	}
	_, got = request("GET", "/v2/app/manifests/actual", nil, 200)
	if !bytes.Equal(got, manifest) {
		t.Fatal("exact original manifest")
	}
	// Independently read every regular tar member from the previously external-zstd-decoded tar.
	var args = []string{"app:actual"}
	var expected bytes.Buffer
	tr := tar.NewReader(bytes.NewReader(plain))
	seen := map[string]bool{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || seen[h.Name] {
			continue
		}
		seen[h.Name] = true
		args = append(args, h.Name)
		if _, e = io.Copy(&expected, tr); e != nil {
			t.Fatal(e)
		}
	}
	var out bytes.Buffer
	start := time.Now()
	if e = c.command(ctx, "cat", args, 0, &out); e != nil || !bytes.Equal(out.Bytes(), expected.Bytes()) {
		t.Fatal("native zstd all regular files", len(args)-1, out.Len(), expected.Len(), e)
	}
	t.Logf("oci1596 actual regular=%d cat_bytes=%d ns=%d original=%x diff=%x", len(args)-1, out.Len(), time.Since(start).Nanoseconds(), sha256.Sum256(raw), sha256.Sum256(plain))
	out.Reset()
	if e = c.command(ctx, "ls", []string{"app:actual"}, 0, &out); e != nil || !strings.Contains(out.String(), "etc/alpine-release") {
		t.Fatal("native ls", e)
	}
	// Real OCI mixed-layer view: ordinary gzip upper replaces an actual lower file and removes one via whiteout.
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	for _, x := range []struct {
		name string
		data []byte
	}{{"etc/alpine-release", []byte("owned fixture")}, {"etc/apk/.wh.repositories", nil}} {
		if e = tw.WriteHeader(&tar.Header{Name: x.name, Mode: 0644, Typeflag: tar.TypeReg, Size: int64(len(x.data))}); e != nil {
			t.Fatal(e)
		}
		if _, e = tw.Write(x.data); e != nil {
			t.Fatal(e)
		}
	}
	if e = tw.Close(); e != nil {
		t.Fatal(e)
	}
	var g bytes.Buffer
	gz := gzip.NewWriter(&g)
	if _, e = gz.Write(tarBuf.Bytes()); e != nil {
		t.Fatal(e)
	}
	if e = gz.Close(); e != nil {
		t.Fatal(e)
	}
	makeDoc := func(ids []string, extra bool) ([]byte, []byte) {
		cfg, _ := json.Marshal(map[string]any{"architecture": "amd64", "os": "linux", "rootfs": map[string]any{"type": "layers", "diff_ids": ids}})
		layers := []map[string]any{{"mediaType": "application/vnd.oci.image.layer.v1.tar+zstd", "digest": ociDigest(sha256.Sum256(raw)), "size": len(raw)}}
		if extra {
			layers = append(layers, map[string]any{"mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "digest": ociDigest(sha256.Sum256(g.Bytes())), "size": g.Len()})
		}
		d, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": ociImageType, "config": map[string]any{"mediaType": "application/vnd.oci.image.config.v1+json", "digest": ociDigest(sha256.Sum256(cfg)), "size": len(cfg)}, "layers": layers})
		return cfg, d
	}
	cfg, m := makeDoc([]string{ociDigest(sha256.Sum256(plain)), ociDigest(sha256.Sum256(tarBuf.Bytes()))}, true)
	upload(cfg)
	upload(g.Bytes())
	request("PUT", "/v2/app/manifests/mixed", m, 201, "Content-Type", ociImageType)
	out.Reset()
	if e = c.command(ctx, "cat", []string{"app:mixed", "etc/alpine-release"}, 0, &out); e != nil || out.String() != "owned fixture" {
		t.Fatal("mixed exact replacement", out.String(), e)
	}
	out.Reset()
	if e = c.command(ctx, "cat", []string{"app:mixed", "etc/apk/repositories"}, 0, &out); e == nil || out.Len() != 0 {
		t.Fatal("mixed whiteout", e)
	}
	// Valid compressed layer and valid config blob, but wrong declared DiffID, must not expose anything.
	cfg, m = makeDoc([]string{ociDigest([32]byte{})}, false)
	upload(cfg)
	request("PUT", "/v2/app/manifests/bad-diff", m, 201, "Content-Type", ociImageType)
	out.Reset()
	if e = c.command(ctx, "cat", []string{"app:bad-diff", "bin/busybox"}, 0, &out); !errors.Is(e, errRepMismatch) || out.Len() != 0 {
		t.Fatal("wrong DiffID admitted", out.Len(), e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native backing deep", e, v.Issues)
	}
	// Registry process reopen path, same native committed backing.
	reopened, e := newOCIClient(c.cfg)
	if e != nil {
		t.Fatal(e)
	}
	out.Reset()
	if e = reopened.command(ctx, "cat", []string{"app:actual", "etc/alpine-release"}, 0, &out); e != nil || out.Len() != 7 {
		t.Fatal("registry reopen", e, out.Len())
	}
	t.Log("oci1596 actual manifest/blob, all regular files, mixed upper and whiteout, false DiffID refusal, new client and native deep exact")
}

func TestBacklogOCIZstdBounds1596(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1596_FIXTURES"), "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"))
	if e != nil {
		t.Fatal(e)
	}
	plain, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1596_FIXTURES"), "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar"))
	if e != nil {
		t.Fatal(e)
	}
	c := &ociClient{}
	ctx := t.Context()
	diff := sha256.Sum256(plain)
	sum := sha256.Sum256(raw)
	for _, v := range []struct {
		name      string
		data      []byte
		size      int64
		sum, diff [32]byte
	}{{"wrong-compressed", raw, int64(len(raw)), [32]byte{}, diff}, {"wrong-diff", raw, int64(len(raw)), sum, [32]byte{}}, {"truncated", raw[:len(raw)-1], int64(len(raw) - 1), sha256.Sum256(raw[:len(raw)-1]), diff}, {"over-limit", nil, 257 << 20, sum, diff}, {"wrong-size", raw, int64(len(raw) - 1), sum, diff}} {
		f := &ociFile{path: v.name, how: ociInline, size: v.size, data: v.data}
		if x, e := c.inflateZstd(ctx, f, v.sum, v.diff); e == nil || x != nil {
			t.Fatal(fmt.Sprintf("%s invalid fallback", v.name), e)
		}
	}
	dead, cancel := context.WithCancel(ctx)
	cancel()
	if x, e := c.inflateZstd(dead, &ociFile{how: ociInline, size: int64(len(raw)), data: raw}, sum, diff); !errors.Is(e, context.Canceled) || x != nil {
		t.Fatal("cancel", e)
	}
}
