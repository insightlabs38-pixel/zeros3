package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestBacklogNativeTileDBGroup2963(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name     *string
		RawURI   string `json:"raw_uri"`
		Relative bool
		Kind     string
	}
	var oracle []struct {
		Array   string
		Results []struct {
			TS   uint64
			Rows []row
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2961/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, v := range oracle {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		must(w.MkdirAll("/group/__group", 0755))
		source := filepath.Join("/workspace/scratch/59970b1bf780", v.Array)
		marker, e := w.OpenFile("/group/__tiledb_group.tdb", os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		must(marker.Close())
		entries, e := os.ReadDir(filepath.Join(source, "__group"))
		must(e)
		for _, f := range entries {
			b, e := os.ReadFile(filepath.Join(source, "__group", f.Name()))
			must(e)
			wr, e := w.OpenFile("/group/__group/"+f.Name(), os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = wr.WriteAt(b, 0)
			must(e)
			must(wr.Close())
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		for _, r := range v.Results {
			got, e := s.InspectTileDBGroup(context.Background(), root.Tree, root.Gen, "/group", r.TS, 1<<20, 1<<20, 1000, 1<<20)
			must(e)
			var want []TileDBGroupMemberInfo
			for _, row := range r.Rows {
				kind := uint8(2)
				if row.Kind == "Group" {
					kind = 1
				}
				name := ""
				if row.Name != nil {
					name = *row.Name
				}
				want = append(want, TileDBGroupMemberInfo{name, row.Name != nil, row.RawURI, row.Relative, kind})
			}
			key := func(v TileDBGroupMemberInfo) string {
				if v.HasName {
					return v.Name
				}
				return v.RawURI
			}
			sort.Slice(want, func(i, j int) bool { return key(want[i]) < key(want[j]) })
			if !got.Complete || got.Root != root.Commitment() || got.Generation != root.Gen || !reflect.DeepEqual(got.Members, want) {
				t.Fatal("actual group", v.Array, r.TS, got, want)
			}
			if len(want) > 0 {
				if _, e = s.InspectTileDBGroup(context.Background(), root.Tree, root.Gen, "/group", r.TS, 0, 1<<20, 1000, 1<<20); e == nil {
					t.Fatal("wire budget")
				}
			}
			t.Logf("%s as-of=%d members=%d files=%d", v.Array, r.TS, len(want), len(got.Files))
		}
		// Unclassified metadata on the new immutable root must not silently
		// establish full membership; old generation remains exact.
		last := v.Results[len(v.Results)-1].TS
		old, e := s.InspectTileDBGroup(context.Background(), root.Tree, root.Gen, "/group", last, 1<<20, 1<<20, 1000, 1<<20)
		must(e)
		next, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		f, e := next.OpenFile("/group/__group/unknown", os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		must(f.Close())
		fresh, e := next.Commit()
		must(e)
		must(next.Close())
		current, e := s.InspectTileDBGroup(context.Background(), root.Tree, fresh.Gen, "/group", last, 1<<20, 1<<20, 1000, 1<<20)
		must(e)
		if current.Complete || len(current.Opaque) != 1 {
			t.Fatal("unknown group file")
		}
		again, e := s.InspectTileDBGroup(context.Background(), root.Tree, root.Gen, "/group", last, 1<<20, 1<<20, 1000, 1<<20)
		must(e)
		if !reflect.DeepEqual(old, again) {
			t.Fatal("old membership changed")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
