package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeLanceConcat2020(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type cell struct {
		Family              int
		Left, Right, SHA256 string
		Target              int64
		LeftRows            uint64 `json:"left_rows"`
		RightRows           uint64 `json:"right_rows"`
		SourcePayload       int64  `json:"source_payload"`
	}
	var m struct{ Results []cell }
	b, e := os.ReadFile("/tmp/zs-resume/studies/1996/results.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Results) != 14 {
		t.Fatal("actual coverage")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("src"))
	trees := map[string]string{}
	for _, family := range []int{1980, 1989} {
		dir := fmt.Sprintf("/tmp/zs-resume/studies/%d/data", family)
		b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
		must(e)
		var files []struct {
			Name, SHA256 string
			Bytes        int
		}
		must(json.Unmarshal(b, &files))
		for _, x := range files {
			p := x.Name + ".lance"
			b, e := os.ReadFile(filepath.Join(dir, p))
			must(e)
			if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
				t.Fatal("source")
			}
			key := fmt.Sprintf("%d/%s", family, p)
			_, e = s.PutObject("src", key, b, "", nil)
			must(e)
			from := ComposeSource{Bucket: "src", Key: key}
			tree := newUUIDv7()
			a, e := s.FileTreeApply(tree, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				return fn(1, &FileTreeOp{Op: "compose", Path: p, All: true, From: &from, SHA256: x.SHA256})
			})
			must(e)
			if a.Root == nil || a.Root.Gen != 1 {
				t.Fatal("source")
			}
			trees[key] = tree
		}
	}
	src := func(f int, n string) LanceConcatSource {
		return LanceConcatSource{Tree: trees[fmt.Sprintf("%d/%s.lance", f, n)], Generation: 1, Path: n + ".lance"}
	}
	out := "/tmp/zs-resume/studies/2020/variant-fixture-names/out/extracted"
	must(os.MkdirAll(out, 0700))
	for i, x := range m.Results {
		t.Run(fmt.Sprintf("%d/%d", x.Family, i), func(t *testing.T) {
			a, b := src(x.Family, x.Left), src(x.Family, x.Right)
			r, e := s.LanceConcat(t.Context(), []LanceConcatSource{a, b}, "new", "joined.lance")
			must(e)
			if r.Bytes != x.Target || r.Rows != x.LeftRows+x.RightRows || r.SourcePayloadBytes != x.SourcePayload || r.TargetGeneration != 1 || len(r.Sources) != 2 || r.Sources[0].Tree != a.Tree || r.Sources[1].Tree != b.Tree {
				t.Fatal("native concat plan", r, x)
			}
			rd, e := s.FileTreeOpenReader(r.TargetTree, 1)
			must(e)
			f, e := rd.Open("joined.lance")
			must(e)
			v, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			rd.Close()
			if int64(len(v)) != x.Target || fmt.Sprintf("%x", sha256.Sum256(v)) != x.SHA256 {
				t.Fatal("native exact target", fmt.Sprintf("%x", sha256.Sum256(v)), x.SHA256)
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%02d.lance", i)), v, 0600))
			t.Logf("actual family=%d rows=%d bytes=%d source-payload=%d ranges=%d", x.Family, r.Rows, r.Bytes, r.SourcePayloadBytes, r.Ranges)
		})
	}
	for _, x := range [][2]LanceConcatSource{{src(1980, "actual-major-old-2.2-16384-rev0"), src(1980, "actual-major-old-2.0-16384-rev0")}, {src(1980, "actual-major-old-2.2-16384-rev0"), src(1980, "actual-major-old-2.2-16384-rev1")}, {src(1989, "t5-zstd-base-2.2-65536-rev0"), src(1989, "t5-shard-edit-2.1-65536-rev0")}, {src(1989, "t5-zstd-base-2.2-65536-rev0"), src(1989, "t5-zstd-base-2.2-1048576-rev1")}} {
		if _, e = s.LanceConcat(t.Context(), x[:], "new", "joined.lance"); e == nil {
			t.Fatal("schema/version mismatch accepted")
		}
	}
	x := m.Results[0]
	srcA, srcB := src(x.Family, x.Left), src(x.Family, x.Right)
	if _, e = s.LanceConcat(t.Context(), []LanceConcatSource{srcA, srcB}, srcA.Tree, "joined.lance"); e == nil {
		t.Fatal("source mutation")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
