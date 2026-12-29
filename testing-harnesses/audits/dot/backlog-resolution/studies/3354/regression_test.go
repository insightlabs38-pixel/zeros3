package main

import (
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
	"strings"
	"testing"
)

func TestBacklogMatrixMarketNative3354(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	type fixture struct {
		Name, File, SHA  string
		Rows, Dimensions uint64
		Declared         uint64 `json:"declared_entries"`
		Canonical        uint64 `json:"canonical_nonzero"`
		SourceSHA        string `json:"source_sha"`
	}
	var oracle struct{ Receipts []fixture }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3351/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	if len(oracle.Receipts) != 5 {
		t.Fatal("actual external producer count")
	}
	base := MatrixMarketSparseLimits{Archive: SparseCountLimits{MaxRows: 1 << 50, MaxDimensions: 1 << 50, MaxNonzero: 4 << 20, MaxGroups: 50000, MaxNormRows: 10000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 16 << 20, MaxDirectoryBytes: 8 << 20, MaxEncodedBytes: 128 << 20}, GroupSpan: 128, MaxEntries: 2 << 20, MaxExpanded: 4 << 20, MaxColumnRecords: 10000, MaxLineBytes: 4096, MaxMemoryRecords: 4096, MaxOpenRuns: 8, MaxSpoolBytes: 128 << 20}
	dest := "/workspace/scratch/59970b1bf780/zs-mm-export3354"
	must(os.MkdirAll(dest, 0700))
	for _, x := range oracle.Receipts {
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-mm3351", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA {
			t.Fatal("actual producer pin", x.Name)
		}
		gz, e := gzip.NewReader(bytes.NewReader(raw))
		must(e)
		spool := t.TempDir()
		f, e := os.CreateTemp(t.TempDir(), "native-count")
		must(e)
		l := base
		l.ExpectedSourceSHA256 = x.SourceSHA
		r, e := ImportMatrixMarketSparseCounts(ctx, f, gz, spool, l)
		must(e)
		must(gz.Close())
		if r.Archive.Spec.Rows != x.Rows || r.Archive.Spec.Dimensions != x.Dimensions || r.DeclaredEntries != x.Declared || r.Archive.Nonzero != x.Canonical || r.Archive.SourceSHA256 != x.SourceSHA || r.PeakSpoolBytes > l.MaxSpoolBytes || r.InitialRuns == 0 {
			t.Fatal("actual canonical source receipt", x.Name, r)
		}
		tmp, e := os.ReadDir(spool)
		must(e)
		if len(tmp) != 0 {
			t.Fatal("owned spool not cleaned", tmp)
		}
		a, e := OpenSparseCountArchive(f, r.Archive.EncodedBytes, l.Archive)
		must(e)
		var pin [32]byte
		v, e := hex.DecodeString(x.SourceSHA)
		must(e)
		copy(pin[:], v)
		must(a.Verify(ctx, &pin))
		var export bytes.Buffer
		must(a.WriteMatrixMarket(ctx, &export))
		if !strings.HasPrefix(export.String(), "%%MatrixMarket matrix coordinate integer general\n") {
			t.Fatal("canonical export type")
		}
		// Save only own generated external test fixture; independent SciPy
		// replay separately checks canonical exact counts and source identity.
		must(os.WriteFile(filepath.Join(dest, x.Name+".mtx"), export.Bytes(), 0600))
		must(f.Close())
		t.Logf("actual %s declared=%d expanded=%d canonical=%d initial-runs=%d merge-operations=%d peak-spool=%d archive=%d export=%d", x.Name, r.DeclaredEntries, r.ExpandedEntries, r.Archive.Nonzero, r.InitialRuns, r.MergeOperations, r.PeakSpoolBytes, r.Archive.EncodedBytes, export.Len())
	}
	controls := []string{"%%MatrixMarket matrix coordinate real general\n1 1 1\n1 1 1.0\n", "%%MatrixMarket matrix coordinate integer general\n1 1 1\n1 1 -2\n", "%%MatrixMarket matrix coordinate integer symmetric\n2 2 1\n1 2 1\n", "%%MatrixMarket matrix coordinate integer general\n1 1 2\n1 1 18446744073709551615\n1 1 1\n", "%%MatrixMarket matrix coordinate integer general\n1 1 1\n1 1 1\n1 1 2\n"}
	for _, bad := range controls {
		f, e := os.CreateTemp(t.TempDir(), "bad")
		must(e)
		spool := t.TempDir()
		if _, e = ImportMatrixMarketSparseCounts(ctx, f, strings.NewReader(bad), spool, base); e == nil {
			t.Fatal("bad source accepted", bad)
		}
		tmp, e := os.ReadDir(spool)
		must(e)
		if len(tmp) != 0 {
			t.Fatal("failed source spool cleanup")
		}
		must(f.Close())
	}
	tiny := "%%MatrixMarket matrix coordinate integer general\n2 1 2\n1 1 1\n2 1 2\n"
	for _, l := range []MatrixMarketSparseLimits{func() MatrixMarketSparseLimits { x := base; x.MaxColumnRecords = 1; return x }(), func() MatrixMarketSparseLimits { x := base; x.MaxMemoryRecords = 1; x.MaxSpoolBytes = 24; return x }(), func() MatrixMarketSparseLimits {
		x := base
		x.ExpectedSourceSHA256 = strings.Repeat("00", 32)
		return x
	}()} {
		f, e := os.CreateTemp(t.TempDir(), "budget")
		must(e)
		if _, e = ImportMatrixMarketSparseCounts(ctx, f, strings.NewReader(tiny), t.TempDir(), l); e == nil {
			t.Fatal("budget or expected digest ignored")
		}
		must(f.Close())
	}
	// Empty source still produces a complete verifiable archive, with exact
	// Matrix Market header and no invented zero records.
	f, e := os.CreateTemp(t.TempDir(), "empty")
	must(e)
	r, e := ImportMatrixMarketSparseCounts(ctx, f, strings.NewReader("%%MatrixMarket matrix coordinate pattern general\n0 5 0\n"), t.TempDir(), base)
	must(e)
	a, e := OpenSparseCountArchive(f, r.Archive.EncodedBytes, base.Archive)
	must(e)
	must(a.Verify(ctx, nil))
	must(a.WriteMatrixMarket(ctx, io.Discard))
	must(f.Close())
}
