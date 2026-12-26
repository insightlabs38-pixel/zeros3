package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogOCIRange1607(t *testing.T) {
	s, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL1607", SecretAccessKey: "OwnedRangeReferenceOnly"}
	peer := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer peer.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	c, e := newOCIClient(ociConfig{Peer: syncClientConfig{Endpoint: peer.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}, Tree: root.Tree, Dir: t.TempDir(), RawReleases: 0, Log: io.Discard})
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
	query := func(method, path string, b []byte, headers ...string) (int, http.Header, []byte) {
		t.Helper()
		if !strings.HasPrefix(path, "http") {
			path = server.URL + path
		}
		q, e := http.NewRequest(method, path, bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < len(headers); i += 2 {
			q.Header.Set(headers[i], headers[i+1])
		}
		r, e := http.DefaultClient.Do(q)
		if e != nil {
			t.Fatal(method, path, e)
		}
		defer r.Body.Close()
		data, e := io.ReadAll(r.Body)
		if e != nil {
			t.Fatal("complete response", method, path, e)
		}
		return r.StatusCode, r.Header, data
	}
	put := func(b []byte) {
		code, _, data := query("POST", "/v2/app/blobs/uploads/?digest="+url.QueryEscape(ociDigest(sha256.Sum256(b))), b)
		if code != 201 {
			t.Fatal("actual upload", code, string(data))
		}
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1596_FIXTURES"), "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"))
	if e != nil {
		t.Fatal(e)
	}
	put(raw)
	put(nil)
	owner, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	p := owner[:2<<20]
	if e = tw.WriteHeader(&tar.Header{Name: "owner.go", Mode: 0644, Size: int64(len(p))}); e != nil {
		t.Fatal(e)
	}
	if _, e = tw.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = tw.Close(); e != nil {
		t.Fatal(e)
	}
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	if _, e = w.Write(tb.Bytes()); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	wire := gz.Bytes()
	put(wire)
	config, _ := json.Marshal(map[string]any{"architecture": "amd64", "os": "linux", "rootfs": map[string]any{"type": "layers", "diff_ids": []string{ociDigest(sha256.Sum256(tb.Bytes()))}}})
	put(config)
	manifest, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": ociImageType, "config": map[string]any{"mediaType": "application/vnd.oci.image.config.v1+json", "digest": ociDigest(sha256.Sum256(config)), "size": len(config)}, "layers": []map[string]any{{"mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "digest": ociDigest(sha256.Sum256(wire)), "size": len(wire)}}})
	if code, _, data := query("PUT", "/v2/app/manifests/v1", manifest, "Content-Type", ociImageType); code != 201 {
		t.Fatal("actual manifest", code, string(data))
	}
	if _, e = c.settleAll(t.Context(), t.TempDir()); e != nil {
		t.Fatal(e)
	}
	b, e := c.blob(t.Context(), 0, sha256.Sum256(wire), false)
	if e != nil || b.replay == nil || b.file != nil {
		t.Fatal("actual old-blob native replay", e)
	}
	b.close()
	for _, fx := range []struct {
		name string
		data []byte
	}{{"raw-public", raw}, {"native-replay", wire}, {"empty", nil}} {
		path := "/v2/app/blobs/" + ociDigest(sha256.Sum256(fx.data))
		n := int64(len(fx.data))
		for _, rang := range []string{"", "bytes=0-0", "bytes=3-9", "bytes=0-9223372036854775807", "bytes=1-9223372036854775807", "bytes=-9223372036854775807", "bytes=-0", "bytes=--9223372036854775808", "bytes=4-2", "bytes=oops-", "bytes=0-1,3-4", "foo=0-1", fmt.Sprintf("bytes=%d-", n), "bytes=1-"} {
			code, h, data := query("GET", path, nil, "Range", rang)
			r, seen, ok := parseRangeSpec(rang, n)
			want := fx.data
			expected := 200
			contentRange := ""
			if seen {
				if !ok {
					expected = 416
					contentRange = fmt.Sprintf("bytes */%d", n)
				} else {
					expected = 206
					want = fx.data[r.start : r.end+1]
					contentRange = fmt.Sprintf("bytes %d-%d/%d", r.start, r.end, n)
				}
			}
			if code != expected || h.Get("Content-Range") != contentRange {
				t.Fatal("exact HTTP range", fx.name, rang, code, expected, h.Get("Content-Range"), contentRange)
			}
			if expected != 416 && (!bytes.Equal(want, data) || h.Get("Content-Length") != strconv.Itoa(len(want))) {
				t.Fatal("exact ranged bytes and length", fx.name, rang, len(data), len(want), h.Get("Content-Length"))
			}
		}
		code, h, data := query("HEAD", path, nil, "Range", "bytes=0-0")
		if code != 200 || len(data) != 0 || h.Get("Content-Length") != strconv.Itoa(len(fx.data)) {
			t.Fatal("existing HEAD semantics", fx.name, code, h)
		}
		t.Logf("oci1607 actual %s range matrix exact bytes=%d", fx.name, n)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
