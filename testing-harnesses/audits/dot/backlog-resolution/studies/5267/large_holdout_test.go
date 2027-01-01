package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNiftiLargeNative5267(t *testing.T) {
	base := os.Getenv("ZS_ROOT_NIFTI5267")
	b, e := os.ReadFile(filepath.Join(base, "studies/5268/out/producer.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label   string
		Offset  int64
		Bytes   int64 `json:"logical_file_bytes"`
		Queries []struct {
			Pos   []int64
			Value byte
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	stat, e := w.SyncDir(os.Getenv("ZS_NIFTI_LARGE5267"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	if e != nil || stat.BytesRead > 1<<20 {
		t.Fatal("actual sparse import", stat, e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	n := 0
	for _, x := range rows {
		i, e := r.Stat(x.Label)
		if e != nil || i.Size != x.Bytes {
			t.Fatal("native sparse length", x.Label, i, e)
		}
		for _, q := range x.Queries {
			hi := append([]int64(nil), q.Pos...)
			for i := range hi {
				hi[i]++
			}
			o := NiftiReadOptions{From: q.Pos, To: hi, MaxInputBytes: 545, MaxResultBytes: 1, MaxMetadataBytes: 544, MaxRanges: 8}
			b, p, e := r.NiftiRead(x.Label, o)
			if e != nil || len(b) != 1 || b[0] != q.Value || p.Info.Offset != x.Offset || p.LogicalInputBytes != 545 {
				t.Fatal("native wide exact", x.Label, q, p, e)
			}
			o.MaxInputBytes = 544
			if b, _, e := r.NiftiRead(x.Label, o); e == nil || b != nil {
				t.Fatal("one-under wide input")
			}
			n++
		}
		if x.Label == "wide-dims.nii" {
			if b, _, e := r.NiftiRead(x.Label, NiftiReadOptions{MaxResultBytes: 1 << 20}); e == nil || b != nil {
				t.Fatal("full result cap")
			}
		}
		t.Logf("%s native logical file=%d offset=%d selected=%d import bytes total=%d", x.Label, x.Bytes, x.Offset, len(x.Queries), stat.BytesRead)
	}
	if n != 16 {
		t.Fatal(n)
	}
}
