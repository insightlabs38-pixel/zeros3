package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeLanceBlobClosure1985(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/1983"
	raw, e := os.ReadFile(filepath.Join(base, "results.json"))
	ok(e)
	type row struct {
		Version, Rows, PhysicalSlots uint64
		Physical                     uint64            `json:"physical_slots"`
		Counts                       map[string]uint64 `json:"descriptor_kinds"`
		SafeBytes                    int64             `json:"safe_bytes"`
		Receipt                      map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	var prior []row
	ok(json.Unmarshal(raw, &prior))
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("source"))
	roots := map[string]string{}
	sources := map[string]string{}
	setup := func(name, root string) {
		if roots[name] != "" {
			return
		}
		var ops []FileTreeOp
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: "lance", All: true})
		ok(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if p == root {
				return nil
			}
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			rel = filepath.ToSlash(rel)
			dst := "lance/" + rel
			if d.IsDir() {
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: dst, All: true})
				return nil
			}
			if d.Type() != 0 {
				return fmt.Errorf("nonregular actual fixture")
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			key := name + "/" + rel
			sum := fmt.Sprintf("%x", sha256.Sum256(b))
			if _, e = s.PutObject("source", key, b, "application/octet-stream", nil); e != nil {
				return e
			}
			from := ComposeSource{Bucket: "source", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: dst, All: true, From: &from, SHA256: sum})
			return nil
		}))
		id := newUUIDv7()
		res, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		ok(e)
		if res.Status != "committed" {
			t.Fatal("fixture tree")
		}
		roots[name], sources[name] = id, root
	}

	setup("blob", filepath.Join(base, "data/table"))
	out := "/tmp/zs-resume/studies/1985/out/extracted"
	ok(os.MkdirAll(out, 0700))
	for _, x := range prior {
		t.Run(fmt.Sprint(x.Version), func(t *testing.T) {
			p, e := s.LanceClosure(t.Context(), roots["blob"], 1, "lance", x.Version, true)
			ok(e)
			if p.Version != x.Version || p.Rows != x.Rows || p.PhysicalRows != x.Physical || p.Bytes != x.SafeBytes || p.BlobDescriptors != x.Counts["0"]+x.Counts["1"]+x.Counts["2"] || len(p.Files) != len(x.Receipt) {
				t.Fatal("actual physical blob closure", p, x)
			}
			for _, f := range p.Files {
				w, yes := x.Receipt[f.Path]
				if !yes || w.Bytes != f.Bytes || w.SHA256 != f.SHA256 {
					t.Fatal("actual source identity", f, w)
				}
			}
			if x.Version != 1 && x.Version != 4 && x.Version != 6 {
				return
			}
			r, e := s.LanceTree(t.Context(), roots["blob"], 1, "lance", x.Version, true, "new")
			ok(e)
			if r.SHA256 != p.SHA256 || r.TargetGeneration != 1 {
				t.Fatal("target identity")
			}
			rr, e := s.FileTreeOpenReader(r.TargetTree, 1)
			ok(e)
			defer rr.Close()
			seen := 0
			ok(rr.Walk("", func(f FileTreeInfo) error {
				if f.Type == fs.ModeDir {
					return nil
				}
				w, yes := x.Receipt[f.Path]
				if !yes || f.Type != 0 || w.Bytes != f.Size {
					return fmt.Errorf("target path %s", f.Path)
				}
				b, e := rr.Open(f.Path)
				if e != nil {
					return e
				}
				data, e := io.ReadAll(io.NewSectionReader(b, 0, f.Size))
				if e != nil {
					return e
				}
				if fmt.Sprintf("%x", sha256.Sum256(data)) != w.SHA256 {
					return fmt.Errorf("target digest")
				}
				src, e := os.ReadFile(filepath.Join(base, "data/table", filepath.FromSlash(f.Path)))
				if e != nil || !bytes.Equal(src, data) {
					return fmt.Errorf("target source bytes")
				}
				dst := filepath.Join(out, fmt.Sprintf("v%d", x.Version), filepath.FromSlash(f.Path))
				if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
					return e
				}
				seen++
				return os.WriteFile(dst, data, 0600)
			}))
			if seen != len(x.Receipt) {
				t.Fatal("target count")
			}
			t.Logf("native physical Blob v%d rows=%d physical=%d descriptors=%d bytes=%d files=%d", p.Version, p.Rows, p.PhysicalRows, p.BlobDescriptors, p.Bytes, len(p.Files))
		})
	}
	setup("external", "/tmp/zs-resume/studies/1984/data/external-table")
	if _, e = s.LanceClosure(t.Context(), roots["external"], 1, "lance", 1, true); e == nil {
		t.Fatal("external references silently ignored")
	} else {
		t.Logf("actual external descriptor refused: %v", e)
	}
	setup("many", "/tmp/zs-resume/studies/1984/data/multipage")
	p, e := s.LanceClosure(t.Context(), roots["many"], 1, "lance", 1, true)
	ok(e)
	if p.Rows != 1000 || p.BlobDescriptors != 947 {
		t.Fatal("large actual descriptor set", p)
	}
	setup("nonblob", "/tmp/zs-resume/studies/1975/data/stable-v2")
	p, e = s.LanceClosure(t.Context(), roots["nonblob"], 1, "lance", 7, true)
	ok(e)
	if p.Rows != 5397 || p.BlobDescriptors != 0 || p.IndexSegments != 2 {
		t.Fatal("normal Lance regression", p)
	}
	// A necessary actual tombstoned sidecar is still a physical dependency; refuse missing without rewriting the file.
	var missing string
	for _, x := range prior {
		if x.Version == 4 {
			for p := range x.Receipt {
				if filepath.Ext(p) == ".blob" {
					missing = p
					break
				}
			}
		}
	}
	if missing == "" {
		t.Fatal("missing fixture")
	}
	ap, e := s.FileTreeApply(roots["blob"], FileTreeApplyOptions{Expect: 1}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "remove", Path: "lance/" + missing})
	})
	ok(e)
	if ap.Root.Gen != 2 {
		t.Fatal("source generation")
	}
	if _, e = s.LanceClosure(t.Context(), roots["blob"], 2, "lance", 4, false); e == nil {
		t.Fatal("missing sidecar ignored")
	}
	if _, e = s.LanceClosure(t.Context(), roots["blob"], 1, "lance", 4, true); e != nil {
		t.Fatal("previous pin", e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("all %d actual Blob version closures; actual external-reference refusal, 1000-descriptor and plain table controls", len(prior))
}
