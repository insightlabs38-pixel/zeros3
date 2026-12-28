package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeALPVectorBatch3169(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet")
	must(e)
	if sha(b) != "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0" {
		t.Fatal("actual source")
	}
	o, e := os.ReadFile("/tmp/zs-resume/studies/3164/out/result.json")
	must(e)
	var xs []struct {
		Group, Column, Width, Nonnull, Rows int
		Vectors                             []string
		RowSHA                              []string `json:"row_sha"`
		VectorBytes                         []int64  `json:"vector_bytes"`
	}
	must(json.Unmarshal(o, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(base.Tree, base.Gen)
	must(e)
	h, e := w.OpenFile("/alp.parquet", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = h.WriteAt(b, 0)
	must(e)
	must(h.Close())
	base, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	lim := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 2 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 100, MaxColumns: 100, MaxChunks: 10000, MaxPages: 100, MaxHeader: 1 << 20, MaxPageValues: 1 << 20, MaxDecodedBytes: 1 << 20}
	vectors, values := 0, 0
	var wire, selected int64
	for _, x := range xs {
		want := make([]int, len(x.Vectors))
		for i := range want {
			want[i] = len(want) - 1 - i
		}
		batch, e := s.FileTreeReadParquetALPVectors(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, want, lim)
		must(e)
		if len(batch.Vectors) != len(want) || batch.WireRead <= 0 {
			t.Fatal("batch extent")
		}
		wire += batch.WireRead
		for j, v := range batch.Vectors {
			i := want[j]
			if v.Vector != i || v.WireRead != 0 || v.Root != base.Commitment() || v.Generation != base.Gen || v.Tree != base.Tree || v.Path != "/alp.parquet" || v.Width != x.Width || v.PageValues != x.Rows || v.PageNonNull != x.Nonnull || sha(v.Values) != x.Vectors[i] || v.VectorBytes != x.VectorBytes[i] {
				t.Fatal("actual batch identity", x.Group, x.Column, i)
			}
			r := make([]byte, 8*len(v.RowIndices))
			for k, row := range v.RowIndices {
				binary.LittleEndian.PutUint64(r[8*k:], uint64(row))
			}
			if sha(r) != x.RowSHA[i] || len(v.RowIndices)*v.Width != len(v.Values) {
				t.Fatal("batch row map")
			}
			vectors++
			values += len(v.RowIndices)
			selected += v.VectorBytes
		}
		// Compare sparse selection with individual API, exact value and rows,
		// and shared wire savings for multiple selections.
		pick := []int{0}
		if len(want) > 2 {
			pick = append(pick, len(want)-1, len(want)/2)
		}
		b, e := s.FileTreeReadParquetALPVectors(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, pick, lim)
		must(e)
		var separate int64
		for j, i := range pick {
			q, e := s.FileTreeReadParquetALPVector(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, i, lim)
			must(e)
			v := b.Vectors[j]
			if sha(v.Values) != sha(q.Values) || v.Vector != i || len(q.RowIndices) != len(v.RowIndices) {
				t.Fatal("single/batch mismatch")
			}
			for k, z := range q.RowIndices {
				if v.RowIndices[k] != z {
					t.Fatal("row mismatch")
				}
			}
			separate += q.WireRead
		}
		if len(pick) > 1 && b.WireRead >= separate {
			t.Fatal("shared wire did not decrease", b.WireRead, separate)
		}
	}
	if vectors != 596 || values != 54144 {
		t.Fatal("actual coverage", vectors, values)
	}
	x := xs[0]
	for _, v := range [][]int{nil, {0, 0}, {-1}, {999}} {
		if _, e := s.FileTreeReadParquetALPVectors(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, v, lim); e == nil {
			t.Fatal("invalid selection", v)
		}
	}
	bad := lim
	bad.MaxDecodedBytes = x.Width * 1024
	if _, e := s.FileTreeReadParquetALPVectors(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, []int{0, 1}, bad); e == nil {
		t.Fatal("aggregate budget")
	}
	if wire >= 3606178 {
		t.Fatal("actual repeated footer/control regression", wire)
	}
	t.Logf("actual reverse all-vector batches=%d vectors=%d values=%d wire=%d vs separate3606178 vector bytes=%d", len(xs), vectors, values, wire, selected)
}
