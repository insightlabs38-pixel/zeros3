package main

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"reflect"
	"testing"
)

func TestBacklogNativeOCIVisiblePaths2228(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var f struct {
		Base, One, Two map[string]string
		Source         string
		Layers         map[string]string
	}
	root := "/tmp/zs-resume/studies/2227"
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &f))
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2228", SecretAccessKey: "NativeOCIPathReference"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	rt, e := s.FileTreeCreate()
	must(e)
	var doc ociDoc
	var ops []FileTreeOp
	dirs := map[string]bool{}
	for _, p := range []string{f.Source, root + "/overlay1.tar", root + "/overlay2.tar"} {
		data, e := os.ReadFile(p)
		must(e)
		sum := sha256.Sum256(data)
		name := ociBlobDir + fmt.Sprintf("%x", sum)
		d := path.Dir(name)
		if !dirs[d] {
			dirs[d] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
		}
		ops = append(ops, FileTreeOp{Op: "put", Path: name, Data: data})
		doc.Layers = append(doc.Layers, ociDesc{Digest: ociDigest(sum), MediaType: "application/vnd.oci.image.layer.v1.tar", Size: int64(len(data))})
	}
	app, e := s.FileTreeApply(rt.Tree, FileTreeApplyOptions{Expect: rt.Gen, Commitment: rt.commit}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	cli, e := newOCIClient(ociConfig{Peer: peer, Tree: rt.Tree, Dir: t.TempDir(), CacheBytes: 16 << 20, Log: io.Discard})
	must(e)
	for i, want := range []map[string]string{f.Base, f.One, f.Two} {
		part := doc
		part.Layers = doc.Layers[:i+1]
		view, e := cli.rootfs(ctx, app.Root.Gen, &part)
		must(e)
		got := map[string]string{}
		for n, v := range view {
			if v.h.Typeflag != tar.TypeReg {
				continue
			}
			r, e := cli.readerAt(ctx, v.layer)
			must(e)
			h := sha256.New()
			nbytes, e := io.Copy(h, io.NewSectionReader(r, v.off, v.h.Size))
			must(e)
			if nbytes != v.h.Size {
				t.Fatal("native file size", n)
			}
			got[n] = fmt.Sprintf("%x", h.Sum(nil))
		}
		if !reflect.DeepEqual(got, want) {
			for n, h := range want {
				if got[n] != h {
					t.Errorf("native missing/different %s", n)
				}
			}
			for n := range got {
				if _, ok := want[n]; !ok {
					t.Errorf("native extra %s", n)
				}
			}
			t.Fatal("native visible paths")
		}
		t.Logf("actual signed native OCI layers=%d regular=%d full nodes=%d exact known external regular identities", i+1, len(got), len(view))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
