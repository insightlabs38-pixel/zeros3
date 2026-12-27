package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeZarrInnerUpdate2012(t *testing.T) {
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
	type changed struct {
		Path, SHA256 string
		Bytes        int64
		Delete       bool
		Plan         []span
		Literal      [][]json.RawMessage
	}
	var panel struct {
		Changed                  []changed
		Whole, New, Old, Literal int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2011/results.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	if len(panel.Changed) != 3 {
		t.Fatal("coverage")
	}
	base := "/tmp/zs-resume/studies/2011/data"
	out := "/tmp/zs-resume/studies/2012/out/extracted"
	must(os.MkdirAll(out, 0700))
	for _, reuse := range []bool{false, true} {
		t.Run(fmt.Sprint(reuse), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			must(s.CreateBucket("src"))
			var ops []FileTreeOp
			made := map[string]bool{}
			old := filepath.Join(base, "t5-zstd-base")
			must(filepath.WalkDir(old, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() {
					return nil
				}
				rel, e := filepath.Rel(old, p)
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
			apply := func(opt FileTreeApplyOptions, ops []FileTreeOp) (FileTreeApplied, error) {
				return s.FileTreeApply(tree, opt, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
			}
			a, e := apply(FileTreeApplyOptions{Create: true}, ops)
			must(e)
			if a.Root == nil || a.Root.Gen != 1 {
				t.Fatal("source")
			}
			commit := a.Root.commit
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
			var rhs []FileTreeOp
			var literal, reused, whole int64
			for _, z := range panel.Changed {
				if z.Delete {
					rhs = append(rhs, FileTreeOp{Op: "remove", Path: z.Path})
					continue
				}
				b, e := os.ReadFile(filepath.Join(base, "t5-zstd-edit", z.Path))
				must(e)
				if int64(len(b)) != z.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != z.SHA256 {
					t.Fatal("target bytes")
				}
				whole += z.Bytes
				var ranges []RootRange
				if !reuse {
					ranges = append(ranges, RootRange{Data: b})
					literal += int64(len(b))
				} else {
					type piece struct {
						at, n int64
						rr    RootRange
					}
					var ps []piece
					for _, r := range z.Plan {
						if r.Destination < 0 || r.Length <= 0 || r.Destination+r.Length > z.Bytes {
							t.Fatal("span")
						}
						if r.Source == "old" {
							src := ComposeSource{Tree: tree, Generation: 1, Commitment: fmt.Sprintf("%x", commit), Path: z.Path}
							n := r.Length
							ps = append(ps, piece{r.Destination, n, RootRange{From: &src, Offset: r.Offset, Length: &n}})
							reused += n
						} else if r.Source == "new" {
							v := b[r.Destination : r.Destination+r.Length]
							if fmt.Sprintf("%x", sha256.Sum256(v)) != r.SHA256 {
								t.Fatal("new span")
							}
							ps = append(ps, piece{r.Destination, r.Length, RootRange{Data: v}})
							literal += r.Length
						} else {
							t.Fatal("source kind")
						}
					}
					for _, r := range z.Literal {
						var at int64
						var h string
						must(json.Unmarshal(r[0], &at))
						must(json.Unmarshal(r[1], &h))
						v, e := hex.DecodeString(h)
						must(e)
						ps = append(ps, piece{at, int64(len(v)), RootRange{Data: v}})
						literal += int64(len(v))
					}
					sort.Slice(ps, func(i, j int) bool { return ps[i].at < ps[j].at })
					var at int64
					for _, p := range ps {
						if p.at != at {
							t.Fatal("coverage")
						}
						at += p.n
						ranges = append(ranges, p.rr)
					}
					if at != z.Bytes {
						t.Fatal("output length")
					}
				}
				rhs = append(rhs, FileTreeOp{Op: "compose", Path: z.Path, All: true, Ranges: ranges, SHA256: z.SHA256})
			}
			opt := FileTreeApplyOptions{Expect: 1, Commitment: commit}
			a, e = apply(opt, rhs)
			must(e)
			if a.Root == nil || a.Root.Gen != 2 {
				t.Fatal("target")
			}
			elapsed := time.Since(start)
			growth := size() - before
			if _, e = apply(opt, rhs); e == nil {
				t.Fatal("stale update accepted")
			}
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			for _, gen := range []uint64{1, 2} {
				r, e := s.FileTreeOpenReader(tree, gen)
				must(e)
				dst := filepath.Join(out, fmt.Sprintf("%t-%d", reuse, gen))
				_, e = r.Export("", dst, false)
				must(e)
				r.Close()
				name := "t5-zstd-base"
				if gen == 2 {
					name = "t5-zstd-edit"
				}
				root := filepath.Join(base, name)
				must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					rel, e := filepath.Rel(root, p)
					if e != nil {
						return e
					}
					a, e := os.ReadFile(p)
					if e != nil {
						return e
					}
					b, e := os.ReadFile(filepath.Join(dst, rel))
					if e != nil {
						return e
					}
					if sha256.Sum256(a) != sha256.Sum256(b) {
						return fmt.Errorf("exact retained file %s", rel)
					}
					return nil
				}))
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			if reuse && (literal != 61019 || reused != 273643) || !reuse && literal != 334662 || whole != 334662 {
				t.Fatal("literal/reuse accounting", literal, reused, whole)
			}
			t.Logf("reuse=%t whole-changed=%d new-literals=%d old-ranges=%d native-store-growth=%d elapsed=%v", reuse, whole, literal, reused, growth, elapsed)
		})
	}
}
