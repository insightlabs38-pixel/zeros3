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

func TestBacklogNativeLanceClosure1979(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/1975"
	type row struct {
		Case, Operation, Digest string
		Version, Rows           uint64
		Fragments               []struct {
			PhysicalRows uint64 `json:"physical_rows"`
		}
		Deletions []struct {
			Count uint64
			Where string
		}
		Indices []struct {
			UUID  string
			Files []string
		}
		Receipt map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	raw, e := os.ReadFile(filepath.Join(base, "results.json"))
	ok(e)
	var prior struct{ Snapshots []row }
	ok(json.Unmarshal(raw, &prior))
	raw, e = os.ReadFile(filepath.Join(base, "bitmap-results.json"))
	ok(e)
	var extra []row
	ok(json.Unmarshal(raw, &extra))
	prior.Snapshots = append(prior.Snapshots, extra...)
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
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: "lance", All: true})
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
			dst := "lance/" + rel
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

	out := "/tmp/zs-resume/studies/1979/out/extracted"
	ok(os.MkdirAll(out, 0700))
	latest := map[string]uint64{}
	for _, x := range prior.Snapshots {
		latest[x.Case] = max(latest[x.Case], x.Version)
		t.Run(fmt.Sprintf("%s/%d", x.Case, x.Version), func(t *testing.T) {
			setup(x.Case, filepath.Join(base, "data", x.Case))
			p, e := s.LanceClosure(t.Context(), roots[x.Case], 1, "lance", x.Version, true)
			ok(e)
			var physical, deleted uint64
			var total int64
			for _, f := range x.Fragments {
				physical += f.PhysicalRows
			}
			for _, f := range x.Deletions {
				deleted += f.Count
			}
			for _, f := range x.Receipt {
				total += f.Bytes
			}
			if p.Version != x.Version || p.Rows != x.Rows || p.PhysicalRows != physical || p.Deleted != deleted || p.Fragments != len(x.Fragments) || p.IndexSegments != len(x.Indices) || p.Bytes != total || len(p.Files) != len(x.Receipt) {
				t.Fatal("independent exact closure", p, x)
			}
			for _, f := range p.Files {
				w, yes := x.Receipt[f.Path]
				if !yes || w.Bytes != f.Bytes || w.SHA256 != f.SHA256 {
					t.Fatal("independent content identity", f, w)
				}
			}
			selected := x.Case == "classic-v1" && (x.Version == 1 || x.Version == 6 || x.Version == 9) || x.Case == "stable-v2" && (x.Version == 1 || x.Version == 7 || x.Version == 10) || x.Case == "bitmap-control" && x.Version == 2
			if !selected {
				return
			}
			r, e := s.LanceTree(t.Context(), roots[x.Case], 1, "lance", x.Version, true, "new")
			ok(e)
			if r.SHA256 != p.SHA256 || r.TargetGeneration != 1 {
				t.Fatal("target closure identity")
			}
			rr, e := s.FileTreeOpenReader(r.TargetTree, 1)
			ok(e)
			defer rr.Close()
			seen := 0
			ok(rr.Walk("", func(f FileTreeInfo) error {
				if f.Type == fs.ModeDir {
					return nil
				}
				w, yes := x.Receipt[f.Path]
				if !yes || f.Type != 0 || w.Bytes != f.Size {
					return fmt.Errorf("target path %s", f.Path)
				}
				b, e := rr.Open(f.Path)
				if e != nil {
					return e
				}
				data, e := io.ReadAll(io.NewSectionReader(b, 0, f.Size))
				if e != nil {
					return e
				}
				if fmt.Sprintf("%x", sha256.Sum256(data)) != w.SHA256 {
					return fmt.Errorf("actual target checksum")
				}
				original, e := os.ReadFile(filepath.Join(base, "data", x.Case, filepath.FromSlash(f.Path)))
				if e != nil || !bytes.Equal(data, original) {
					return fmt.Errorf("target exact source")
				}
				dst := filepath.Join(out, fmt.Sprintf("%s-v%d", x.Case, x.Version), filepath.FromSlash(f.Path))
				if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
					return e
				}
				seen++
				return os.WriteFile(dst, data, 0600)
			}))
			if seen != len(x.Receipt) {
				t.Fatal("target exhaustive", seen, len(x.Receipt))
			}
			t.Logf("actual native selected %s v%d rows=%d files=%d bytes=%d dv=%d idx=%d", x.Case, x.Version, p.Rows, len(p.Files), p.Bytes, p.DeletionFiles, p.IndexSegments)
		})
	}
	for c, v := range latest {
		p, e := s.LanceClosure(t.Context(), roots[c], 1, "lance", 0, false)
		ok(e)
		if p.Version != v {
			t.Fatal("latest version", c, p.Version, v)
		}
	}
	if _, e = s.LanceClosure(t.Context(), roots["stable-v2"], 1, "lance", 999, false); e == nil {
		t.Fatal("unavailable version")
	}
	if _, e = s.LanceClosure(t.Context(), roots["stable-v2"], 1, "../bad", 0, false); e == nil {
		t.Fatal("invalid prefix")
	}
	if _, e = s.LanceTree(t.Context(), roots["stable-v2"], 1, "lance", 0, false, roots["stable-v2"]); e == nil {
		t.Fatal("source mutation")
	}
	// Remove one actual index file from a new source generation: previous pinned version remains valid.
	var index string
	for _, x := range prior.Snapshots {
		if x.Case == "stable-v2" && x.Version == 7 {
			for p := range x.Receipt {
				if len(p) > 9 && p[:9] == "_indices/" {
					index = p
					break
				}
			}
		}
	}
	if index == "" {
		t.Fatal("missing fixture index")
	}
	ap, e := s.FileTreeApply(roots["stable-v2"], FileTreeApplyOptions{Expect: 1}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "remove", Path: "lance/" + index})
	})
	ok(e)
	if ap.Root.Gen != 2 {
		t.Fatal("source generation")
	}
	if _, e = s.LanceClosure(t.Context(), roots["stable-v2"], 2, "lance", 7, false); e == nil {
		t.Fatal("missing index ignored")
	}
	if _, e = s.LanceClosure(t.Context(), roots["stable-v2"], 1, "lance", 7, true); e != nil {
		t.Fatal("old generation", e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("all %d independent Lance closures exact", len(prior.Snapshots))
}
