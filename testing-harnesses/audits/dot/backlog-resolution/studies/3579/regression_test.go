package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeNixAtomicClosureBaseline3579(t *testing.T) {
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
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3579/out/producers.json")
	must(e)
	must(json.Unmarshal(b, &input))
	if len(input.Objects) != 4 {
		t.Fatal("actual diamond")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	ctx := context.Background()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	type catEntry struct {
		Store, Target, SHA string
		Refs               []string
		Size               int64
		Generation         uint64
	}
	var catalog struct {
		Root    string
		Objects []catEntry
	}
	catalog.Root = input.Root
	var srcs []*VolumeRoot
	req := TransactionRequest{Version: 2}
	for _, o := range input.Objects {
		r, e := s.VolumeImportFile(o.Raw, g)
		must(e)
		srcs = append(srcs, r)
		rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(rd, 0, rd.Size()))
		must(e)
		must(rd.Close())
		if n != o.Size || fmt.Sprintf("%x", h.Sum(nil)) != o.SHA {
			t.Fatal("native candidate source identity", o.Store)
		}
		dst := newUUIDv7()
		catalog.Objects = append(catalog.Objects, catEntry{Store: o.Store, Target: dst, SHA: o.SHA, Refs: o.Refs, Size: o.Size, Generation: 1})
		req.Roots = append(req.Roots, TransactionRoot{Volume: dst, Create: true, From: &TransactionFrom{ID: r.Volume, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}})
	}
	catalogBytes, e := json.Marshal(catalog)
	must(e)
	catID := newUUIDv7()
	req.Roots = append(req.Roots, TransactionRoot{Tree: catID, Create: true, Do: []FileTreeOp{{Op: "put", Path: "/closure.json", Data: catalogBytes}}})
	absent := func() {
		for _, x := range catalog.Objects {
			r, e := s.VolumeOpenReader(x.Target, 0)
			if e == nil {
				r.Close()
				t.Fatal("premature volume publication", x.Target)
			}
		}
		r, e := s.FileTreeOpenReader(catID, 0)
		if e == nil {
			r.Close()
			t.Fatal("premature catalog")
		}
	}
	absent()
	bad := req
	bad.Roots = append([]TransactionRoot(nil), req.Roots...)
	f := *bad.Roots[2].From
	f.Commitment = fmt.Sprintf("%064x", 0)
	bad.Roots[2].From = &f
	if _, e := s.Transact(ctx, bad); e == nil {
		t.Fatal("wrong source commitment transaction accepted")
	}
	absent()
	dry := req
	dry.DryRun = true
	if _, e := s.Transact(ctx, dry); e != nil {
		t.Fatal("dry run", e)
	}
	absent()
	res, e := s.Transact(ctx, req)
	must(e)
	if len(res.Roots) != 5 || res.Transaction == "" {
		t.Fatal("native group receipt", res)
	}
	verify := func() {
		r, e := s.FileTreeOpenReader(catID, 1)
		must(e)
		f, e := r.Open("/closure.json")
		must(e)
		data, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		must(r.Close())
		if !bytes.Equal(data, catalogBytes) {
			t.Fatal("catalog identity")
		}
		for _, x := range catalog.Objects {
			r, e := s.VolumeOpenReader(x.Target, x.Generation)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(r, 0, r.Size()))
			must(e)
			must(r.Close())
			if n != x.Size || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
				t.Fatal("published payload", x.Store)
			}
		}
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
	t.Logf("actual diamond four volumes + exact catalog atomic commit %s; no target on wrong bound source or dry run; exact after source retirement and reopen", res.Transaction)
}
