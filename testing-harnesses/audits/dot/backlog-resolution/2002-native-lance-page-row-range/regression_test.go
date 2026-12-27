package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogLanceRowProjection2002(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	out := "/tmp/zs-resume/studies/2002/out/extracted"
	must(os.MkdirAll(out, 0700))
	nGood, nHeld := 0, 0
	for _, group := range []struct{ src, ref int }{{1980, 1992}, {1989, 1994}} {
		t.Run(fmt.Sprint(group.src), func(t *testing.T) {
			base := fmt.Sprintf("/tmp/zs-resume/studies/%d/data", group.src)
			b, e := os.ReadFile(filepath.Join(base, "manifest.json"))
			must(e)
			var files []struct {
				Name, SHA256 string
				Bytes        int
			}
			must(json.Unmarshal(b, &files))
			b, e = os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/results.json", group.ref))
			must(e)
			type oracle struct {
				Name, SHA256    string
				Columns         []string
				Rows, Lo, Hi    uint64
				Bytes           int64
				SelectedPayload int64 `json:"selected_payload"`
			}
			var rows []oracle
			must(json.Unmarshal(b, &rows))
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("src"))
			var ops []FileTreeOp
			for _, x := range files {
				p := x.Name + ".lance"
				b, e := os.ReadFile(filepath.Join(base, p))
				must(e)
				if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
					t.Fatal("source exact")
				}
				_, e = s.PutObject("src", p, b, "application/octet-stream", nil)
				must(e)
				from := ComposeSource{Bucket: "src", Key: p}
				ops = append(ops, FileTreeOp{Op: "compose", Path: p, All: true, From: &from, SHA256: x.SHA256})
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
			for i, x := range rows {
				p := x.Name + ".lance"
				if x.SHA256 == "" {
					nHeld++
					if _, e = s.LanceProjectRows(t.Context(), tree, 1, p, x.Columns, nil, 1, 2, "new", "view.lance"); e == nil {
						t.Fatal("nonaligned control accepted", x.Name, x.Columns)
					}
					continue
				}
				nGood++
				r, e := s.LanceProjectRows(t.Context(), tree, 1, p, x.Columns, nil, x.Lo, x.Hi, "new", "view.lance")
				must(e)
				if r.Bytes != x.Bytes || r.SourcePayloadBytes != x.SelectedPayload || !slices.Equal(r.Columns, x.Columns) || r.SourceGeneration != 1 || r.TargetGeneration != 1 {
					t.Fatal("native row projection proof", r, x)
				}
				rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
				must(e)
				f, e := rd.Open("view.lance")
				must(e)
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				rd.Close()
				if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
					t.Fatal("independent byte identity", x.Name, x.Columns, len(b), x.Bytes, fmt.Sprintf("%x", sha256.Sum256(b)), x.SHA256)
				}
				must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%02d.lance", group.src, i)), b, 0600))
				if _, e = s.LanceProjectRows(t.Context(), tree, 1, p, x.Columns, nil, x.Hi, x.Hi, "new", "view.lance"); e == nil {
					t.Fatal("empty interval accepted")
				}
				t.Logf("actual %d %s cols=%v rows=[%d,%d) target=%d payload=%d", group.src, x.Name, x.Columns, x.Lo, x.Hi, r.Bytes, r.SourcePayloadBytes)
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
	if nGood != 42 || nHeld != 24 {
		t.Fatal("actual coverage", nGood, nHeld)
	}
}
