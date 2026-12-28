package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeTileDBSparseBounds2999(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle []struct {
		Fragment, Schema string
		Fanout           uint32
		Levels           [][][4]int32
		Queries          []struct {
			Rect               [4]int32
			Candidates, Actual []int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2998/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	src := "/workspace/scratch/59970b1bf780/zs-tiledb-history2918/sparse"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	write := func(rel string) {
		b, e := os.ReadFile(filepath.Join(src, rel))
		must(e)
		dest := "/array/" + filepath.ToSlash(rel)
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
		f, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
	}
	seen := map[string]bool{}
	for _, v := range oracle {
		if !seen[v.Schema] {
			write("__schema/" + v.Schema)
			seen[v.Schema] = true
		}
		write("__fragments/" + v.Fragment + "/__fragment_metadata.tdb")
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	for _, v := range oracle {
		x, e := s.InspectTileDBSparseBounds(context.Background(), root.Tree, root.Gen, "/array", v.Fragment, 1<<20, 1<<20, 1000, 1<<20)
		must(e)
		if x.Schema != v.Schema || x.Fanout != v.Fanout || x.Root != root.Commitment() || x.Generation != root.Gen {
			t.Fatal("source", x)
		}
		levels := x.Levels()
		if len(levels) != len(v.Levels) {
			t.Fatal("level count")
		}
		for i, level := range levels {
			for j, box := range level {
				want := v.Levels[i][j]
				if !reflect.DeepEqual(box, []TileDBInt32Range{{want[0], want[1]}, {want[2], want[3]}}) {
					t.Fatal("actual MBR")
				}
			}
		}
		for _, q := range v.Queries {
			r := []TileDBInt32Range{{q.Rect[0], q.Rect[1]}, {q.Rect[2], q.Rect[3]}}
			got, e := x.Candidates(r)
			must(e)
			if fmt.Sprint(got) != fmt.Sprint(q.Candidates) {
				t.Fatal("actual candidate indices", got, q)
			}
			t.Logf("%s query=%v candidate=%d/%d actual=%d", v.Fragment, q.Rect, len(got), x.TileCount, len(q.Actual))
		}
		if _, e = s.InspectTileDBSparseBounds(context.Background(), root.Tree, root.Gen, "/array", v.Fragment, 1<<20, 1<<20, 0, 1<<20); e == nil {
			t.Fatal("box budget")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
