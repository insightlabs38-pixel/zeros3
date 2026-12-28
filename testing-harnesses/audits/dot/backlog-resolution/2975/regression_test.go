package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogTileDBNativeSchema2975(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type oracleRow struct {
		Array, Name  string
		DecodedSHA   string `json:"decoded_sha"`
		WireSHA      string `json:"wire_sha"`
		Schema       map[string]any
		Enumerations []map[string]any
	}
	var rows []oracleRow
	for _, p := range []string{"/tmp/zs-resume/studies/2970/out/result.json", "/tmp/zs-resume/studies/2973/out/result.json"} {
		b, e := os.ReadFile(p)
		must(e)
		var a []oracleRow
		must(json.Unmarshal(b, &a))
		rows = append(rows, a...)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	write := func(p string, b []byte) {
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(p)), 0755))
		f, e := w.OpenFile(p, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
	}
	for i, v := range rows {
		source := "/workspace/scratch/59970b1bf780/zs-tiledb-schema2965"
		if v.Array != "" {
			source = filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-schemahold2971", v.Array)
		}
		b, e := os.ReadFile(filepath.Join(source, "__schema", v.Name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != v.WireSHA {
			t.Fatal("schema wire source")
		}
		write(fmt.Sprintf("/array%d/schema", i), b)
		for j, x := range v.Enumerations {
			b, e := os.ReadFile(filepath.Join(source, "__schema/__enumerations", x["path"].(string)))
			must(e)
			write(fmt.Sprintf("/array%d/enum%d", i, j), b)
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	boolean := func(x bool) int {
		if x {
			return 1
		}
		return 0
	}
	pipeline := func(p TileDBSchemaPipeline) map[string]any {
		a := make([]map[string]any, 0, len(p.Filters))
		for _, f := range p.Filters {
			a = append(a, map[string]any{"type": f.Kind, "options": hex.EncodeToString(f.Options)})
		}
		return map[string]any{"cap": p.MaxChunkSize, "filters": a}
	}
	for i, v := range rows {
		x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, fmt.Sprintf("/array%d/schema", i), 1<<20)
		must(e)
		got, e := x.InspectArraySchemaV22(1<<20, 1<<20, 1000, 1<<20)
		must(e)
		if got.Source != x.Info() {
			t.Fatal("source")
		}
		data := make([]byte, x.Info().DecodedSize)
		n, e := x.ReadDecodedAt(data, 0, 1<<20, 1<<20)
		must(e)
		if n != len(data) || fmt.Sprintf("%x", sha256.Sum256(data)) != v.DecodedSHA {
			t.Fatal("schema decoded source")
		}
		dims := make([]map[string]any, 0, len(got.Dimensions))
		for _, d := range got.Dimensions {
			var extent any
			if !d.NullTileExtent {
				extent = hex.EncodeToString(d.TileExtent)
			}
			dims = append(dims, map[string]any{"name": d.Name, "type": d.Type, "cell_val_num": d.CellValNum, "filters": pipeline(d.Filters), "domain": hex.EncodeToString(d.Domain), "tile_extent": extent})
		}
		attrs := make([]map[string]any, 0, len(got.Attributes))
		for _, d := range got.Attributes {
			attrs = append(attrs, map[string]any{"name": d.Name, "type": d.Type, "cell_val_num": d.CellValNum, "filters": pipeline(d.Filters), "fill": hex.EncodeToString(d.Fill), "nullable": boolean(d.Nullable), "validity": d.Validity, "order": d.Order, "enumeration": d.Enumeration})
		}
		ranges := make([]map[string]any, 0, len(got.CurrentDomain.Ranges))
		for _, r := range got.CurrentDomain.Ranges {
			ranges = append(ranges, map[string]any{"raw": hex.EncodeToString(r.Raw), "start": r.StartSize})
		}
		schema := map[string]any{"version": got.Version, "dups": boolean(got.AllowsDuplicates), "array_type": got.ArrayType, "tile_order": got.TileOrder, "cell_order": got.CellOrder, "capacity": got.Capacity, "coords": pipeline(got.Coords), "offsets": pipeline(got.Offsets), "validity": pipeline(got.Validity), "dimensions": dims, "attributes": attrs, "labels": 0, "enumerations": got.Enumerations, "current_domain": map[string]any{"version": got.CurrentDomain.Version, "empty": boolean(got.CurrentDomain.Empty), "ranges": ranges}}
		if _, ok := v.Schema["enumerations"].(float64); ok {
			v.Schema["enumerations"] = map[string]string{}
		}
		cd := v.Schema["current_domain"].(map[string]any)
		if _, ok := cd["ranges"]; !ok {
			cd["ranges"] = []any{}
		}
		a, e := json.Marshal(schema)
		must(e)
		b, e := json.Marshal(v.Schema)
		must(e)
		if string(a) != string(b) {
			t.Fatalf("schema oracle %s\n%s\n%s", v.Name, a, b)
		}
		if _, e = x.InspectArraySchemaV22(1<<20, 1<<20, 0, 1<<20); e == nil {
			t.Fatal("row budget")
		}
		must(x.Close())
		for j, want := range v.Enumerations {
			x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, fmt.Sprintf("/array%d/enum%d", i, j), 1<<20)
			must(e)
			g, e := x.InspectEnumerationV0(1<<20, 1<<20, 1000, 1<<20)
			must(e)
			actual := map[string]any{"version": g.Version, "name": g.Name, "path": g.Path, "type": g.Type, "cell_val_num": g.CellValNum, "ordered": boolean(g.Ordered), "values": hex.EncodeToString(g.Values), "offsets": g.Offsets}
			a, e := json.Marshal(actual)
			must(e)
			b, e := json.Marshal(want)
			must(e)
			if string(a) != string(b) {
				t.Fatalf("enum oracle\n%s\n%s", a, b)
			}
			must(x.Close())
		}
		t.Logf("actual %s %s dims=%d attrs=%d enums=%d current-domain-empty=%v", v.Array, v.Name, len(got.Dimensions), len(got.Attributes), len(got.Enumerations), got.CurrentDomain.Empty)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
