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
