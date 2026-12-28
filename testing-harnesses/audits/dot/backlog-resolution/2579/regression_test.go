package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"

	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeN5RawPolicy2579(t *testing.T) {
	type file struct {
		SHA   string
		Bytes int64
	}
	type query struct {
		Kind, Region, SHA string
		Shape             []int64
	}
	type frame struct {
		Name, Path, Dtype string
		Stage             int
		Files             map[string]file
		Queries           []query
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []frame
	for _, name := range []string{"/tmp/zs-resume/studies/2557/fixtures.json", "/tmp/zs-resume/studies/2559/fixtures.json", "/tmp/zs-resume/studies/2562/datasets.json", "/tmp/zs-resume/studies/2564/fixtures.json", "/tmp/zs-resume/studies/2580/fixtures.json"} {
		b, e := os.ReadFile(name)
		must(e)
		var f []frame
		must(json.Unmarshal(b, &f))
		rows = append(rows, f...)
	}
	groups := map[string][]frame{}
	for _, r := range rows {
		groups[r.Name] = append(groups[r.Name], r)
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			prior := map[string]file{}
			var previous *FileTreeRoot
			var previousQuery query
			read := func(rd *FileTreeReader, path string) ([]byte, error) {
				f, e := rd.Open(path)
				if e != nil {
					return nil, e
				}
				if f.Info.Size < 0 || f.Info.Size > arrayMaxChunk+1<<20 {
					return nil, fmt.Errorf("native source size")
				}
				b := make([]byte, f.Info.Size)
				n, e := f.ReadAt(b, 0)
				if n != len(b) || e != nil {
					return nil, fmt.Errorf("native source read: %v", e)
				}
				return b, nil
			}
			for _, r := range groups[name] {
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				must(w.MkdirAll("/dataset", 0700))
				for name := range prior {
					if _, ok := r.Files[name]; !ok {
						must(w.Remove("/dataset/" + name))
					}
				}
				for _, k := range slices.Sorted(maps.Keys(r.Files)) {
					f := r.Files[k]
					b, e := os.ReadFile(filepath.Join(r.Path, k))
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("producer pin", k)
					}
					if prior[k].SHA == f.SHA {
						continue
					}
					dest := "/dataset/" + k
					must(w.MkdirAll(filepath.Dir(dest), 0700))
					o, e := w.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					n, e := o.WriteAt(b, 0)
					must(e)
					if n != len(b) {
						t.Fatal("native write")
					}
					must(o.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				for k, f := range r.Files {
					b, e := read(rd, "/dataset/"+k)
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("native immutable source file", k)
					}
				}
				info, e := s.N5Inspect(root.Tree, root.Gen, "/dataset")
				must(e)
				if info.Generation != root.Gen || info.Commitment == "" {
					t.Fatal("source identity", info)
				}
				for _, q := range r.Queries {
					out, st, e := s.N5Read(context.Background(), root.Tree, root.Gen, "/dataset", q.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA || st.Info.Commitment != info.Commitment {
						t.Fatal("native N5 selected", q, st)
					}
					if q.Kind == "point" || q.Kind == "full" {
						t.Logf("actual %s stage=%d %s selected=%d source=%d files=%d holes=%d", name, r.Stage, q.Kind, len(out), st.SourceBytes, st.SourceFiles, st.MissingBlocks)
					}
					npy, _, e := s.N5Read(context.Background(), root.Tree, root.Gen, "/dataset", q.Region, true)
					must(e)
					if !bytes.HasSuffix(npy, out) || !bytes.HasPrefix(npy, []byte("\x93NUMPY")) {
						t.Fatal("NPY bytes")
					}
					if name == "large-raw" || name == "large-raw-trimmed" {
						meta := r.Files["attributes.json"].Bytes
						if q.Kind == "point" && st.SourceBytes != meta+18 {
							t.Fatal("narrow native raw point cost", st)
						}
						if q.Kind == "edge" && st.SourceBytes > meta+7000 {
							t.Fatal("narrow native raw edge cost", st)
						}
						if q.Kind == "full" {
							var total int64
							for _, f := range r.Files {
								total += f.Bytes
							}
							if st.SourceBytes != total {
								t.Fatal("broad native raw source cost", st, total)
							}
						}
					}
					if name == "raw" && q.Kind == "point" {
						if st.SourceBytes != r.Files["attributes.json"].Bytes+r.Files["1/1/2"].Bytes {
							t.Fatal("small raw unchanged", st)
						}
					}

				}
				if previous != nil {
					out, _, e := s.N5Read(context.Background(), previous.Tree, previous.Gen, "/dataset", previousQuery.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(out)) != previousQuery.SHA {
						t.Fatal("old generation")
					}
				}
				t.Logf("actual %s stage=%d queries=%d", name, r.Stage, len(r.Queries))
				must(rd.Check())
				must(rd.Close())
				prior = r.Files
				previous = root
				previousQuery = r.Queries[1]
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}

		})
	}
}
