package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBacklogFixedMixedCapture2089(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, b := range []string{"outera", "outerb"} {
		must(s.CreateBucket(b))
		_, e = s.PutObject(b, "key", []byte("snapshot "+b), "application/octet-stream", nil)
		must(e)
	}
	root, e := s.FileTreeCreate()
	must(e)
	tree := root.Tree
	roots := []*FileTreeRoot{}
	for _, b := range []string{"old generation", "current generation"} {
		w, e := s.FileTreeOpen(tree, root.Gen)
		must(e)
		f, e := w.OpenFile("state", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		n, e := f.WriteAt([]byte(b), 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
	}
	creds := Credentials{AccessKeyID: "LOCAL2089", SecretAccessKey: "owned-local-fixed-fixture"}
	h := NewServer(s, creds, "us-east-1")
	var posts atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == zeros3CapturePath {
			posts.Add(1)
		}
		h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1"}
	caps, e := discoverZeroS3(cfg)
	must(e)
	if caps.Capture != 5 {
		t.Fatal("actual discovery", caps.Capture)
	}
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "fixed-mixed", Members: []CaptureMember{{Name: "old", Kind: "tree", ID: tree}, {Name: "a", Kind: "snapshot", Bucket: "outera"}, {Name: "live", Kind: "tree", ID: tree}, {Name: "b", Kind: "snapshot", Bucket: "outerb"}}, Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "old", Role: "data"}, {Member: "live", Role: "data"}}, Fixed: map[string]uint64{"old": roots[0].Gen}}}
	prior := caps
	prior.Capture = 4
	older := cfg
	older.found = &prior
	var got CaptureResult
	if e := captureCall(older, http.MethodPost, nil, req, &got); e == nil || !strings.Contains(e.Error(), "historical") || posts.Load() != 0 {
		t.Fatal("older discovery must not substitute current", e, posts.Load())
	}
	must(captureCall(cfg, http.MethodPost, nil, req, &got))
	if posts.Load() != 1 || len(got.Members) != 4 || got.Members[0].Generation != roots[0].Gen || got.Members[2].Generation != roots[1].Gen || got.Members[1].Bucket != "outera" || got.Members[3].Bucket != "outerb" {
		t.Fatalf("mixed %+v", got)
	}
	x, e := s.ExperimentShow(req.Series, got.Generation, true)
	must(e)
	for _, p := range x.Available {
		if !p.Ready {
			t.Fatalf("not ready %+v", p)
		}
	}
	dest := filepath.Join(t.TempDir(), "restore")
	rec, e := s.ExperimentRestore(req.Series, got.Generation, dest, false)
	must(e)
	if !rec.Recovered {
		t.Fatal("mixed restore")
	}
	for n, v := range map[string]string{"old/state": "old generation", "live/state": "current generation", "a/key": "snapshot outera", "b/key": "snapshot outerb"} {
		b, e := os.ReadFile(filepath.Join(dest, n))
		must(e)
		if !bytes.Equal(b, []byte(v)) {
			t.Fatal("wrong restored member", n, string(b))
		}
	}
	fixed := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "all-fixed", Members: []CaptureMember{{Name: "old", Kind: "tree", ID: tree}}, Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "old", Role: "data"}}, Fixed: map[string]uint64{"old": roots[0].Gen}}}
	var all CaptureResult
	must(captureCall(cfg, http.MethodPost, nil, fixed, &all))
	if len(all.Members) != 1 || all.Members[0].Generation != roots[0].Gen || all.Members[0].Commitment != fmt.Sprintf("%x", roots[0].commit) {
		t.Fatal("fixed-only")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual signed capability %d; old cached capability refused without POST; mixed four roots and fixed-only exact restore", caps.Capture)
}
