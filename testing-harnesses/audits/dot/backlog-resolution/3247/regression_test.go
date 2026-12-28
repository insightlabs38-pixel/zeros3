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

func TestBacklogNativeParquetRowGroupProjection3247(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	var xs []struct {
		Source, File, SHA string
		SourceGroup       string `json:"source_group"`
		SourceSHA         string `json:"source_sha"`
		Rows, Bytes       int64
		PageBytes         int64 `json:"page_bytes"`
		PageChunks        int   `json:"page_chunks"`
		OffsetIndexes     int   `json:"offset_indexes"`
		ColumnIndexes     int   `json:"column_indexes"`
		Selected          []int
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3246/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	seen := map[string]bool{}
	for _, x := range xs {
		name := x.SourceGroup + "-" + x.Source
		if seen[name] {
			continue
		}
		seen[name] = true
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", "zs-pq-index"+x.SourceGroup, x.Source))
		must(e)
		if sha(b) != x.SourceSHA {
			t.Fatal("actual source")
		}
		h, e := w.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	ctx := context.Background()
	var rows, wire, metadata, reused, copied int64
	chunks, offsets, cols := 0, 0, 0
	for _, x := range xs {
		name := x.SourceGroup + "-" + x.Source
		f, e := r.Open("/" + name)
		must(e)
		p, e := pqProject3247(f, f.Info.Size, x.Selected, repPQLimits{}, 64<<20, 64<<20, 100000)
		must(e)
		if p.size != x.Bytes || p.rows != x.Rows || p.pageBytes != x.PageBytes || p.chunks != x.PageChunks || p.offsetIndexes != x.OffsetIndexes || p.columnIndexes != x.ColumnIndexes {
			t.Fatal("actual projection geometry", x.File, p, x)
		}
		var ranges []ComposeRange
		idx := 0
		for _, z := range p.parts {
			if z.data != nil {
				ranges = append(ranges, ComposeRange{Data: z.data})
			} else {
				n := z.n
				ranges = append(ranges, ComposeRange{Source: &idx, Offset: z.off, Length: &n})
			}
		}
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name}
		res, e := s.Compose(ctx, ComposeRequest{Version: 3, Sources: []ComposeSource{src}, Ranges: ranges, Size: &p.size, Into: &ComposeInto{Tree: "new", Path: "/projected.parquet", Create: true}})
		must(e)
		rr, e := s.FileTreeOpenReader(res.Tree, res.Generation)
		must(e)
		o, e := rr.Open("/projected.parquet")
		must(e)
		b := make([]byte, p.size)
		must(repPQreadFull(o, b, 0))
		must(rr.Close())
		if sha(b) != x.SHA {
			t.Fatal("actual native projection differs from independent checksum-verified output", x.File, sha(b), x.SHA)
		}
		rows += p.rows
		wire += p.size
		metadata += p.metadataRead
		reused += res.Reused
		copied += res.Copied
		chunks += p.chunks
		offsets += p.offsetIndexes
		cols += p.columnIndexes
	}
	if len(xs) != 24 || rows != 17088 || chunks != 112 || offsets != 112 || cols != 84 {
		t.Fatal("actual projection coverage", len(xs), rows, chunks, offsets, cols)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual indexed Parquet projections=%d rows=%d bytes=%d original page chunks=%d offset indexes=%d column indexes=%d logical meta reads=%d native reused=%d copied=%d", len(xs), rows, wire, chunks, offsets, cols, metadata, reused, copied)
}
