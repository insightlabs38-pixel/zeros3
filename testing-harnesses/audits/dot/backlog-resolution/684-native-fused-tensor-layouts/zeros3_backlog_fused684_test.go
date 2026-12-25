package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeFusedLayouts684(t *testing.T) {
	source := os.Getenv("ZEROS3_BACKLOG_684_SOURCE")
	orig, e := os.ReadFile(source)
	if e != nil {
		t.Fatal(e)
	}
	src := woven677Load(t, source)
	by := map[string]woven677Tensor{}
	for _, x := range src {
		by[x.name] = x
	}
	findData := func(part string) woven677Tensor {
		for k, v := range by {
			if strings.HasSuffix(k, "."+part+"_proj.weight") {
				return v
			}
		}
		t.Fatal("missing tensor", part)
		return woven677Tensor{}
	}
	q, k, v := findData("q"), findData("k"), findData("v")
	if q.rows != 896 || k.rows != 128 || v.rows != 128 || q.cols != 896 || k.cols != q.cols || v.cols != q.cols {
		t.Fatal("unexpected actual GQA schema")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	host := t.TempDir()
	if e = os.WriteFile(filepath.Join(host, "qkv.safetensors"), orig, 0600); e != nil {
		t.Fatal(e)
	}
	root, e := s.CheckpointSave(host, "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.FileTreeOpenReader(root.Root.Tree, root.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	files, ino, e := ckTreeFiles(r)
	if e != nil {
		t.Fatal(e)
	}
	layout, e := ckScan(files)
	if e != nil {
		t.Fatal(e)
	}
	groups := ckGroups(layout.parts)
	if len(groups) != 1 {
		t.Fatal("expected one authentic tensor group")
	}
	var base *ckBase
	for _, g := range groups {
		base = newCKBase(s, g)
	}
	base.ino = ino
	part := func(x woven677Tensor) *ckPart {
		p := base.tensors[x.name]
		if len(p) != 1 {
			t.Fatal("source tensor parts", x.name)
		}
		return p[0]
	}
	qp, kp, vp := part(q), part(k), part(v)
	type proposal struct {
		name     string
		segments []ckSeg
		want     []byte
	}
	var cases []proposal
	// Ordinary head-block fusion in actual Qwen GQA order, Q7/K1/V1 for each KV head.
	fused := proposal{name: "native-interleaved-heads"}
	for group := 0; group < 2; group++ {
		for _, x := range []struct {
			a      woven677Tensor
			p      *ckPart
			r0, r1 int
		}{{q, qp, group * 448, (group + 1) * 448}, {k, kp, group * 64, (group + 1) * 64}, {v, vp, group * 64, (group + 1) * 64}} {
			lo, hi := int64(x.r0*x.a.cols*x.a.elem), int64(x.r1*x.a.cols*x.a.elem)
			fused.segments = append(fused.segments, ckSeg{off: int64(len(fused.want)), rows: 1, lanes: []ckRun{{part: x.p, pos: x.p.off + lo, run: hi - lo, stride: hi - lo}}})
			fused.want = append(fused.want, x.a.data[lo:hi]...)
		}
	}
	cases = append(cases, fused)
	// Valid actual data permutation: equal-sized Q subset/K/V element-interleaved.
	elements := len(k.data) / 2
	el := proposal{name: "native-interleaved-elements", segments: []ckSeg{{rows: int64(elements), lanes: []ckRun{{qp, qp.off, 2, 2}, {kp, kp.off, 2, 2}, {vp, vp.off, 2, 2}}}}}
	for i := 0; i < elements; i++ {
		el.want = append(el.want, q.data[i*2:i*2+2]...)
		el.want = append(el.want, k.data[i*2:i*2+2]...)
		el.want = append(el.want, v.data[i*2:i*2+2]...)
	}
	cases = append(cases, el)
	// Exact transpose of a genuine 32-row submatrix, not a claim of whole transpose support.
	tile := proposal{name: "native-transpose-32row-tile"}
	seg := ckSeg{rows: int64(q.cols)}
	for row := 0; row < 32; row++ {
		seg.lanes = append(seg.lanes, ckRun{qp, qp.off + int64(row*q.cols*2), 2, 2})
	}
	tile.segments = []ckSeg{seg}
	for col := 0; col < q.cols; col++ {
		for row := 0; row < 32; row++ {
			at := (row*q.cols + col) * 2
			tile.want = append(tile.want, q.data[at:at+2]...)
		}
	}
	cases = append(cases, tile)
	// Whole transpose of an actual full Q matrix exceeds current lane geometry.
	// This is a healthy representational constraint, not a malformed input test.
	full := ckSeg{rows: int64(q.cols)}
	for row := 0; row < q.rows; row++ {
		full.lanes = append(full.lanes, ckRun{qp, qp.off + int64(row*q.cols*2), 2, 2})
	}
	done := s.beginRead()
	ex, n, e := base.extents(&r.st.view, &full)
	done()
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual_full_transpose_geometry rows=%d lanes=%d supported_lanes=%d returned_extents=%d returned_rows=%d", q.rows, len(full.lanes), ftMaxLanes, len(ex), n)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			defer tree.Close()
			f, e := tree.OpenFile("target.bin", os.O_CREATE|os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			extents, woven, meta := 0, 0, 0
			for _, seg := range c.segments {
				pos := int64(0)
				for pos < seg.rows {
					g := ckSeg{off: seg.off + pos*seg.period(), rows: seg.rows - pos, lanes: append([]ckRun(nil), seg.lanes...)}
					for i := range g.lanes {
						g.lanes[i].pos += pos * g.lanes[i].stride
					}
					var ex []ftExt
					var n int64
					for {
						done := s.beginRead()
						ex, n, e = base.extents(&r.st.view, &g)
						done()
						if e != nil {
							t.Fatal(e)
						}
						if len(ex) > 0 {
							break
						}
						if n <= 0 || n >= g.rows {
							t.Fatal("native healthy layout cannot fit", c.name, pos, g.rows, n)
						}
						g.rows = n
					}
					if n <= 0 || n > g.rows {
						t.Fatal("native extent coverage", n, g.rows)
					}
					length := n * g.period()
					got := make([]byte, length)
					done := s.beginRead()
					e = s.ftReadExtents(got, g.off, ex)
					done()
					if e != nil || !bytes.Equal(got, c.want[g.off:g.off+length]) {
						t.Fatal("exact native prepublication byte check", e)
					}
					if e = f.mapRange(g.off, g.off+length, ex); e != nil {
						t.Fatal(e)
					}
					for _, x := range ex {
						extents++
						meta += len(x.encode())
						if x.flags == ftWoven {
							woven++
						}
					}
					pos += n
				}
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			mapped, e := tree.Commit()
			if e != nil {
				t.Fatal(e)
			}
			mappedStats := tree.LastCommit()
			mappedWall := time.Since(at)
			native, e := s.FileTreeOpenReader(mapped.Tree, mapped.Gen)
			if e != nil {
				t.Fatal(e)
			}
			g, e := native.Open("target.bin")
			if e != nil {
				t.Fatal(e)
			}
			got := make([]byte, len(c.want))
			n, e2 := g.ReadAt(got, 0)
			if e2 != nil && e2 != io.EOF || n != len(got) || !bytes.Equal(got, c.want) {
				t.Fatal("exact persisted mapped target", e2, n)
			}
			if e = native.Close(); e != nil {
				t.Fatal(e)
			}
			stock, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			defer stock.Close()
			sf, e := stock.OpenFile("target.bin", os.O_CREATE|os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			if n, e = sf.WriteAt(c.want, 0); e != nil || n != len(c.want) {
				t.Fatal("native stock target", n, e)
			}
			if e = sf.Close(); e != nil {
				t.Fatal(e)
			}
			plain, e := stock.Commit()
			if e != nil {
				t.Fatal(e)
			}
			stockStats := stock.LastCommit()
			stockWall := time.Since(at)
			sr, e := s.FileTreeOpenReader(plain.Tree, plain.Gen)
			if e != nil {
				t.Fatal(e)
			}
			sh, e := sr.Open("target.bin")
			if e != nil {
				t.Fatal(e)
			}
			got = make([]byte, len(c.want))
			if n, e = sh.ReadAt(got, 0); e != nil && e != io.EOF || n != len(got) || !bytes.Equal(got, c.want) {
				t.Fatal("stock exact", e)
			}
			sr.Close()
			t.Logf("native_fused_layout case=%s target=%d metadata=%d extents=%d woven=%d mapped_new_block=%d mapped_new_node=%d stock_new_block=%d stock_new_node=%d mapped_wall=%s stock_wall=%s", c.name, len(c.want), meta, extents, woven, mappedStats.BlockBytes, mappedStats.NodeBytes, stockStats.BlockBytes, stockStats.NodeBytes, mappedWall, stockWall)
		})
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native source and exact mapped roots deep", e, v.Issues)
	}
}
