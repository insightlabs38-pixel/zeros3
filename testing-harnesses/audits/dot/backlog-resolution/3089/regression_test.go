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

func TestBacklogNativeTIFFDecodedBlocks3089(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type block struct {
		Band         uint64
		ByteRange    [2]int64  `json:"byte_range"`
		VisibleShape [3]uint64 `json:"visible_shape"`
		VisibleSHA   string    `json:"visible_sha"`
		Present      *bool
	}
	type directory struct {
		Kind          uint64
		Tiles, Blocks []block
	}
	type file struct {
		File    string
		WireSHA string `json:"wire_sha"`
		IFDs    []directory
		root    string
	}
	var cases []file
	for _, n := range []string{"3065", "3068", "3077"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var a []file
		must(json.Unmarshal(p, &a))
		for i := range a {
			a[i].root = "/workspace/scratch/59970b1bf780/zs-cog3062"
			if n == "3077" {
				a[i].root = "/workspace/scratch/59970b1bf780/zs-tiff-layout3076"
			}
		}
		cases = append(cases, a...)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join(x.root, x.File))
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
	ctx := context.Background()
	present, absent := 0, 0
	for _, x := range cases {
		v, e := s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 10000, 10000, 1<<16)
		must(e)
		info := v.Info()
		for j, q := range x.IFDs {
			d := info.Directories[j]
			want := q.Tiles
			if len(want) == 0 {
				want = q.Blocks
			}
			for k, z := range want {
				b := d.Blocks[k]
				mask := q.Kind&4 != 0
				samples := d.Samples
				if d.Planar == 2 {
					samples = 1
				}
				raw := b.PhysicalWidth * b.PhysicalHeight * samples * 2
				visible := b.VisibleWidth * b.VisibleHeight * samples * 2
				if mask {
					raw = ((b.PhysicalWidth + 7) / 8) * b.PhysicalHeight
					visible = b.VisibleWidth * b.VisibleHeight
				}
				if z.Present != nil && !*z.Present {
					a, e := v.ReadDecodedBlock(j, k, 0, 0, 0)
					must(e)
					if a.Present || len(a.Data) != 0 || a.Width != z.VisibleShape[1] || a.Height != z.VisibleShape[0] {
						t.Fatal("omitted physical block", a)
					}
					absent++
					continue
				}
				a, e := v.ReadDecodedBlock(j, k, b.Bytes, int64(raw), int64(visible))
				must(e)
				if !a.Present || a.Mask != mask || a.Band != b.Band || a.Width != z.VisibleShape[1] || a.Height != z.VisibleShape[0] || a.Samples != z.VisibleShape[2] || fmt.Sprintf("%x", sha256.Sum256(a.Data)) != z.VisibleSHA {
					t.Fatal("actual visible bytes/geometry", x.File, j, k, a.Width, a.Height, a.Samples)
				}
				if raw > 0 {
					if _, e = v.ReadDecodedBlock(j, k, b.Bytes, int64(raw)-1, int64(visible)); e == nil {
						t.Fatal("physical decoded budget")
					}
				}
				if visible > 0 {
					if _, e = v.ReadDecodedBlock(j, k, b.Bytes, int64(raw), int64(visible)-1); e == nil {
						t.Fatal("visible output budget")
					}
				}
				present++
			}
		}
		must(v.Close())
		if _, e = v.ReadDecodedBlock(0, 0, 1<<20, 1<<20, 1<<20); e == nil {
			t.Fatal("closed decoded view")
		}
	}
	if present != 772 || absent != 2 {
		t.Fatal("scope", present, absent)
	}
	t.Logf("actual native decoded TIFF visible blocks=%d absent=%d across seven deterministic producer sources", present, absent)
}
