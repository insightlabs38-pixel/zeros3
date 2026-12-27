package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeZarrInnerShard2004(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Source, SHA256              string
		Offset, Length, Destination int64
	}
	type shard struct {
		Target, SHA256, Index string
		Bytes                 int64
		Ranges                []span
	}
	type cell struct {
		Source, Name, Metadata, LogicalSHA256 string
		Selected, Missing                     int64
		IndexBytes                            int64 `json:"index_bytes"`
		Shards                                []shard
	}
	type oracle struct{ Results []cell }
	var panel oracle
	b, e := os.ReadFile("/tmp/zs-resume/studies/2003/results.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	if len(panel.Results) != 14 {
		t.Fatal("actual coverage", len(panel.Results))
	}
	out := "/tmp/zs-resume/studies/2004/out/extracted"
	must(os.MkdirAll(out, 0700))
	for j, x := range panel.Results {
		t.Run(fmt.Sprintf("%s/%d", x.Name, j), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer s.Close()
			must(s.CreateBucket("src"))
			var ops []FileTreeOp
			made := map[string]bool{}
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
				src := ComposeSource{Bucket: "src", Key: rel}
				ops = append(ops, FileTreeOp{Op: "compose", Path: rel, All: true, From: &src, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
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
			commit := fmt.Sprintf("%x", a.Root.commit)
			var rhs []FileTreeOp
			rhs = append(rhs, FileTreeOp{Op: "compose", Path: "zarr.json", All: true, Ranges: []RootRange{{Data: []byte(x.Metadata)}}})
			made = map[string]bool{}
			var payload, literal int64
			for _, z := range x.Shards {
				p := filepath.ToSlash(filepath.Dir(z.Target))
				if p != "." && !made[p] {
					made[p] = true
					rhs = append(rhs, FileTreeOp{Op: "mkdir", Path: p, All: true})
				}
				var ranges []RootRange
				var at int64
				for _, r := range z.Ranges {
					if r.Destination != at || r.Length <= 0 {
						t.Fatal("recipe geometry")
					}
					at += r.Length
					payload += r.Length
					src := ComposeSource{Tree: tree, Generation: 1, Commitment: commit, Path: r.Source}
					n := r.Length
					ranges = append(ranges, RootRange{From: &src, Offset: r.Offset, Length: &n})
				}
				idx, e := hex.DecodeString(z.Index)
				must(e)
				literal += int64(len(idx))
				if at+int64(len(idx)) != z.Bytes {
					t.Fatal("shard total")
				}
				ranges = append(ranges, RootRange{Data: idx})
				rhs = append(rhs, FileTreeOp{Op: "compose", Path: z.Target, All: true, Ranges: ranges, SHA256: z.SHA256})
			}
			if payload != x.Selected || literal != x.IndexBytes {
				t.Fatal("overall accounting", payload, literal, x.Selected, x.IndexBytes)
			}
			size := func() int64 {
				var n int64
				must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.Type().IsRegular() {
						v, e := d.Info()
						if e != nil {
							return e
						}
						n += v.Size()
					}
					return nil
				}))
				return n
			}
			before := size()
			start := time.Now()
			dest := newUUIDv7()
			a, e = s.FileTreeApply(dest, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				for i := range rhs {
					if e := fn(i+1, &rhs[i]); e != nil {
						return e
					}
				}
				return nil
			})
			must(e)
			if a.Root == nil || a.Root.Gen != 1 {
				t.Fatal("dest")
			}
			dt := time.Since(start)
			growth := size() - before
			rd, e := s.FileTreeOpenReader(dest, 1)
			must(e)
			p := filepath.Join(out, fmt.Sprintf("%02d", j))
			_, e = rd.Export("", p, false)
			must(e)
			rd.Close()
			for _, z := range x.Shards {
				b, e := os.ReadFile(filepath.Join(p, z.Target))
				must(e)
				if int64(len(b)) != z.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != z.SHA256 {
					t.Fatal("exact shard")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual name=%s selected=%d index=%d metadata=%d whole-store-growth=%d elapsed=%v shards=%d", x.Name, payload, literal, len(x.Metadata), growth, dt, len(x.Shards))
		})
	}
}
