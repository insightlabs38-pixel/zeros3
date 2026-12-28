package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeTileDBDenseFragment2993(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type tileRow struct {
		Attr         string
		Tile         []int64
		ByteRange    [2]int64 `json:"byte_range"`
		DecodedSHA   string   `json:"decoded_sha"`
		VisibleCells int64    `json:"visible_cells"`
	}
	var rows []struct {
		Fragment, Schema string
		Tiles            []tileRow
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2990/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	src := "/workspace/scratch/59970b1bf780/zs-tiledb-schema2965"
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		if rel == "." {
			return nil
		}
		dest := "/array/" + filepath.ToSlash(rel)
		if d.IsDir() {
			return w.MkdirAll(dest, 0755)
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		f, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		if len(b) > 0 {
			_, e = f.WriteAt(b, 0)
			if e != nil {
				return e
			}
		}
		return f.Close()
	}))
	root, e = w.Commit()
	must(e)
	must(w.Close())
	checked := 0
	for _, r := range rows {
		byAttr := map[string][]tileRow{}
		for _, v := range r.Tiles {
			byAttr[v.Attr] = append(byAttr[v.Attr], v)
		}
		for attr, tiles := range byAttr {
			x, e := s.FileTreeOpenTileDBDenseFragment(context.Background(), root.Tree, root.Gen, "/array", r.Fragment, attr, 1<<20, 1<<20, 1<<20)
			must(e)
			info := x.Info()
			if info.Schema != r.Schema || info.TileCount != int64(len(tiles)) || info.Root != root.Commitment() || info.Generation != root.Gen {
				t.Fatal("actual fragment geometry", info)
			}
			for i, v := range tiles {
				g, e := x.Tile(int64(i))
				must(e)
				if !reflect.DeepEqual(g.Coordinates, v.Tile) || g.Offset != v.ByteRange[0] || g.Offset+g.WireBytes != v.ByteRange[1] {
					t.Fatal("actual tile geometry", g, v)
				}
				cells := int64(1)
				for j := range g.VisibleMin {
					cells *= g.VisibleMax[j] - g.VisibleMin[j] + 1
				}
				if cells != v.VisibleCells {
					t.Fatal("visible tile", g, v)
				}
				b, e := x.ReadTile(int64(i), g.WireBytes, g.DecodedBytes)
				must(e)
				if int64(len(b)) != g.DecodedBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.DecodedSHA {
					t.Fatal("actual physical tile decoded SHA", r.Fragment, v.Tile)
				}
				if _, e = x.ReadTile(int64(i), g.WireBytes-1, g.DecodedBytes); e == nil {
					t.Fatal("wire budget")
				}
				checked++
			}
			t.Logf("%s attr=%s schema=%s exact tiles=%d physical bytes=%d", r.Fragment, attr, r.Schema, len(tiles), info.DataSize)
			must(x.Close())
			if _, e = x.ReadTile(0, 1<<20, 1<<20); e == nil {
				t.Fatal("closed")
			}
		}
	}
	if checked != 74 {
		t.Fatal(checked)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
