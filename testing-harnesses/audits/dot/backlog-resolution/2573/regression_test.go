package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type n5BridgeFile2573 struct {
	SHA   string
	Bytes int64
}

func TestBacklogN5ZarrRange2573(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source, Target, MetadataFile string
		Format, Stage                      int
		Trimmed                            bool
		SourceFiles                        map[string]n5BridgeFile2573
		Files                              []struct {
			Source, Target, SHA string
			Offset, Bytes       int64
		}
		Queries []struct{ Region, SHA string }
	}
	var rows []row
	for _, name := range []string{"2571", "2572"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + name + "/fixtures.json")
		must(e)
		var r []row
		must(json.Unmarshal(b, &r))
		rows = append(rows, r...)
	}
	count, queries := 0, 0
	for _, row := range rows {
		if row.Format != 3 || row.Trimmed {
			continue
		}
		count++
		t.Run(fmt.Sprintf("%s-%d", row.Name, row.Stage), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			source, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(source.Tree, source.Gen)
			must(e)
			put := func(w *FileTree, name string, b []byte) {
				t.Helper()
				must(w.MkdirAll(filepath.Dir(name), 0700))
				f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("put length")
				}
				must(f.Close())
			}
			for key, expected := range row.SourceFiles {
				b, e := os.ReadFile(filepath.Join(row.Source, key))
				must(e)
				if int64(len(b)) != expected.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != expected.SHA {
					t.Fatal("pinned source", key)
				}
				put(w, "/n5/"+key, b)
			}
			source, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			target, e := s.FileTreeCreate()
			must(e)
			w, e = s.FileTreeOpen(target.Tree, target.Gen)
			must(e)
			meta, e := os.ReadFile(filepath.Join(row.Target, row.MetadataFile))
			must(e)
			put(w, "/zarr/zarr.json", meta)
			var body int64
			for _, f := range row.Files {
				n := f.Bytes
				name := "/zarr/" + f.Target
				must(w.MkdirAll(filepath.Dir(name), 0700))
				src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/n5/" + f.Source}
				must(w.Apply(&FileTreeOp{Op: "compose", Path: name, Ranges: []RootRange{{From: &src, Offset: f.Offset, Length: &n}}, SHA256: f.SHA}))
				body += n
			}
			named, copied := w.from.named, w.from.copied
			target, e = w.Commit()
			must(e)
			added := w.LastCommit()
			must(w.Close())
			s.sealSegments()
			if named+copied != body {
				t.Fatal("composition accounting", named, copied, body)
			}
			rd, e := s.FileTreeOpenReader(target.Tree, target.Gen)
			must(e)
			for _, f := range row.Files {
				r, e := rd.Open("/zarr/" + f.Target)
				must(e)
				if r.Info.Size != f.Bytes {
					t.Fatal("size", f)
				}
				b := make([]byte, r.Info.Size)
				n, e := r.ReadAt(b, 0)
				must(e)
				if n != len(b) || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
					t.Fatal("composed body", f)
				}
			}
			must(rd.Check())
			must(rd.Close())
			for _, q := range row.Queries {
				b, _, e := s.ArrayRead(target.Tree, target.Gen, "/zarr", q.Region, false)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("native Zarr semantic equivalence", q)
				}
				queries++
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual %s stage=%d body=%d native named=%d copied=%d target commit new block bytes=%d selected hashes=%d", row.Name, row.Stage, body, named, copied, added.BlockBytes, len(row.Queries))
		})
	}
	t.Logf("actual native v3 N5 range composition stages=%d queries=%d", count, queries)
}
