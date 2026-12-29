package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

type sparseRead3350 struct {
	r io.ReaderAt
	n int64
}

func (r *sparseRead3350) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(b, o)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeSparseCount3350(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	// Use explicit JSON aliases for independent producer field names.
	type fixture struct {
		Corpus              string
		ArchiveSHA          string `json:"archive_sha"`
		SourceSHA           string `json:"source_sha"`
		Rows, Dims, Nonzero uint64
		NormRows            uint64 `json:"norm_rows"`
		Heldout             []int
	}
	var ff []fixture
	b, e := os.ReadFile("/tmp/zs-resume/studies/3350/out/source.json")
	must(e)
	must(json.Unmarshal(b, &ff))
	l := SparseCountLimits{MaxRows: 1 << 60, MaxDimensions: 1 << 50, MaxNonzero: 2 << 20, MaxGroups: 50000, MaxNormRows: 10000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 16 << 20, MaxDirectoryBytes: 8 << 20, MaxEncodedBytes: 128 << 20}
	for _, m := range ff {
		f, e := os.Open(filepath.Join("/workspace/scratch/59970b1bf780/zs-sparse3345", m.Corpus+".gz"))
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != m.ArchiveSHA {
			t.Fatal("actual source pin")
		}
		_, e = f.Seek(0, 0)
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		r := bufio.NewReader(gz)
		var D, W, N uint64
		_, e = fmt.Fscan(r, &D, &W, &N)
		must(e)
		held := map[int]bool{}
		for _, i := range m.Heldout {
			held[i] = true
		}
		mapping := make([]int64, D)
		j := int64(0)
		for i := range mapping {
			mapping[i] = -1
			if !held[i] {
				mapping[i] = j
				j++
			}
		}
		if uint64(j) != m.Rows || W != m.Dims {
			t.Fatal("actual source shape")
		}
		cols := map[uint64][]SparseCountValue{}
		rows := map[uint64][][2]uint64{}
		for i := uint64(0); i < N; i++ {
			var d, w, c uint64
			_, e = fmt.Fscan(r, &d, &w, &c)
			must(e)
			if d == 0 || d > D || w == 0 || w > W || c == 0 {
				t.Fatal("actual triple geometry")
			}
			id := mapping[d-1]
			if id < 0 {
				continue
			}
			cols[w-1] = append(cols[w-1], SparseCountValue{uint64(id), c})
			rows[uint64(id)] = append(rows[uint64(id)], [2]uint64{w - 1, c})
		}
		must(gz.Close())
		must(f.Close())
		ids := make([]uint64, 0, len(cols))
		for c := range cols {
			ids = append(ids, c)
		}
		slices.Sort(ids)
		var want [32]byte
		sha, e := hex.DecodeString(m.SourceSHA)
		must(e)
		copy(want[:], sha)
		for _, span := range []uint64{8, 128} {
			at := 0
			next := func() (SparseCountColumn, error) {
				if at == len(ids) {
					return SparseCountColumn{}, io.EOF
				}
				id := ids[at]
				at++
				return SparseCountColumn{Index: id, Values: cols[id]}, nil
			}
			stage, e := os.CreateTemp(t.TempDir(), "sparse")
			must(e)
			receipt, e := BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: m.Rows, Dimensions: m.Dims, GroupSpan: span}, l, next)
			must(e)
			must(stage.Close())
			wire, e := os.ReadFile(stage.Name())
			must(e)
			if receipt.SourceSHA256 != m.SourceSHA || receipt.Nonzero != m.Nonzero || receipt.NonzeroRows != m.NormRows || receipt.EncodedBytes != int64(len(wire)) {
				t.Fatal("independent canonical source binding", receipt, m)
			}
			rd := &sparseRead3350{r: bytes.NewReader(wire)}
			a, e := OpenSparseCountArchive(rd, int64(len(wire)), l)
			must(e)
			if a.Receipt() != receipt {
				t.Fatal("actual reopen receipt")
			}
			meta := rd.n
			col := ids[len(ids)/2]
			var got []SparseCountValue
			must(a.ReadColumn(ctx, col, func(v SparseCountValue) error { got = append(got, v); return nil }))
			if !reflect.DeepEqual(got, cols[col]) {
				t.Fatal("actual selected column")
			}
			selected := rd.n
			for _, row := range []uint64{0, m.Rows / 2, m.Rows - 1} {
				var vals [][2]uint64
				must(a.ReadRow(ctx, row, func(c, v uint64) error { vals = append(vals, [2]uint64{c, v}); return nil }))
				if !reflect.DeepEqual(vals, rows[row]) {
					t.Fatal("actual row", row)
				}
			}
			must(a.Verify(ctx, &want))
			bad := want
			bad[0] ^= 1
			if a.Verify(ctx, &bad) == nil {
				t.Fatal("wrong trusted source")
			}
			if selected >= int64(len(wire)) || selected <= meta {
				t.Fatal("selected group physical read", selected, meta, len(wire))
			}
			t.Logf("actual %s span=%d stored=%d groups=%d rows=%d nnz=%d metadata=%d selected+metadata=%d", m.Corpus, span, len(wire), receipt.Groups, receipt.NonzeroRows, receipt.Nonzero, meta, selected)
			// Full-frame proof and selective-vs-full semantics.
			if len(a.groups) > 1 {
				bad := append([]byte(nil), wire...)
				last := a.groups[len(a.groups)-1]
				bad[last.off+5] ^= 1
				z, e := OpenSparseCountArchive(bytes.NewReader(bad), int64(len(bad)), l)
				must(e)
				first := ids[0]
				must(z.ReadColumn(ctx, first, func(v SparseCountValue) error { return nil }))
				if z.Verify(ctx, &want) == nil {
					t.Fatal("unrelated posting corruption accepted")
				}
			}
			badWire := append([]byte(nil), wire...)
			badWire[a.norm.off+5] ^= 1
			z, e := OpenSparseCountArchive(bytes.NewReader(badWire), int64(len(badWire)), l)
			must(e)
			if z.Verify(ctx, &want) == nil {
				t.Fatal("norm corruption accepted")
			}
			badWire = append([]byte(nil), wire...)
			badWire[8] ^= 1
			if _, e = OpenSparseCountArchive(bytes.NewReader(badWire), int64(len(badWire)), l); e == nil {
				t.Fatal("header corruption accepted")
			}
		}
	}
	// Sparse geometry can be very large without allocating row/column shape.
	maxv := ^uint64(0)
	rows, dim := uint64(1)<<50, uint64(1)<<40
	cols := []SparseCountColumn{{1, []SparseCountValue{{10, maxv}, {rows - 1, maxv - 1}}}, {dim - 1, []SparseCountValue{{10, maxv}}}}
	i := 0
	next := func() (SparseCountColumn, error) {
		if i == len(cols) {
			return SparseCountColumn{}, io.EOF
		}
		x := cols[i]
		i++
		return x, nil
	}
	stage, e := os.CreateTemp(t.TempDir(), "huge")
	must(e)
	rec, e := BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: rows, Dimensions: dim, GroupSpan: 128}, l, next)
	must(e)
	a, e := OpenSparseCountArchive(stage, rec.EncodedBytes, l)
	must(e)
	must(a.Verify(ctx, nil))
	norm, e := a.normRows(ctx)
	must(e)
	if len(norm) != 2 || norm[10].bigValue().BitLen() != 129 {
		t.Fatal("wide exact sparse norms", norm)
	}
	called := false
	must(a.ReadRow(ctx, 0, func(c, v uint64) error { called = true; return nil }))
	must(a.ReadColumn(ctx, 17, func(v SparseCountValue) error { called = true; return nil }))
	if called {
		t.Fatal("implicit zero shape")
	}
	must(stage.Close())
	for _, bad := range [][]SparseCountColumn{{{1, []SparseCountValue{{0, 0}}}}, {{1, []SparseCountValue{{0, 1}, {0, 2}}}}, {{1, []SparseCountValue{{0, 1}}}, {1, []SparseCountValue{{1, 2}}}}, {{dim, []SparseCountValue{{0, 1}}}}, {{0, []SparseCountValue{{rows, 1}}}}} {
		stage, e := os.CreateTemp(t.TempDir(), "bad")
		must(e)
		i := 0
		next := func() (SparseCountColumn, error) {
			if i == len(bad) {
				return SparseCountColumn{}, io.EOF
			}
			x := bad[i]
			i++
			return x, nil
		}
		if _, e = BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: rows, Dimensions: dim}, l, next); e == nil {
			t.Fatal("noncanonical sparse accepted")
		}
		must(stage.Close())
	}
	stage, e = os.CreateTemp(t.TempDir(), "empty")
	must(e)
	rec, e = BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: 0, Dimensions: 100}, l, func() (SparseCountColumn, error) { return SparseCountColumn{}, io.EOF })
	must(e)
	a, e = OpenSparseCountArchive(stage, rec.EncodedBytes, l)
	must(e)
	must(a.Verify(ctx, nil))
	must(stage.Close())
}
