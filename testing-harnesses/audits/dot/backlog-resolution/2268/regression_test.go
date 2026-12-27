package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeOCISpoolDiffID2268(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	plain, e := os.ReadFile(base + ".tar")
	must(e)
	diff := sha256.Sum256(plain)
	gzipRaw, e := os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz")
	must(e)
	zstdRaw, e := os.ReadFile(base + ".zst")
	must(e)
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2268", SecretAccessKey: "NativeOCIProofSpool"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	rt, e := s.FileTreeCreate()
	must(e)
	var gen uint64
	stage := func(raw []byte, mt string) ociDesc {
		h := sha256.Sum256(raw)
		name := ociBlobDir + fmt.Sprintf("%x", h)
		a, e := s.FileTreeApply(rt.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			if e := fn(1, &FileTreeOp{Op: "mkdir", Path: path.Dir(name), All: true}); e != nil {
				return e
			}
			return fn(2, &FileTreeOp{Op: "put", Path: name, Data: raw})
		})
		must(e)
		gen = a.Root.Gen
		return ociDesc{Digest: ociDigest(h), Size: int64(len(raw)), MediaType: mt}
	}
	gd := stage(gzipRaw, "application/vnd.oci.image.layer.v1.tar+gzip")
	zd := stage(zstdRaw, "application/vnd.oci.image.layer.v1.tar+zstd")
	actualConfig, e := os.ReadFile("/tmp/zs-resume/oci-fixtures/49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009.json")
	must(e)
	ac := stage(actualConfig, "application/vnd.oci.image.config.v1+json")
	if ac.Digest != "sha256:49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009" {
		t.Fatal("exact actual config")
	}
	customConfig := func(diffs ...string) ociDesc {
		b, e := json.Marshal(map[string]any{"rootfs": map[string]any{"type": "layers", "diff_ids": diffs}})
		must(e)
		return stage(b, "application/vnd.oci.image.config.v1+json")
	}
	bothConfig := customConfig(ociDigest(diff), ociDigest(diff))
	wrongConfig := customConfig(ociDigest(sha256.Sum256([]byte("other decoded body"))))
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
	verify := func(ds []ociDesc, config ociDesc) {
		files, e := c.rootfs(ctx, gen, &ociDoc{Layers: ds, Config: &config})
		must(e)
		if countTemp() != 1 {
			t.Fatal("exact one live logical layer", countTemp())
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
			t.Fatal("spool cleanup")
		}
	}
	verify([]ociDesc{gd}, ac)
	verify([]ociDesc{zd}, ac)
	verify([]ociDesc{gd, zd}, bothConfig)
	if _, e = c.rootfs(ctx, gen, &ociDoc{Layers: []ociDesc{zd}, Config: &wrongConfig}); e == nil || countTemp() != 0 {
		t.Fatal("wrong configuration DiffID", e, countTemp())
	}
	for _, ds := range []ociDesc{gd, zd} {
		sum, _ := parseOCIDigest(ds.Digest)
		blob, e := c.blob(ctx, gen, sum, false)
		must(e)
		defer blob.close()
		zstd := strings.HasSuffix(ds.MediaType, "+zstd")
		for arm := 0; arm < 2; arm++ {
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			var out *ociFile
			if arm == 0 {
				if zstd {
					out, e = c.inflateZstdStock2268(ctx, blob.file, sum, diff)
				} else {
					out, e = c.inflate(ctx, blob.file)
				}
			} else {
				if zstd {
					out, e = c.inflateZstd(ctx, blob.file, sum, diff)
				} else {
					out, e = c.inflateGzipSpool(ctx, blob.file, sum)
				}
			}
			must(e)
			runtime.ReadMemStats(&after)
			elapsed := time.Since(start)
			h := sha256.New()
			must(c.stream(ctx, out, 0, out.size, h))
			if [32]byte(h.Sum(nil)) != diff {
				t.Fatal("complete decoded identity")
			}
			t.Logf("actual %s arm=%d total_alloc=%d sampled_heap_delta=%d decode=%v exact decoded SHA", ds.MediaType, arm, after.TotalAlloc-before.TotalAlloc, int64(after.HeapAlloc)-int64(before.HeapAlloc), elapsed)
			out.closeLocal()
			if countTemp() != 0 {
				t.Fatal("measurement spool leak")
			}
		}
		wrong := sha256.Sum256([]byte("different compressed descriptor"))
		if zstd {
			_, e = c.inflateZstd(ctx, blob.file, wrong, diff)
		} else {
			_, e = c.inflateGzipSpool(ctx, blob.file, wrong)
		}
		if e == nil || countTemp() != 0 {
			t.Fatal("wrong raw digest or leak", e)
		}
		cancelCtx, cancel := context.WithCancel(ctx)
		cancel()
		if zstd {
			_, e = c.inflateZstd(cancelCtx, blob.file, sum, diff)
		} else {
			_, e = c.inflateGzipSpool(cancelCtx, blob.file, sum)
		}
		if e == nil || countTemp() != 0 {
			t.Fatal("cancel or leak", e)
		}
	}
	frag := gzipRaw[:len(gzipRaw)/2]
	f := &ociFile{how: ociInline, data: frag, size: int64(len(frag))}
	if _, e = c.inflateGzipSpool(ctx, f, sha256.Sum256(frag)); e == nil || countTemp() != 0 {
		t.Fatal("truncated layer or leak", e)
	}
	var tiny bytes.Buffer
	zw := gzip.NewWriter(&tiny)
	_, e = zw.Write([]byte("tiny exact"))
	must(e)
	must(zw.Close())
	tf := &ociFile{how: ociInline, size: int64(tiny.Len()), data: tiny.Bytes()}
	decoded, e := c.inflateGzipSpool(ctx, tf, sha256.Sum256(tiny.Bytes()))
	must(e)
	if decoded.local != nil || string(decoded.data) != "tiny exact" || countTemp() != 0 {
		t.Fatal("tiny stock path")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("exact previously accepted OCI raw+DiffID proof preserved, %d regular paths, %d bytes, actual overlay and local lifetime", len(refs), len(plain))
}
