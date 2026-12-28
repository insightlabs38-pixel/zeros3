package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeParquetGeometryValues3131(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type stats struct {
		Types                                          []uint32 `json:"geospatial_types"`
		XMin, XMax, YMin, YMax, ZMin, ZMax, MMin, MMax *float64
	}
	type group struct {
		Rows int64
		Geo  *stats
	}
	type source struct {
		File              string
		WireSHA           string `json:"wire_sha"`
		GeometrySHA       string `json:"geometry_sha"`
		Native, Spherical bool
		Groups            []group
		root              string
	}
	var r struct{ Sources []source }
	p, e := os.ReadFile("/tmp/zs-resume/studies/3118/out/result.json")
	must(e)
	must(json.Unmarshal(p, &r))
	var cases []source
	for _, x := range r.Sources {
		if x.Native && !x.Spherical {
			x.root = "zs-geoparquet3118"
			cases = append(cases, x)
		}
	}
	var dim source
	p, e = os.ReadFile("/tmp/zs-resume/studies/3122/out/result.json")
	must(e)
	must(json.Unmarshal(p, &dim))
	dim.root = "zs-geodim3122"
	p, e = os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dim.root, "geometry.wkbframes"))
	must(e)
	h := sha256.New()
	for len(p) > 0 {
		if len(p) < 8 {
			t.Fatal("frame")
		}
		k := int32(binary.LittleEndian.Uint32(p[4:]))
		h.Write(p[4:8])
		p = p[8:]
		if k >= 0 {
			if int(k) > len(p) {
				t.Fatal("frame extent")
			}
			h.Write(p[:k])
			p = p[k:]
		}
	}
	dim.GeometrySHA = fmt.Sprintf("%x", h.Sum(nil))
	cases = append(cases, dim)
	total, values := 0, 0
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", x.root, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual source identity")
		}
		rd := bytes.NewReader(b)
		f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
		must(e)
		ord := 2
		if x.root == "zs-geodim3122" {
			ord = 0
		}
		if f.Columns[ord].Phys != repPQTByteArr || f.Columns[ord].MaxDef != 1 || f.Columns[ord].MaxRep != 0 {
			t.Fatal("actual flat optional WKB column")
		}
		h := sha256.New()
		for gi, rg := range f.RowGroups {
			c := &rg.Chunks[ord]
			a := repPQNewAnalyzer(rd, f, repPQLimits{})
			var vals [][]byte
			var levels []byte
			lv := func(rec []byte, items int) error {
				u, n := binary.Uvarint(rec)
				if n != len(rec) || int(u>>4) != items || u&15 > 1 || items > int(rg.NumRows)-len(levels) {
					return fmt.Errorf("actual level run")
				}
				for j := 0; j < items; j++ {
					levels = append(levels, byte(u&15))
				}
				return nil
			}
			opaque, e := a.Content(c, func(rec []byte) error {
				if len(rec) < 4 || uint64(binary.LittleEndian.Uint32(rec)) != uint64(len(rec)-4) {
					return fmt.Errorf("canonical WKB record")
				}
				vals = append(vals, bytes.Clone(rec[4:]))
				return nil
			}, lv)
			must(e)
			if opaque {
				t.Fatal("actual WKB page opaque", x.File, gi)
			}
			must(a.FinishColumn(ord, lv))
			if int64(len(levels)) != rg.NumRows {
				t.Fatal("actual row count")
			}
			var all geoWKBBox3131
			types := map[uint32]bool{}
			vi := 0
			for _, d := range levels {
				if d == 0 {
					h.Write([]byte{255, 255, 255, 255})
					continue
				}
				if vi >= len(vals) {
					t.Fatal("actual WKB value count")
				}
				v := vals[vi]
				vi++
				h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(v))))
				h.Write(v)
				kind, q, e := geoWKBEnvelope3131(v, 100000)
				must(e)
				types[kind] = true
				for j := 0; j < 4; j++ {
					if q.Mask&(1<<uint(j)) != 0 {
						must(all.add(j, q.Lo[j]))
						must(all.add(j, q.Hi[j]))
					}
				}
				values++
			}
			if vi != len(vals) {
				t.Fatal("extra WKB records")
			}
			w := x.Groups[gi].Geo
			if w == nil {
				t.Fatal("actual expected geo stats")
			}
			if len(types) != len(w.Types) {
				t.Fatal("actual type set", gi)
			}
			for _, k := range w.Types {
				if !types[k] {
					t.Fatal("actual type code")
				}
			}
			for j, lo := range []*float64{w.XMin, w.YMin, w.ZMin, w.MMin} {
				hi := []*float64{w.XMax, w.YMax, w.ZMax, w.MMax}[j]
				if lo == nil || hi == nil {
					if all.Mask&(1<<uint(j)) != 0 {
						t.Fatal("unexpected coordinate bound")
					}
				} else if all.Mask&(1<<uint(j)) == 0 || all.Lo[j] != *lo || all.Hi[j] != *hi {
					t.Fatal("actual coordinate bounds", x.File, gi, j)
				}
			}
			total++
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != x.GeometrySHA {
			t.Fatal("actual full WKB row sequence SHA", x.File)
		}
	}
	if total != 72 {
		t.Fatal("actual group count", total)
	}
	t.Logf("actual native complete WKB original row-sequence and geometry bounds groups=%d nonnull values=%d", total, values)
}
