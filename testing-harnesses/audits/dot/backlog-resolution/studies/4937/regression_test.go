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

func TestSparseFloatArchiveExternalTranspose4937(t *testing.T) {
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
		scratch := t.TempDir()
		sl := SparseFloatSpoolLimits{RunEntries: 8192, FanIn: 8, MaxRuns: 256, MaxRowEntries: uint64(len(rows)), MaxSpoolBytes: 48 * int64(x.Entries)}
		tr, e := a.ExternalTransposeSparseFloatArchive(ctx, dst, scratch, &expected, span, limits, sl)
		if e != nil || tr.Transposed.SourceSHA != txSHA || tr.Transposed.Entries != x.Entries || tr.Original.SourceSHA != rec.SourceSHA {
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

		wantRuns := int((x.Entries + 8191) / 8192)
		wantPasses := 0
		for n := wantRuns; n > 8; n = (n + 7) / 8 {
			wantPasses++
		}
		if tr.InitialRuns != wantRuns || tr.MergePasses != wantPasses || tr.SpoolReadBytes != tr.SpoolWrittenBytes || tr.PeakSpoolBytes < int64(x.Entries)*24 || tr.PeakSpoolBytes > sl.MaxSpoolBytes {
			t.Fatal("spool exact accounting", name, tr)
		}
		left, e := os.ReadDir(scratch)
		if e != nil || len(left) != 0 {
			t.Fatal("scratch cleanup", left, e)
		}
		t.Logf("%s entries=%d original/transposed=%d/%d runs=%d passes=%d peak=%d read/written=%d/%d", name, x.Entries, rec.Bytes, tr.Transposed.Bytes, tr.InitialRuns, tr.MergePasses, tr.PeakSpoolBytes, tr.SpoolReadBytes, tr.SpoolWrittenBytes)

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

func TestSparseFloatArchiveExternalTransposeLimits4937(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 1 << 55, MaxDimensions: 1 << 55, MaxGroups: 20, MaxEntries: 20, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 2240, MaxArchiveBytes: 65536}
	f, e := os.CreateTemp(t.TempDir(), "huge")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rs := []SparseFloatArchiveRow{{Row: 3, Values: []SparseFloatArchiveValue{{3, 0x8000000000000000}, {1 << 39, 0x7ff8000000000042}}}, {Row: (1 << 50) - 1, Values: []SparseFloatArchiveValue{{3, 0}, {(1 << 40) - 1, 0xfff0000000000000}}}}
	at := 0
	r, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: 1 << 50, Dimensions: 1 << 40, Width: 8}, l, func() (SparseFloatArchiveRow, error) {
		if at == len(rs) {
			return SparseFloatArchiveRow{}, io.EOF
		}
		z := rs[at]
		at++
		return z, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	a, e := OpenSparseFloatArchive(f, r.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	scratch := t.TempDir()
	sl := SparseFloatSpoolLimits{RunEntries: 1, FanIn: 2, MaxRuns: 4, MaxRowEntries: 2, MaxSpoolBytes: 192}
	makeDst := func() *os.File {
		t.Helper()
		d, e := os.CreateTemp(t.TempDir(), "dst")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { d.Close() })
		return d
	}
	for _, change := range []func(*SparseFloatSpoolLimits){func(x *SparseFloatSpoolLimits) { x.MaxRuns = 3 }, func(x *SparseFloatSpoolLimits) { x.MaxSpoolBytes = 95 }, func(x *SparseFloatSpoolLimits) { x.FanIn = 1 }} {
		k := sl
		change(&k)
		d := makeDst()
		if _, e = a.ExternalTransposeSparseFloatArchive(ctx, d, scratch, &r.SourceSHA, 64, l, k); e == nil {
			t.Fatal("admission")
		}
		st, e := d.Stat()
		if e != nil || st.Size() != 0 {
			t.Fatal("destination touched")
		}
	}
	wrong := r.SourceSHA
	wrong[0] ^= 1
	d := makeDst()
	if _, e = a.ExternalTransposeSparseFloatArchive(ctx, d, scratch, &wrong, 64, l, sl); e == nil {
		t.Fatal("original identity")
	}
	st, e := d.Stat()
	if e != nil || st.Size() != 0 {
		t.Fatal("destination touched")
	}
	d = makeDst()
	q, e := a.ExternalTransposeSparseFloatArchive(ctx, d, scratch, &r.SourceSHA, 64, l, sl)
	if e != nil || q.InitialRuns != 4 || q.MergePasses != 1 || q.SpoolReadBytes != 192 || q.SpoolWrittenBytes != 192 || q.PeakSpoolBytes != 144 {
		t.Fatal(q, e)
	}
	b, e := OpenSparseFloatArchive(d, q.Transposed.Bytes, l)
	if e != nil || b.Verify(ctx, &q.Transposed.SourceSHA) != nil {
		t.Fatal(e)
	}
	for _, row := range rs {
		for _, v := range row.Values {
			got, e := b.ReadRow(ctx, v.Coordinate, 2)
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, y := range got.Values {
				if y.Coordinate == row.Row && y.Bits == v.Bits {
					found = true
				}
			}
			if !found {
				t.Fatal(got)
			}
		}
	}
	left, e := os.ReadDir(scratch)
	if e != nil || len(left) != 0 {
		t.Fatal("scratch cleanup", left, e)
	}
	// Direct local run integrity control: changed bytes at unchanged length
	// are rejected by a verified reader before it can report successful EOF.
	acc := &sparseFloatSpoolAccounting{limit: 1024}
	i := 0
	run, e := acc.writeRun(ctx, scratch, 2, func() (sparseFloatSpoolRecord, error) {
		if i == 2 {
			return sparseFloatSpoolRecord{}, io.EOF
		}
		i++
		return sparseFloatSpoolRecord{row: uint64(i), coord: 1, value: 2}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	w, e := os.OpenFile(run.path, os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt([]byte{9}, 16); e != nil {
		t.Fatal(e)
	}
	w.Close()
	reader, e := sparseFloatOpenSpoolRun(run)
	if e != nil {
		t.Fatal(e)
	}
	defer reader.f.Close()
	for j := 0; j < 2; j++ {
		if _, e = reader.next(); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = reader.next(); e == nil || e == io.EOF {
		t.Fatal("changed run digest")
	}
}
