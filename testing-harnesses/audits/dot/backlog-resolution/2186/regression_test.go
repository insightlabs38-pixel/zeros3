package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func actionField2186(num int, b []byte) []byte {
	return append(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(num<<3|2)), uint64(len(b))), b...)
}
func actionVarint2186(num int, v uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(num<<3)), v)
}
func TestBacklogNativeCompressedActionCAS2186(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2186", SecretAccessKey: "LocalCompressedBlobProof"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	root, e := s.FileTreeCreate()
	must(e)
	front := func() (*actFront, *httptest.Server) {
		f, e := newActFront(ctx, actionsConfig{Peer: peer, Tree: root.Tree, Dir: t.TempDir(), CacheBytes: 16 << 20, MaxBlob: 8 << 20, Log: io.Discard})
		must(e)
		return f, httptest.NewServer(f)
	}
	f, httpFront := front()
	request := func(ts *httptest.Server, method, path, encoding, size string, b []byte) (int, []byte) {
		req, e := http.NewRequest(method, ts.URL+path, bytes.NewReader(b))
		must(e)
		if encoding != "" {
			req.Header.Set("Content-Encoding", encoding)
		}
		if size != "" {
			req.Header.Set("X-Digest-SizeBytes", size)
		}
		resp, e := ts.Client().Do(req)
		must(e)
		defer resp.Body.Close()
		out, e := io.ReadAll(resp.Body)
		must(e)
		return resp.StatusCode, out
	}
	var result []byte
	type actual struct {
		path string
		body []byte
	}
	var seen []actual
	var logical int64
	for i, p := range []string{"/tmp/zs-base223/zeros3.go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5"} {
		raw, e := os.ReadFile(p)
		must(e)
		raw = raw[:min(len(raw), 2<<20)]
		sha := sha256.Sum256(raw)
		id := hex.EncodeToString(sha[:])
		path := "/cas/" + id
		seen = append(seen, actual{path, raw})
		logical += int64(len(raw))
		compress := func(raw []byte) []byte {
			c := exec.Command("zstd", "-q", "-3", "-c")
			c.Stdin = bytes.NewReader(raw)
			b, e := c.Output()
			must(e)
			return b
		}
		var b []byte
		if i == 1 {
			b = append(compress(raw[:len(raw)/2]), compress(raw[len(raw)/2:])...)
		} else {
			b = compress(raw)
		}
		// Valid actual compressed representation but the first request's stated size is inaccurate.
		if i == 0 {
			if code, _ := request(httpFront, "PUT", path, "zstd", strconv.Itoa(len(raw)+1), b); code != 400 {
				t.Fatal("wrong stated size", code)
			}
			if code, _ := request(httpFront, "GET", path, "", "", nil); code != 404 {
				t.Fatal("incomplete upload visible", code)
			}
		}
		if code, msg := request(httpFront, "PUT", path, "zstd", strconv.Itoa(len(raw)), b); code != 200 {
			t.Fatal("actual compressed CAS", code, string(msg))
		}
		if code, out := request(httpFront, "GET", path, "", "", nil); code != 200 || !bytes.Equal(out, raw) {
			t.Fatal("immediate logical body", code)
		}
		dh := append(actionField2186(1, []byte(id)), actionVarint2186(2, uint64(len(raw)))...)
		result = append(result, actionField2186(2, append(actionField2186(1, []byte(filepath.Base(p))), actionField2186(2, dh)...))...)
		t.Logf("actual external compressed CAS file=%s wire=%d logical=%d exact GET", filepath.Base(p), len(b), len(raw))
	}
	// The ordinary identity PUT contract remains unchanged.
	raw := []byte("ordinary identity control")
	sha := sha256.Sum256(raw)
	path := "/cas/" + hex.EncodeToString(sha[:])
	if code, msg := request(httpFront, "PUT", path, "", "", raw); code != 200 {
		t.Fatal(code, string(msg))
	}
	logical += int64(len(raw))
	if f.snapshot().BlobPutBytes != logical {
		t.Fatal("logical accounting", f.snapshot())
	}
	key := sha256.Sum256([]byte("actual native compressed cache result"))
	apath := "/ac/" + hex.EncodeToString(key[:])
	if code, msg := request(httpFront, "PUT", apath, "", "", result); code != 200 {
		t.Fatal(code, string(msg))
	}
	httpFront.Close()
	f.close()
	f2, server2 := front()
	defer server2.Close()
	defer f2.close()
	if code, b := request(server2, "GET", apath, "", "", nil); code != 200 || !bytes.Equal(b, result) {
		t.Fatal("published action result", code)
	}
	for _, a := range seen {
		if code, b := request(server2, "GET", a.path, "", "", nil); code != 200 || !bytes.Equal(a.body, b) {
			t.Fatal("fresh native body", code)
		}
	}
	_, rd, e := s.fileTreeAt(root.Tree, 0)
	must(e)
	v, e := s.actVerify(rd)
	rd.Close()
	must(e)
	if !v.OK || v.Actions != 1 {
		t.Fatal(v)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
