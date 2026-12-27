package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeSparseHugeZarr2014(t *testing.T) {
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
		Lo, Hi, Shape    []int64
		Present, Missing uint64
		Selected         int64
		Files            []file
	}
	var m struct {
		Source string
		Cases  []row
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2014/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Cases) != 4 || m.Cases[0].Missing < 1<<40 {
		t.Fatal("huge control")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("src"))
	var ops []FileTreeOp
	made := map[string]bool{}
	must(filepath.WalkDir(m.Source, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		key, e := filepath.Rel(m.Source, p)
		if e != nil {
			return e
		}
		key = filepath.ToSlash(key)
		parent := filepath.ToSlash(filepath.Dir(key))
		if parent != "." && !made[parent] {
			made[parent] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: parent, All: true})
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		_, e = s.PutObject("src", key, b, "application/octet-stream", nil)
		if e != nil {
			return e
		}
		from := ComposeSource{Bucket: "src", Key: key}
		ops = append(ops, FileTreeOp{Op: "compose", Path: key, All: true, From: &from, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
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
	out := "/tmp/zs-resume/studies/2014/out/extracted"
	must(os.MkdirAll(out, 0700))
	for i, x := range m.Cases {
		begin := time.Now()
		r, e := s.ZarrView(t.Context(), tree, 1, "", x.Lo, x.Hi, "new")
		must(e)
		dt := time.Since(begin)
		if !slices.Equal(r.Shape, x.Shape) || r.Present != x.Present || r.Missing != x.Missing || r.SourceBytes != x.Selected {
			t.Fatal("sparse geometry", r, x)
		}
		rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
		must(e)
		dst := filepath.Join(out, fmt.Sprint(i))
		_, e = rd.Export("", dst, false)
		must(e)
		rd.Close()
		for _, f := range x.Files {
			b, e := os.ReadFile(filepath.Join(dst, f.Target))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
				t.Fatal("exact chunk")
			}
		}
		t.Logf("actual shape=%v present=%d missing=%d selected=%d elapsed=%v", r.Shape, r.Present, r.Missing, r.SourceBytes, dt)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
