package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSparseFloatMatrixMarketSymmetry4943(t *testing.T) {
	var inputs []struct {
		Name, File, WireSHA, Mode, SourceSHA string
		Width, Stored, Expanded, Rows, Dim   uint64
		WireBytes                            int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4942/out/source.json")
	if e != nil || json.Unmarshal(b, &inputs) != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 1000000, MaxDimensions: 1000000, MaxGroups: 10000, MaxEntries: 2000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 2 << 20, MaxArchiveBytes: 64 << 20}
	exports := os.Getenv("ZS4943_EXPORT")
	if exports == "" {
		exports = t.TempDir()
	}
	if e = os.MkdirAll(exports, 0755); e != nil {
		t.Fatal(e)
	}
	for _, x := range inputs {
		var expected [32]byte
		p, e := hex.DecodeString(x.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(expected[:], p)
		sl := SparseFloatSpoolLimits{RunEntries: 4096, FanIn: 8, MaxRuns: 256, MaxRowEntries: x.Dim, MaxSpoolBytes: 48 * int64(x.Expanded)}
		scratch := t.TempDir()
		in, e := os.Open(filepath.Join(os.Getenv("ZS4942_ROOT"), x.File))
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.CreateTemp(t.TempDir(), "sym")
		if e != nil {
			t.Fatal(e)
		}
		r, e := ImportSparseFloatMatrixMarket(ctx, in, f, scratch, x.Width, 64, x.WireBytes, 1024, l, sl)
		in.Close()
		if e != nil || r.Archive.SourceSHA != expected || r.Archive.Entries != x.Expanded || r.StoredEntries != x.Stored || r.Symmetry != x.Mode || hex.EncodeToString(r.InputSHA[:]) != x.WireSHA {
			t.Fatal(x.Name, r, e)
		}
		a, e := OpenSparseFloatArchive(f, r.Archive.Bytes, l)
		if e != nil || a.Verify(ctx, &expected) != nil {
			t.Fatal(x.Name, e)
		}
		out, e := os.Create(filepath.Join(exports, x.File))
		if e != nil {
			t.Fatal(e)
		}
		n, e := a.ExportSparseFloatMatrixMarket(ctx, out, &expected, x.WireBytes*4)
		out.Close()
		f.Close()
		if e != nil {
			t.Fatal(x.Name, e)
		}
		t.Logf("%s stored=%d expanded=%d original=%d canonical general=%d", x.Name, x.Stored, x.Expanded, x.WireBytes, n)
	}
}
func TestSparseFloatMatrixMarketSymmetryLimits4943(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 10, MaxDimensions: 10, MaxGroups: 4, MaxEntries: 10, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 448, MaxArchiveBytes: 65536}
	sl := SparseFloatSpoolLimits{RunEntries: 1, FanIn: 2, MaxRuns: 10, MaxRowEntries: 10, MaxSpoolBytes: 480}
	scratch := t.TempDir()
	newFile := func() *os.File {
		f, e := os.CreateTemp(t.TempDir(), "test")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	sym := "%%MatrixMarket matrix coordinate real symmetric\n"
	skew := "%%MatrixMarket matrix coordinate real skew-symmetric\n"
	// Diagonal-only input should fit exact expanded entry and run admission
	// despite a pessimistic twice-stored count exceeding it.
	g := sym + "3 3 3\n1 1 1\n2 2 0\n3 3 -0\n"
	lim := l
	lim.MaxEntries = 3
	sp := sl
	sp.MaxRuns = 3
	f := newFile()
	r, e := ImportSparseFloatMatrixMarket(ctx, strings.NewReader(g), f, scratch, 4, 2, int64(len(g)), 128, lim, sp)
	if e != nil || r.StoredEntries != 3 || r.Archive.Entries != 3 {
		t.Fatal(r, e)
	}
	g = skew + "3 3 2\n2 1 -0\n3 1 2.5\n"
	f = newFile()
	r, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(g), f, scratch, 4, 2, int64(len(g)), 128, l, sl)
	if e != nil || r.Archive.Entries != 4 {
		t.Fatal(r, e)
	}
	a, e := OpenSparseFloatArchive(f, r.Archive.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	want := map[uint64][]SparseFloatArchiveValue{0: {{1, 0}, {2, 0xc0200000}}, 1: {{0, 0x80000000}}, 2: {{0, 0x40200000}}}
	for row, v := range want {
		p, e := a.ReadRow(ctx, row, 10)
		if e != nil || len(p.Values) != len(v) {
			t.Fatal(p, e)
		}
		for i, z := range v {
			if p.Values[i] != z {
				t.Fatal(p, v)
			}
		}
	}
	var out bytes.Buffer
	if _, e = a.ExportSparseFloatMatrixMarket(ctx, &out, &r.Archive.SourceSHA, 1024); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{sym + "3 4 1\n1 1 1\n", sym + "3 3 1\n1 2 1\n", skew + "3 3 1\n2 2 0\n", sym + "3 3 2\n2 1 1\n2 1 2\n", skew + "3 3 1\n1 2 1\n"} {
		if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(bad), newFile(), scratch, 4, 2, int64(len(bad)), 128, l, sl); e == nil {
			t.Fatal("admitted invalid triangular source", bad)
		}
	}
	lim = l
	lim.MaxEntries = 3
	if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(g), newFile(), scratch, 4, 2, int64(len(g)), 128, lim, sl); e == nil {
		t.Fatal("expanded entry budget")
	}
	sp = sl
	sp.MaxRuns = 3
	if _, e = ImportSparseFloatMatrixMarket(ctx, strings.NewReader(g), newFile(), scratch, 4, 2, int64(len(g)), 128, l, sp); e == nil {
		t.Fatal("expanded run budget")
	}
}
