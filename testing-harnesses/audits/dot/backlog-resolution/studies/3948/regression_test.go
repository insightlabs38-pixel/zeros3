package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeNOAAALPVectorReference3948(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		File                                     string
		G, C, Page, Vector, Width, Nonnull, Rows int
		RowSHA                                   string `json:"row_sha"`
		ValueSHA                                 string `json:"value_sha"`
		VectorOffset                             int64  `json:"vector_offset"`
		VectorBytes                              int64  `json:"vector_bytes"`
	}
	type file struct {
		File, Encoding, Codec, SHA string
		Bytes                      int64
	}
	var scopes []span
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3948/out/scopes.json")
	must(e)
	must(json.Unmarshal(raw, &scopes))
	if len(scopes) != 1018 {
		t.Fatal("actual scopes")
	}
	var receipt struct{ Files []file }
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3947/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	dir := os.Getenv("ZS3948_INPUT")
	if dir == "" {
		t.Fatal("actual producer")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	files := map[string]file{}
	for _, p := range receipt.Files {
		if p.Encoding != "alp" || p.Codec != "uncompressed" {
			continue
		}
		src := filepath.Join(dir, p.File)
		v, e := os.ReadFile(src)
		must(e)
		if int64(len(v)) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(v)) != p.SHA {
			t.Fatal("actual source")
		}
		private := filepath.Join(t.TempDir(), p.File)
		must(os.WriteFile(private, v, 0600))
		op := FileTreeOp{Op: "put", Path: "/" + p.File, File: private}
		must(w.Apply(&op))
		must(os.Remove(private))
		files[p.File] = p
	}
	if len(files) != 2 {
		t.Fatal("actual uncompressed files")
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	for _, p := range files {
		f, e := r.Open("/" + p.File)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if n != p.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != p.SHA {
			t.Fatal("retired exact")
		}
	}
	must(r.Close())
	l := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 16 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 32, MaxColumns: 32, MaxChunks: 1024, MaxPages: 4096, MaxHeader: 4096, MaxPageValues: 65536, MaxDecodedBytes: 1 << 20}
	var values, selected, wire int64
	empty := 0
	for _, q := range scopes {
		got, e := s.FileTreeReadParquetALPVector(context.Background(), root.Tree, root.Gen, "/"+q.File, q.G, q.C, q.Page, q.Vector, l)
		if q.Rows == 0 {
			if e == nil {
				t.Fatal("all-null page returned vector", q)
			}
			empty++
			continue
		}
		if e != nil {
			t.Fatalf("actual scope %v: %v", q, e)
		}
		if got.Width != q.Width || got.PageNonNull != q.Nonnull || len(got.RowIndices) != q.Rows || len(got.Values) != q.Rows*q.Width || got.VectorOffset != q.VectorOffset || got.VectorBytes != q.VectorBytes || got.Root != root.Commitment() {
			t.Fatal("physical or logical identity", q, got.Width, got.PageNonNull, len(got.RowIndices), got.VectorOffset, got.VectorBytes)
		}
		h := sha256.New()
		var b [8]byte
		for _, i := range got.RowIndices {
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			h.Write(b[:])
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != q.RowSHA || fmt.Sprintf("%x", sha256.Sum256(got.Values)) != q.ValueSHA {
			t.Fatal("row and bit oracle", q)
		}
		values += int64(q.Rows)
		selected += got.VectorBytes
		wire += got.WireRead
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual NOAA ALP native two producers scopes=%d values=%d emptyRefused=%d selectedVectorBytes=%d logicalRead=%d", len(scopes), values, empty, selected, wire)
}
