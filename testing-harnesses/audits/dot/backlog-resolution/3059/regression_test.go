package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeTileDBFragmentAggregate3059(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var cases []struct {
		Root, Fragment string
		Fields         []struct {
			Field         int
			Min, Max, Sum string
			Nulls         uint64
		}
		Conditions []string
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3053/out/result.json")
	must(e)
	must(json.Unmarshal(p, &cases))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var schemas []string
	for i, x := range cases {
		base := filepath.Join("/workspace/scratch/59970b1bf780", x.Root)
		rel := "__fragments/" + x.Fragment + "/__fragment_metadata.tdb"
		b, e := os.ReadFile(filepath.Join(base, rel))
		must(e)
		fs := int(binary.LittleEndian.Uint64(b[len(b)-8:]))
		off := len(b) - 8 - fs
		n := int(binary.LittleEndian.Uint64(b[off+4:]))
		schema := string(b[off+12 : off+12+n])
		schemas = append(schemas, schema)
		for _, rel := range []string{rel, "__schema/" + schema} {
			b, e := os.ReadFile(filepath.Join(base, rel))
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
	cells := []uint64{1300, 1025, 12001, 16425}
	roles := [][]string{{"attribute", "attribute", "legacy-coordinates", "dimension", "dimension"}, {"attribute", "attribute", "attribute", "legacy-coordinates", "dimension"}, {"attribute", "attribute", "attribute", "attribute", "attribute", "attribute", "attribute", "attribute", "legacy-coordinates", "dimension"}, {"attribute", "legacy-coordinates", "dimension", "dimension", "timestamp", "deletion-time", "deletion-condition"}}
	names := [][]string{{"v", "label", "", "station", "row"}, {"v", "label", "float", "", "row"}, {"raw32", "byte32", "bit32", "raw64", "byte64", "bit64", "sha_zstd", "zstd_sha", "", "row"}, {"v", "", "x", "y", "", "", ""}}
	total := 0
	for i, x := range cases {
		dir := fmt.Sprintf("/case%d", i)
		a, e := s.InspectTileDBPhysicalFragmentAggregate(ctx, root.Tree, root.Gen, dir, x.Fragment, 1<<20, 1<<20, 100, 100, 1<<20)
		must(e)
		if a.Generation != root.Gen || a.Root != root.Commitment() || a.Schema != schemas[i] || a.PhysicalCells != cells[i] || len(a.Fields) != len(x.Fields) || a.Timestamped != (i == 3) || a.Deleted != (i == 3) {
			t.Fatal("source identity", i, a)
		}
		if len(a.ProcessedConditions) != len(x.Conditions) {
			t.Fatal("condition count")
		}
		for j, k := range a.ProcessedConditions {
			if k != x.Conditions[j] {
				t.Fatal("opaque condition identity")
			}
		}
		for j, r := range a.Fields {
			v := x.Fields[j]
			if r.Role != roles[i][j] || r.Name != names[i][j] || fmt.Sprintf("%x", r.MinRaw) != v.Min || fmt.Sprintf("%x", r.MaxRaw) != v.Max || fmt.Sprintf("%x", r.SumRaw) != v.Sum || r.Nulls != v.Nulls {
				t.Fatal("actual aggregate record", i, j, r, v)
			}
			total++
		}
		if _, e = s.InspectTileDBPhysicalFragmentAggregate(ctx, root.Tree, root.Gen, dir, x.Fragment, 1<<20, 1<<20, 0, 100, 1<<20); e == nil {
			t.Fatal("field budget")
		}
		if _, e = s.InspectTileDBPhysicalFragmentAggregate(ctx, root.Tree, root.Gen, dir, x.Fragment, 8, 1<<20, 100, 100, 1<<20); e == nil {
			t.Fatal("wire budget")
		}
		if _, e = s.InspectTileDBPhysicalFragmentAggregate(ctx, root.Tree, root.Gen, dir, x.Fragment, 1<<20, 1, 100, 100, 1<<20); e == nil {
			t.Fatal("decode budget")
		}
		if i == 3 {
			if _, e = s.InspectTileDBPhysicalFragmentAggregate(ctx, root.Tree, root.Gen, dir, x.Fragment, 1<<20, 1<<20, 100, 0, 1<<20); e == nil {
				t.Fatal("condition budget")
			}
			if !reflect.DeepEqual(a.ProcessedConditions, x.Conditions) {
				t.Fatal("processed exact")
			}
		}
	}
	if total != 27 {
		t.Fatal(total)
	}
	t.Logf("actual physical fragment summaries=%d opaque condition source markers=1", total)
}
