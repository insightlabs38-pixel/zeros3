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

func TestBacklogNativeTIFFPhysical3069(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		File    string
		WireSHA string `json:"wire_sha"`
		BigTIFF bool   `json:"bigtiff"`
		COG     bool   `json:"cog"`
		IFDs    []struct {
			IFD                                                  int64
			Kind, Width, Height, Samples, Compression, Predictor uint64
			TileWidth                                            uint64 `json:"tile_width"`
			TileHeight                                           uint64 `json:"tile_height"`
			Tiles                                                []struct {
				ByteRange [2]int64 `json:"byte_range"`
				SHA       string   `json:"compressed_sha"`
				Present   *bool
			}
		}
	}
	var cases []file
	b, e := os.ReadFile("/tmp/zs-resume/studies/3065/out/result.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3068/out/result.json")
	must(e)
	var sparse []file
	must(json.Unmarshal(b, &sparse))
	cases = append(cases, sparse...)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	base := "/workspace/scratch/59970b1bf780/zs-cog3062"
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join(base, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("exact source bytes", x.File)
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
	ctx := context.Background()
	present, absent, envelopes := 0, 0, 0
	var pinned *TIFFPhysicalView
	var oldSHA string
	for i, x := range cases {
		v, e := s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 10000, 10000, 1<<16)
		must(e)
		info := v.Info()
		if info.Root != root.Commitment() || info.Generation != root.Gen || info.BigTIFF != x.BigTIFF || info.GDALMetadataComplete != x.COG || len(info.Directories) != len(x.IFDs) {
			t.Fatal("source physical identity", x.File, info)
		}
		if info.MetadataBytes <= 0 || info.MetadataBytes >= info.FileBytes {
			t.Fatal("selected metadata scope", info.MetadataBytes, info.FileBytes)
		}
		for j, a := range info.Directories {
			q := x.IFDs[j]
			if a.Offset != q.IFD || a.SubfileType != q.Kind || a.Width != q.Width || a.Height != q.Height || a.TileWidth != q.TileWidth || a.TileHeight != q.TileHeight || a.Samples != q.Samples || a.Compression != q.Compression || a.Predictor != q.Predictor || len(a.Blocks) != len(q.Tiles) {
				t.Fatal("actual IFD geometry", x.File, j, a)
			}
			for k, d := range a.Blocks {
				z := q.Tiles[k]
				wantPresent := z.Present == nil || *z.Present
				if d.Present != wantPresent || d.Offset != z.ByteRange[0] || d.Offset+d.Bytes != z.ByteRange[1] {
					t.Fatal("actual block geometry", x.File, j, k, d, z)
				}
				p, e := v.ReadRawBlock(j, k, d.Bytes)
				must(e)
				if !wantPresent {
					if len(p) != 0 {
						t.Fatal("omitted block")
					}
					absent++
					continue
				}
				if fmt.Sprintf("%x", sha256.Sum256(p)) != z.SHA {
					t.Fatal("actual compressed source SHA", x.File, j, k)
				}
				present++
				if _, e = v.ReadRawBlock(j, k, d.Bytes-1); e == nil {
					t.Fatal("block wire budget")
				}
				if x.COG {
					p, e = v.ReadCOGBlock(j, k, d.Bytes+8)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(p)) != z.SHA {
						t.Fatal("actual COG leader/trailer")
					}
					envelopes++
				}
			}
		}
		clone := v.Info()
		clone.Directories[0].Blocks[0].Offset = -1
		if v.Info().Directories[0].Blocks[0].Offset < 0 {
			t.Fatal("detached block info")
		}
		if _, e = s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 0, 10000, 10000, 1<<16); e == nil {
			t.Fatal("IFD budget")
		}
		if _, e = s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 0, 10000, 1<<16); e == nil {
			t.Fatal("tag budget")
		}
		if _, e = s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 10000, 0, 1<<16); e == nil {
			t.Fatal("block index budget")
		}
		if _, e = s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 8, 100, 10000, 10000, 1<<16); e == nil {
			t.Fatal("metadata wire budget")
		}
		t.Logf("actual %s IFDs=%d metadata bytes=%d file bytes=%d", x.File, len(info.Directories), info.MetadataBytes, info.FileBytes)
		if i == 0 {
			pinned = v
			oldSHA = x.IFDs[0].Tiles[0].SHA
			continue
		}
		must(v.Close())
		if _, e = v.ReadRawBlock(0, 0, 1<<20); e == nil {
			t.Fatal("closed view")
		}
	}
	if present != 508 || absent != 2 || envelopes != 258 {
		t.Fatal("actual coverage", present, absent, envelopes)
	}
	next, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	must(next.Remove("/" + cases[0].File))
	fresh, e := next.Commit()
	must(e)
	must(next.Close())
	if _, e = s.FileTreeOpenTIFFPhysical(ctx, root.Tree, fresh.Gen, "/"+cases[0].File, 1<<20, 100, 10000, 10000, 1<<16); e == nil {
		t.Fatal("missing fresh source")
	}
	p, e := pinned.ReadRawBlock(0, 0, 1<<20)
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(p)) != oldSHA {
		t.Fatal("pinned original source")
	}
	must(pinned.Close())
	t.Logf("actual physical TIFF input slots=%d present=%d absent=%d COG envelopes=%d", present+absent, present, absent, envelopes)
}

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
