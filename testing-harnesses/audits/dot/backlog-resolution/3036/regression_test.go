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

func TestBacklogNativeTileDBSparseColumnContracts3036(t *testing.T) {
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
		want                    bool
	}{{1, 1, 1, 1, true}, {0, 0, 0, 0, false}, {1, 0, 1, 1, false}, {2, 1, 1, 1, false}, {1, 2, 1, 1, false}} {
		if tileDBSparseCompressedPartExtent(c.a, c.z, c.remain, c.available) != c.want {
			t.Fatal("bounded positive decoded part", c)
		}
	}
}
