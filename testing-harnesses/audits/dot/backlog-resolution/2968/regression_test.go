package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogTileDBFragmentSchema2968(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle struct {
		Fragments []struct {
			Fragment, Schema, SHA string
			FileBytes             int64 `json:"file_bytes"`
			FooterBytes           int64 `json:"footer_bytes"`
			NameBytes             int64 `json:"name_bytes"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2966/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	var fixtures map[string]struct{ SHA256, Base64 string }
	b, e = os.ReadFile("/tmp/zs-resume/studies/2967/fixture.json")
	must(e)
	must(json.Unmarshal(b, &fixtures))
	source := "/workspace/scratch/59970b1bf780/zs-tiledb-schema2965"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for p, x := range fixtures {
		b, e := os.ReadFile(filepath.Join(source, p))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
			t.Fatal("source fixture SHA")
		}
		dest := "/array/" + p
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(dest)), 0755))
		f, e := w.OpenFile(dest, os.O_CREATE|os.O_WRONLY, 0600)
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
	for _, v := range oracle.Fragments {
		x, e := r.InspectTileDBFragmentSchema(context.Background(), "/array", v.Fragment, 128)
		must(e)
		if x.SchemaName != v.Schema || x.MetadataSize != v.FileBytes || x.FooterSize != v.FooterBytes || x.PrefixReadBytes != 20+v.NameBytes || x.Root != root.Commitment() || x.Generation != root.Gen {
			t.Fatal("actual schema dependency", v, x)
		}
		f, e := r.Open(x.SchemaPath)
		must(e)
		b := make([]byte, x.SchemaSize)
		_, e = f.ReadAt(b, 0)
		must(e)
		want, e := hex.DecodeString(fixtures["__schema/"+v.Schema].SHA256)
		must(e)
		got := sha256.Sum256(b)
		if !reflect.DeepEqual(got[:], want) {
			t.Fatal("exact schema file SHA")
		}
		if _, e = r.InspectTileDBFragmentSchema(context.Background(), "/array", v.Fragment, v.NameBytes-1); e == nil {
			t.Fatal("name budget")
		}
		t.Logf("%s schema=%s metadata=%d footer=%d prefix=%d", v.Fragment, x.SchemaName, x.MetadataSize, x.FooterSize, x.PrefixReadBytes)
	}
	old := oracle.Fragments[0]
	next, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	must(next.Remove("/array/__schema/" + old.Schema))
	fresh, e := next.Commit()
	must(e)
	must(next.Close())
	nr, e := s.FileTreeOpenReader(root.Tree, fresh.Gen)
	must(e)
	if _, e = nr.InspectTileDBFragmentSchema(context.Background(), "/array", old.Fragment, 128); e == nil {
		t.Fatal("missing schema dependency")
	}
	got, e := r.InspectTileDBFragmentSchema(context.Background(), "/array", old.Fragment, 128)
	must(e)
	if got.SchemaName != old.Schema {
		t.Fatal("old snapshot changed")
	}
	must(nr.Close())
	must(r.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
