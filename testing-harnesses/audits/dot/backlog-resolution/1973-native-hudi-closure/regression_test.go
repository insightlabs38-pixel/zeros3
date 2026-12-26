package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeHudiClosure1973(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/1969/data"
	raw, e := os.ReadFile(filepath.Join(base, "producer-receipts.json"))
	ok(e)
	type row struct {
		Table, Digest string
		Step, Rows    int
		Selected      []struct {
			Path, SHA256 string
			Bytes        int64
		}
	}
	var prior struct{ Snapshots []row }
	ok(json.Unmarshal(raw, &prior))
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("source"))
	roots := map[string]string{}
	sources := map[string]string{}
	setup := func(name, root string) {
		if roots[name] != "" {
			return
		}
		var ops []FileTreeOp
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: "hudi", All: true})
		ok(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if p == root {
				return nil
			}
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			rel = filepath.ToSlash(rel)
			dst := "hudi/" + rel
			if d.IsDir() {
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: dst, All: true})
				return nil
			}
			if d.Type() != 0 {
				return fmt.Errorf("nonregular actual fixture")
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			key := name + "/" + rel
			sum := fmt.Sprintf("%x", sha256.Sum256(b))
			if _, e = s.PutObject("source", key, b, "application/octet-stream", nil); e != nil {
				return e
			}
			from := ComposeSource{Bucket: "source", Key: key}
			ops = append(ops, FileTreeOp{Op: "compose", Path: dst, All: true, From: &from, SHA256: sum})
			return nil
		}))
		id := newUUIDv7()
		res, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		ok(e)
		if res.Status != "committed" {
			t.Fatal("fixture tree")
		}
		roots[name], sources[name] = id, root
	}

	out := "/tmp/zs-resume/studies/1973/out/extracted"
	ok(os.MkdirAll(out, 0700))
	for _, x := range prior.Snapshots {
		t.Run(fmt.Sprintf("%s/%d", x.Table, x.Step), func(t *testing.T) {
			name := fmt.Sprintf("%s-%d", x.Table, x.Step)
			root := filepath.Join(base, "captures", x.Table, fmt.Sprint(x.Step))
			setup(name, root)
			p, e := s.HudiClosure(t.Context(), roots[name], 1, "hudi", true)
			ok(e)
			if p.Version != 8 && p.Version != 9 || p.Table != x.Table || p.SourceGeneration != 1 || p.SHA256 == "" || p.DataFiles == 0 || p.MetadataFiles == 0 {
				t.Fatal("native closure identity", p)
			}
			want := map[string]struct {
				Path, SHA256 string
				Bytes        int64
			}{}
			for _, f := range x.Selected {
				want[f.Path] = f
			}
			if len(p.Files) != len(want) {
				t.Fatal("exact closure paths", len(p.Files), len(want))
			}
			for _, f := range p.Files {
				w, yes := want[f.Path]
				if !yes || w.Bytes != f.Bytes || w.SHA256 != f.SHA256 {
					t.Fatal("exact content", f, w)
				}
			}
			if x.Step != 1 && x.Step != 5 && !(x.Table == "mor-v9" && x.Step == 9) {
				return
			}
			r, e := s.HudiTree(t.Context(), roots[name], 1, "hudi", true, "new")
			ok(e)
			if r.SHA256 != p.SHA256 || r.TargetGeneration != 1 || r.TargetTree == roots[name] {
				t.Fatal("materialized identity")
			}
			rr, e := s.FileTreeOpenReader(r.TargetTree, 1)
			ok(e)
			defer rr.Close()
			seen := 0
			ok(rr.Walk("", func(f FileTreeInfo) error {
				if f.Type == fs.ModeDir {
					return nil
				}
				w, yes := want[f.Path]
				if !yes || f.Type != 0 || w.Bytes != f.Size {
					return fmt.Errorf("target path %s", f.Path)
				}
				file, e := rr.Open(f.Path)
				if e != nil {
					return e
				}
				b, e := io.ReadAll(io.NewSectionReader(file, 0, f.Size))
				if e != nil {
					return e
				}
				if fmt.Sprintf("%x", sha256.Sum256(b)) != w.SHA256 {
					return fmt.Errorf("target digest %s", f.Path)
				}
				src, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Path)))
				if e != nil || !bytes.Equal(src, b) {
					return fmt.Errorf("target bytes %s", f.Path)
				}
				dst := filepath.Join(out, name, filepath.FromSlash(f.Path))
				if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
					return e
				}
				seen++
				return os.WriteFile(dst, b, 0600)
			}))
			if seen != len(want) {
				t.Fatal("target traversal", seen, len(want))
			}
			t.Logf("actual native selected tree %s files=%d bytes=%d data=%d metadata=%d blocks=%d digest=%s", name, len(p.Files), p.Bytes, p.DataFiles, p.MetadataFiles, p.UserLogBlocks, p.SHA256)
		})
	}
	// Current full writer directory contains retained obsolete file bodies; compare current selection with last exact capture.
	for _, table := range []string{"cow-v8", "cow-v9", "mor-v9"} {
		var last row
		for _, x := range prior.Snapshots {
			if x.Table == table && x.Step > last.Step {
				last = x
			}
		}
		setup(table+"-full", filepath.Join(base, table))
		p, e := s.HudiClosure(t.Context(), roots[table+"-full"], 1, "hudi", true)
		ok(e)
		want := map[string]bool{}
		for _, f := range last.Selected {
			want[f.Path] = true
		}
		for _, f := range p.Files {
			if !want[f.Path] {
				t.Fatal("obsolete selected", table, f.Path)
			}
		}
		if len(p.Files) != len(want) {
			t.Fatal("full latest closure count", table, len(p.Files), len(want))
		}
		t.Logf("full retained source %s exact current selection %d files", table, len(p.Files))
	}
	if _, e = s.HudiClosure(t.Context(), roots["mor-v9-full"], 1, "../bad", false); e == nil {
		t.Fatal("invalid prefix")
	}
	if _, e = s.HudiTree(t.Context(), roots["mor-v9-full"], 1, "hudi", false, roots["mor-v9-full"]); e == nil {
		t.Fatal("source mutation")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("all %d actual native selected Hudi closures", len(prior.Snapshots))
}
