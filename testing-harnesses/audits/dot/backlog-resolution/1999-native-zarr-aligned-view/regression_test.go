package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeZarrView1999(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type item struct {
		Source, Target, SHA256 string
		Bytes                  int64
	}
	type cell struct {
		Name, Source, Metadata string
		Lo, Hi, Shape          []int64
		Original, Selected     int64
		Missing                uint64
		Entries                []item
	}
	var panel struct {
		Results  []cell
		Controls []json.RawMessage
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/1998/results.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	if len(panel.Results) != 28 || len(panel.Controls) != 16 {
		t.Fatal("coverage")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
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
			if !d.Type().IsRegular() {
				return fmt.Errorf("bad source fixture")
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
			src := ComposeSource{Bucket: "src", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: key, All: true, From: &src, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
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
	out := "/tmp/zs-resume/studies/1999/out/extracted"
	must(os.RemoveAll(out)) // only this study's reproducible extracted fixture
	must(os.MkdirAll(out, 0700))
	for i, x := range panel.Results {
		t.Run(fmt.Sprintf("%s/%d", x.Name, i), func(t *testing.T) {
			r, e := s.ZarrView(t.Context(), tree, 1, x.Name, x.Lo, x.Hi, "new")
			must(e)
			if !slices.Equal(r.Shape, x.Shape) || r.SourceBytes != x.Selected || r.Present != uint64(len(x.Entries)) || r.Missing != x.Missing || r.SourceGeneration != 1 || r.TargetGeneration != 1 || r.SourceCommitment != fmt.Sprintf("%x", a.Root.commit) {
				t.Fatal("native geometry", r, x.Name)
			}
			rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
			must(e)
			dest := filepath.Join(out, fmt.Sprintf("%02d", i))
			_, e = rd.Export("", dest, false)
			must(e)
			rd.Close()
			meta, e := os.ReadFile(filepath.Join(dest, "zarr.json"))
			must(e)
			var got, want any
			must(json.Unmarshal(meta, &got))
			must(json.Unmarshal([]byte(x.Metadata), &want))
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(want)
			if string(g) != string(w) {
				t.Fatal("metadata semantics")
			}
			for _, f := range x.Entries {
				b, e := os.ReadFile(filepath.Join(dest, f.Target))
				must(e)
				if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
					t.Fatal("exact original encoded object", f.Target)
				}
			}
			count := 0
			must(filepath.WalkDir(dest, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.Type().IsRegular() {
					count++
				}
				return nil
			}))
			if count != len(x.Entries)+1 {
				t.Fatal("unexpected extra data", count)
			}
			t.Logf("actual name=%s shape=%v present=%d missing=%d src=%d metadata=%d", x.Name, r.Shape, r.Present, r.Missing, r.SourceBytes, r.MetadataBytes)
		})
	}
	for _, raw := range panel.Controls {
		var vals []json.RawMessage
		must(json.Unmarshal(raw, &vals))
		var x string
		var lo, hi []int64
		must(json.Unmarshal(vals[0], &x))
		must(json.Unmarshal(vals[1], &lo))
		must(json.Unmarshal(vals[2], &hi))
		if _, e = s.ZarrView(t.Context(), tree, 1, x, lo, hi, "new"); e == nil || !strings.Contains(e.Error(), "unaligned") {
			t.Fatal("unaligned control", x, e)
		}
	}
	x := panel.Results[0]
	if _, e = s.ZarrView(t.Context(), tree, 1, x.Name, x.Lo, x.Hi, tree); e == nil {
		t.Fatal("source mutation")
	}
	_, e = s.FileTreeApply(tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "compose", Path: x.Name + "/zarr.json", All: true, Ranges: []RootRange{{Data: []byte("{}")}}})
	})
	must(e)
	if _, e = s.ZarrView(t.Context(), tree, 2, x.Name, x.Lo, x.Hi, "new"); e == nil {
		t.Fatal("current invalid metadata")
	}
	r, e := s.ZarrView(t.Context(), tree, 1, x.Name, x.Lo, x.Hi, "new")
	must(e)
	if r.SourceBytes != x.Selected || r.SourceCommitment != fmt.Sprintf("%x", a.Root.commit) {
		t.Fatal("old pin")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
