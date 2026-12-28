package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestBacklogNativeTIFFRangePlan3082(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3074/out/result.json")
	must(e)
	type query struct {
		Level                   [2]uint64
		Window                  [4]uint64
		PhysicalRequestedBlocks int `json:"physical_requested_blocks"`
		Absent                  int
		Ranges                  map[string]struct {
			Requests int
			Bytes    int64
		}
	}
	var oracle []struct {
		File      string
		FileBytes int64 `json:"file_bytes"`
		Queries   []query
	}
	must(json.Unmarshal(p, &oracle))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, x := range oracle {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cog3062", x.File))
		must(e)
		if int64(len(b)) != x.FileBytes {
			t.Fatal("actual source extent")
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
	total := 0
	for _, x := range oracle {
		v, e := s.FileTreeOpenTIFFPhysical(ctx, root.Tree, root.Gen, "/"+x.File, 1<<20, 100, 10000, 10000, 1<<16)
		must(e)
		info := v.Info()
		for _, q := range x.Queries {
			ifd := -1
			for i, d := range info.Directories {
				if d.SubfileType&4 == 0 && d.Width == q.Level[0] && d.Height == q.Level[1] {
					if ifd >= 0 {
						t.Fatal("ambiguous actual IFD")
					}
					ifd = i
				}
			}
			if ifd < 0 {
				t.Fatal("actual image IFD")
			}
			for _, gap := range []int64{0, 4096, 16384, 65536} {
				want := q.Ranges[strconv.FormatInt(gap, 10)]
				a, e := v.PlanWindow(ifd, q.Window[0], q.Window[1], q.Window[2], q.Window[3], true, info.GDALMetadataComplete, gap, info.FileBytes, info.FileBytes, 10000, 10000)
				must(e)
				if a.Root != root.Commitment() || len(a.Requests) != want.Requests || a.WireBytes != want.Bytes || len(a.Blocks) != q.PhysicalRequestedBlocks {
					t.Fatal("actual matched range plan", x.File, q.Window, gap, a, want)
				}
				absent := 0
				for _, b := range a.Blocks {
					if !b.Present {
						absent++
						if b.Request != -1 {
							t.Fatal("absent request")
						}
						continue
					}
					if b.Request < 0 || b.Request >= len(a.Requests) {
						t.Fatal("block request identity")
					}
					rr := a.Requests[b.Request]
					if rr.Offset > b.PayloadOffset || rr.Offset+rr.Bytes < b.PayloadOffset+b.PayloadBytes {
						t.Fatal("request does not cover block")
					}
					if a.IncludesEnvelope && (rr.Offset > b.PayloadOffset-4 || rr.Offset+rr.Bytes < b.PayloadOffset+b.PayloadBytes+4) {
						t.Fatal("request envelope coverage")
					}
				}
				if absent != q.Absent {
					t.Fatal("absent coverage")
				}
				total++
			}
			zero, e := v.PlanWindow(ifd, q.Window[0], q.Window[1], q.Window[2], q.Window[3], true, info.GDALMetadataComplete, 65536, 0, info.FileBytes, 10000, 10000)
			must(e)
			if zero.WireBytes != q.Ranges["0"].Bytes || zero.GapBytes != 0 || len(zero.Requests) != q.Ranges["0"].Requests {
				t.Fatal("explicit zero overfetch")
			}
			if _, e = v.PlanWindow(ifd, q.Window[0], q.Window[1], q.Window[2], q.Window[3], true, false, 0, 0, info.FileBytes, 10000, 0); e == nil {
				t.Fatal("selected block budget")
			}
			if q.Ranges["0"].Bytes > 0 {
				if _, e = v.PlanWindow(ifd, q.Window[0], q.Window[1], q.Window[2], q.Window[3], true, info.GDALMetadataComplete, 0, 0, 0, 10000, 10000); e == nil {
					t.Fatal("wire budget")
				}
				if _, e = v.PlanWindow(ifd, q.Window[0], q.Window[1], q.Window[2], q.Window[3], true, info.GDALMetadataComplete, 0, 0, info.FileBytes, 0, 10000); e == nil {
					t.Fatal("range budget")
				}
			}
		}
		must(v.Close())
	}
	if total != 1452 {
		t.Fatal(total)
	}
	t.Logf("actual ROI coalescing plans=%d exact bytes/ranges and zero-overfetch control", total)
}
