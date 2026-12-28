package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeN52566(t *testing.T) {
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
	if raw := os.Getenv("ZS_N5_CLI_2566"); raw != "" {
		var a []string
		must(json.Unmarshal([]byte(raw), &a))
		runArray(a)
		return
	}
	baseOut := "/workspace/scratch/59970b1bf780/zs-n5-native2566"
	must(os.MkdirAll(baseOut, 0700))
	run, e := os.MkdirTemp(baseOut, "lane-")
	must(e)
	type external struct {
		Path, Dtype, SHA string
		Shape            []int64
	}
	var externalRows []external
	var rows []frame
	for _, name := range []string{"/tmp/zs-resume/studies/2557/fixtures.json", "/tmp/zs-resume/studies/2559/fixtures.json", "/tmp/zs-resume/studies/2562/datasets.json", "/tmp/zs-resume/studies/2564/fixtures.json"} {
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
					if q.Kind == "full" {
						path := filepath.Join(run, fmt.Sprintf("%s-%d.npy", name, r.Stage))
						must(os.WriteFile(path, npy, 0600))
						externalRows = append(externalRows, external{path, r.Dtype, q.SHA, q.Shape})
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
			if name == "large-raw" {
				must(s.Close())
				r := groups[name][0]
				q := r.Queries[1]
				out := filepath.Join(run, "cli.npy")
				args := []string{"n5-read", "-store", home, "-gen", fmt.Sprint(root.Gen), "-box", q.Region, "-npy", "-out", out, root.Tree, "/dataset"}
				raw, e := json.Marshal(args)
				must(e)
				c := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeN52566$")
				c.Env = append(os.Environ(), "ZS_N5_CLI_2566="+string(raw))
				reply, e := c.CombinedOutput()
				if e != nil {
					t.Fatal("native CLI", e, string(reply))
				}
				externalRows = append(externalRows, external{out, r.Dtype, q.SHA, q.Shape})
			}
		})
	}
	b, e := json.MarshalIndent(externalRows, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(run, "external.json"), b, 0600))
	t.Logf("actual N5 external output %s count=%d", run, len(externalRows))
}
func TestBacklogN5SparseSelection2566(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	put := func(path string, b []byte) {
		t.Helper()
		if e := w.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		f, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n, e := f.WriteAt(b, 0)
		if e != nil || n != len(b) {
			t.Fatal(n, e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	put("/sparse/attributes.json", []byte(`{"dimensions":[1000000000000,2],"blockSize":[1,2],"dataType":"uint8","compression":{"type":"raw"}}`))
	put("/sparse/0/0", []byte{0, 0, 0, 2, 0, 0, 0, 1, 0, 0, 0, 2, 13, 17})
	put("/sparse/999999999999/0", []byte{0, 0, 0, 2, 0, 0, 0, 1, 0, 0, 0, 2, 23, 29})
	r, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	out, st, e := s.N5Read(context.Background(), r.Tree, r.Gen, "/sparse", "0:1000000000000:999999999999,:", false)
	if e != nil || !bytes.Equal(out, []byte{13, 17, 23, 29}) || st.SourceFiles != 3 {
		t.Fatal(out, st, e)
	}
	out, st, e = s.N5Read(context.Background(), r.Tree, r.Gen, "/sparse", "0:1000000000000:9223372036854775807,:", false)
	if e != nil || !bytes.Equal(out, []byte{13, 17}) || st.SourceFiles != 2 {
		t.Fatal(out, st, e)
	}
	if _, _, e = s.N5Read(context.Background(), r.Tree, r.Gen, "/sparse", "", false); e == nil {
		t.Fatal("buffered cap")
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, e = s.N5Read(c, r.Tree, r.Gen, "/sparse", "0,:", false); e == nil {
		t.Fatal("cancellation")
	}
}
