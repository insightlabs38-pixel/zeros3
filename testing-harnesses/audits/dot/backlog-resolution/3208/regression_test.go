package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeGeometrySemantic3208(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var xs []struct {
		File, Codec, Page string
		WireSHA           string `json:"wire_sha"`
		Groups            []struct {
			Group         int
			Rows, NonNull int64
			ValueSHA      string `json:"value_sha"`
			LevelsSHA     string `json:"levels_sha"`
			Geo           struct {
				Types                                          []uint32 `json:"geospatial_types"`
				XMin, XMax, YMin, YMax, ZMin, ZMax, MMin, MMax *float64
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3201/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(path string, b []byte) {
		h, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for _, x := range xs {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-geo-semantic3201", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual semantic source")
		}
		add("/"+x.File, b)
	}
	// Controlled local CRC mismatch on an otherwise unchanged actual source.
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-geo-semantic3201/zstd-v1.0.parquet")
	must(e)
	rd := bytes.NewReader(b)
	f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
	must(e)
	changed := false
	must(f.Pages(rd, &f.RowGroups[0].Chunks[0], func(p *repPQPage, _ []byte) error {
		if !changed {
			if !p.HasCRC {
				t.Fatal("actual page CRC absent")
			}
			b[p.PayloadOff()] ^= 1
			changed = true
		}
		return nil
	}))
	if !changed {
		t.Fatal("actual page")
	}
	add("/local-crc.parquet", b)
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	lim := ParquetGeometryVerificationLimits{Metadata: ParquetGeoMetadataLimits{1 << 20, 100, 100, 10000, 10, 1000, 10000, 10000}, MaxWireRead: 64 << 20, MaxDecodedPageWork: 64 << 20, MaxWKBBytes: 32 << 20, MaxRows: 100000, MaxPages: 10000, MaxHeader: 1 << 20, MaxPageBytes: 4 << 20, MaxValueBytes: 1 << 20, MaxNodes: 100000, MaxCoords: 1000000, MaxRings: 100000}
	groups := 0
	for _, x := range xs {
		g, e := s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/"+x.File, 0, lim)
		must(e)
		if g.Root != root.Commitment() || len(g.Groups) != len(x.Groups) {
			t.Fatal("actual proof source")
		}
		for i, z := range g.Groups {
			q := x.Groups[i]
			var mask uint16
			var bounds [8]float64
			for j, v := range []*float64{q.Geo.XMin, q.Geo.XMax, q.Geo.YMin, q.Geo.YMax, q.Geo.ZMin, q.Geo.ZMax, q.Geo.MMin, q.Geo.MMax} {
				if v != nil {
					mask |= 1 << j
					bounds[j] = *v
				}
			}
			if z.Group != i || z.Rows != q.Rows || z.NonNull != q.NonNull || fmt.Sprintf("%x", z.ValuesSHA) != q.ValueSHA || fmt.Sprintf("%x", z.LevelsSHA) != q.LevelsSHA || z.BoundsMask != mask || z.Bounds != bounds || !slices.Equal(z.Types, q.Geo.Types) || !z.DeclaredPresent || !z.DeclaredBoundsExact || !z.DeclaredTypesExact {
				t.Fatal("actual semantic group proof", x.File, i, z, q)
			}
			groups++
		}
		ix, e := s.FileTreeOpenVerifiedParquetGeometryIndex(ctx, root.Tree, root.Gen, "/"+x.File, 0, lim)
		must(e)
		q := ParquetPlanarBBox{-119, 35, -118, 36}
		plan, e := ix.Plan(q, 100)
		must(e)
		var want []int
		for i, z := range g.Groups {
			if z.NonNull != z.Empty && (z.UnknownXY != 0 || z.BoundsMask&15 != 15 || z.Bounds[0] <= q.MaxX && z.Bounds[1] >= q.MinX && z.Bounds[2] <= q.MaxY && z.Bounds[3] >= q.MinY) {
				want = append(want, i)
			}
		}
		var got []int
		for _, a := range plan.Candidates {
			got = append(got, a.Group)
		}
		if !slices.Equal(want, got) {
			t.Fatal("actual semantic plan")
		}
		bad := lim
		bad.MaxDecodedPageWork = g.DecodedPageWork - 1
		if _, e = s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/"+x.File, 0, bad); e == nil {
			t.Fatal("semantic budget")
		}
		t.Logf("actual %s verified groups=%d rows=%d native requested=%d decoded page work=%d", x.File, len(g.Groups), g.Rows, g.WireRead, g.DecodedPageWork)
	}
	if groups != 64 {
		t.Fatal("actual coverage", groups)
	}
	if _, e = s.FileTreeVerifyParquetGeometry(ctx, root.Tree, root.Gen, "/local-crc.parquet", 0, lim); e == nil {
		t.Fatal("owned CRC mismatch accepted")
	}
	var members []struct {
		Codec        string
		DecodedSHA   string `json:"decoded_sha"`
		DecodedBytes int64  `json:"decoded_bytes"`
		PayloadSHA   string `json:"payload_sha"`
		PayloadB64   string `json:"payload_b64"`
	}
	z, e := os.ReadFile("/tmp/zs-resume/studies/3207/out/result.json")
	must(e)
	must(json.Unmarshal(z, &members))
	for _, m := range members {
		p, e := base64.StdEncoding.DecodeString(m.PayloadB64)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(p)) != m.PayloadSHA {
			t.Fatal("actual multi-member source")
		}
		codec := repPQCodecGzip
		if m.Codec == "zstd" {
			codec = repPQCodecZstd
		}
		raw, e := parquetGeoSemanticDecode(codec, p, m.DecodedBytes, repPQLimits{}.norm())
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != m.DecodedSHA {
			t.Fatal("actual multi-member semantic bits")
		}
		if _, e = parquetGeoSemanticDecode(codec, p, m.DecodedBytes-1, repPQLimits{}.norm()); e == nil {
			t.Fatal("actual multi-member decoded budget")
		}
	}

}
