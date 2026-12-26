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
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeDeltaClosure1968(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1968/variant-single-checkpoint-metadata/corrected-results.json")
	ok(e)
	type priorRow struct {
		Table                       string
		Version, Checkpoint, Active int64
		ClosureBytes                int64 `json:"closure_bytes"`
		Rows                        int
		Paths                       []string
		SourceDataDigest            string `json:"source_data_digest"`
	}
	var prior struct{ Snapshots []priorRow }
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
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: "delta", All: true})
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
			dst := "delta/" + rel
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
	out := "/tmp/zs-resume/studies/1968/out/extracted"
	ok(os.MkdirAll(out, 0700))
	export := func(name string, v int64, expect *priorRow) {
		id := roots[name]
		start, e := s.DeltaClosure(t.Context(), id, 1, "delta", v, true)
		ok(e)
		if expect != nil && (start.Bytes != expect.ClosureBytes || int64(start.ActiveFiles) != expect.Active) {
			t.Fatal("deep plan changed selection")
		}
		dest, e := s.DeltaTree(t.Context(), id, 1, "delta", v, true, "new")
		ok(e)
		if dest.SHA256 != start.SHA256 || dest.TargetGeneration != 1 || dest.TargetTree == id {
			t.Fatal("native selected closure identity")
		}
		got, e := s.DeltaClosure(t.Context(), dest.TargetTree, dest.TargetGeneration, "", v, true)
		ok(e)
		if got.SHA256 != start.SHA256 || got.Version != v || got.TableID != start.TableID || !slices.Equal(got.Files, start.Files) {
			t.Fatal("selected target closure portable digest", got, start)
		}
		r, e := s.FileTreeOpenReader(dest.TargetTree, dest.TargetGeneration)
		ok(e)
		defer r.Close()
		want := map[string]DeltaClosureFile{}
		for _, f := range start.Files {
			want[f.Path] = f
		}
		dir := filepath.Join(out, fmt.Sprintf("%s-v%d", name, v))
		ok(os.MkdirAll(dir, 0700))
		seen := 0
		ok(r.Walk("", func(info FileTreeInfo) error {
			p := filepath.Join(dir, filepath.FromSlash(info.Path))
			if info.Type == fs.ModeDir {
				return os.MkdirAll(p, 0700)
			}
			w, yes := want[info.Path]
			if !yes || info.Size != w.Bytes {
				return fmt.Errorf("unexpected target file %s", info.Path)
			}
			f, e := r.Open(info.Path)
			if e != nil {
				return e
			}
			body, e := io.ReadAll(io.NewSectionReader(f, 0, info.Size))
			if e != nil {
				return e
			}
			if fmt.Sprintf("%x", sha256.Sum256(body)) != w.SHA256 {
				return fmt.Errorf("actual target digest")
			}
			old, e := os.ReadFile(filepath.Join(sources[name], filepath.FromSlash(info.Path)))
			if e != nil {
				return e
			}
			if !bytes.Equal(old, body) {
				return fmt.Errorf("source target exact bytes")
			}
			seen++
			return os.WriteFile(p, body, 0600)
		}))
		if seen != len(want) {
			t.Fatal("missing selected target files")
		}
		t.Logf("native materialized table=%s version=%d files=%d bytes=%d closure=%s", name, v, seen, start.Bytes, start.SHA256)
	}
	for _, x := range prior.Snapshots {
		t.Run(fmt.Sprintf("%s/%d", x.Table, x.Version), func(t *testing.T) {
			if x.Table == "v2-feature" { setup(x.Table, "/tmp/zs-resume/studies/1968/variant-single-checkpoint-metadata/v2-feature") } else { setup(x.Table, filepath.Join("/tmp/zs-resume/studies/1963/data", x.Table)) }
			p, e := s.DeltaClosure(t.Context(), roots[x.Table], 1, "delta", x.Version, false)
			ok(e)
			paths := make([]string, 0, len(p.Files))
			for _, f := range p.Files {
				paths = append(paths, f.Path)
			}
			if p.Version != x.Version || p.Checkpoint != x.Checkpoint || int64(p.ActiveFiles) != x.Active || p.Bytes != x.ClosureBytes || !slices.Equal(paths, x.Paths) {
				t.Fatal("independent exact selection", p, x)
			}
			if x.Table == "classic" && x.Version == 4 || x.Table == "v2-feature" || x.Table == "dv-state" && x.Version == 6 {
				export(x.Table, x.Version, &x)
			}
		})
	}
	for _, name := range []string{"complete", "fallback", "incomplete"} {
		t.Run("multipart-"+name, func(t *testing.T) {
			key := "multipart-" + name
			setup(key, filepath.Join("/tmp/zs-resume/studies/1966/data", name))
			p, e := s.DeltaClosure(t.Context(), roots[key], 1, "delta", 4, false)
			if name == "incomplete" {
				if e == nil {
					t.Fatal("incomplete current checkpoint without older log")
				}
				return
			}
			ok(e)
			v := int64(4)
			if name == "fallback" {
				v = 3
			}
			if p.Checkpoint != v || p.ActiveFiles != 3 {
				t.Fatal("multipart selection", p)
			}
			if name == "complete" {
				export(key, 4, nil)
			}
		})
	}
	// Real writer persisted nonnull DV descriptor Parquet checkpoint at version6.
	setup("dv-checkpoint", "/tmp/zs-resume/studies/1964/data/dv-checkpoint")
	p, e := s.DeltaClosure(t.Context(), roots["dv-checkpoint"], 1, "delta", 6, false)
	ok(e)
	if p.Checkpoint != 6 || p.ActiveFiles != 3 {
		t.Fatal("native nonnull DV checkpoint", p)
	}
	export("dv-checkpoint", 6, nil)
	if _, e = s.DeltaClosure(t.Context(), roots["classic"], 1, "../bad", 4, false); e == nil {
		t.Fatal("noncanonical prefix")
	}
	if _, e = s.DeltaClosure(t.Context(), roots["classic"], 1, "delta", 100, false); e == nil {
		t.Fatal("missing future version")
	}
	if _, e = s.DeltaTree(t.Context(), roots["classic"], 1, "delta", 4, false, roots["classic"]); e == nil {
		t.Fatal("source mutation")
	}
	// Actual reader's required v2 and DV features were decoded rather than ignored.
	for _, name := range []string{"v2-feature", "dv-checkpoint"} {
		p, e := s.DeltaClosure(t.Context(), roots[name], 1, "delta", -1, false)
		ok(e)
		need := "deletionVectors"
		if name == "v2-feature" {
			need = "v2Checkpoint"
		}
		if p.ReaderVersion != 3 || !slices.Contains(p.ReaderFeatures, need) {
			t.Fatal("protocol reader features", p)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log(strings.Join([]string{"18 independent closure versions exact", "complete/fallback multipart", "source generation immutable", "five actual extracted selected trees"}, "; "))
}
