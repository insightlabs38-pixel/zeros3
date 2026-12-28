package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetFileReferences3312(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("parquet"))
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var actual struct {
		Receipts []struct {
			Mode, File      string
			WireSHA         string `json:"wire_sha"`
			Rows, RowGroups int
			InlineBytes     int64 `json:"inline_bytes"`
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3307/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &actual))
	var subsets []struct {
		Mode, File, SHA string
		Rows, Groups    int
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3313/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &subsets))
	if len(actual.Receipts) != 3 || len(subsets) != 3 {
		t.Fatal("actual external corpus")
	}
	base := "/workspace/scratch/59970b1bf780"
	put := func(path, sha, name string) {
		b, e := os.ReadFile(path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != sha {
			t.Fatal("actual pin", name)
		}
		f, e := w.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
	}
	for _, r := range actual.Receipts {
		put(filepath.Join(base, "zs-annotated-file3307", r.File), r.WireSHA, r.File)
	}
	for _, r := range subsets {
		put(filepath.Join(base, "zs-file-subsets3313", r.File), r.SHA, r.File)
	}
	put(filepath.Join(base, "zs-file-reference3138", "locator.parquet"), "fc705fd7ea7097332c149bf768ffa5092f39c7760cdb8e59642f1d92764da501", "plain.parquet")
	root, e = w.Commit()
	must(e)
	must(w.Close())
	b, e := os.ReadFile("/tmp/zs-resume/studies/3305/file_reference.parquet")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "135eb2c90319a4c01798c7b8f8e381a696f6ba5333e78a1ed0d379351a0de243" {
		t.Fatal("official pin")
	}
	_, e = s.PutObject("parquet", "golden", b, "application/octet-stream", nil)
	must(e)
	l := ParquetFileReferenceLimits{MaxSourceBytes: 40 << 20, MaxReadBytes: 80 << 20, MaxFooter: 4 << 20, MaxPageBytes: 16 << 20, MaxInlineBytes: 16 << 20, MaxTextBytes: 2 << 20, MaxRowGroups: 32, MaxColumns: 64, MaxChunks: 1024, MaxPages: 10000, MaxPageHeaderBytes: 64 << 10, MaxValue: 4 << 20, MaxRows: 2000}
	gs := ComposeSource{Bucket: "parquet", Key: "golden"}
	gold, e := s.InspectParquetFileReferences(ctx, gs, "file", nil, l)
	must(e)
	r := gold.References
	if len(r) != 15 || gold.Source.Size != int64(len(b)) || gold.ReadBytes <= 0 || gold.InlineBytes != 38 {
		t.Fatal("actual golden summary", gold)
	}
	want := []string{"inline", "inline", "locator", "locator", "locator", "locator", "inline_and_locator", "locator", "inline", "inline", "inline", "inline", "locator", "null", "inline"}
	for i, x := range r {
		if x.Status != want[i] || x.Row != int64(i) || x.Group != 0 {
			t.Fatal("golden row", i, x)
		}
	}
	if r[0].InlineBytes == nil || *r[0].InlineBytes != 8 || r[1].InlineBytes == nil || *r[1].InlineBytes != 0 || r[3].Offset != nil || r[3].Size == nil || *r[3].Size != 1024 || r[5].Offset == nil || *r[5].Offset != 0 || r[5].Size == nil || *r[5].Size != 0 || r[7].URI == nil || *r[7].URI != "images/cat.jpg" || !r[13].Null {
		t.Fatal("actual range/null semantics", r)
	}
	for _, i := range []int{6, 8, 9, 10, 11} {
		if r[i].ChecksumStatus != "verified_inline" {
			t.Fatal("actual checksum", i, r[i])
		}
	}
	if r[12].ChecksumStatus != "opaque_etag" || r[14].ChecksumStatus != "unrecognized_algorithm" {
		t.Fatal("opaque checksum semantics", r[12], r[14])
	}
	tree := func(name string) ComposeSource {
		return ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + name}
	}
	for _, x := range actual.Receipts {
		src := tree(x.File)
		all, e := s.InspectParquetFileReferences(ctx, src, "asset", nil, l)
		must(e)
		if len(all.References) != x.Rows || all.InlineBytes != x.InlineBytes || all.Source.Generation != root.Gen || all.Source.Commitment != src.Commitment {
			t.Fatal("actual reference summary", x.Mode, len(all.References), all.InlineBytes)
		}
		var inline, loc int
		for _, q := range all.References {
			if q.Status == "invalid" || q.Null || q.Checksum == nil {
				t.Fatal("actual value invalid", q)
			}
			if q.InlineBytes != nil {
				inline++
				if q.ChecksumStatus != "verified_inline" || q.InlineSHA256 == "" {
					t.Fatal("expected inline proof", q)
				}
			}
			if q.URI != nil {
				loc++
				if q.Status == "locator" && q.ChecksumStatus != "not_read_external" {
					t.Fatal("unread external claimed verified", q)
				}
			}
		}
		if x.Mode == "inline" && inline != 474 || x.Mode == "locator" && loc != 474 || x.Mode == "hybrid" && (inline == 0 || inline >= 474 || loc != 474) {
			t.Fatal("actual producer modes", x.Mode, inline, loc)
		}
		prior := map[string]int64{"inline": 19736688, "locator": 50974, "hybrid": 131314}[x.Mode]
		if all.ReadBytes >= prior {
			t.Fatal("one-pass semantic read did not reduce prior exact logical work", x.Mode, all.ReadBytes, prior)
		}
		t.Logf("same actual source previous=%d one-pass=%d", prior, all.ReadBytes)
		part, e := s.InspectParquetFileReferences(ctx, src, "asset", []int{2, 0}, l)
		must(e)
		if !slices.Equal(part.Groups, []int{2, 0}) || len(part.References) != 316 || part.References[0].Row != 316 || part.References[158].Row != 0 || part.ReadBytes >= all.ReadBytes {
			t.Fatal("selected group geometry", x.Mode, part.ReadBytes, all.ReadBytes)
		}
		empty, e := s.InspectParquetFileReferences(ctx, src, "asset", []int{}, l)
		must(e)
		if len(empty.References) != 0 {
			t.Fatal("empty selection")
		}
		t.Logf("actual FILE %s rows=%d inline refs=%d locator refs=%d full read=%d selected=%d", x.Mode, len(all.References), inline, loc, all.ReadBytes, part.ReadBytes)
	}
	for _, x := range subsets {
		all, e := s.InspectParquetFileReferences(ctx, tree(x.File), "asset", nil, l)
		must(e)
		if len(all.References) != x.Rows {
			t.Fatal(x.Mode, len(all.References))
		}
		for i, q := range all.References {
			switch x.Mode {
			case "inline":
				if q.Status != "inline" || q.ChecksumStatus != "absent" || q.URI != nil || q.InlineBytes == nil {
					t.Fatal(q)
				}
			case "locator":
				if q.Status != "locator" || q.ChecksumStatus != "absent" || q.InlineBytes != nil || q.URI == nil || q.Offset != nil || q.Size != nil {
					t.Fatal(q)
				}
			case "invalid":
				if q.Status != "invalid" || q.Problem == "" || i == 4 && q.ChecksumStatus != "mismatch" {
					t.Fatal("invalid actual producer value", i, q)
				}
			}
		}
	}
	for _, q := range []ParquetFileReferenceLimits{func() ParquetFileReferenceLimits { x := l; x.MaxRows = 14; return x }(), func() ParquetFileReferenceLimits { x := l; x.MaxReadBytes = 10; return x }(), func() ParquetFileReferenceLimits { x := l; x.MaxFooter = 10; return x }(), func() ParquetFileReferenceLimits { x := l; x.MaxInlineBytes = 0; return x }(), func() ParquetFileReferenceLimits { x := l; x.MaxTextBytes = 0; return x }()} {
		if _, e = s.InspectParquetFileReferences(ctx, gs, "file", nil, q); e == nil {
			t.Fatal("ignored caller budget", q)
		}
	}
	if _, e = s.InspectParquetFileReferences(ctx, gs, "file", []int{0, 0}, l); e == nil {
		t.Fatal("duplicate group")
	}
	if _, e = s.InspectParquetFileReferences(ctx, tree("plain.parquet"), "asset", nil, l); e == nil {
		t.Fatal("plain struct classified as FILE")
	}
	cancel, stop := context.WithCancel(ctx)
	stop()
	if _, e = s.InspectParquetFileReferences(cancel, gs, "file", nil, l); e == nil {
		t.Fatal("cancel ignored")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
