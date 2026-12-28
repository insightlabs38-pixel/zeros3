package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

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
