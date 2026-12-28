package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogTileDBPhysicalSelection2946(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		File          string
		SelectedCount int    `json:"selected_count"`
		CanonicalSHA  string `json:"canonical_sha"`
		Physical      struct {
			Wire, Logical             int64
			Chunks, Rows, IndexChunks int
			IndexDecoded              int64 `json:"index_decoded"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2941/out/oracle.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, v := range manifest {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File))
		must(e)
		f, e := w.OpenFile("/"+v.File, os.O_CREATE|os.O_WRONLY, 0600)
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
	for _, v := range manifest {
		f, e := r.Open("/" + v.File)
		must(e)

		x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, f.Info.Path, 1<<20)
		must(e)
		h, e := x.InspectPhysicalMetadata(10000, 1<<20, v.Physical.Wire, v.Physical.Logical)
		must(e)
		if len(h.Rows) != v.Physical.Rows || h.DecodedBytes != v.Physical.IndexDecoded {
			t.Fatal("header control")
		}
		choose := func(row TileDBPhysicalMetadataRow) bool {
			return !row.Deleted && (strings.HasPrefix(row.Key, "small-key-") || strings.HasPrefix(row.Key, "mixed-key-") || strings.HasPrefix(row.Key, "__np_flat_large-map-") || strings.HasPrefix(row.Key, "__np_flat_mixed-map-"))
		}
		var keys []string
		for _, row := range h.Rows {
			if choose(row) {
				keys = append(keys, row.Key)
			}
		}
		got, e := x.ReadPhysicalMetadataValues(keys, 10000, 1<<20, 3*v.Physical.Wire, 3*v.Physical.Logical, v.Physical.Logical)
		must(e)
		actual := map[string]string{}
		for _, value := range got.Values {
			actual[value.Row.Key] = fmt.Sprintf("%x", sha256.Sum256(value.Value))
		}
		a, e := json.Marshal(actual)
		must(e)
		if len(actual) != v.SelectedCount || fmt.Sprintf("%x", sha256.Sum256(a)) != v.CanonicalSHA || got.Source != x.Info() {
			t.Fatal("selected oracle", v)
		}
		if got.DecodedChunks > h.DecodedChunks+x.ChunkCount() {
			t.Fatal("repeated selected chunk decode", got.DecodedChunks)
		}
		if _, e = x.ReadPhysicalMetadataValues(keys, 10000, 1<<20, 3*v.Physical.Wire, 3*v.Physical.Logical, 0); e == nil {
			t.Fatal("output budget")
		}
		if _, e = x.ReadPhysicalMetadataValues(keys, 10000, 1<<20, 0, 3*v.Physical.Logical, v.Physical.Logical); e == nil {
			t.Fatal("wire budget")
		}
		t.Logf("%s selected=%d index+selection decoded=%d chunks=%d output=%d", v.File, len(actual), got.DecodedBytes, got.DecodedChunks, got.OutputBytes)
		must(x.Close())

	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
