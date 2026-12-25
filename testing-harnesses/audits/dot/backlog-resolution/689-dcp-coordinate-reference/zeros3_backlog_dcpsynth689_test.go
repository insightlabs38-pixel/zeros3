package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func dcp689header(t *testing.T, tt []woven677Tensor, rank, ranks int) ([]byte, []int64) {
	h := map[string]any{}
	meta := map[string]any{}
	var off int
	var offsets []int64
	for _, x := range tt {
		c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
		start := off
		offsets = append(offsets, int64(start))
		off += x.rows * (c1 - c0) * x.elem
		h[x.name] = map[string]any{"dtype": x.dtype, "shape": []int{x.rows, c1 - c0}, "data_offsets": []int{start, off}}
		meta[x.name] = map[string]any{"saved_offsets": []int{0, c0}}
	}
	if ranks > 1 {
		m, e := json.Marshal(meta)
		if e != nil {
			t.Fatal(e)
		}
		h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(m)}
	}
	hb, e := json.Marshal(h)
	if e != nil {
		t.Fatal(e)
	}
	return append(binary.LittleEndian.AppendUint64(nil, uint64(len(hb))), hb...), offsets
}
func TestBacklogNativeDCPSynthesis689(t *testing.T) {
	tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_689_SOURCE"))
	for _, ranks := range []int{1, 4, 8, 16} {
		for _, direct := range []bool{false, true} {
			t.Run(fmt.Sprintf("r%d/direct=%v", ranks, direct), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				src := t.TempDir()
				woven677Write(t, src, tt, 1)
				base, e := s.CheckpointSave(src, "", 0, nil, false, false)
				if e != nil {
					t.Fatal(e)
				}
				dest := t.TempDir()
				var tree string
				var gen uint64
				var stats VolumeCommitStats
				var hostBytes, headerBytes, extents int64
				var bodies map[string][]byte
				start := time.Now()
				if !direct {
					bodies = woven677Write(t, dest, tt, ranks)
					for _, b := range bodies {
						hostBytes += int64(len(b))
					}
					got, e := s.CheckpointSave(dest, "", 0, []string{volKeyOf(base.Root.Tree, base.Root.Gen)}, false, false)
					if e != nil {
						t.Fatal(e)
					}
					tree, gen, stats = got.Root.Tree, got.Root.Gen, got.Commit
				} else {
					r, e := s.FileTreeOpenReader(base.Root.Tree, base.Root.Gen)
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
						t.Fatal("source groups")
					}
					var b *ckBase
					for _, g := range groups {
						b = newCKBase(s, g)
					}
					b.ino = ino
					ft, e := s.fileTreeNew()
					if e != nil {
						t.Fatal(e)
					}
					defer ft.Close()
					for rank := 0; rank < ranks; rank++ {
						hdr, offsets := dcp689header(t, tt, rank, ranks)
						headerBytes += int64(len(hdr))
						f, e := ft.OpenFile(fmt.Sprintf("rank-%02d.safetensors", rank), os.O_CREATE|os.O_RDWR, 0600)
						if e != nil {
							t.Fatal(e)
						}
						if n, e := f.WriteAt(hdr, 0); e != nil || n != len(hdr) {
							t.Fatal("header", n, e)
						}
						for i, x := range tt {
							parts := b.lookup(x.name)
							if len(parts) != 1 {
								t.Fatal("source part", x.name)
							}
							p := parts[0]
							c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
							seg := ckSeg{off: int64(len(hdr)) + offsets[i], rows: int64(x.rows), lanes: []ckRun{{p, p.off + int64(c0*x.elem), int64((c1 - c0) * x.elem), int64(x.cols * x.elem)}}}
							for _, g := range seg.split(ckPiece, ckLongRun) {
								for at := int64(0); at < g.rows; {
									h := g.part(at, g.rows-at)
									var ex []ftExt
									var rows int64
									for {
										end := s.beginRead()
										ex, rows, e = b.extents(&r.st.view, &h)
										end()
										if e != nil {
											t.Fatal(e)
										}
										if len(ex) > 0 {
											break
										}
										if rows <= 0 || rows >= h.rows {
											t.Fatal("unsupported native geometry", rank, x.name, rows, h.rows)
										}
										h = h.part(0, rows)
									}
									if rows < 1 || rows > h.rows {
										t.Fatal("coverage", rows)
									}
									if e = f.mapRange(h.off, h.off+rows*h.period(), ex); e != nil {
										t.Fatal(e)
									}
									extents += int64(len(ex))
									at += rows
								}
							}
						}
						if e = f.Close(); e != nil {
							t.Fatal(e)
						}
					}
					root, e := ft.Commit()
					if e != nil {
						t.Fatal(e)
					}
					tree, gen, stats = root.Tree, root.Gen, ft.LastCommit()
				}
				elapsed := time.Since(start)
				t.Logf("dcp689 ranks=%d direct=%v host_bytes=%d header_bytes=%d mapped_extents=%d block_bytes=%d node_bytes=%d elapsed=%s", ranks, direct, hostBytes, headerBytes, extents, stats.BlockBytes, stats.NodeBytes, elapsed)
				if direct {
					if v, e := os.ReadDir(dest); e != nil || len(v) != 0 {
						t.Fatal("direct wrote host files", e)
					}
					// Only now generate independent expected output for complete readback.
					bodies = woven677Write(t, filepath.Join(t.TempDir(), "oracle"), tt, ranks)
				}
				r, e := s.FileTreeOpenReader(tree, gen)
				if e != nil {
					t.Fatal(e)
				}
				defer r.Close()
				for n, w := range bodies {
					f, e := r.Open(n)
					if e != nil {
						t.Fatal(e)
					}
					b := make([]byte, len(w))
					nr, e := f.ReadAt(b, 0)
					if e != nil && e != io.EOF || nr != len(w) || !bytes.Equal(b, w) {
						t.Fatal("exact synthesized rank", n, nr, e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("deep", e, v.Issues)
				}
			})
		}
	}
}
