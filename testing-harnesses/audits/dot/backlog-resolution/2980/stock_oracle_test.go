package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogTileDBGeneric2935(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest struct {
		Tiles []struct {
			Path, SHA     string
			Logical, Wire int64
			ChunkCount    int `json:"chunk_count"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, v := range manifest.Tiles {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path))
		must(e)
		must(w.MkdirAll("/"+filepath.ToSlash(filepath.Dir(v.Path)), 0755))
		f, e := w.OpenFile("/"+v.Path, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, v := range manifest.Tiles {
		f, e := r.Open("/" + v.Path)
		must(e)
		x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, f.Info.Path, 1<<20)
		must(e)
		if x.Info().DecodedSize != v.Logical || x.ChunkCount() != v.ChunkCount {
			t.Fatal("geometry", v, x.Info().DecodedSize, x.ChunkCount())
		}
		all := make([]byte, int(x.Info().DecodedSize))
		n, e := x.ReadDecodedAt(all, 0, v.Wire, x.Info().DecodedSize)
		must(e)
		if n != len(all) || fmt.Sprintf("%x", sha256.Sum256(all)) != v.SHA {
			t.Fatal("full SHA", v)
		}
		for _, off := range []int64{0, x.Info().DecodedSize / 2, max(0, x.Info().DecodedSize-17), min(65530, x.Info().DecodedSize-1)} {
			p := make([]byte, min(int64(29), x.Info().DecodedSize-off))
			n, e := x.ReadDecodedAt(p, off, v.Wire, 2*65536)
			must(e)
			if n != len(p) || !bytes.Equal(p, all[off:off+int64(n)]) {
				t.Fatal("selected", off)
			}
		}
		if _, e = x.ReadDecodedAt(make([]byte, 1), 0, v.Wire, 0); e == nil {
			t.Fatal("missing caller budget")
		}
		if _, e = x.ReadDecodedAt(make([]byte, 1), 0, 0, x.Info().DecodedSize); e == nil {
			t.Fatal("missing input budget")
		}
		if x.Info().Generation != root.Gen || x.Info().Root != root.Commitment() || x.Info().Tree != root.Tree {
			t.Fatal("source binding")
		}
		if _, e = s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, f.Info.Path, 1); e == nil {
			t.Fatal("missing index budget")
		}
		if v.ChunkCount > 1 {
			replacement := manifest.Tiles[len(manifest.Tiles)-1]
			data, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", replacement.Path))
			must(e)
			next, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			edit, e := next.OpenFile(f.Info.Path, os.O_WRONLY|os.O_TRUNC, 0600)
			must(e)
			_, e = edit.WriteAt(data, 0)
			must(e)
			must(edit.Close())
			changed, e := next.Commit()
			must(e)
			must(next.Close())
			newer, e := s.FileTreeOpenTileDBGeneric(root.Tree, changed.Gen, f.Info.Path, 1<<20)
			must(e)
			if newer.Info().DecodedSize != replacement.Logical || newer.Info().Root == x.Info().Root {
				t.Fatal("new snapshot identity")
			}
			b := make([]byte, 17)
			n, e := x.ReadDecodedAt(b, 0, v.Wire, x.Info().DecodedSize)
			must(e)
			if n != 17 || !bytes.Equal(b, all[:17]) {
				t.Fatal("old pinned tile changed")
			}
			must(newer.Close())
		}
		must(x.Close())
		if _, e = x.ReadDecodedAt(make([]byte, 1), 0, v.Wire, x.Info().DecodedSize); e == nil {
			t.Fatal("closed tile")
		}
		t.Logf("%s persisted=%d decoded=%d chunks=%d", v.Path, v.Wire, v.Logical, x.ChunkCount())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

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

func TestBacklogNativeTileDBVariableCurrent2987(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name    string
		WireSHA string `json:"wire_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2986/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	if len(rows) != 1 {
		t.Fatal("source")
	}
	data, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-schema-varcurrent2985/__schema", rows[0].Name))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(data)) != rows[0].WireSHA {
		t.Fatal("source SHA")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("/schema", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt(data, 0)
	must(e)
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, "/schema", 1024)
	must(e)
	defer x.Close()
	a, e := x.InspectArraySchemaV22(1<<20, 1<<20, 1000, 1<<20)
	must(e)
	r := a.CurrentDomain.Ranges
	if a.CurrentDomain.Empty || len(r) != 2 || r[0].StartSize != 4 || string(r[0].Raw) != "alfazulu" || r[1].StartSize != 0 || !bytes.Equal(r[1].Raw, []byte{20, 0, 0, 0, 250, 0, 0, 0}) {
		t.Fatal("actual variable rectangle", a.CurrentDomain)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
