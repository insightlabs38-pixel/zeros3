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

func TestBacklogNativeZarrInnerView2013(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type shard struct {
		Target, SHA256 string
		Bytes          int64
	}
	type row struct {
		Source, Name, Metadata string
		Lo, Hi, Shape          []int64
		Selected               int64
		IndexBytes             int64 `json:"index_bytes"`
		Missing                uint64
		Shards                 []shard
	}
	out := "/tmp/zs-resume/studies/2013/out/extracted"
	must(os.RemoveAll(out))
	must(os.MkdirAll(out, 0700))
	total := 0
	for _, id := range []int{2003, 2010} {
		var panel struct{ Results []row }
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/results.json", id))
		must(e)
		must(json.Unmarshal(b, &panel))
		s, e := OpenStore(t.TempDir())
		must(e)
		must(s.CreateBucket("src"))
		var ops []FileTreeOp
		seen := map[string]bool{}
		made := map[string]bool{}
		for _, x := range panel.Results {
			if seen[x.Name] {
				continue
			}
			seen[x.Name] = true
			must(filepath.WalkDir(x.Source, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() {
					return nil
				}
				rel, e := filepath.Rel(x.Source, p)
				if e != nil {
					return e
				}
				key := x.Name + "/" + filepath.ToSlash(rel)
				parent := filepath.ToSlash(filepath.Dir(key))
				if !made[parent] {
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
		for i, x := range panel.Results {
			total++
			t.Run(fmt.Sprintf("%d-%s-%d", id, x.Name, i), func(t *testing.T) {
				r, e := s.ZarrView(t.Context(), tree, 1, x.Name, x.Lo, x.Hi, "new")
				must(e)
				if !slices.Equal(r.Shape, x.Shape) || r.SourceBytes != x.Selected || r.IndexBytes != x.IndexBytes || r.InnerMissing != x.Missing || r.Present != uint64(len(x.Shards)) || r.IndexReadBytes <= 0 || r.SourceGeneration != 1 || r.TargetGeneration != 1 {
					t.Fatal("native inner geometry", r, x.Name)
				}
				rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
				must(e)
				p := filepath.Join(out, fmt.Sprintf("%d-%02d", id, i))
				_, e = rd.Export("", p, false)
				must(e)
				rd.Close()
				meta, e := os.ReadFile(filepath.Join(p, "zarr.json"))
				must(e)
				var got, want any
				must(json.Unmarshal(meta, &got))
				must(json.Unmarshal([]byte(x.Metadata), &want))
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(want)
				if string(g) != string(w) {
					t.Fatal("metadata")
				}
				for _, z := range x.Shards {
					b, e := os.ReadFile(filepath.Join(p, z.Target))
					must(e)
					if int64(len(b)) != z.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != z.SHA256 {
						t.Fatal("exact shard", z.Target)
					}
				}
				t.Logf("group=%d actual=%s shape=%v payload=%d index=%d index-read=%d inner=%d missing=%d shards=%d", id, x.Name, r.Shape, r.SourceBytes, r.IndexBytes, r.IndexReadBytes, r.InnerPresent, r.InnerMissing, r.Present)
			})
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.Close())
	}
	if total != 26 {
		t.Fatal("actual coverage", total)
	}
}
