package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogTileDBPhysicalMetadata2938(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		File    string
		Records []struct {
			Key     string
			Deleted bool
			Dtype   byte
			Count   uint32
			Bytes   int64
			SHA     string
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2933/out/result.json")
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
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929/__meta", v.File))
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
		h, e := x.InspectPhysicalMetadata(1000, 1<<20, f.Info.Size, x.Info().DecodedSize)
		rows := h.Rows
		must(e)
		if h.Source != x.Info() {
			t.Fatal("source identity")
		}
		if _, e = x.InspectPhysicalMetadata(1000, 1<<20, 0, x.Info().DecodedSize); e == nil {
			t.Fatal("wire budget")
		}
		if _, e = x.InspectPhysicalMetadata(1000, 1<<20, f.Info.Size, 0); e == nil {
			t.Fatal("decode budget")
		}
		if len(rows) != len(v.Records) {
			t.Fatal("count")
		}
		t.Logf("%s physical keys=%d index decoded=%d/%d chunks=%d/%d actual wire=%d", v.File, len(rows), h.DecodedBytes, x.Info().DecodedSize, h.DecodedChunks, x.ChunkCount(), h.WireBytes)
		if x.ChunkCount() > 1 && (h.DecodedChunks != 2 || h.DecodedBytes >= x.Info().DecodedSize) {
			t.Fatal("large skip not preserved")
		}
		for i, row := range rows {
			want := v.Records[i]
			if row.Key != want.Key || row.Deleted != want.Deleted || row.Dtype != want.Dtype || row.Count != want.Count || row.Bytes != want.Bytes {
				t.Fatal("row", row, want)
			}
			if row.Deleted {
				continue
			}
			b := make([]byte, row.Bytes)
			n, e := x.ReadDecodedAt(b, row.Offset, f.Info.Size, x.Info().DecodedSize)
			must(e)
			if n != len(b) || fmt.Sprintf("%x", sha256.Sum256(b)) != want.SHA {
				t.Fatal("value", row.Key)
			}
		}
		must(x.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
