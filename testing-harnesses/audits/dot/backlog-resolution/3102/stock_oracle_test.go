package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTIFFLayout3078(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var cases []struct {
		File, Order string
		BigTIFF     bool   `json:"bigtiff"`
		WireSHA     string `json:"wire_sha"`
		IFDs        []struct {
			IFD                                                          int64
			Kind, Width, Height, Samples, Planar, Compression, Predictor uint64
			Tiled                                                        bool
			BlockWidth                                                   uint64 `json:"block_width"`
			BlockHeight                                                  uint64 `json:"block_height"`
			Blocks                                                       []struct {
				Band, X, Y    uint64
				ByteRange     [2]int64  `json:"byte_range"`
				SHA           string    `json:"compressed_sha"`
				PhysicalShape [2]uint64 `json:"physical_shape"`
				VisibleShape  [3]uint64 `json:"visible_shape"`
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3077/out/result.json")
	must(e)
	must(json.Unmarshal(p, &cases))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiff-layout3076", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual source")
		}
		h, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	total := 0
	for _, x := range cases {
		v, e := s.FileTreeOpenTIFFPhysical(context.Background(), root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 10000, 10000, 1<<16)
		must(e)
		info := v.Info()
		endian := "II"
		if x.Order == ">" {
			endian = "MM"
		}
		if info.Endian != endian || info.BigTIFF != x.BigTIFF || info.Root != root.Commitment() || len(info.Directories) != len(x.IFDs) || info.GDALMetadataComplete {
			t.Fatal("actual layout source", info)
		}
		for j, q := range x.IFDs {
			d := info.Directories[j]
			if d.Offset != q.IFD || d.SubfileType != q.Kind || d.Width != q.Width || d.Height != q.Height || d.Samples != q.Samples || d.Planar != q.Planar || d.Compression != q.Compression || d.Predictor != q.Predictor || d.Tiled != q.Tiled || d.BlockWidth != q.BlockWidth || d.BlockHeight != q.BlockHeight || len(d.Blocks) != len(q.Blocks) {
				t.Fatal("actual directory layout", d, q)
			}
			for k, z := range q.Blocks {
				a := d.Blocks[k]
				if !a.Present || a.Offset != z.ByteRange[0] || a.Offset+a.Bytes != z.ByteRange[1] || a.Band != z.Band || a.X != z.X || a.Y != z.Y || a.PhysicalHeight != z.PhysicalShape[0] || a.PhysicalWidth != z.PhysicalShape[1] || a.VisibleHeight != z.VisibleShape[0] || a.VisibleWidth != z.VisibleShape[1] {
					t.Fatal("actual planar/strip block geometry", x.File, j, k, a, z)
				}
				p, e := v.ReadRawBlock(j, k, a.Bytes)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(p)) != z.SHA {
					t.Fatal("exact physical block", x.File, j, k)
				}
				total++
			}
		}
		must(v.Close())
	}
	if total != 264 {
		t.Fatal(total)
	}
	t.Logf("actual additional native endian/planar/strip physical blocks=%d", total)
}
