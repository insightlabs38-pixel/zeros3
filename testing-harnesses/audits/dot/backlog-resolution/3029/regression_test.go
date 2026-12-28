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

func TestBacklogNativeTileDBSparseTypedBounds3029(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Root, Fragment, Schema string
		Fanout                 uint32
		Levels                 [][][]any
		Queries                []struct {
			Rect               []any
			Candidates, Actual []int
		}
	}
	var rows []row
	for _, n := range []int{3015, 3019} {
		p, e := os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/out/result.json", n))
		must(e)
		var a []row
		must(json.Unmarshal(p, &a))
		rows = append(rows, a...)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for i, a := range rows {
		for _, rel := range []string{"__schema/" + a.Schema, "__fragments/" + a.Fragment + "/__fragment_metadata.tdb"} {
			p, e := os.ReadFile(filepath.Join(a.Root, rel))
			must(e)
			dest := fmt.Sprintf("/case%d/%s", i, rel)
			must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
			h, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(p, 0)
			must(e)
			must(h.Close())
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	convert := func(a []any) []TileDBSparseTypedRange {
		return []TileDBSparseTypedRange{{Type: 11, MinASCII: a[0].(string), MaxASCII: a[1].(string)}, {Type: 0, MinInt32: int32(a[2].(float64)), MaxInt32: int32(a[3].(float64))}}
	}
	total := 0
	for i, a := range rows {
		dest := fmt.Sprintf("/case%d", i)
		x, e := s.InspectTileDBSparseTypedBounds(ctx, root.Tree, root.Gen, dest, a.Fragment, 1<<20, 1<<20, 1000, 1<<20, 1<<20)
		must(e)
		if x.Root != root.Commitment() || x.Generation != root.Gen || x.Schema != a.Schema || x.Fanout != a.Fanout {
			t.Fatal("source identity", x)
		}
		var want [][][]TileDBSparseTypedRange
		for _, l := range a.Levels {
			var level [][]TileDBSparseTypedRange
			for _, b := range l {
				level = append(level, convert(b))
			}
			want = append(want, level)
		}
		if !reflect.DeepEqual(x.Levels(), want) {
			t.Fatal("actual physical bounds", i)
		}
		clone := x.Levels()
		clone[0][0][0].MinASCII = "different"
		if !reflect.DeepEqual(x.Levels(), want) {
			t.Fatal("detached view")
		}
		for _, q := range a.Queries {
			got, e := x.Candidates(convert(q.Rect))
			must(e)
			if len(got) != len(q.Candidates) {
				t.Fatal("candidate count", got, q)
			}
			for j, k := range got {
				if k != q.Candidates[j] {
					t.Fatal("exact candidates", got, q)
				}
			}
			for _, k := range q.Actual {
				found := false
				for _, z := range got {
					if k == z {
						found = true
					}
				}
				if !found {
					t.Fatal("missing actual coordinate tile")
				}
			}
			total++
		}
		bad := convert(a.Queries[0].Rect)
		bad[0].Type = 0
		if _, e = x.Candidates(bad); e == nil {
			t.Fatal("typed query mismatch")
		}
		bad = convert(a.Queries[0].Rect)
		bad[0].MinASCII = "\xff"
		if _, e = x.Candidates(bad); e == nil {
			t.Fatal("ASCII type bound")
		}
		if _, e = s.InspectTileDBSparseTypedBounds(ctx, root.Tree, root.Gen, dest, a.Fragment, 1<<20, 1<<20, 1000, 1<<20, 0); e == nil {
			t.Fatal("retained bound budget")
		}
		if _, e = s.InspectTileDBSparseTypedBounds(ctx, root.Tree, root.Gen, dest, a.Fragment, 1<<20, 1<<20, 0, 1<<20, 1<<20); e == nil {
			t.Fatal("box budget")
		}
		t.Logf("actual mixed bounds case=%d levels=%d leaves=%d", i, len(a.Levels), len(a.Levels[len(a.Levels)-1]))
	}
	if total != 21 {
		t.Fatal(total)
	}
}
