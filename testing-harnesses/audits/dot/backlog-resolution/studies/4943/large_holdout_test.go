package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSparseFloatMatrixMarket4940(t *testing.T) {
	var inputs []struct {
		Name, File, WireSHA string
		Width, Entries      uint64
		WireBytes           int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4939/out/source.json")
	if e != nil || json.Unmarshal(b, &inputs) != nil {
		t.Fatal(e)
	}
	var refs []struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4933/out/reference.json")
	if e != nil || json.Unmarshal(b, &refs) != nil {
		t.Fatal(e)
	}
	by := map[string]struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}{}
	for _, r := range refs {
		by[r.Name] = r
	}
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 1 << 52, MaxDimensions: 1 << 42, MaxGroups: 10000, MaxEntries: 2000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 2 << 20, MaxArchiveBytes: 64 << 20}
	exports := os.Getenv("ZS4940_EXPORT")
	if exports == "" {
		exports = t.TempDir()
	}
	if e = os.MkdirAll(exports, 0755); e != nil {
		t.Fatal(e)
	}
	for _, x := range inputs {
		ref := by[x.Name]
		var expected [32]byte
		p, e := hex.DecodeString(ref.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(expected[:], p)
		sl := SparseFloatSpoolLimits{RunEntries: 8192, FanIn: 8, MaxRuns: 256, MaxRowEntries: ref.Dim, MaxSpoolBytes: 48 * int64(x.Entries)}
		scratch := t.TempDir()
		in, e := os.Open(filepath.Join(os.Getenv("ZS4939_ROOT"), x.File))
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.CreateTemp(t.TempDir(), "archive")
		if e != nil {
			t.Fatal(e)
		}
		rec, e := ImportSparseFloatMatrixMarket(ctx, in, f, scratch, x.Width, 64, x.WireBytes, 1024, l, sl)
		in.Close()
		if e != nil || rec.Archive.SourceSHA != expected || rec.InputBytes != x.WireBytes || hex.EncodeToString(rec.InputSHA[:]) != x.WireSHA || rec.Archive.Entries != x.Entries {
			t.Fatal(x.Name, rec, e)
		}
		a, e := OpenSparseFloatArchive(f, rec.Archive.Bytes, l)
		if e != nil || a.Verify(ctx, &expected) != nil {
			t.Fatal(x.Name, e)
		}
		out, e := os.Create(filepath.Join(exports, x.File))
		if e != nil {
			t.Fatal(e)
		}
		n, e := a.ExportSparseFloatMatrixMarket(ctx, out, &expected, x.WireBytes*2)
		f.Close()
		if e != nil {
			out.Close()
			t.Fatal(x.Name, e)
		}
		if _, e = out.Seek(0, io.SeekStart); e != nil {
			t.Fatal(e)
		}
		z, e := os.CreateTemp(t.TempDir(), "roundtrip")
		if e != nil {
			t.Fatal(e)
		}
		again, e := ImportSparseFloatMatrixMarket(ctx, out, z, scratch, x.Width, 64, n, 1024, l, sl)
		out.Close()
		z.Close()
		if e != nil || again.Archive.SourceSHA != expected || again.Archive.Entries != x.Entries {
			t.Fatal(x.Name, again, e)
		}
		left, e := os.ReadDir(scratch)
		if e != nil || len(left) != 0 {
			t.Fatal("scratch cleanup", left, e)
		}
		t.Logf("%s entries=%d original text=%d canonical text=%d archive=%d exact source=%x", x.Name, x.Entries, x.WireBytes, n, rec.Archive.Bytes, expected)
	}
}
func TestSparseFloatMatrixMarketLimits4940(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 10, MaxDimensions: 10, MaxGroups: 10, MaxEntries: 10, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 1120, MaxArchiveBytes: 65536}
	sl := SparseFloatSpoolLimits{RunEntries: 1, FanIn: 2, MaxRuns: 10, MaxRowEntries: 10, MaxSpoolBytes: 480}
	scratch := t.TempDir()
	newFile := func() *os.File {
		t.Helper()
		f, e := os.CreateTemp(t.TempDir(), "archive")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	head := "%%MatrixMarket matrix coordinate real general\n% comment\n"
	good := head + "4 5 5\n3 2 -0\n1 4 1.25D+0\n4 1 -2.5\n2 1 1.40129846e-45\n1 2 0\n"
	f := newFile()
	r, e := ImportSparseFloatMatrixMarket(ctx, strings.NewReader(good), f, scratch, 4, 2, int64(len(good)), 128, l, sl)
	if e != nil || r.Archive.Entries != 5 {
		t.Fatal(r, e)
	}
	a, e := OpenSparseFloatArchive(f, r.Archive.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	want := map[uint64][]SparseFloatArchiveValue{0: {{1, 0}, {3, 0x3fa00000}}, 1: {{0, 1}}, 2: {{1, 0x80000000}}, 3: {{0, 0xc0200000}}}
	for row, v := range want {
		q, e := a.ReadRow(ctx, row, 10)
		if e != nil || len(q.Values) != len(v) {
			t.Fatal(q, e)
		}
		for i, x := range v {
			if q.Values[i] != x {
				t.Fatal(q, v)
			}
		}
	}
	var out bytes.Buffer
	if _, e = a.ExportSparseFloatMatrixMarket(ctx, &out, &r.Archive.SourceSHA, 1024); e != nil {
		t.Fatal(e)
	}
	f2 := newFile()
	q, e := ImportSparseFloatMatrixMarket(ctx, bytes.NewReader(out.Bytes()), f2, scratch, 4, 2, int64(out.Len()), 128, l, sl)
	if e != nil || q.Archive.SourceSHA != r.Archive.SourceSHA {
		t.Fatal(q, e)
	}
	for _, bad := range []string{head + "4 5 2\n1 1 1\n1 1 2\n", head + "4 5 2\n1 1 1\n", head + "4 5 1\n0 1 1\n", head + "4 5 1\n1 6 1\n", head + "4 5 1\n1 1 NaN\n", head + "4 5 1\n1 1 Inf\n", head + "4 5 1\n1 1 0x1p2\n", head + "4 5 1\n1 1 1e999\n", head + "4 5 1\n1 1 1\n2 2 2\n", head + "4 5 1\n1 1 1e\n", "%%MatrixMarket matrix coordinate real symmetric\n4 4 1\n1 2 1\n"} {
		if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(bad), newFile(), scratch, 4, 2, int64(len(bad)), 128, l, sl); e == nil {
			t.Fatal("admitted invalid input", bad)
		}
	}
	if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(good), newFile(), scratch, 4, 2, int64(len(good)-1), 128, l, sl); e == nil {
		t.Fatal("input budget")
	}
	if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(good), newFile(), scratch, 4, 2, int64(len(good)), 10, l, sl); e == nil {
		t.Fatal("line budget")
	}
	for _, z := range []string{head + "0 7 0\n", head + "4 0 0\n", head + "0 0 0\n"} {
		if q, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(z), newFile(), scratch, 4, 2, int64(len(z)), 128, l, sl); e != nil || q.Archive.Entries != 0 {
			t.Fatal(q, e)
		}
	}
	// Nonfinite exact source archive has no lossless decimal representation.
	f3 := newFile()
	at := 0
	z, e := BuildSparseFloatArchive(ctx, f3, SparseFloatArchiveSpec{Rows: 1, Dimensions: 1, Width: 8}, l, func() (SparseFloatArchiveRow, error) {
		if at != 0 {
			return SparseFloatArchiveRow{}, io.EOF
		}
		at++
		return SparseFloatArchiveRow{Row: 0, Values: []SparseFloatArchiveValue{{0, 0x7ff8000000000042}}}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	bad, e := OpenSparseFloatArchive(f3, z.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	out.Reset()
	if _, e = bad.ExportSparseFloatMatrixMarket(ctx, &out, &z.SourceSHA, 1024); e == nil || out.Len() != 0 {
		t.Fatal("nonfinite partial output")
	}
	out.Reset()
	if _, e = a.ExportSparseFloatMatrixMarket(ctx, &out, &r.Archive.SourceSHA, 0); e == nil || out.Len() != 0 {
		t.Fatal("output admission")
	}
	left, e := os.ReadDir(scratch)
	if e != nil || len(left) != 0 {
		t.Fatal("scratch cleanup", left, e)
	}
}
