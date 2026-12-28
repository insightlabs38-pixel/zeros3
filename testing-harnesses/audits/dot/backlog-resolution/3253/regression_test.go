package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeParquetPublicProjection3253(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type row struct {
		Source, File, SHA string
		SourceGroup       string `json:"source_group"`
		SourceSHA         string `json:"source_sha"`
		Rows, Bytes       int64
		PageBytes         int64 `json:"page_bytes"`
		PageChunks        int   `json:"page_chunks"`
		OffsetIndexes     int   `json:"offset_indexes"`
		ColumnIndexes     int   `json:"column_indexes"`
		Selected          []int
		Blooms            []json.RawMessage
	}
	var xs []row
	for _, n := range []string{"3246", "3250"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var v []row
		must(json.Unmarshal(b, &v))
		xs = append(xs, v...)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("parquet"))
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	seen := map[string]bool{}
	name := func(x row) string { return x.SourceGroup + "-" + x.Source }
	for _, x := range xs {
		if seen[name(x)] {
			continue
		}
		seen[name(x)] = true
		dir := "zs-pq-index" + x.SourceGroup
		if x.SourceGroup == "" {
			dir = "zs-pq-bloom3249"
		}
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, x.Source))
		must(e)
		if sha(b) != x.SourceSHA {
			t.Fatal("actual source", x.Source)
		}
		h, e := w.OpenFile("/"+name(x), os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
		_, e = s.PutObject("parquet", name(x), b, "application/octet-stream", nil)
		must(e)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ParquetProjectionLimits{MaxSourceBytes: 64 << 20, MaxMetadataRead: 64 << 20, MaxOutputBytes: 64 << 20, MaxFooter: 64 << 20, MaxPageBytes: 64 << 20, MaxBloomBytes: 64 << 20, MaxRowGroups: 1000, MaxColumns: 1000, MaxChunks: 10000, MaxPages: 100000, MaxPageHeaderBytes: 65536}
	ctx := context.Background()
	var last ComposeResult
	var totalRows, totalWire, read, reused, copied int64
	var blooms int
	for i, x := range xs {
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name(x)}
		if i%2 == 1 {
			src = ComposeSource{Bucket: "parquet", Key: name(x)}
		}
		got, e := s.FileTreeProjectParquetRowGroups(ctx, ComposeInto{Tree: "new", Path: "/projected.parquet", Create: true}, src, x.Selected, lim)
		must(e)
		last = got.Destination
		if src.Tree != "" && (got.Source.Generation != root.Gen || got.Source.Commitment != src.Commitment) || src.Bucket != "" && (got.Source.Version == "" || got.Source.ETag == "") {
			t.Fatal("source pin", got.Source)
		}
		if got.Rows != x.Rows || got.Bytes != x.Bytes || got.OriginalPageBytes != x.PageBytes || got.ColumnChunks != x.PageChunks || got.OffsetIndexes != x.OffsetIndexes || got.ColumnIndexes != x.ColumnIndexes || got.BloomFilters != len(x.Blooms) || last.Size != x.Bytes {
			t.Fatal("actual geometry", x.File, got)
		}
		r, e := s.FileTreeOpenReader(last.Tree, last.Generation)
		must(e)
		f, e := r.Open("/projected.parquet")
		must(e)
		b := make([]byte, got.Bytes)
		must(repPQreadFull(f, b, 0))
		must(r.Close())
		if sha(b) != x.SHA {
			t.Fatal("external checksum-verified exact file", x.File, sha(b), x.SHA)
		}
		totalRows += got.Rows
		totalWire += got.Bytes
		read += got.MetadataRead
		reused += last.Reused
		copied += last.Copied
		blooms += got.BloomFilters
	}
	x := xs[len(xs)-1]
	src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name(x)}
	dst := ComposeInto{Tree: last.Tree, Path: "/projected.parquet", Expect: last.Generation}
	for _, sel := range [][]int{{-1}, {0, 0}, {100000}} {
		if _, e = s.FileTreeProjectParquetRowGroups(ctx, dst, src, sel, lim); e == nil {
			t.Fatal("invalid selection", sel)
		}
	}
	for _, which := range []string{"source", "metadata", "output", "bloom", "page"} {
		l := lim
		switch which {
		case "source":
			l.MaxSourceBytes = 1
		case "metadata":
			l.MaxMetadataRead = 1
		case "output":
			l.MaxOutputBytes = 12
		case "bloom":
			l.MaxBloomBytes = 32
		case "page":
			l.MaxPageBytes = 1
		}
		if _, e = s.FileTreeProjectParquetRowGroups(ctx, dst, src, []int{0}, l); e == nil {
			t.Fatal("invalid budget", which)
		}
	}
	bad := src
	bad.Commitment = fmt.Sprintf("%064x", 0)
	if _, e = s.FileTreeProjectParquetRowGroups(ctx, dst, bad, []int{0}, lim); e == nil {
		t.Fatal("wrong source commitment")
	}
	bad = ComposeSource{Bucket: "parquet", Key: name(x), ETag: "wrong"}
	if _, e = s.FileTreeProjectParquetRowGroups(ctx, dst, bad, []int{0}, lim); e == nil {
		t.Fatal("wrong source object etag")
	}
	rr, e := s.FileTreeOpenReader(last.Tree, 0)
	must(e)
	if rr.root.Gen != last.Generation || fmt.Sprintf("%x", rr.root.Commitment()) != last.Commitment {
		t.Fatal("invalid projection changed target")
	}
	must(rr.Close())
	if len(xs) != 28 || blooms != 2 {
		t.Fatal("actual coverage", len(xs), blooms)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual public projections=%d rows=%d bytes=%d metadata=%d blooms=%d named=%d copied=%d; alternating pinned tree and current object source", len(xs), totalRows, totalWire, read, blooms, reused, copied)
}
