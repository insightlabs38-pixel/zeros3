package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBacklogNativeTileDBAsOf2952(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type oracle struct {
		Array string
		TS    uint64
		Files []string
	}
	var expected []oracle
	for _, p := range []string{"/tmp/zs-resume/studies/2948/out/result.json", "/tmp/zs-resume/studies/2951/out/result.json"} {
		b, e := os.ReadFile(p)
		must(e)
		var rows []oracle
		must(json.Unmarshal(b, &rows))
		expected = append(expected, rows...)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	grouped := map[string][]oracle{}
	for _, v := range expected {
		grouped[v.Array] = append(grouped[v.Array], v)
	}
	for name, rows := range grouped {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		must(w.MkdirAll("/data/__meta", 0755))
		source := filepath.Join("/workspace/scratch/59970b1bf780", name, "__meta")
		files, e := os.ReadDir(source)
		must(e)
		for _, d := range files {
			if d.IsDir() {
				continue
			}
			b, e := os.ReadFile(filepath.Join(source, d.Name()))
			must(e)
			f, e := w.OpenFile("/data/__meta/"+d.Name(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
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
		for _, v := range rows {
			x, e := r.InspectTileDBMetadataAsOf(context.Background(), "/data", v.TS, 1<<20)
			must(e)
			got := make([]string, 0, len(x.Files))
			for _, f := range x.Files {
				got = append(got, f.Name)
			}
			if !x.CompleteSelection || x.Root != root.Commitment() || x.Generation != root.Gen || strings.Join(got, ",") != strings.Join(v.Files, ",") {
				t.Fatal("actual producer oracle", v, x)
			}
			t.Logf("%s as-of=%d files=%d suppressed=%d", name, v.TS, len(got), len(x.Suppressed))
		}
		before, e := r.InspectTileDBMetadataAsOf(context.Background(), "/data", rows[len(rows)-1].TS, 1<<20)
		must(e)
		next, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		f, e := next.OpenFile("/data/__meta/new-unknown", os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		must(f.Close())
		fresh, e := next.Commit()
		must(e)
		must(next.Close())
		nr, e := s.FileTreeOpenReader(root.Tree, fresh.Gen)
		must(e)
		changed, e := nr.InspectTileDBMetadataAsOf(context.Background(), "/data", rows[len(rows)-1].TS, 1<<20)
		must(e)
		if changed.CompleteSelection || len(changed.Opaque) != 1 {
			t.Fatal("unknown file", changed)
		}
		old, e := r.InspectTileDBMetadataAsOf(context.Background(), "/data", rows[len(rows)-1].TS, 1<<20)
		must(e)
		if !reflect.DeepEqual(old, before) {
			t.Fatal("old native snapshot changed")
		}
		must(nr.Close())
		must(r.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
