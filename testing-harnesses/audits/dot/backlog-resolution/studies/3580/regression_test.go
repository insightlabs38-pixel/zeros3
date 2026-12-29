package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeNixWideClosureTree3580(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type obj struct {
		Store, Raw, SHA string
		Refs            []string
		Size            int64
	}
	var input struct {
		Root    string
		Objects []obj
		Edges   int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3580/out/producers.json")
	must(e)
	must(json.Unmarshal(b, &input))
	if len(input.Objects) != 42 || input.Edges != 80 {
		t.Fatal("actual official closure")
	}
	ctx := context.Background()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	target := newUUIDv7()
	req := TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: target, Create: true}}}
	overwide := TransactionRequest{Version: 2}
	type catEntry struct {
		Store, Path, SHA string
		Refs             []string
		Size             int64
	}
	var cat struct {
		Root    string
		Objects []catEntry
	}
	cat.Root = input.Root
	srcs := make([]*VolumeRoot, 0, len(input.Objects))
	req.Roots[0].Do = append(req.Roots[0].Do, FileTreeOp{Op: "mkdir", Path: "/nar", All: true})
	for _, o := range input.Objects {
		r, e := s.VolumeImportFile(o.Raw, g)
		must(e)
		srcs = append(srcs, r)
		file := "/nar/" + filepath.Base(o.Store) + ".nar"
		cat.Objects = append(cat.Objects, catEntry{Store: o.Store, Path: file, SHA: o.SHA, Refs: o.Refs, Size: o.Size})
		from := &ComposeSource{Volume: r.Volume, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
		req.Roots[0].Do = append(req.Roots[0].Do, FileTreeOp{Op: "compose", Path: file, Ranges: []RootRange{{From: from}}, SHA256: o.SHA})
		overwide.Roots = append(overwide.Roots, TransactionRoot{Volume: newUUIDv7(), Create: true, From: &TransactionFrom{ID: r.Volume, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}})
	}
	raw, e := json.Marshal(cat)
	must(e)
	req.Roots[0].Do = append(req.Roots[0].Do, FileTreeOp{Op: "put", Path: "/closure.json", Data: raw})
	if _, e = s.Transact(ctx, overwide); e == nil {
		t.Fatal("unexpected transaction participant-cap assumption")
	}
	absent := func() {
		r, e := s.FileTreeOpenReader(target, 0)
		if e == nil {
			r.Close()
			t.Fatal("unpublished root visible")
		}
	}
	absent()
	bad := req
	bad.Roots = append([]TransactionRoot(nil), req.Roots...)
	bad.Roots[0].Do = append([]FileTreeOp(nil), req.Roots[0].Do...)
	bad.Roots[0].Do[19].SHA256 = fmt.Sprintf("%064x", 0)
	if _, e = s.Transact(ctx, bad); e == nil {
		t.Fatal("wrong expected payload SHA committed")
	}
	absent()
	res, e := s.Transact(ctx, req)
	must(e)
	if len(res.Roots) != 1 || res.Roots[0].Tree != target || res.Roots[0].Generation != 1 {
		t.Fatal("single catalog root receipt", res)
	}
	verify := func() {
		r, e := s.FileTreeOpenReader(target, 1)
		must(e)
		f, e := r.Open("/closure.json")
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if !bytes.Equal(b, raw) {
			t.Fatal("catalog identity")
		}
		for _, o := range cat.Objects {
			f, e := r.Open(o.Path)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != o.Size || fmt.Sprintf("%x", h.Sum(nil)) != o.SHA {
				t.Fatal("exact packaged NAR", o.Store)
			}
		}
		must(r.Close())
	}
	verify()
	for _, r := range srcs {
		must(s.VolumeDelete(r.Volume))
	}
	verify()
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	verify()
	must(s.Close())
	t.Logf("actual official closure %d nodes %d edges, one native tree transaction, exact every NAR after source retirement/reopen, participant limit untouched", len(input.Objects), input.Edges)
}
