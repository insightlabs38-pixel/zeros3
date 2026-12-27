package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeLanceConcat2008(t *testing.T) {
	type span struct {
		Source         int
		Offset, Length int64
		Literal        []byte
	}
	type row struct {
		Family              int
		Left, Right, SHA256 string
		Target, Original    int64
		SourcePayload       int64 `json:"source_payload"`
		Plan                []span
	}
	var plans []row
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/1997/recipes.json")
	must(e)
	must(json.Unmarshal(b, &plans))
	if len(plans) != 14 {
		t.Fatal("coverage", len(plans))
	}
	for _, p := range plans {
		t.Run(p.Left+"-"+p.Right, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer s.Close()
			must(s.CreateBucket("src"))
			paths := []string{p.Left + ".lance", p.Right + ".lance"}
			tree := newUUIDv7()
			ops := []FileTreeOp{}
			for _, name := range paths {
				body, e := os.ReadFile(filepath.Join(fmt.Sprintf("/tmp/zs-resume/studies/%d/data", p.Family), name))
				must(e)
				_, e = s.PutObject("src", name, body, "application/octet-stream", nil)
				must(e)
				src := ComposeSource{Bucket: "src", Key: name}
				ops = append(ops, FileTreeOp{Op: "compose", Path: name, All: true, From: &src, SHA256: fmt.Sprintf("%x", sha256.Sum256(body))})
			}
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
				t.Fatal("source generation")
			}
			sources := []ComposeSource{}
			for _, name := range paths {
				sources = append(sources, ComposeSource{Tree: tree, Generation: 1, Commitment: fmt.Sprintf("%x", a.Root.commit), Path: name})
			}
			var refs []RootRange
			var literal, named int64
			for _, q := range p.Plan {
				if len(q.Literal) > 0 {
					literal += int64(len(q.Literal))
					refs = append(refs, RootRange{Data: q.Literal})
				} else {
					if q.Source < 0 || q.Source >= 2 || q.Length <= 0 {
						t.Fatal("bad source span")
					}
					n := q.Length
					named += n
					refs = append(refs, RootRange{From: &sources[q.Source], Offset: q.Offset, Length: &n})
				}
			}
			if named != p.SourcePayload || named+literal != p.Target {
				t.Fatal("recipe accounting", named, literal, p.Target)
			}
			size := func() int64 {
				var n int64
				must(filepath.WalkDir(dir, func(root string, d os.DirEntry, e error) error {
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
			// Materialized ordinary native path: independently assemble the exact original bytes
			// from source bodies and literals, then use single-literal native FileTree composition.
			var whole bytes.Buffer
			sourceBodies := make([][]byte, 2)
			for i, n := range paths {
				b, e := os.ReadFile(filepath.Join(fmt.Sprintf("/tmp/zs-resume/studies/%d/data", p.Family), n))
				must(e)
				sourceBodies[i] = b
			}
			for _, q := range p.Plan {
				if len(q.Literal) > 0 {
					whole.Write(q.Literal)
				} else {
					b := sourceBodies[q.Source]
					if q.Offset < 0 || q.Length <= 0 || q.Offset+q.Length > int64(len(b)) {
						t.Fatal("ordinary recipe bounds")
					}
					whole.Write(b[q.Offset : q.Offset+q.Length])
				}
			}
			if int64(whole.Len()) != p.Target || fmt.Sprintf("%x", sha256.Sum256(whole.Bytes())) != p.SHA256 {
				t.Fatal("ordinary exact original")
			}

			dest := newUUIDv7()
			r, e := s.FileTreeApply(dest, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				return fn(1, &FileTreeOp{Op: "compose", Path: "joined.lance", All: true, Ranges: []RootRange{{Data: whole.Bytes()}}, SHA256: p.SHA256})
			})
			must(e)
			if r.Root == nil || r.Root.Gen != 1 {
				t.Fatal("destination")
			}
			dt := time.Since(start)
			growth := size() - before
			rd, e := s.FileTreeOpenReader(dest, 1)
			must(e)
			f, e := rd.Open("joined.lance")
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			rd.Close()
			if n != p.Target || fmt.Sprintf("%x", h.Sum(nil)) != p.SHA256 {
				t.Fatal("materialized bytes")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual family=%d source=%d target=%d named-recipe=%d literal=%d ordinary-store-growth=%d elapsed=%v spans=%d", p.Family, p.Original, p.Target, named, literal, growth, dt, len(refs))
		})
	}
}
