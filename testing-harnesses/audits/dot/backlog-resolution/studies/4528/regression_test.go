package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeHDF5ExternalCompose4528(t *testing.T) {
	type raw struct {
		Name, SHA string
		Bytes     int64
	}
	var m struct {
		Rows []struct {
			Folder, FileSHA, ValueSHA string
			LogicalBytes              int64
			Sources                   []raw
		}
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(path string) []byte { b, e := os.ReadFile(path); must(e); return b }
	must(json.Unmarshal(read("/tmp/zs-resume/studies/4525/out/result.json"), &m))
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		must(e)
		if len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, r := range m.Rows {
		for _, p := range r.Sources {
			b := read(filepath.Join(os.Getenv("ZS4525_INPUT"), r.Folder, p.Name))
			if int64(len(b)) != p.Bytes || sha256.Sum256(b) != id(p.SHA) {
				t.Fatal("raw source")
			}
			must(w.Apply(&FileTreeOp{Op: "put", Path: "/" + r.Folder + "-" + p.Name, Data: b}))
		}
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	var physical, logical int64
	for _, r := range m.Rows {
		folder := filepath.Join(os.Getenv("ZS4525_INPUT"), r.Folder)
		b := read(filepath.Join(folder, "source.h5"))
		bindings := map[string]HDF5ExternalSource{}
		refs := map[string]ComposeSource{}
		var budget int64
		for _, p := range r.Sources {
			z := read(filepath.Join(folder, p.Name))
			bindings[p.Name] = HDF5ExternalSource{Reader: bytes.NewReader(z), Bytes: p.Bytes, SHA: id(p.SHA)}
			refs[p.Name] = ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: source.Commitment(), Path: "/" + r.Folder + "-" + p.Name}
			budget += p.Bytes
		}
		d, e := BuildHDF5ExternalPhysicalDirectory(ctx, bytes.NewReader(b), int64(len(b)), id(r.FileSHA), "weather", bindings, int64(len(b)), 1<<20, 1<<20, budget, 1024, 20, 1000, 1000, 1000)
		if e != nil {
			t.Fatal(e)
		}
		// maxSourceTotal and map are explicit; exact source IDs retained across native publication.
		into := ComposeInto{Tree: "new", Path: "/weather.raw"}
		got, e := s.FileTreeComposeHDF5External(ctx, d, refs, into, id(r.ValueSHA), budget)
		must(e)
		if got.ComposeIntoResult == nil || got.Size != r.LogicalBytes || got.SHA256 != r.ValueSHA {
			t.Fatal("compose receipt", r.Folder)
		}
		rd, e := s.FileTreeOpenReader(got.Tree, got.Generation)
		must(e)
		f, e := rd.Open("/weather.raw")
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if n != r.LogicalBytes || fmt.Sprintf("%x", h.Sum(nil)) != r.ValueSHA {
			t.Fatal("native exact logical output", r.Folder)
		}
		must(rd.Close())
		for _, p := range d.Parts {
			physical += p.PhysicalBytes
		}
		logical += n
		if z, e := s.FileTreeComposeHDF5External(ctx, d, refs, into, id(r.ValueSHA), budget-1); e == nil || z.ComposeIntoResult != nil {
			t.Fatal("source byte budget")
		}
		incorrect := id(r.ValueSHA)
		incorrect[0] ^= 1
		if z, e := s.FileTreeComposeHDF5External(ctx, d, refs, into, incorrect, budget); e == nil || z.ComposeIntoResult != nil {
			t.Fatal("incorrect logical hash published")
		}
		for k, v := range refs {
			v.Generation = 0
			refs[k] = v
			break
		}
		if z, e := s.FileTreeComposeHDF5External(ctx, d, refs, into, id(r.ValueSHA), budget); e == nil || z.ComposeIntoResult != nil {
			t.Fatal("mutable source accepted")
		}
	}
	if logical != 98304 || physical != 97662 {
		t.Fatal("result inventory", logical, physical)
	}
	vr, e := s.Verify(true)
	must(e)
	t.Logf("actual logical=%d source ranges=%d zero tails=%d verification=%+v", logical, physical, logical-physical, vr)
}
