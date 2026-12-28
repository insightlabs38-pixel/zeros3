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

func TestBacklogNativeALPVector3163(t *testing.T) {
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
		for i, q := range x.Vectors {
			v, e := s.FileTreeReadParquetALPVector(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, i, lim)
			must(e)
			if v.Root != base.Commitment() || v.Generation != base.Gen || v.Tree != base.Tree || v.Path != "/alp.parquet" || v.Width != x.Width || v.PageValues != x.Rows || v.PageNonNull != x.Nonnull || sha(v.Values) != q || v.VectorBytes != x.VectorBytes[i] || v.VectorOffset < 0 || v.VectorOffset+v.VectorBytes > int64(len(b)) || v.WireRead <= 0 {
				t.Fatal("actual selected value/source", x.Group, x.Column, i)
			}
			r := make([]byte, 8*len(v.RowIndices))
			for j, k := range v.RowIndices {
				binary.LittleEndian.PutUint64(r[8*j:], uint64(k))
			}
			if sha(r) != x.RowSHA[i] || len(v.RowIndices)*v.Width != len(v.Values) {
				t.Fatal("actual row mapping", x.Group, x.Column, i)
			}
			vectors++
			values += len(v.RowIndices)
			wire += v.WireRead
			selected += v.VectorBytes
		}
	}
	if vectors != 596 || values != 54144 {
		t.Fatal("actual coverage", vectors, values)
	}
	x := xs[0]
	for _, bad := range []ParquetALPVectorLimits{func() ParquetALPVectorLimits { v := lim; v.MaxWireRead = 1; return v }(), func() ParquetALPVectorLimits { v := lim; v.MaxDecodedBytes = 1; return v }(), func() ParquetALPVectorLimits { v := lim; v.MaxPageValues = 1; return v }()} {
		if _, e := s.FileTreeReadParquetALPVector(ctx, base.Tree, base.Gen, "/alp.parquet", x.Group, x.Column, 0, 0, bad); e == nil {
			t.Fatal("budget accepted")
		}
	}
	for _, sel := range [][4]int{{-1, 2, 0, 0}, {0, 0, 0, 0}, {0, 2, 99, 0}, {0, 2, 0, 999}} {
		if _, e := s.FileTreeReadParquetALPVector(ctx, base.Tree, base.Gen, "/alp.parquet", sel[0], sel[1], sel[2], sel[3], lim); e == nil {
			t.Fatal("invalid profile/selection accepted", sel)
		}
	}
	t.Logf("actual ALP vector reads=%d values=%d requested wire=%d vector bodies=%d, exact PLAIN bits and row mapping", vectors, values, wire, selected)
}
