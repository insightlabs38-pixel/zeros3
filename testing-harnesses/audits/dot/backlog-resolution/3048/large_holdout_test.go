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

func TestBacklogNativeTileDBSparseColumnLarge3017(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Root, Fragment, Schema string
		Tiles                  []struct {
			Cells   int64
			Columns map[string]struct {
				ByteRange [2]int64 `json:"byte_range"`
				SHA       string   `json:"decoded_sha"`
				Decoded   int64    `json:"decoded_bytes"`
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3017/out/result.json")
	must(e)
	must(json.Unmarshal(p, &rows))
	if len(rows) != 1 || len(rows[0].Tiles) != 24 {
		t.Fatal("holdout geometry")
	}
	row := rows[0]
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(rel string) {
		p, e := os.ReadFile(filepath.Join(row.Root, rel))
		must(e)
		dest := "/array/" + filepath.ToSlash(rel)
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
		h, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(p, 0)
		must(e)
		must(h.Close())
	}
	put("__schema/" + row.Schema)
	pre := "__fragments/" + row.Fragment + "/"
	put(pre + "__fragment_metadata.tdb")
	fields := map[string][2]string{"a0": {"v", "data"}, "a0_validity": {"v", "validity"}, "a1": {"label", "offsets"}, "a1_var": {"label", "variable"}, "d0": {"station", "offsets"}, "d0_var": {"station", "variable"}, "d1": {"row", "data"}}
	for name := range fields {
		put(pre + name + ".tdb")
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	var total, labels int64
	multi := 0
	for name, fr := range fields {
		x, e := s.FileTreeOpenTileDBSparseColumn(context.Background(), root.Tree, root.Gen, "/array", row.Fragment, fr[0], fr[1], 1<<20, 1<<20, 1<<20)
		must(e)
		for i, tile := range row.Tiles {
			a := tile.Columns[name]
			g, e := x.Tile(int64(i))
			must(e)
			if g.Cells != tile.Cells || g.Offset != a.ByteRange[0] || g.Offset+g.WireBytes != a.ByteRange[1] || g.DecodedBytes != a.Decoded {
				t.Fatal("actual geometry", i, name, g)
			}
			raw, e := x.ReadTile(int64(i), g.WireBytes, g.DecodedBytes)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != a.SHA {
				t.Fatal("actual decoded bytes", i, name)
			}
			total += g.DecodedBytes
			if name == "a1_var" {
				labels += g.DecodedBytes
				if g.DecodedBytes > 65536 {
					multi++
				}
			}
		}
		must(x.Close())
	}
	if labels != 1542285 || multi != 16 {
		t.Fatal("multichunk holdout", labels, multi)
	}
	t.Logf("large external sparse holdout tiles=24 columns=168 label bytes=%d two-chunk tiles=%d total decoded=%d", labels, multi, total)
}
