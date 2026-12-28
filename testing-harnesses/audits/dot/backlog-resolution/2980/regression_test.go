package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogTileDBSchemaLabels2980(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle []struct {
		Name, WireSHA string
		Schema        struct {
			Labels []struct {
				Dim            uint32
				Name           string
				Relative       int
				URI, Attribute string
				Order, Type    uint8
				CellValNum     uint32 `json:"cell_val_num"`
				External       int
			}
		}
	}
	// producer JSON uses wire_sha
	var pin []struct {
		Name    string
		WireSHA string `json:"wire_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2979/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	must(json.Unmarshal(b, &pin))
	if len(oracle) != 1 || len(oracle[0].Schema.Labels) != 2 {
		t.Fatal("actual label oracle")
	}
	r := oracle[0]
	source := filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-label2978/__schema", r.Name)
	data, e := os.ReadFile(source)
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(data)) != pin[0].WireSHA {
		t.Fatal("schema source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("/label-schema", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt(data, 0)
	must(e)
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, "/label-schema", 1024)
	must(e)
	defer x.Close()
	got, e := x.InspectArraySchemaV22(1<<20, 1<<20, 1000, 1<<20)
	must(e)
	if len(got.Labels) != len(r.Schema.Labels) {
		t.Fatal("label count")
	}
	for i, v := range r.Schema.Labels {
		want := TileDBSchemaLabelInfo{v.Dim, v.Name, v.Relative == 1, v.URI, v.Attribute, v.Order, v.Type, v.CellValNum, v.External == 1}
		if got.Labels[i] != want {
			t.Fatal("label descriptor", got.Labels[i], want)
		}
	}
	if got.Source != x.Info() {
		t.Fatal("source identity")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
