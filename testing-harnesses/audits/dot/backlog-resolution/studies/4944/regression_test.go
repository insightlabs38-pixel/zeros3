package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSparseFloatMatrixMarketCompact4944(t *testing.T) {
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
	exports := os.Getenv("ZS4944_EXPORT")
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
		n, e := a.ExportCompactSparseFloatMatrixMarket(ctx, out, &expected, x.Expanded, x.WireBytes*4)
		out.Close()
		f.Close()
		if e != nil || n.Symmetry != x.Mode || n.StoredEntries != x.Stored {
			t.Fatal(x.Name, n, e)
		}
		t.Logf("%s stored=%d expanded=%d original=%d compact=%d", x.Name, x.Stored, x.Expanded, x.WireBytes, n.Bytes)
	}
}

func TestSparseFloatMatrixMarketCompactLimits4944(t *testing.T) {
	ctx := context.Background()
	l := SparseFloatArchiveLimits{MaxRows: 8, MaxDimensions: 8, MaxGroups: 4, MaxEntries: 12, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 448, MaxArchiveBytes: 65536}
	for _, q := range []struct {
		rows []SparseFloatArchiveRow
		mode string
	}{
		{[]SparseFloatArchiveRow{{0, []SparseFloatArchiveValue{{1, 0x80000000}}}, {1, []SparseFloatArchiveValue{{0, 0x80000000}}}}, "symmetric"},
		{[]SparseFloatArchiveRow{{0, []SparseFloatArchiveValue{{1, 0}}}, {1, []SparseFloatArchiveValue{{0, 0x80000000}}}}, "skew-symmetric"},
		{[]SparseFloatArchiveRow{{0, []SparseFloatArchiveValue{{0, 0}, {1, 0}}}, {1, []SparseFloatArchiveValue{{0, 0x80000000}}}}, "general"},
		{[]SparseFloatArchiveRow{{0, []SparseFloatArchiveValue{{1, 0}}}}, "general"},
		{[]SparseFloatArchiveRow{{0, []SparseFloatArchiveValue{{0, 0}}}}, "general"},
	} {
		f, e := os.CreateTemp(t.TempDir(), "bits")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		at := 0
		r, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: 2, Dimensions: 2, Width: 4}, l, func() (SparseFloatArchiveRow, error) {
			if at == len(q.rows) {
				return SparseFloatArchiveRow{}, io.EOF
			}
			v := q.rows[at]
			at++
			return v, nil
		})
		if e != nil {
			t.Fatal(e)
		}
		a, e := OpenSparseFloatArchive(f, r.Bytes, l)
		if e != nil {
			t.Fatal(e)
		}
		var out bytes.Buffer
		z, e := a.ExportCompactSparseFloatMatrixMarket(ctx, &out, &r.SourceSHA, 12, 1024)
		if e != nil || z.Symmetry != q.mode {
			t.Fatal(q.mode, z, e)
		}
		out.Reset()
		z, e = a.ExportCompactSparseFloatMatrixMarket(ctx, &out, &r.SourceSHA, 0, 1024)
		if e != nil || z.Symmetry != "general" {
			t.Fatal("budget fallback", z, e)
		}
		out.Reset()
		wrong := r.SourceSHA
		wrong[0] ^= 1
		if _, e = a.ExportCompactSparseFloatMatrixMarket(ctx, &out, &wrong, 12, 1024); e == nil || out.Len() != 0 {
			t.Fatal("source mismatch before output")
		}
	}
}
