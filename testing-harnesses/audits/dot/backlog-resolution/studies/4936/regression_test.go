package main

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSparseFloatArchiveTranspose4936(t *testing.T) {
	var sources []struct {
		Corpus, Mode string
		Files        []struct{ File, Sha string }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3358/out/source.json")
	if e != nil || json.Unmarshal(b, &sources) != nil {
		t.Fatal(e)
	}
	var oracle []struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4933/out/reference.json")
	if e != nil || json.Unmarshal(b, &oracle) != nil {
		t.Fatal(e)
	}
	by := map[string]struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}{}
	for _, x := range oracle {
		by[x.Name] = x
	}
	var tx []struct {
		Name, SourceSHA string
		ActiveColumns   uint64
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4935/out/reference.json")
	if e != nil || json.Unmarshal(b, &tx) != nil {
		t.Fatal(e)
	}
	transposed := map[string]struct {
		Name, SourceSHA string
		ActiveColumns   uint64
	}{}
	for _, q := range tx {
		transposed[q.Name] = q
	}
	ctx := context.Background()
	limits := SparseFloatArchiveLimits{MaxRows: 1 << 52, MaxDimensions: 1 << 42, MaxGroups: 10000, MaxEntries: 2000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 2 << 20, MaxArchiveBytes: 64 << 20}
	check := func(name string, dim uint32, w int, rows []sparse4932Row) {
		t.Helper()
		x := by[name]
		if x.Rows != uint64(len(rows)) || x.Dim != uint64(dim) || x.Width != uint64(w) {
			t.Fatal("shape", name)
		}
		var expected [32]byte
		q, e := hex.DecodeString(x.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(expected[:], q)
		f, e := os.CreateTemp(t.TempDir(), "archive")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		at := 0
		rec, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: uint64(len(rows)), Dimensions: uint64(dim), Width: uint64(w), GroupSpan: 64}, limits, func() (SparseFloatArchiveRow, error) {
			for at < len(rows) {
				i := at
				at++
				r := rows[i]
				if len(r.c) == 0 {
					continue
				}
				o := SparseFloatArchiveRow{Row: uint64(i), Values: make([]SparseFloatArchiveValue, len(r.c))}
				for j, c := range r.c {
					p := r.v[j*w:]
					var v uint64
					if w == 4 {
						v = uint64(binary.LittleEndian.Uint32(p))
					} else {
						v = binary.LittleEndian.Uint64(p)
					}
					o.Values[j] = SparseFloatArchiveValue{uint64(c), v}
				}
				return o, nil
			}
			return SparseFloatArchiveRow{}, io.EOF
		})
		if e != nil || rec.SourceSHA != expected || rec.Entries != x.Entries {
			t.Fatal(name, rec, e)
		}
		a, e := OpenSparseFloatArchive(f, rec.Bytes, limits)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.Verify(ctx, &expected); e != nil {
			t.Fatal(name, e)
		}
		for k := 0; k < 32; k++ {
			i := (k * 7919) % len(rows)
			r := rows[i]
			v, e := a.ReadRow(ctx, uint64(i), uint64(len(r.c)))
			if e != nil || len(v.Values) != len(r.c) {
				t.Fatal(name, i, e)
			}
			for j, c := range r.c {
				p := r.v[j*w:]
				if v.Values[j].Coordinate != uint64(c) || w == 4 && v.Values[j].Bits != uint64(binary.LittleEndian.Uint32(p)) || w == 8 && v.Values[j].Bits != binary.LittleEndian.Uint64(p) {
					t.Fatal("selected bit identity")
				}
			}
			if len(r.c) > 0 {
				if _, e = a.ReadRow(ctx, uint64(i), uint64(len(r.c)-1)); e == nil {
					t.Fatal("selected budget")
				}
			}
		}

		tx := transposed[name]
		var txSHA [32]byte
		q, e = hex.DecodeString(tx.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(txSHA[:], q)
		span := uint64(64)
		if dim > 1000000 {
			span = 1 << 20
		}
		dst, e := os.CreateTemp(t.TempDir(), "transposed")
		if e != nil {
			t.Fatal(e)
		}
		defer dst.Close()
		tr, e := a.TransposeSparseFloatArchive(ctx, dst, &expected, span, x.Entries, tx.ActiveColumns, limits)
		if e != nil || tr.Transposed.SourceSHA != txSHA || tr.Transposed.Entries != x.Entries || tr.ActiveRows != tx.ActiveColumns || tr.Original.SourceSHA != rec.SourceSHA {
			t.Fatal(name, tr, e)
		}
		c, e := OpenSparseFloatArchive(dst, tr.Transposed.Bytes, limits)
		if e != nil || c.Verify(ctx, &txSHA) != nil {
			t.Fatal(name, e)
		}
		// Independently compare selected transposed rows to original coordinate
		// pairs, including zero columns and the last logical column.
		for k := 0; k < 16; k++ {
			col := uint64((k * 7919) % int(dim))
			var want []SparseFloatArchiveValue
			for i, r := range rows {
				for j, coord := range r.c {
					if uint64(coord) == col {
						p := r.v[j*w:]
						var bits uint64
						if w == 4 {
							bits = uint64(binary.LittleEndian.Uint32(p))
						} else {
							bits = binary.LittleEndian.Uint64(p)
						}
						want = append(want, SparseFloatArchiveValue{uint64(i), bits})
						break
					}
				}
			}
			got, e := c.ReadRow(ctx, col, uint64(len(want)))
			if e != nil || len(got.Values) != len(want) {
				t.Fatal(name, col, e)
			}
			for j, v := range want {
				if got.Values[j] != v {
					t.Fatal("transpose selection")
				}
			}
		}
		bad, e := os.CreateTemp(t.TempDir(), "limited")
		if e != nil {
			t.Fatal(e)
		}
		defer bad.Close()
		if _, e = a.TransposeSparseFloatArchive(ctx, bad, &expected, 64, x.Entries, tx.ActiveColumns-1, limits); e == nil {
			t.Fatal("active column budget")
		}
		st, e := bad.Stat()
		if e != nil || st.Size() != 0 {
			t.Fatal("destination touched before original admission")
		}
		if dim > 1000000 {
			if _, e = a.TransposeSparseFloatArchive(ctx, bad, &expected, 64, x.Entries, tx.ActiveColumns, limits); e == nil {
				t.Fatal("narrow group budget")
			}
			st, e = bad.Stat()
			if e != nil || st.Size() != 0 {
				t.Fatal("destination touched before group admission")
			}
		}
		wrong := expected
		wrong[0] ^= 1
		if _, e = a.TransposeSparseFloatArchive(ctx, bad, &wrong, 64, x.Entries, tx.ActiveColumns, limits); e == nil {
			t.Fatal("wrong original source")
		}
		st, e = bad.Stat()
		if e != nil || st.Size() != 0 {
			t.Fatal("destination touched before original proof")
		}
		t.Logf("%s original=%d transposed=%d active columns=%d exact entries=%d", name, rec.Bytes, tr.Transposed.Bytes, tr.ActiveRows, tr.Transposed.Entries)

	}
	for _, x := range sources {
		d, w, r := sparse4932File(t, filepath.Join(os.Getenv("ZS3358_ROOT"), x.Files[0].File), x.Files[0].Sha)
		check(x.Corpus+"-"+x.Mode, d, w, r)
	}
	for _, name := range []string{"kos", "nips"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4926_ROOT"), name, "oracle.csv"))
		check("pg-real-"+name, d, w, r)
	}
	for _, name := range []string{"a", "b", "c"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4919_ROOT"), name, "oracle.csv"))
		check("pg-mutation-"+name, d, w, r)
	}
}

func TestSparseFloatArchiveTransposeZeroShape4936(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 1 << 55, MaxDimensions: 1 << 55, MaxGroups: 10, MaxEntries: 10, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 1120, MaxArchiveBytes: 65536}
	for _, shape := range [][2]uint64{{0, 0}, {3, 0}, {0, 7}, {1 << 50, 1 << 40}} {
		f, e := os.CreateTemp(t.TempDir(), "zero-source")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		rows := []SparseFloatArchiveRow(nil)
		if shape[0] > 0 && shape[1] > 0 {
			rows = []SparseFloatArchiveRow{{Row: 5, Values: []SparseFloatArchiveValue{{Coordinate: 1 << 39, Bits: 0x8000000000000000}}}, {Row: (1 << 50) - 1, Values: []SparseFloatArchiveValue{{Coordinate: 3, Bits: 0x7ff8000000000042}}}}
		}
		at := 0
		r, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: shape[0], Dimensions: shape[1], Width: 8}, l, func() (SparseFloatArchiveRow, error) {
			if at == len(rows) {
				return SparseFloatArchiveRow{}, io.EOF
			}
			q := rows[at]
			at++
			return q, nil
		})
		if e != nil {
			t.Fatal(shape, e)
		}
		a, e := OpenSparseFloatArchive(f, r.Bytes, l)
		if e != nil {
			t.Fatal(e)
		}
		dst, e := os.CreateTemp(t.TempDir(), "zero-transpose")
		if e != nil {
			t.Fatal(e)
		}
		defer dst.Close()
		q, e := a.TransposeSparseFloatArchive(ctx, dst, &r.SourceSHA, 64, 10, 10, l)
		if e != nil || q.Transposed.Spec.Rows != shape[1] || q.Transposed.Spec.Dimensions != shape[0] {
			t.Fatal(shape, q, e)
		}
		b, e := OpenSparseFloatArchive(dst, q.Transposed.Bytes, l)
		if e != nil || b.Verify(ctx, &q.Transposed.SourceSHA) != nil {
			t.Fatal(e)
		}
		for _, row := range rows {
			for _, v := range row.Values {
				got, e := b.ReadRow(ctx, v.Coordinate, 1)
				if e != nil || len(got.Values) != 1 || got.Values[0] != (SparseFloatArchiveValue{Coordinate: row.Row, Bits: v.Bits}) {
					t.Fatal(got, e)
				}
			}
		}
	}
}
