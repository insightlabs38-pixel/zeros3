package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeZarrV2Scalar2021(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		Source, Target, SHA256 string
		Bytes                  int64
	}
	type row struct {
		Name          string
		Lo, Hi, Shape []int64
		Missing       uint64
		Entries       []file
	}
	base := "/tmp/zs-resume/studies/2015"
	b, e := os.ReadFile(filepath.Join(base, "results.json"))
	must(e)
	var rows []row
	must(json.Unmarshal(b, &rows))
	if len(rows) != 12 {
		t.Fatal("actual coverage")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("src"))
	made := map[string]bool{}
	seen := map[string]bool{}
	var ops []FileTreeOp
	for _, x := range rows {
		if seen[x.Name] {
			continue
		}
		seen[x.Name] = true
		root := filepath.Join(base, "data", x.Name)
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
			key := x.Name + "/" + filepath.ToSlash(rel)
			par := filepath.ToSlash(filepath.Dir(key))
			if !made[par] {
				made[par] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: par, All: true})
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			_, e = s.PutObject("src", key, b, "", nil)
			if e != nil {
				return e
			}
			from := ComposeSource{Bucket: "src", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: key, All: true, From: &from, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
			return nil
		}))
	}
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
	out := "/tmp/zs-resume/studies/2021/out/extracted"
	must(os.RemoveAll(out))
	must(os.MkdirAll(out, 0700))
	for i, x := range rows {
		t.Run(fmt.Sprintf("%s/%d", x.Name, i), func(t *testing.T) {
			r, e := s.ZarrView(t.Context(), tree, 1, x.Name, x.Lo, x.Hi, "new")
			must(e)
			var n int64
			for _, f := range x.Entries {
				n += f.Bytes
			}
			if !slices.Equal(r.Shape, x.Shape) || r.SourceBytes != n || r.Present != uint64(len(x.Entries)) || r.Missing != x.Missing || r.TargetGeneration != 1 {
				t.Fatal("native v2/scalar geometry", r, x)
			}
			rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
			must(e)
			dst := filepath.Join(out, fmt.Sprint(i))
			_, e = rd.Export("", dst, false)
			must(e)
			rd.Close()
			for _, f := range x.Entries {
				b, e := os.ReadFile(filepath.Join(dst, f.Target))
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
					t.Fatal("exact selected original bytes")
				}
			}
			t.Logf("actual name=%s shape=%v present=%d missing=%d bytes=%d", x.Name, r.Shape, r.Present, r.Missing, n)
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
