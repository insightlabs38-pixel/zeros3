package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeLanceProjectedClosure2018(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		Bytes  int64
		SHA256 string
	}
	type row struct {
		Case, Name     string
		Old, New, Rows uint64
		Receipt        map[string]file
		Indices        []json.RawMessage
	}
	base := "/tmp/zs-resume/studies/2018"
	b, e := os.ReadFile(filepath.Join(base, "results.json"))
	must(e)
	var rows []row
	must(json.Unmarshal(b, &rows))
	if len(rows) != 6 {
		t.Fatal("coverage")
	}
	out := filepath.Join(base, "out", "extracted")
	must(os.MkdirAll(out, 0700))
	for _, x := range rows {
		t.Run(x.Case, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("src"))
			root := filepath.Join(base, "data", x.Case)
			var ops []FileTreeOp
			made := map[string]bool{}
			must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() {
					return nil
				}
				rel, e := filepath.Rel(root, p)
				if e != nil {
					return e
				}
				rel = filepath.ToSlash(rel)
				parent := filepath.ToSlash(filepath.Dir(rel))
				if parent != "." && !made[parent] {
					made[parent] = true
					ops = append(ops, FileTreeOp{Op: "mkdir", Path: parent, All: true})
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				_, e = s.PutObject("src", rel, b, "application/octet-stream", nil)
				if e != nil {
					return e
				}
				from := ComposeSource{Bucket: "src", Key: rel}
				ops = append(ops, FileTreeOp{Op: "compose", Path: rel, All: true, From: &from, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
				return nil
			}))
			tree := newUUIDv7()
			a, e := s.FileTreeApply(tree, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				for i := range ops {
					if e := fn(i+1, &ops[i]); e != nil {
						return e
					}
				}
				return nil
			})
			must(e)
			if a.Root == nil || a.Root.Gen != 1 {
				t.Fatal("source")
			}
			r, e := s.LanceClosure(t.Context(), tree, 1, "", x.New, true)
			must(e)
			if r.Rows != x.Rows || r.Version != x.New || len(r.Files) != len(x.Receipt) || r.IndexSegments != len(x.Indices) {
				t.Fatal("actual projected closure", r, x.Case)
			}
			for _, f := range r.Files {
				z, ok := x.Receipt[f.Path]
				if !ok || z.Bytes != f.Bytes || z.SHA256 != f.SHA256 {
					t.Fatal("independent exact selected file", f)
				}
			}
			q, e := s.LanceTree(t.Context(), tree, 1, "", x.New, true, "new")
			must(e)
			if q.SHA256 != r.SHA256 || q.TargetGeneration != 1 {
				t.Fatal("target closure")
			}
			rd, e := s.FileTreeOpenReader(q.TargetTree, 1)
			must(e)
			dst := filepath.Join(out, x.Case)
			_, e = rd.Export("", dst, false)
			must(e)
			rd.Close()
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual case=%s rows=%d files=%d bytes=%d indices=%d", x.Case, r.Rows, len(r.Files), r.Bytes, r.IndexSegments)
		})
	}
}
