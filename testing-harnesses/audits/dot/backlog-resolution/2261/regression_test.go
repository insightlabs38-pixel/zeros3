package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"strings"
	"testing"
)

func TestBacklogNativeOCIFallback2261(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	plain, e := os.ReadFile(base + ".tar")
	must(e)
	gzipRaw, e := os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz")
	must(e)
	zstdRaw, e := os.ReadFile(base + ".zst")
	must(e)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2261", SecretAccessKey: "NativeOCIFallbackSpool"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	rt, e := s.FileTreeCreate()
	must(e)
	gen := rt.Gen
	var descs []ociDesc
	for _, x := range []struct {
		raw []byte
		mt  string
	}{{gzipRaw, "application/vnd.oci.image.layer.v1.tar+gzip"}, {zstdRaw, "application/vnd.oci.image.layer.v1.tar+zstd"}} {
		h := sha256.Sum256(x.raw)
		name := ociBlobDir + fmt.Sprintf("%x", h)
		a, e := s.FileTreeApply(rt.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			if e := fn(1, &FileTreeOp{Op: "mkdir", Path: path.Dir(name), All: true}); e != nil {
				return e
			}
			return fn(2, &FileTreeOp{Op: "put", Path: name, Data: x.raw})
		})
		must(e)
		gen = a.Root.Gen
		descs = append(descs, ociDesc{Digest: ociDigest(h), Size: int64(len(x.raw)), MediaType: x.mt})
	}
	cache := t.TempDir()
	c, e := newOCIClient(ociConfig{Peer: peer, Tree: rt.Tree, Dir: cache, CacheBytes: 0, Log: io.Discard})
	must(e)
	countTemp := func() int {
		fs, e := os.ReadDir(cache)
		must(e)
		n := 0
		for _, f := range fs {
			if strings.HasPrefix(f.Name(), "decoded-layer-") {
				n++
			}
		}
		return n
	}
	refs := map[string][]byte{}
	tr := tar.NewReader(bytes.NewReader(plain))
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		if h.Typeflag == tar.TypeReg {
			b, e := io.ReadAll(tr)
			must(e)
			refs[path.Clean("/" + h.Name)[1:]] = b
		}
	}
	verify := func(ds []ociDesc) {
		files, e := c.rootfs(ctx, gen, &ociDoc{Layers: ds})
		must(e)
		if countTemp() != 1 {
			t.Fatal("exact one live decoded layer", countTemp())
		}
		for name, want := range refs {
			n := files[name]
			if n == nil || n.h.Typeflag != tar.TypeReg || n.layer.local == nil {
				t.Fatal("regular backing", name)
			}
			var got bytes.Buffer
			must(c.stream(ctx, n.layer, n.off, n.off+n.h.Size, &got))
			if !bytes.Equal(got.Bytes(), want) {
				t.Fatal("exact body", name)
			}
		}
		closeOCILocalLayers(files)
		if countTemp() != 0 {
			t.Fatal("spool leak")
		}
	}
	verify(descs[:1])
	verify(descs[1:])
	verify(descs)
	sum, _ := parseOCIDigest(descs[0].Digest)
	blob, e := c.blob(ctx, gen, sum, false)
	must(e)
	defer blob.close()
	wrong := descs[0]
	wrong.Digest = ociDigest(sha256.Sum256([]byte("different descriptor")))
	if _, e = c.inflateLayer(ctx, blob.file, wrong); e == nil || countTemp() != 0 {
		t.Fatal("wrong descriptor or leak", e, countTemp())
	}
	frag := gzipRaw[:len(gzipRaw)/2]
	f := &ociFile{how: ociInline, data: frag, size: int64(len(frag))}
	truncated := ociDesc{Digest: ociDigest(sha256.Sum256(frag)), Size: f.size, MediaType: descs[0].MediaType}
	if _, e = c.inflateLayer(ctx, f, truncated); e == nil || countTemp() != 0 {
		t.Fatal("truncated layer or leak", e, countTemp())
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = c.inflateLayer(cancelCtx, blob.file, descs[0]); e == nil || countTemp() != 0 {
		t.Fatal("cancelled layer or leak", e, countTemp())
	}
	var tiny bytes.Buffer
	zw := gzip.NewWriter(&tiny)
	_, e = zw.Write([]byte("tiny exact"))
	must(e)
	must(zw.Close())
	tf := &ociFile{how: ociInline, size: int64(tiny.Len()), data: tiny.Bytes()}
	td := ociDesc{Digest: ociDigest(sha256.Sum256(tiny.Bytes())), Size: tf.size, MediaType: descs[0].MediaType}
	decoded, e := c.inflateLayer(ctx, tf, td)
	must(e)
	if decoded.local != nil || string(decoded.data) != "tiny exact" || countTemp() != 0 {
		t.Fatal("tiny path")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual native gzip/zstd and two-layer overlay exact %d regular paths, %d decoded bytes; prior layer spool reclaimed, exact small path and all failure cleanup", len(refs), len(plain))
}
