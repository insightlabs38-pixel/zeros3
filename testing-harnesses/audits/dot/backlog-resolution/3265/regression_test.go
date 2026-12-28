package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogIncumbentParquetGeoMetadata3265(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(root, "zs-pq-incumbent-geo3265")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		dir, file, sha string
		groups         [][]int
	}{
		{"zs-geo-metadata3261", "split-v1.1.0.parquet", "1a3d74f0eb01eaa4a9ebcf14c36895d28eba58d5b97abb79283f806f60287218", [][]int{{}, {0}, {1}, {1, 2}, {0, 1, 2, 3, 4}}},
		{"zs-geo-metadata3261", "split-v2.0.0.parquet", "1d6f0d994a1a9ef90582789f3ba993f02e3dd3220ed7a3ed6fed9887dd90c964", [][]int{{}, {0}, {1}, {1, 2}, {0, 1, 2, 3, 4}}},
	}
	for _, c := range cases {
		b, e := os.ReadFile(filepath.Join(root, c.dir, c.file))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != c.sha {
			t.Fatal("actual input pin")
		}
		for i, sel := range c.groups {
			rs, n, e := pqProject(int64(len(b)), func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
					return nil, fmt.Errorf("range")
				}
				return append([]byte(nil), b[off:off+n]...), nil
			}, nil, sel)
			if e != nil {
				t.Fatal(c.file, sel, e)
			}
			var v []byte
			for _, r := range rs {
				if r.Source == nil {
					v = append(v, r.Data...)
					continue
				}
				if *r.Source != 0 || r.Length == nil {
					t.Fatal("source range")
				}
				v = append(v, b[r.Offset:r.Offset+*r.Length]...)
			}
			if int64(len(v)) != n {
				t.Fatal("project output length")
			}
			m, e := pqReadMeta(n, func(off, n int64) ([]byte, error) { return append([]byte(nil), v[off:off+n]...), nil }, 0)
			if e != nil {
				t.Fatal(e)
			}
			var geo, arrow []byte
			kvs, ok := m.meta.list(5)
			if !ok {
				t.Fatal("native metadata")
			}
			for _, k := range kvs {
				key, _ := tcGet[[]byte](k, 1)
				val, _ := tcGet[[]byte](k, 2)
				switch string(key) {
				case "geo":
					geo = val
				case "ARROW:schema":
					arrow = val
				}
			}
			var parsed struct {
				Columns map[string]struct {
					Types []string  `json:"geometry_types"`
					BBox  []float64 `json:"bbox"`
				}
			}
			if e = json.Unmarshal(geo, &parsed); e != nil {
				t.Fatal(e)
			}
			types := parsed.Columns["geometry"].Types
			box := parsed.Columns["geometry"].BBox
			if len(sel) == 5 {
				if len(types) != 2 || len(box) != 4 {
					t.Fatal("full source promise changed")
				}
			} else if len(box) != 0 {
				t.Fatal("stale projected bbox")
			}
			if len(sel) < 5 {
				if c.file == "split-v1.1.0.parquet" && len(types) != 0 {
					t.Fatal("unproven legacy types", types)
				}
				if c.file == "split-v2.0.0.parquet" {
					want := ""
					switch i {
					case 1:
						want = "MultiPolygon"
					case 2, 3:
						want = "Polygon"
					}
					if want == "" && len(types) != 0 || want != "" && (len(types) != 1 || types[0] != want) {
						t.Fatal("native producer type union", sel, types)
					}
				}
			}
			aa, e := pqArrowSubsetGeo(arrow, geo, geo)
			if e != nil || !bytes.Equal(aa, arrow) {
				t.Fatal("embedded geometry metadata not coherent", e)
			}
			if _, e = pqArrowSubsetGeo(arrow, []byte("{}"), []byte("{}")); e == nil {
				t.Fatal("inconsistent embedded metadata accepted")
			}

			p := filepath.Join(out, fmt.Sprintf("%s-%d.parquet", c.file, i))
			if e = os.WriteFile(p, v, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("incumbent actual %s selection=%v bytes=%d SHA=%x", c.file, sel, n, sha256.Sum256(v))
		}
	}
}
