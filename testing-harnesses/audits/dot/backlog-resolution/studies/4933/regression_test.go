package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSparseFloatArchive4933(t *testing.T) {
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
		// A changed compressed frame must fail complete verification; the original
		// exact source and header/directory identities are retained.
		p, e := os.ReadFile(f.Name())
		if e != nil {
			t.Fatal(e)
		}
		if len(a.frames) > 0 {
			p[a.frames[0].off] ^= 1
			bad, e := OpenSparseFloatArchive(bytes.NewReader(p), int64(len(p)), limits)
			if e != nil || bad.Verify(ctx, &expected) == nil {
				t.Fatal("changed frame")
			}
		}
		t.Logf("%s rows=%d entries=%d group=%d complete wire=%d", name, rec.Spec.Rows, rec.Entries, rec.Groups, rec.Bytes)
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
	// Genuine huge shape is an explicit synthetic boundary control, with exact
	// signed zero, NaN, infinity, positive zero and an implicit absent row.
	f, e := os.CreateTemp(t.TempDir(), "wide")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows := []SparseFloatArchiveRow{{Row: 5, Values: []SparseFloatArchiveValue{{0, 0}, {1 << 39, 0x8000000000000000}, {(1 << 40) - 1, 0x7ff8000000000042}}}, {Row: (1 << 50) - 1, Values: []SparseFloatArchiveValue{{2, 0x7ff0000000000000}, {3, 0xfff0000000000000}}}}
	at := 0
	rec, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: 1 << 50, Dimensions: 1 << 40, Width: 8, GroupSpan: 64}, limits, func() (SparseFloatArchiveRow, error) {
		if at == len(rows) {
			return SparseFloatArchiveRow{}, io.EOF
		}
		r := rows[at]
		at++
		return r, nil
	})
	if e != nil || rec.Groups != 2 || rec.Entries != 5 {
		t.Fatal(rec, e)
	}
	a, e := OpenSparseFloatArchive(f, rec.Bytes, limits)
	if e != nil || a.Verify(ctx, &rec.SourceSHA) != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		x, e := a.ReadRow(ctx, r.Row, 5)
		if e != nil || len(x.Values) != len(r.Values) {
			t.Fatal(x, e)
		}
		for i, v := range r.Values {
			if x.Values[i] != v {
				t.Fatal("wide exact")
			}
		}
	}
	if x, e := a.ReadRow(ctx, 4, 0); e != nil || len(x.Values) != 0 {
		t.Fatal(x, e)
	}
	// Empty source has zero frames and exact non-dense shape.
	g, e := os.CreateTemp(t.TempDir(), "empty")
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	z, e := BuildSparseFloatArchive(ctx, g, SparseFloatArchiveSpec{Rows: 0, Dimensions: 1 << 40, Width: 4}, limits, func() (SparseFloatArchiveRow, error) { return SparseFloatArchiveRow{}, io.EOF })
	if e != nil || z.Groups != 0 || z.Bytes != sparseFloatArchiveHeader {
		t.Fatal(z, e)
	}
	empty, e := OpenSparseFloatArchive(g, z.Bytes, limits)
	if e != nil || empty.Verify(ctx, &z.SourceSHA) != nil {
		t.Fatal(e)
	}
}

func TestSparseFloatArchiveLimits4933(t *testing.T) {
	ctx := context.Background()
	s := SparseFloatArchiveSpec{Rows: 8, Dimensions: 16, Width: 4, GroupSpan: 4}
	l := SparseFloatArchiveLimits{MaxRows: 8, MaxDimensions: 16, MaxGroups: 2, MaxEntries: 4, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 224, MaxArchiveBytes: 16384}
	run := func(q SparseFloatArchiveSpec, lim SparseFloatArchiveLimits, rows []SparseFloatArchiveRow) (SparseFloatArchiveReceipt, error, *os.File) {
		t.Helper()
		f, e := os.CreateTemp(t.TempDir(), "limits")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		i := 0
		rec, e := BuildSparseFloatArchive(ctx, f, q, lim, func() (SparseFloatArchiveRow, error) {
			if i == len(rows) {
				return SparseFloatArchiveRow{}, io.EOF
			}
			r := rows[i]
			i++
			return r, nil
		})
		return rec, e, f
	}
	good := []SparseFloatArchiveRow{{Row: 0, Values: []SparseFloatArchiveValue{{1, 0}, {8, 0x80000000}}}, {Row: 7, Values: []SparseFloatArchiveValue{{0, 0x7fc00042}, {15, 0x7f800000}}}}
	for _, bad := range [][]SparseFloatArchiveRow{{{Row: 0, Values: []SparseFloatArchiveValue{{4, 1}, {4, 2}}}}, {{Row: 0, Values: []SparseFloatArchiveValue{{16, 1}}}}, {{Row: 8, Values: []SparseFloatArchiveValue{{0, 1}}}}, {{Row: 0, Values: []SparseFloatArchiveValue{{0, 1 << 32}}}}, {{Row: 0, Values: nil}}, {{Row: 7, Values: []SparseFloatArchiveValue{{0, 1}}}, {Row: 0, Values: []SparseFloatArchiveValue{{0, 1}}}}} {
		if _, e, _ := run(s, l, bad); e == nil {
			t.Fatal("admitted noncanonical input", bad)
		}
	}
	for _, fn := range []func(*SparseFloatArchiveLimits){func(x *SparseFloatArchiveLimits) { x.MaxEntries = 3 }, func(x *SparseFloatArchiveLimits) { x.MaxGroups = 1 }, func(x *SparseFloatArchiveLimits) { x.MaxDirectoryBytes = 111 }, func(x *SparseFloatArchiveLimits) { x.MaxRawFrameBytes = 8 }, func(x *SparseFloatArchiveLimits) { x.MaxFrameBytes = 1 }, func(x *SparseFloatArchiveLimits) { x.MaxArchiveBytes = 176 }} {
		m := l
		fn(&m)
		if _, e, _ := run(s, m, good); e == nil {
			t.Fatal("admitted insufficient budget")
		}
	}
	rec, e, f := run(s, l, good)
	if e != nil {
		t.Fatal(e)
	}
	a, e := OpenSparseFloatArchive(f, rec.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	wrong := rec.SourceSHA
	wrong[0] ^= 1
	if a.Verify(ctx, &wrong) == nil {
		t.Fatal("wrong external source")
	}
	if _, e = a.ReadRow(ctx, 8, 4); e == nil {
		t.Fatal("row outside shape")
	}
	cancel, stop := context.WithCancel(ctx)
	stop()
	if a.Verify(cancel, nil) == nil {
		t.Fatal("cancelled verify")
	}
	if _, e = a.ReadRow(cancel, 0, 4); e == nil {
		t.Fatal("cancelled read")
	}
	p, e := os.ReadFile(f.Name())
	if e != nil {
		t.Fatal(e)
	}
	for _, i := range []int{0, 136, 144, len(p) - 1} {
		q := append([]byte(nil), p...)
		q[i] ^= 1
		if _, e = OpenSparseFloatArchive(bytes.NewReader(q), int64(len(q)), l); e == nil {
			t.Fatal("corrupt header/directory", i)
		}
	}
}

func TestSparseFloatArchiveShuffle4933(t *testing.T) {
	ctx := context.Background()
	coords := []byte{1, 2, 1, 4}
	values := binary.LittleEndian.AppendUint64(nil, 0x8000000000000000)
	values = binary.LittleEndian.AppendUint64(values, 0x7ff8000000000042)
	for _, mode := range []byte{0, 1} {
		v := values
		if mode == 1 {
			v = sparseFloatArchiveShuffle(values, 8)
		}
		raw := sparseFloatArchiveFrameRaw(coords, v, 1, mode)
		wire := arrayZstd(raw, true)
		f := sparseFloatArchiveFrame{rows: 1, entries: 2, wire: int64(len(wire)), raw: int64(len(raw)), wireSHA: sha256.Sum256(wire), rawSHA: sha256.Sum256(raw)}
		a := SparseFloatArchive{r: bytes.NewReader(wire), receipt: SparseFloatArchiveReceipt{Spec: SparseFloatArchiveSpec{Rows: 8, Dimensions: 8, Width: 8, GroupSpan: 4}}}
		var got []SparseFloatArchiveValue
		e := a.eachFrame(ctx, f, func(r, c, v uint64) error {
			if r != 0 {
				t.Fatal(r)
			}
			got = append(got, SparseFloatArchiveValue{c, v})
			return nil
		})
		if e != nil || len(got) != 2 || got[0] != (SparseFloatArchiveValue{0, 0x8000000000000000}) || got[1] != (SparseFloatArchiveValue{4, 0x7ff8000000000042}) {
			t.Fatal(mode, got, e)
		}
	}
}

func TestSparseFloatArchiveZeroAxis4933(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 10, MaxDimensions: 10, MaxGroups: 4, MaxEntries: 10, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 448, MaxArchiveBytes: 16384}
	for _, shape := range [][2]uint64{{0, 0}, {3, 0}, {0, 7}} {
		f, e := os.CreateTemp(t.TempDir(), "zero-axis")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		r, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: shape[0], Dimensions: shape[1], Width: 4}, l, func() (SparseFloatArchiveRow, error) { return SparseFloatArchiveRow{}, io.EOF })
		if e != nil || r.Entries != 0 || r.Groups != 0 {
			t.Fatal(shape, r, e)
		}
		a, e := OpenSparseFloatArchive(f, r.Bytes, l)
		if e != nil || a.Verify(ctx, &r.SourceSHA) != nil {
			t.Fatal(shape, e)
		}
		if shape[0] > 0 {
			q, e := a.ReadRow(ctx, shape[0]-1, 0)
			if e != nil || len(q.Values) != 0 {
				t.Fatal(q, e)
			}
		}
	}
}
