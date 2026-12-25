package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func stream707Payload(tt []woven677Tensor, ranks int) (CheckpointStreamRequest, []byte) {
	tt = slices.Clone(tt)
	slices.SortFunc(tt, func(a, b woven677Tensor) int { return strings.Compare(a.name, b.name) })
	req := CheckpointStreamRequest{Version: 1, Ranks: ranks}
	var payload []byte
	for _, x := range tt {
		req.Tensors = append(req.Tensors, CheckpointStreamTensor{Name: x.name, DType: x.dtype, Shape: []int64{int64(x.rows), int64(x.cols)}, Axis: 1})
	}
	for rank := 0; rank < ranks; rank++ {
		for _, x := range tt {
			c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
			for row := 0; row < x.rows; row++ {
				payload = append(payload, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
			}
		}
	}
	sum := sha256.Sum256(payload)
	req.SHA256 = hex.EncodeToString(sum[:])
	return req, payload
}
func TestBacklogNativeCheckpointIngest707(t *testing.T) {
	for _, dataset := range []string{"BASE", "INSTRUCT"} {
		tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_707_"+dataset))
		for _, ranks := range []int{1, 3, 4, 7, 8, 16} {
			req, payload := stream707Payload(tt, ranks)
			for _, direct := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/r%d/direct=%v", dataset, ranks, direct), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					host := t.TempDir()
					at := time.Now()
					var root *FileTreeRoot
					var stats VolumeCommitStats
					var hostBytes int64
					if direct {
						res, e := s.CheckpointIngest(t.Context(), bytes.NewReader(payload), req)
						if e != nil || res.Root == nil || res.Payload != int64(len(payload)) || res.SHA256 != req.SHA256 {
							t.Fatal("native stream", res, e)
						}
						root, stats = res.Root, res.Commit
					} else {
						bodies := woven677Write(t, host, tt, ranks)
						for _, b := range bodies {
							hostBytes += int64(len(b))
						}
						res, e := s.CheckpointSave(host, "", 0, nil, false, false)
						if e != nil {
							t.Fatal(e)
						}
						root, stats = res.Root, res.Commit
					}
					elapsed := time.Since(at)
					if direct {
						entries, e := os.ReadDir(host)
						if e != nil || len(entries) != 0 {
							t.Fatal("host rank files written", e)
						}
						rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
						if e != nil {
							t.Fatal(e)
						}
						defer rd.Close()
						for rank := 0; rank < ranks; rank++ {
							stream707Rank(t, rd, rank, tt, ranks, 1)
						}
					}
					c, e := s.CheckpointOpen(root.Tree, root.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer c.Close()
					if !c.Status().Complete || len(c.Tensors()) != len(tt) {
						t.Fatal("complete native declarations", c.Status())
					}
					by := map[string]woven677Tensor{}
					for _, x := range tt {
						by[x.name] = x
					}
					for _, x := range c.Tensors() {
						var got bytes.Buffer
						if e = c.Write(&got, &x, nil, nil); e != nil || !bytes.Equal(got.Bytes(), by[x.Name].data) {
							t.Fatal("exact logical source", x.Name, e)
						}
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("deep", e, v.Issues)
					}
					t.Logf("ckingest707 dataset=%s ranks=%d direct=%v payload=%d host_bytes=%d new_blocks=%d new_nodes=%d wall=%s", dataset, ranks, direct, len(payload), hostBytes, stats.BlockBytes, stats.NodeBytes, elapsed)
				})
			}
		}
	}
}
func TestBacklogCheckpointIngestExternal707(t *testing.T) {
	out := os.Getenv("ZEROS3_BACKLOG_707_EXPORT")
	if out == "" {
		t.Skip("external fixture requested separately")
	}
	tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_707_BASE"))
	req, payload := stream707Payload(tt, 4)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	res, e := s.CheckpointIngest(t.Context(), bytes.NewReader(payload), req)
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.FileTreeOpenReader(res.Root.Tree, res.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	if e = os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 4; i++ {
		name := fmt.Sprintf("rank-%05d-of-%05d.safetensors", i, 4)
		f, e := rd.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, f.Info.Size)
		n, e := f.ReadAt(b, 0)
		if e != nil && e != io.EOF || n != len(b) {
			t.Fatal("native fixture", n, e)
		}
		if e = os.WriteFile(filepath.Join(out, name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
