package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeFileTreeGeoParquet3124(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var a struct {
		Sources []struct {
			File, Root string
			WireSHA    string `json:"wire_sha"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3118/out/result.json")
	must(e)
	must(json.Unmarshal(p, &a))
	for i := range a.Sources {
		a.Sources[i].Root = "zs-geoparquet3118"
	}
	var dim struct {
		File, Root string
		WireSHA    string `json:"wire_sha"`
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3122/out/result.json")
	must(e)
	must(json.Unmarshal(p, &dim))
	dim.Root = "zs-geodim3122"
	a.Sources = append(a.Sources, dim)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	raw := map[string][]byte{}
	for _, x := range a.Sources {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", x.Root, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual Parquet source")
		}
		raw[x.File] = b
		h, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	l := ParquetGeoMetadataLimits{1 << 20, 100, 100, 10000, 10, 1000, 10000, 10000}
	total := 0
	for _, x := range a.Sources {
		b := raw[x.File]
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		must(e)
		ref, e := pqGeoInspect3121(f, 10, 1000, 10000, 10000)
		must(e)
		g, e := s.FileTreeReadParquetGeoMetadata(context.Background(), root.Tree, root.Gen, "/"+x.File, l)
		must(e)
		if g.Root != root.Commitment() || g.Generation != root.Gen || g.Tree != root.Tree || g.Path != "/"+x.File || g.FileBytes != int64(len(b)) || g.FooterBytes != int64(f.FooterLen) || g.FooterSHA != sha256.Sum256(f.Raw) || g.Rows != f.NumRows || len(g.Columns) != len(ref.Columns) || len(g.RowGroups) != len(ref.Rows) {
			t.Fatal("actual pinned geo metadata identity", x.File, g)
		}
		for _, c := range g.Columns {
			d := ref.Columns[c.Column]
			kind := "GEOMETRY"
			if d.Kind == 18 {
				kind = "GEOGRAPHY"
			}
			if c.Kind != kind || c.CRS != d.CRS || c.HasCRS != d.HasCRS || c.HasAlgorithm != d.HasAlgorithm || c.Algorithm != d.Algorithm || !reflect.DeepEqual(c.Path, f.Columns[c.Column].Path) {
				t.Fatal("declared geo type")
			}
		}
		for i, z := range g.RowGroups {
			q := ref.Rows[i]
			chunk := f.RowGroups[q.Group].Chunks[q.Column]
			if z.Group != q.Group || z.Column != q.Column || z.Start != chunk.Start || z.Bytes != chunk.TotalComp || z.Rows != f.RowGroups[q.Group].NumRows || z.BoundsMask != q.Stat.Mask || z.Bounds != q.Stat.Bounds || !reflect.DeepEqual(z.Types, q.Stat.Types) {
				t.Fatal("declared geo stats")
			}
			total++
		}
		small := l
		small.MaxFooter = g.FooterBytes - 1
		if _, e = s.FileTreeReadParquetGeoMetadata(context.Background(), root.Tree, root.Gen, "/"+x.File, small); e == nil {
			t.Fatal("footer byte bound")
		}
		if len(g.Columns) > 0 {
			small = l
			small.MaxGeoColumns = 0
			if _, e = s.FileTreeReadParquetGeoMetadata(context.Background(), root.Tree, root.Gen, "/"+x.File, small); e == nil {
				t.Fatal("geo column bound")
			}
		}
		if len(g.RowGroups) > 0 {
			small = l
			small.MaxGeoStats = 0
			if _, e = s.FileTreeReadParquetGeoMetadata(context.Background(), root.Tree, root.Gen, "/"+x.File, small); e == nil {
				t.Fatal("geo stats bound")
			}
		}
	}
	if total != 72 {
		t.Fatal("actual complete geo stats", total)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = s.FileTreeReadParquetGeoMetadata(ctx, root.Tree, root.Gen, "/"+a.Sources[0].File, l); e == nil {
		t.Fatal("cancelled")
	}
	t.Logf("actual native pinned Parquet geospatial rowgroups=%d, exact footer/source", total)
}
