package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func shard700Rank(t *testing.T, r *FileTreeReader, rank int, tt []woven677Tensor, ranks, axis int) {
	t.Helper()
	name := fmt.Sprintf("rank-%05d.safetensors", rank)
	f, e := r.Open(name)
	if e != nil {
		t.Fatal(name, e)
	}
	b := make([]byte, f.Info.Size)
	n, e := f.ReadAt(b, 0)
	if e != nil && e != io.EOF || n != len(b) {
		t.Fatal("read exact output file", n, e)
	}
	hdr := binary.LittleEndian.Uint64(b[:8])
	if hdr > uint64(len(b)-8) {
		t.Fatal("header")
	}
	var h map[string]json.RawMessage
	if e = json.Unmarshal(b[8:8+hdr], &h); e != nil {
		t.Fatal(e)
	}
	var metadata map[string]string
	if m := h["__metadata__"]; len(m) > 0 {
		if e = json.Unmarshal(m, &metadata); e != nil {
			t.Fatal(e)
		}
		delete(h, "__metadata__")
	}
	var coords map[string]struct {
		Offsets []int `json:"saved_offsets"`
	}
	if ranks > 1 {
		if e = json.Unmarshal([]byte(metadata["DCP_SHARDING_INFO"]), &coords); e != nil {
			t.Fatal("DCP metadata", e)
		}
	}
	body := b[8+hdr:]
	if len(h) != len(tt) {
		t.Fatal("tensor inventory", len(h), len(tt))
	}
	var covered int
	for _, x := range tt {
		var item struct {
			Dtype   string
			Shape   []int
			Offsets []int `json:"data_offsets"`
		}
		if e = json.Unmarshal(h[x.name], &item); e != nil {
			t.Fatal(e)
		}
		var r0, r1, c0, c1 int
		r1, c1 = x.rows, x.cols
		if axis == 0 {
			r0, r1 = x.rows*rank/ranks, x.rows*(rank+1)/ranks
		} else {
			c0, c1 = x.cols*rank/ranks, x.cols*(rank+1)/ranks
		}
		if item.Dtype != x.dtype || !slices.Equal(item.Shape, []int{r1 - r0, c1 - c0}) || len(item.Offsets) != 2 {
			t.Fatal("rank metadata", x.name, item)
		}
		if ranks > 1 && !slices.Equal(coords[x.name].Offsets, []int{r0, c0}) {
			t.Fatal("rank coordinates", x.name, coords[x.name])
		}
		var want []byte
		for row := r0; row < r1; row++ {
			want = append(want, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
		}
		lo, hi := item.Offsets[0], item.Offsets[1]
		if lo < 0 || hi > len(body) || hi-lo != len(want) || !bytes.Equal(body[lo:hi], want) {
			t.Fatal("independent rank oracle", x.name, rank, axis)
		}
		covered += hi - lo
	}
	if covered != len(body) {
		t.Fatal("entire rank body", covered, len(body))
	}
}
func TestBacklogNativeCheckpointShard700(t *testing.T) {
	for _, dataset := range []string{"BASE", "INSTRUCT"} {
		t.Run(dataset, func(t *testing.T) {
			tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_700_"+dataset))
			for _, sourceRanks := range []int{1, 8} {
				t.Run(fmt.Sprintf("source-%d", sourceRanks), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					host := t.TempDir()
					woven677Write(t, filepath.Join(host, "full"), tt, 1)
					orig, e := s.CheckpointSave(filepath.Join(host, "full"), "", 0, nil, false, false)
					if e != nil {
						t.Fatal(e)
					}
					source := orig.Root
					if sourceRanks > 1 {
						woven677Write(t, filepath.Join(host, "woven"), tt, sourceRanks)
						v, e := s.CheckpointSave(filepath.Join(host, "woven"), source.Tree, 0, nil, false, false)
						if e != nil || !v.Root.woven {
							t.Fatal("native woven source", e)
						}
						source = v.Root
					}
					for _, axis := range []int{0, 1} {
						for _, ranks := range []int{1, 4, 8, 16} {
							t.Run(fmt.Sprintf("axis%d/r%d", axis, ranks), func(t *testing.T) {
								start := time.Now()
								got, e := s.CheckpointShard(t.Context(), source.Tree, source.Gen, ranks, axis, "", "safetensors")
								if e != nil || got.Root == nil || got.Ranks != ranks || got.Tensors != len(tt) {
									t.Fatal("native shard result", got, e)
								}
								elapsed := time.Since(start)
								payload := 0
								for _, x := range tt {
									payload += len(x.data)
								}
								if got.Mapped+got.Copied != int64(payload) {
									t.Fatal("exact payload coverage", got)
								}
								if sourceRanks == 1 && got.Mapped != int64(payload) {
									t.Error("expected direct native mapping", got.Mapped, got.Copied)
								}
								r, e := s.FileTreeOpenReader(got.Root.Tree, got.Root.Gen)
								if e != nil {
									t.Fatal(e)
								}
								defer r.Close()
								for rank := 0; rank < ranks; rank++ {
									shard700Rank(t, r, rank, tt, ranks, axis)
								}
								c, e := s.CheckpointOpen(got.Root.Tree, got.Root.Gen)
								if e != nil {
									t.Fatal(e)
								}
								defer c.Close()
								if !c.Status().Complete {
									t.Fatal("output checkpoint completeness", c.Status())
								}
								by := map[string]woven677Tensor{}
								for _, x := range tt {
									by[x.name] = x
								}
								for _, x := range c.Tensors() {
									var buf bytes.Buffer
									if e = c.Write(&buf, &x, nil, nil); e != nil || !bytes.Equal(buf.Bytes(), by[x.Name].data) {
										t.Fatal("native full logical tensor", x.Name, e)
									}
								}
								t.Logf("shard700 dataset=%s source_ranks=%d axis=%d ranks=%d payload=%d mapped=%d copied=%d headers=%d block_bytes=%d node_bytes=%d wall=%s", dataset, sourceRanks, axis, ranks, payload, got.Mapped, got.Copied, got.Headers, got.Commit.BlockBytes, got.Commit.NodeBytes, elapsed)
							})
						}
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("native deep all outputs", e, v.Issues)
					}
				})
			}
		})
	}
}
