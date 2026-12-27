package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeHugeZarrExactCount2028(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var x struct {
		Shape, Grid            []int64
		Total, Missing, Source string
		Present                uint64
		Files                  []struct {
			Path, SHA256 string
			Bytes        int64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2027/manifest.json")
	must(e)
	must(json.Unmarshal(b, &x))
	if x.Total != "295147905179352825856" || x.Missing != "295147905179352825854" {
		t.Fatal("producer exact count")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("src"))
	var ops []FileTreeOp
	made := map[string]bool{}
	for _, f := range x.Files {
		b, e := os.ReadFile(filepath.Join(x.Source, f.Path))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
			t.Fatal("fixture identity")
		}
		_, e = s.PutObject("src", f.Path, b, "", nil)
		must(e)
		dir := filepath.ToSlash(filepath.Dir(f.Path))
		if dir != "." && !made[dir] {
			made[dir] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: dir, All: true})
		}
		from := ComposeSource{Bucket: "src", Key: f.Path}
		ops = append(ops, FileTreeOp{Op: "compose", Path: f.Path, All: true, From: &from, SHA256: f.SHA256})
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
	out := "/tmp/zs-resume/studies/2028/out/extracted"
	must(os.RemoveAll(out))
	must(os.MkdirAll(out, 0700))
	cases := []struct {
		lo, hi           []int64
		present, missing uint64
		exact            string
	}{{[]int64{0, 0, 0}, x.Shape, 2, math.MaxUint64, x.Missing}, {[]int64{0, 0, 0}, x.Grid, 1, 0, ""}, {[]int64{32, 32, 32}, []int64{48, 48, 48}, 0, 1, ""}}
	for i, q := range cases {
		r, e := s.ZarrView(t.Context(), tree, 1, "", q.lo, q.hi, "new")
		must(e)
		shape := make([]int64, 3)
		for i := range shape {
			shape[i] = q.hi[i] - q.lo[i]
		}
		if !slices.Equal(r.Shape, shape) || r.Present != q.present || r.Missing != q.missing || r.MissingExact != q.exact {
			t.Fatal("exact result", r, q)
		}
		rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
		must(e)
		_, e = rd.Export("", filepath.Join(out, fmt.Sprint(i)), false)
		must(e)
		rd.Close()
		t.Logf("actual shape=%v present=%d missing=%d exact=%s", r.Shape, r.Present, r.Missing, r.MissingExact)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
