package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetVerifiedGeometry3156(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Root, File string
		WireSHA    string `json:"wire_sha"`
		Column     int
		Groups     []struct {
			Group         int
			Rows, NonNull int64
			ValueSHA      string `json:"value_sha"`
			LevelsSHA     string `json:"levels_sha"`
			Geo           *struct {
				Types                                          []uint32 `json:"geospatial_types"`
				XMin, XMax, YMin, YMax, ZMin, ZMax, MMin, MMax *float64
			}
		}
	}
	var rows []row
	p, e := os.ReadFile("/tmp/zs-resume/studies/3155/out/result.json")
	must(e)
	must(json.Unmarshal(p, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(base, file, want string) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", base, file))
		must(e)
		if want != "" && fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			t.Fatal("actual source identity")
		}
		h, e := w.OpenFile("/"+file, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for _, x := range rows {
		add(x.Root, x.File, x.WireSHA)
	}
	var controls struct {
		Sources []struct {
			File    string
			WireSHA string `json:"wire_sha"`
		}
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3118/out/result.json")
	must(e)
	must(json.Unmarshal(p, &controls))
	for _, x := range controls.Sources {
		if x.File == "native-geography.parquet" || x.File == "legacy-clustered.parquet" {
			add("zs-geoparquet3118", x.File, x.WireSHA)
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	lim := ParquetGeometryVerificationLimits{Metadata: ParquetGeoMetadataLimits{1 << 20, 100, 100, 10000, 10, 1000, 10000, 10000}, MaxWireRead: 64 << 20, MaxDecodedPageWork: 64 << 20, MaxWKBBytes: 32 << 20, MaxRows: 100000, MaxPages: 10000, MaxHeader: 1 << 20, MaxPageBytes: 4 << 20, MaxValueBytes: 1 << 20, MaxNodes: 100000, MaxCoords: 1000000, MaxRings: 100000}
	total, nonnull := 0, int64(0)
	for _, x := range rows {
		g, e := s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/"+x.File, x.Column, lim)
		must(e)
		if g.Root != root.Commitment() || g.Tree != root.Tree || g.Generation != root.Gen || g.Path != "/"+x.File || g.Column != x.Column || len(g.Groups) != len(x.Groups) || g.WireRead <= 0 || g.DecodedPageWork <= 0 {
			t.Fatal("actual verified source metadata", g)
		}
		for i, z := range g.Groups {
			q := x.Groups[i]
			if q.Geo == nil {
				t.Fatal("actual source expected stats")
			}
			var mask uint16
			var bounds [8]float64
			for j, p := range []*float64{q.Geo.XMin, q.Geo.XMax, q.Geo.YMin, q.Geo.YMax, q.Geo.ZMin, q.Geo.ZMax, q.Geo.MMin, q.Geo.MMax} {
				if p != nil {
					mask |= 1 << uint(j)
					bounds[j] = *p
				}
			}
			if z.Group != i || z.Rows != q.Rows || z.NonNull != q.NonNull || z.Nulls != q.Rows-q.NonNull || fmt.Sprintf("%x", z.ValuesSHA) != q.ValueSHA || fmt.Sprintf("%x", z.LevelsSHA) != q.LevelsSHA || z.BoundsMask != mask || z.Bounds != bounds || !slices.Equal(z.Types, q.Geo.Types) || !z.DeclaredPresent || !z.DeclaredBoundsExact || !z.DeclaredTypesExact {
				t.Fatal("actual independently verified geometry group", x.File, i, z, q)
			}
			total++
			nonnull += z.NonNull
		}
		// Explicit aggregate bounds: exact measured requested bytes/page-work and
		// WKB payload budgets may not be exceeded by a second verification.
		for _, bad := range []ParquetGeometryVerificationLimits{func() ParquetGeometryVerificationLimits { l := lim; l.MaxWireRead = g.WireRead - 1; return l }(), func() ParquetGeometryVerificationLimits {
			l := lim
			l.MaxDecodedPageWork = g.DecodedPageWork - 1
			return l
		}(), func() ParquetGeometryVerificationLimits { l := lim; l.MaxWKBBytes = g.WKBBytes - 1; return l }(), func() ParquetGeometryVerificationLimits { l := lim; l.MaxRows = g.Rows - 1; return l }(), func() ParquetGeometryVerificationLimits { l := lim; l.MaxCoords = 0; return l }()} {
			if _, e = s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/"+x.File, x.Column, bad); e == nil {
				t.Fatal("actual aggregate proof budget")
			}
		}
		t.Logf("actual geometry verifier %s rows=%d groups=%d logical requested bytes=%d page work=%d WKB=%d", x.File, g.Rows, len(g.Groups), g.WireRead, g.DecodedPageWork, g.WKBBytes)
	}
	for _, x := range []struct {
		file   string
		column int
	}{{"native-geography.parquet", 0}, {"legacy-clustered.parquet", 2}} {
		if _, e = s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/"+x.file, x.column, lim); e == nil {
			t.Fatal("unsupported geometry profile falsely verified")
		}
	}
	if total != 72 || nonnull != 16466 {
		t.Fatal("actual verified values count", total, nonnull)
	}
}
