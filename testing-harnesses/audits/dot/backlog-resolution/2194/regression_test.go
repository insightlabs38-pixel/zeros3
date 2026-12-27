package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type range2194 struct {
	Offset, Literal, Length int64
	Source                  string
	SourceOffset            int64 `json:"source_offset"`
	SHA256                  string
}
type file2194 struct {
	Bytes  int64
	SHA256 string
	Ranges []range2194
}
type plan2194 struct {
	Target                       string
	Whole, Literal, Reused, Refs int64
	Deleted                      []string
	LogicalSHA256                string `json:"logical_sha256"`
	Files                        map[string]file2194
}

func TestBacklogNativeCrossShardReframe2194(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	root := "/tmp/zs-resume/studies/2193"
	source := "/tmp/zs-resume/studies/2011/data/t5-zstd-base"
	for _, label := range []string{"same-layout-edit", "split-same", "wide-start-edit", "wide-start-other-level", "wide-start-same"} {
		t.Run(label, func(t *testing.T) {
			raw, e := os.ReadFile(root + "/" + label + "-coordinate.json")
			must(e)
			var plan plan2194
			must(json.Unmarshal(raw, &plan))
			target := root + "/data/" + label
			if label == "same-layout-edit" {
				target = "/tmp/zs-resume/studies/2011/data/t5-zstd-edit"
			}
			meta, e := os.ReadFile(target + "/zarr.json")
			must(e)
			a, e := parseArrayNode("", meta)
			must(e)
			if a.opaque != "" || a.chain.ab.shard == nil {
				t.Fatal("target geometry")
			}
			for _, reframe := range []bool{false, true} {
				t.Run(fmt.Sprint(reframe), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					must(e)
					defer s.Close()
					base, e := s.ArrayImportDir(ctx, source, "", "")
					must(e)
					rd, e := s.FileTreeOpenReader(base.Tree, base.Generation)
					must(e)
					defer rd.Close()
					commit := rd.root.commit
					size := func() int64 {
						var n int64
						must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							if d.Type().IsRegular() {
								st, e := d.Info()
								if e != nil {
									return e
								}
								n += st.Size()
							}
							return nil
						}))
						return n
					}
					before := size()
					start := time.Now()
					var ops []FileTreeOp
					var literal, reused int64
					var ar ArrayCommit
					// Exact stock ArrayImportDir-compatible cuts, not artificially weak whole-file chunking.
					p := &arrayPlan{s: s, files: &arrayFiles{rd: rd}, res: &ar}
					names := make([]string, 0, len(plan.Files))
					for n := range plan.Files {
						names = append(names, n)
					}
					slices.Sort(names)
					for _, n := range plan.Deleted {
						if reframe {
							ops = append(ops, FileTreeOp{Op: "remove", Path: n})
						} else {
							p.files.remove(n)
						}
					}
					dirs := map[string]bool{}
					for _, n := range names {
						f := plan.Files[n]
						b, e := os.ReadFile(filepath.Join(target, filepath.FromSlash(n)))
						must(e)
						if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
							t.Fatal("actual target changed")
						}
						if old, e := rd.Open(n); e == nil && old.Info.Size == f.Bytes {
							v, e := io.ReadAll(io.NewSectionReader(old, 0, old.Info.Size))
							must(e)
							if bytes.Equal(v, b) {
								continue
							}
						}
						if !reframe {
							var cuts []int64
							if c, ok := a.cellOf(n); ok {
								cuts = arrayShardCuts(a, c, b)
							}
							p.files.put(n, b, cuts)
							literal += int64(len(b))
							continue
						}
						if parent := path.Dir(n); parent != "." && !dirs[parent] {
							dirs[parent] = true
							ops = append(ops, FileTreeOp{Op: "mkdir", Path: parent, All: true})
						}
						var ranges []RootRange
						var at int64
						for _, r := range f.Ranges {
							if r.Offset != at {
								t.Fatal("exact range coverage")
							}
							if r.Source != "" {
								from := ComposeSource{Tree: base.Tree, Generation: base.Generation, Commitment: base.Commitment, Path: r.Source}
								l := r.Length
								old, e := rd.Open(r.Source)
								must(e)
								v := make([]byte, l)
								_, e = old.ReadAt(v, r.SourceOffset)
								must(e)
								if fmt.Sprintf("%x", sha256.Sum256(v)) != r.SHA256 || !bytes.Equal(v, b[at:at+l]) {
									t.Fatal("source range identity")
								}
								ranges = append(ranges, RootRange{From: &from, Offset: r.SourceOffset, Length: &l})
								at += l
								reused += l
							} else {
								l := r.Literal
								ranges = append(ranges, RootRange{Data: b[at : at+l]})
								at += l
								literal += l
							}
						}
						if at != f.Bytes {
							t.Fatal("complete target coverage")
						}
						ops = append(ops, FileTreeOp{Op: "compose", Path: n, All: true, Ranges: ranges, SHA256: f.SHA256})
					}
					opt := FileTreeApplyOptions{Expect: base.Generation, Commitment: commit}
					if !reframe {
						opt.plan = func(_ *FileTreeRoot) (bool, error) { var e error; ops, e = p.ops(); return false, e }
					}
					apply := func(o FileTreeApplyOptions) (FileTreeApplied, error) {
						return s.FileTreeApply(base.Tree, o, func(fn func(int, *FileTreeOp) error) error {
							for i := range ops {
								if e := fn(i+1, &ops[i]); e != nil {
									return e
								}
							}
							return nil
						})
					}
					next, e := apply(opt)
					must(e)
					elapsed := time.Since(start)
					growth := size() - before
					if next.Root.Gen != base.Generation+1 {
						t.Fatal("atomic generation")
					}
					if _, e = apply(opt); e == nil {
						t.Fatal("stale generation accepted")
					}
					nv, e := s.ArrayCheck(base.Tree, next.Root.Gen, "", true)
					must(e)
					if nv.Damaged != 0 || len(nv.Arrays) != 1 || nv.Arrays[0].Digest != plan.LogicalSHA256 {
						t.Fatal("native target logical digest", nv)
					}
					ov, e := s.ArrayCheck(base.Tree, base.Generation, "", true)
					must(e)
					if ov.Damaged != 0 || len(ov.Arrays) != 1 || ov.Arrays[0].Digest != "08e94642de7dbe9727ce1bdbcf357f9199471d27b244bfe311c0b0aeba986267" {
						t.Fatal("old logical digest", ov)
					}
					nr, e := s.FileTreeOpenReader(base.Tree, next.Root.Gen)
					must(e)
					count := 0
					must(nr.Walk("", func(f FileTreeInfo) error {
						if f.Type != 0 {
							return nil
						}
						v, ok := plan.Files[f.Path]
						if !ok {
							return fmt.Errorf("unexpected target physical file %s", f.Path)
						}
						r, e := nr.Open(f.Path)
						if e != nil {
							return e
						}
						h := sha256.New()
						n, e := io.Copy(h, io.NewSectionReader(r, 0, r.Info.Size))
						if e != nil || n != v.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != v.SHA256 {
							return fmt.Errorf("exact target physical file %s", f.Path)
						}
						count++
						return nil
					}))
					nr.Close()
					if count != len(plan.Files) {
						t.Fatal("target file count", count)
					}
					deep, e := s.Verify(true)
					must(e)
					if !deep.OK() {
						t.Fatal(deep.Issues)
					}
					t.Logf("actual target=%s direct-reframe=%t logical=%s whole=%d changed-literal=%d reused-range=%d actual-storage-growth=%d wall=%v stock-stored-new=%d", label, reframe, plan.LogicalSHA256, plan.Whole, literal, reused, growth, elapsed, ar.StoredNew)
				})
			}
		})
	}
}
