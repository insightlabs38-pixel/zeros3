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

func TestBacklogNativeZarrInnerBounds2030(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	paths := []string{"/tmp/zs-resume/studies/1937/data/t5-shard-edit", "/tmp/zs-resume/studies/1998/data/t5-zstd-edit-multiaxis", "/tmp/zs-resume/studies/2001/data/dot-shard", "/tmp/zs-resume/studies/2010/data/start-dot-zstd", "/tmp/zs-resume/studies/2010/data/start-slash-raw"}
	for _, root := range paths {
		t.Run(filepath.Base(root), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("src"))
			var ops []FileTreeOp
			made := map[string]bool{}
			var shards = map[string][32]byte{}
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
				if rel != "zarr.json" {
					shards[rel] = sha256.Sum256(b)
				}
				_, e = s.PutObject("src", rel, b, "", nil)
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
			b, e := os.ReadFile(filepath.Join(root, "zarr.json"))
			must(e)
			var l zarrViewLayout
			must(json.Unmarshal(b, &l))
			lo := make([]int64, len(l.Shape))
			hi := slices.Clone(l.Shape)
			r, e := s.ZarrView(t.Context(), tree, 1, "", lo, hi, "new")
			must(e)
			if r.IndexReadBytes != 0 || r.IndexBytes != 0 || r.Present != uint64(len(shards)) {
				t.Fatal("outer fast path", r)
			}
			rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
			must(e)
			for p, id := range shards {
				f, e := rd.Open(p)
				must(e)
				b := make([]byte, f.Info.Size)
				must(repReadFullAt(f, b, 0))
				if sha256.Sum256(b) != id {
					t.Fatal("unchanged whole shard")
				}
			}
			rd.Close()
			badlo := slices.Clone(lo)
			badlo[0] = 1
			if _, e = s.ZarrView(t.Context(), tree, 1, "", badlo, hi, "new"); e == nil {
				t.Fatal("unaligned origin")
			}
			badhi := slices.Clone(hi)
			badhi[0] = 1
			if _, e = s.ZarrView(t.Context(), tree, 1, "", lo, badhi, "new"); e == nil {
				t.Fatal("unaligned interior end")
			}
			if _, e = s.ZarrView(t.Context(), tree, 1, "", lo[:1], hi, "new"); e == nil {
				t.Fatal("wrong rank")
			}
			if _, e = s.ZarrView(t.Context(), tree, 1, "", lo, hi, tree); e == nil {
				t.Fatal("source target alias")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual %s unchanged outer path with %d shards and invalid controls", filepath.Base(root), len(shards))
		})
	}
}
