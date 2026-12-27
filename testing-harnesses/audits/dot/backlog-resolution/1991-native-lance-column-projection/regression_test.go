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

func TestBacklogNativeLanceProjection1991(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source := "/tmp/zs-resume/studies/1980/data"
	raw, e := os.ReadFile(filepath.Join(source, "manifest.json"))
	ok(e)
	var files []struct {
		Name, SHA256 string
		Bytes        int
	}
	ok(json.Unmarshal(raw, &files))
	raw, e = os.ReadFile("/tmp/zs-resume/studies/1990/results.json")
	ok(e)
	type row struct {
		Name, SHA256        string
		Columns             []string
		Original, Projected int64
		SourcePayload       int64 `json:"source_payload"`
	}
	var cases []row
	ok(json.Unmarshal(raw, &cases))
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("src"))
	var ops []FileTreeOp
	for _, f := range files {
		p := f.Name + ".lance"
		b, e := os.ReadFile(filepath.Join(source, p))
		ok(e)
		if len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
			t.Fatal("actual source")
		}
		_, e = s.PutObject("src", p, b, "application/octet-stream", nil)
		ok(e)
		from := ComposeSource{Bucket: "src", Key: p}
		ops = append(ops, FileTreeOp{Op: "compose", Path: p, All: true, From: &from, SHA256: f.SHA256})
	}
	id := newUUIDv7()
	a, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	ok(e)
	if a.Root.Gen != 1 {
		t.Fatal("source pin")
	}
	out := "/tmp/zs-resume/studies/1991/out/extracted"
	ok(os.MkdirAll(out, 0700))
	proofs := []LanceProjectionResult{}
	for i, x := range cases {
		t.Run(fmt.Sprintf("%s/%d", x.Name, i), func(t *testing.T) {
			p := x.Name + ".lance"
			result, e := s.LanceProject(t.Context(), id, 1, p, x.Columns, nil, "new", "view.lance")
			ok(e)
			if result.Bytes != x.Projected || result.SourcePayloadBytes != x.SourcePayload || result.PlanMetadataRead >= x.Original || result.SourceGeneration != 1 || !slices.Equal(result.Columns, x.Columns) || result.TargetGeneration != 1 {
				t.Fatal("exact native plan geometry", result, x)
			}
			r, e := s.FileTreeOpenReader(result.TargetTree, 1)
			ok(e)
			f, e := r.Open("view.lance")
			ok(e)
			b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
			ok(e)
			r.Close()
			if int64(len(b)) != x.Projected || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
				t.Fatal("independent projection exact bytes", len(b), x.Projected, fmt.Sprintf("%x", sha256.Sum256(b)), x.SHA256)
			}
			ok(os.WriteFile(filepath.Join(out, fmt.Sprintf("%02d.lance", i)), b, 0600))
			if i%13 == 0 {
				z, e := s.LanceProject(t.Context(), id, 1, p, nil, result.FieldIDs, "new", "id-view.lance")
				ok(e)
				if z.Bytes != result.Bytes || !slices.Equal(z.Columns, x.Columns) {
					t.Fatal("stable field ID projection", z, result)
				}
			}
			proofs = append(proofs, result)
			t.Logf("native projection %s %v original=%d target=%d payload=%d metadata-read=%d", x.Name, x.Columns, x.Original, result.Bytes, result.SourcePayloadBytes, result.PlanMetadataRead)
		})
	}
	if len(cases) != 48 {
		t.Fatal("actual qualification coverage")
	}
	if _, e = s.LanceProject(t.Context(), id, 1, files[0].Name+".lance", []string{"absent"}, nil, "new", "view.lance"); e == nil {
		t.Fatal("missing field")
	}
	if _, e = s.LanceProject(t.Context(), id, 1, files[0].Name+".lance", []string{"id", "id"}, nil, "new", "view.lance"); e == nil {
		t.Fatal("duplicate field")
	}
	if _, e = s.LanceProject(t.Context(), id, 1, files[0].Name+".lance", []string{"id"}, nil, id, "view.lance"); e == nil {
		t.Fatal("source mutation")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	b, e := json.Marshal(proofs)
	ok(e)
	ok(os.WriteFile("/tmp/zs-resume/studies/1991/out/receipt.json", b, 0600))
}
