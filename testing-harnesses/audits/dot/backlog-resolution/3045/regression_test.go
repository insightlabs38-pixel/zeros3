package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTileDBPhysicalStats3045(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var cases []struct {
		Root, Fragment, Schema, Field string
		Type                          uint8
		Nullable, Variable            bool
		Rows                          []struct {
			Cells, Nulls  uint64
			Bounds        bool
			Min, Max, Sum string
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3046/out/result.json")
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
		for _, rel := range []string{"__schema/" + x.Schema, "__fragments/" + x.Fragment + "/__fragment_metadata.tdb"} {
			b, e := os.ReadFile(filepath.Join(x.Root, rel))
			must(e)
			dest := fmt.Sprintf("/case%d/%s", i, rel)
			must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
			h, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(b, 0)
			must(e)
			must(h.Close())
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	total := 0
	verify := func(i int, gen uint64) {
		x := cases[i]
		dir := fmt.Sprintf("/case%d", i)
		r, e := s.InspectTileDBPhysicalSparseAttributeStats(ctx, root.Tree, gen, dir, x.Fragment, x.Field, 1<<20, 1<<20, 100, 1<<20)
		must(e)
		if r.Generation != gen || r.Root != root.Commitment() || r.Schema != x.Schema || r.Type != x.Type || r.Nullable != x.Nullable || r.Variable != x.Variable || len(r.Tiles) != len(x.Rows) {
			t.Fatal("actual source stats identity", i, r)
		}
		for j, a := range r.Tiles {
			v := x.Rows[j]
			if a.Cells != v.Cells || a.Nulls != v.Nulls || a.BoundsPresent != v.Bounds || fmt.Sprintf("%x", a.MinRaw) != v.Min || fmt.Sprintf("%x", a.MaxRaw) != v.Max || fmt.Sprintf("%x", a.SumRaw) != v.Sum {
				t.Fatal("actual producer stats", i, j, a, v)
			}
			total++
		}
		if _, e = s.InspectTileDBPhysicalSparseAttributeStats(ctx, root.Tree, gen, dir, x.Fragment, x.Field, 1<<20, 1<<20, 0, 1<<20); e == nil {
			t.Fatal("row budget")
		}
		if _, e = s.InspectTileDBPhysicalSparseAttributeStats(ctx, root.Tree, gen, dir, x.Fragment, x.Field, 8, 1<<20, 100, 1<<20); e == nil {
			t.Fatal("wire budget")
		}
		if _, e = s.InspectTileDBPhysicalSparseAttributeStats(ctx, root.Tree, gen, dir, x.Fragment, x.Field, 1<<20, 1, 100, 1<<20); e == nil {
			t.Fatal("decoded budget")
		}
	}
	for i := range cases {
		verify(i, root.Gen)
	}
	if total != 21 {
		t.Fatal("actual stats coverage", total)
	}
	next, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	must(next.Remove("/case0/__schema/" + cases[0].Schema))
	fresh, e := next.Commit()
	must(e)
	must(next.Close())
	if _, e = s.InspectTileDBPhysicalSparseAttributeStats(ctx, root.Tree, fresh.Gen, "/case0", cases[0].Fragment, cases[0].Field, 1<<20, 1<<20, 100, 1<<20); e == nil {
		t.Fatal("missing associated schema")
	}
	verify(0, root.Gen)
	t.Logf("actual producer attribute tile stats=%d, exact source, all-null and nonfinite IEEE bytes and source generation", total-1)
}
