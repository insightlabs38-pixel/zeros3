package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTileDBSparseColumn3014(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type column struct {
		ByteRange [2]int64 `json:"byte_range"`
		SHA       string   `json:"decoded_sha"`
	}
	type row struct {
		Root, Fragment, Schema string
		Tiles                  []struct {
			Tile, Cells int
			Columns     map[string]column
		}
	}
	base := "/workspace/scratch/59970b1bf780/"
	cases := []struct {
		receipt, src string
		variable     bool
	}{{"2996", base + "zs-tiledb-history2918/sparse", false}, {"3002", base + "zs-tiledb-lifecycle2920/sparse", false}, {"3005", base + "zs-tiledb-deletecon3003", false}, {"3011", "", true}}
	var all [][]row
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(src, dest string) {
		b, e := os.ReadFile(src)
		must(e)
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
		f, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		if len(b) > 0 {
			_, e = f.WriteAt(b, 0)
			must(e)
		}
		must(f.Close())
	}
	for c, fixture := range cases {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + fixture.receipt + "/out/result.json")
		must(e)
		var rows []row
		must(json.Unmarshal(b, &rows))
		all = append(all, rows)
		for i, v := range rows {
			src := fixture.src
			if fixture.variable {
				src = v.Root
			}
			dest := fmt.Sprintf("/case%d_%d", c, i)
			put(filepath.Join(src, "__schema", v.Schema), dest+"/__schema/"+v.Schema)
			prefix := filepath.Join("__fragments", v.Fragment)
			put(filepath.Join(src, prefix, "__fragment_metadata.tdb"), dest+"/"+prefix+"/__fragment_metadata.tdb")
			for name := range v.Tiles[0].Columns {
				put(filepath.Join(src, prefix, name+".tdb"), dest+"/"+prefix+"/"+name+".tdb")
			}
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	checked := 0
	for c, rows := range all {
		for i, v := range rows {
			dest := fmt.Sprintf("/case%d_%d", c, i)
			for n := range v.Tiles[0].Columns {
				field, role := "", "data"
				switch n {
				case "a0":
					field = "v"
				case "d0":
					field = "x"
					if cases[c].variable {
						field, role = "station", "offsets"
					}
				case "d1":
					field = "y"
					if cases[c].variable {
						field = "row"
					}
				case "t":
					role = "timestamp"
				case "dt":
					role = "deletion-time"
				case "dci":
					role = "deletion-condition"
				case "a0_validity":
					field, role = "v", "validity"
				case "a1":
					field, role = "label", "offsets"
				case "a1_var":
					field, role = "label", "variable"
				case "d0_var":
					field, role = "station", "variable"
				default:
					t.Fatal(n)
				}
				x, e := s.FileTreeOpenTileDBSparseColumn(ctx, root.Tree, root.Gen, dest, v.Fragment, field, role, 1<<20, 1<<20, 1<<20)
				must(e)
				info := x.Info()
				if info.Root != root.Commitment() || info.Generation != root.Gen || info.Schema != v.Schema || info.TileCount != int64(len(v.Tiles)) {
					t.Fatal("source identity", info)
				}
				for j, r := range v.Tiles {
					q := r.Columns[n]
					g, e := x.Tile(int64(j))
					must(e)
					if g.Cells != int64(r.Cells) || g.Offset != q.ByteRange[0] || g.Offset+g.WireBytes != q.ByteRange[1] {
						t.Fatal("physical geometry", g, q)
					}
					b, e := x.ReadTile(int64(j), g.WireBytes, g.DecodedBytes)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
						t.Fatal("physical SHA", c, i, n, j)
					}
					if _, e = x.ReadTile(int64(j), g.WireBytes-1, g.DecodedBytes); e == nil {
						t.Fatal("wire budget")
					}
					if g.DecodedBytes > 0 {
						if _, e = x.ReadTile(int64(j), g.WireBytes, g.DecodedBytes-1); e == nil {
							t.Fatal("decode budget")
						}
					}
					checked++
				}
				must(x.Close())
				if _, e = x.ReadTile(0, 1<<20, 1<<20); e == nil {
					t.Fatal("closed view")
				}
			}
			if _, e = s.FileTreeOpenTileDBSparseColumn(ctx, root.Tree, root.Gen, dest, v.Fragment, "v", "data", 8, 1<<20, 1<<20); e == nil {
				t.Fatal("metadata budget")
			}
			if _, e = s.FileTreeOpenTileDBSparseColumn(ctx, root.Tree, root.Gen, dest, v.Fragment, "v", "data", 1<<20, 1, 1<<20); e == nil {
				t.Fatal("metadata decoded budget")
			}
		}
	}
	if checked != 453 {
		t.Fatal("expected scope", checked)
	}
	t.Logf("real sparse physical columns=%d across ordinary, timestamped, deleted, var and nullable forms", checked)
}

func TestBacklogNativeTileDBSparseColumnContracts3048(t *testing.T) {
	cases := []struct {
		schema TileDBArraySchemaInfo
		want   bool
	}{
		{TileDBArraySchemaInfo{Attributes: []TileDBSchemaAttribute{{Name: ""}, {Name: "v"}}, Dimensions: []TileDBSchemaDimension{{Name: "row"}}}, true},
		{TileDBArraySchemaInfo{Attributes: []TileDBSchemaAttribute{{Name: "v"}, {Name: "v"}}}, false},
		{TileDBArraySchemaInfo{Dimensions: []TileDBSchemaDimension{{Name: "row"}, {Name: "row"}}}, false},
		{TileDBArraySchemaInfo{Attributes: []TileDBSchemaAttribute{{Name: "row"}}, Dimensions: []TileDBSchemaDimension{{Name: "row"}}}, false},
	}
	for i, c := range cases {
		if tileDBSparseUniqueFields(c.schema) != c.want {
			t.Fatal("physical name identity", i)
		}
	}
	for _, c := range []struct {
		a, z, remain, available uint64
		filter                  uint8
		want                    bool
	}{{1, 1, 1, 1, 2, true}, {0, 9, 0, 9, 2, true}, {0, 9, 0, 9, 4, false}, {0, 0, 0, 0, 2, false}, {1, 0, 1, 1, 2, false}, {2, 1, 1, 1, 2, false}, {1, 2, 1, 1, 2, false}} {
		if tileDBSparseCompressedPartExtent(c.a, c.z, c.remain, c.available, c.filter) != c.want {
			t.Fatal("bounded positive decoded part", c)
		}
	}
}
func TestBacklogNativeTileDBSparseEmptyVar3048(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type col struct {
		ByteRange [2]int64 `json:"byte_range"`
		Bytes     int64    `json:"decoded_bytes"`
		SHA       string   `json:"decoded_sha"`
	}
	var cases []struct {
		Root, Fragment, Schema, Field string
		Rows                          []struct {
			Cells             int64
			Variable, Offsets col
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3051/out/result.json")
	must(e)
	must(json.Unmarshal(p, &cases))
	if len(cases) != 3 {
		t.Fatal("actual fields")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	x := cases[0]
	put := func(rel string) {
		b, e := os.ReadFile(filepath.Join(x.Root, rel))
		must(e)
		dest := "/array/" + rel
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
		h, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	put("__schema/" + x.Schema)
	prefix := "__fragments/" + x.Fragment + "/"
	put(prefix + "__fragment_metadata.tdb")
	for i := range cases {
		put(prefix + fmt.Sprintf("a%d.tdb", i))
		put(prefix + fmt.Sprintf("a%d_var.tdb", i))
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	count, zero := 0, 0
	ctx := context.Background()
	for _, x := range cases {
		for _, role := range []string{"offsets", "variable"} {
			v, e := s.FileTreeOpenTileDBSparseColumn(ctx, root.Tree, root.Gen, "/array", x.Fragment, x.Field, role, 1<<20, 1<<20, 1<<20)
			must(e)
			for i, r := range x.Rows {
				c := r.Variable
				if role == "offsets" {
					c = r.Offsets
				}
				g, e := v.Tile(int64(i))
				must(e)
				if g.Cells != r.Cells || g.Offset != c.ByteRange[0] || g.Offset+g.WireBytes != c.ByteRange[1] || g.DecodedBytes != c.Bytes {
					t.Fatal("empty physical extent", x.Field, role, g, c)
				}
				b, e := v.ReadTile(int64(i), g.WireBytes, g.DecodedBytes)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != c.SHA {
					t.Fatal("actual empty value bytes", x.Field, role, i)
				}
				if g.DecodedBytes == 0 {
					if len(b) != 0 {
						t.Fatal("zero output")
					}
					zero++
				}
				count++
			}
			must(v.Close())
		}
	}

	if count != 18 || zero != 6 {
		t.Fatal("actual empty scope", count, zero)
	}
	t.Logf("actual additional empty variable columns=%d decoded-zero tiles=%d (raw, Zstd and GZIP)", count, zero)
}
func TestBacklogNativeTileDBPhysicalFilterPipeline3061(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var cases []struct {
		Root, Fragment, Schema string
		Fields                 []struct {
			Name, File string
			Filters    []struct {
				Type    uint8
				Options string
			}
			Tiles []struct {
				ByteRange [2]int64 `json:"byte_range"`
				Bytes     int64    `json:"decoded_bytes"`
				Cells     int64
				SHA       string
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3061/out/oracle.json")
	must(e)
	must(json.Unmarshal(p, &cases))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for i, x := range cases {
		dir := fmt.Sprintf("/case%d", i)
		put := func(rel string) {
			b, e := os.ReadFile(filepath.Join(x.Root, rel))
			must(e)
			dest := dir + "/" + rel
			must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
			h, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(b, 0)
			must(e)
			must(h.Close())
		}
		put("__schema/" + x.Schema)
		prefix := "__fragments/" + x.Fragment + "/"
		put(prefix + "__fragment_metadata.tdb")
		for _, f := range x.Fields {
			put(prefix + f.File)
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	total := 0
	for i, x := range cases {
		dir := fmt.Sprintf("/case%d", i)
		for _, f := range x.Fields {
			v, e := s.FileTreeOpenTileDBSparseColumn(ctx, root.Tree, root.Gen, dir, x.Fragment, f.Name, "data", 4<<20, 4<<20, 1<<20)
			must(e)
			info := v.Info()
			if info.Root != root.Commitment() || info.Schema != x.Schema || len(info.Filters) != len(f.Filters) {
				t.Fatal("filter/source identity", f.Name, info)
			}
			for j, a := range info.Filters {
				if a.Kind != f.Filters[j].Type || fmt.Sprintf("%x", a.Options) != f.Filters[j].Options {
					t.Fatal("actual schema pipeline", f.Name, a)
				}
				if len(a.Options) > 0 {
					a.Options[0] ^= 255
					if fmt.Sprintf("%x", v.Info().Filters[j].Options) != f.Filters[j].Options {
						t.Fatal("detached filter options")
					}
				}
			}
			for j, a := range f.Tiles {
				g, e := v.Tile(int64(j))
				must(e)
				if g.Cells != a.Cells || g.DecodedBytes != a.Bytes || g.Offset != a.ByteRange[0] || g.Offset+g.WireBytes != a.ByteRange[1] {
					t.Fatal("actual physical geometry", f.Name, g, a)
				}
				b, e := v.ReadTile(int64(j), g.WireBytes, g.DecodedBytes)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != a.SHA {
					t.Fatal("actual typed filtered bytes", f.Name, j)
				}
				if len(f.Filters) == 2 && f.Filters[1].Type == 2 {
					if _, e = v.ReadTileWithWork(int64(j), g.WireBytes, g.DecodedBytes, 0); e == nil {
						t.Fatal("intermediate resource budget")
					}
				}
				total++
			}
			must(v.Close())
		}
	}
	if total != 94 {
		t.Fatal("actual additional source scope", total)
	}
	if _, e := tileDBPhysicalFilterPipeline(TileDBSchemaPipeline{Filters: []TileDBSchemaFilter{{Kind: 8}, {Kind: 9}}}, 2, 7, "data"); e == nil {
		t.Fatal("unsupported pipeline order")
	}
	t.Logf("actual additional typed physical filters=%d tiles across real producer source families", total)
}
