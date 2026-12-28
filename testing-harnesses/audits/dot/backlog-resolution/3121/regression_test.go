package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeGeoParquetFooter3121(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var receipt struct {
		Sources []struct {
			File              string
			WireSHA           string `json:"wire_sha"`
			Native, Spherical bool
			Groups            []struct {
				Rows         int64
				GeometryWire int64 `json:"geometry_wire"`
				Geo          *struct {
					Types                  []int32 `json:"geospatial_types"`
					XMin, XMax, YMin, YMax float64
				}
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3118/out/result.json")
	must(e)
	must(json.Unmarshal(p, &receipt))
	total := 0
	for _, x := range receipt.Sources {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-geoparquet3118", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual source identity")
		}
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		must(e)
		g, e := pqGeoInspect3121(f, 10, 1000, 10000, 10000)
		must(e)
		if !x.Native {
			if len(g.Columns) != 0 || len(g.Rows) != 0 {
				t.Fatal("legacy file must not imply native geospatial stats")
			}
			continue
		}
		ord := 2
		kind := int16(17)
		if x.Spherical {
			ord = 0
			kind = 18
		}
		if len(g.Columns) != 1 || g.Columns[ord].Kind != kind {
			t.Fatal("actual native logical type", x.File, g.Columns)
		}
		if x.Spherical {
			if len(g.Rows) != 0 {
				t.Fatal("actual geography stats absent")
			}
			t.Logf("actual geography CRS=%q algorithm=%d present=%t no stats", g.Columns[ord].CRS, g.Columns[ord].Algorithm, g.Columns[ord].HasAlgorithm)
			continue
		}
		if len(g.Rows) != len(x.Groups) {
			t.Fatal("actual geo group count")
		}
		for i, z := range g.Rows {
			want := x.Groups[i]
			if want.Geo == nil || z.Column != ord || z.Group != i || z.Stat.Mask != 15 || z.Stat.Bounds != ([8]float64{want.Geo.XMin, want.Geo.XMax, want.Geo.YMin, want.Geo.YMax, 0, 0, 0, 0}) || !reflect.DeepEqual(z.Stat.Types, want.Geo.Types) || f.RowGroups[i].NumRows != want.Rows || f.RowGroups[i].Chunks[ord].TotalComp != want.GeometryWire {
				t.Fatal("actual geo footer facts", x.File, i, z, want)
			}
			total++
		}
		if _, e = pqGeoInspect3121(f, 0, 1000, 10000, 10000); e == nil {
			t.Fatal("geo column budget")
		}
		if _, e = pqGeoInspect3121(f, 10, 0, 10000, 10000); e == nil {
			t.Fatal("geo stats budget")
		}
		if _, e = pqGeoInspect3121(f, 10, 1000, 0, 10000); e == nil {
			t.Fatal("geo type budget")
		}
	}
	if total != 64 {
		t.Fatal("actual native stats count", total)
	}
	t.Logf("actual native Parquet GEOMETRY rowgroup stats=%d, legacy/geography fallback exact", total)
}
