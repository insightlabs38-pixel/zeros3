package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogCheckpointShardLifecycle700(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_700_BASE"))
	if e != nil || len(raw) < 2048 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	host := t.TempDir()
	type tensor struct {
		name, dtype string
		shape       []int64
		data        []byte
	}
	tt := []tensor{{"cube", "BF16", []int64{4, 8, 16}, raw[:1024]}, {"vector", "U8", []int64{31}, raw[1024:1055]}, {"scalar", "U8", []int64{}, raw[1055:1056]}, {"empty", "BF16", []int64{0, 5}, nil}}
	header := map[string]any{}
	var body []byte
	for _, x := range tt {
		off := len(body)
		body = append(body, x.data...)
		header[x.name] = map[string]any{"dtype": x.dtype, "shape": x.shape, "data_offsets": []int{off, len(body)}}
	}
	hb, e := json.Marshal(header)
	if e != nil {
		t.Fatal(e)
	}
	for len(hb)%8 != 0 {
		hb = append(hb, ' ')
	}
	b := append(binary.LittleEndian.AppendUint64(nil, uint64(len(hb))), hb...)
	b = append(b, body...)
	if e = os.WriteFile(filepath.Join(host, "source.safetensors"), b, 0600); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	base, e := s.CheckpointSave(host, "", 0, nil, false, false)
	if e != nil {
		t.Fatal("source group", e)
	}
	validate := func(r *FileTreeRoot, only bool) {
		t.Helper()
		c, e := s.CheckpointOpen(r.Tree, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		if !c.Status().Complete {
			t.Fatal("complete output", c.Status())
		}
		expected := map[string]tensor{}
		for _, x := range tt {
			if !only || x.name == "cube" {
				expected[x.name] = x
			}
		}
		tensors := c.Tensors()
		if len(tensors) != len(expected) {
			t.Fatal("tensor selection", len(tensors), len(expected))
		}
		for _, x := range tensors {
			w, ok := expected[x.Name]
			if !ok || x.DType != w.dtype || !slices.Equal(x.Shape, w.shape) {
				t.Fatal("whole shape", x.Name, x.Shape, w.shape)
			}
			var got bytes.Buffer
			if e = c.Write(&got, &x, nil, nil); e != nil || !bytes.Equal(got.Bytes(), w.data) {
				t.Fatal("exact whole logical tensor", x.Name, e)
			}
		}
	}
	result, e := s.CheckpointShard(t.Context(), base.Root.Tree, 0, 4, 2, "", "")
	if e != nil || result.Root == nil || result.Copied+result.Mapped != int64(len(body)) {
		t.Fatal("native generic axis/lower rank", result, e)
	}
	validate(result.Root, false)
	rr, e := s.FileTreeOpenReader(result.Root.Tree, result.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for rank := 1; rank < 4; rank++ {
		f, e := rr.Open("rank-0000" + string(rune('0'+rank)) + ".safetensors")
		if e != nil {
			t.Fatal(e)
		}
		h := make([]byte, f.Info.Size)
		if _, e = f.ReadAt(h, 0); e != nil {
			t.Fatal(e)
		}
		hn := binary.LittleEndian.Uint64(h)
		var fields map[string]json.RawMessage
		if e = json.Unmarshal(h[8:8+hn], &fields); e != nil {
			t.Fatal(e)
		}
		if len(fields) != 2 || fields["cube"] == nil || fields["__metadata__"] == nil {
			t.Fatal("one rank carries scalar/vector/nonaxis only", fields)
		}
	}
	rr.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	prior, e := s.FileTrees()
	if e != nil {
		t.Fatal(e)
	}
	if got, e := s.CheckpointShard(ctx, base.Root.Tree, 0, 4, 2, "", ""); !errors.Is(e, context.Canceled) || got.Root != nil {
		t.Fatal("cancel leaves no root", got, e)
	}
	after, e := s.FileTrees()
	if e != nil || len(after) != len(prior) {
		t.Fatal("cancel did not publish a tree", e, len(after), len(prior))
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	// Exercise the actual CLI parser, exclusive open and dispatch, not a test-only command adapter.
	runCheckpoint([]string{"shard", "-store", dir, "-ranks", "2", "-axis", "1", "-match", "^cube$", base.Root.Tree})
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	ids, e := s.FileTrees()
	if e != nil || len(ids) != len(prior)+1 {
		t.Fatal("CLI published new checkpoint", e, len(ids))
	}
	var cli *FileTreeRoot
	for _, id := range ids {
		if !slices.Contains(prior, id) {
			cli, e = s.FileTreeRootAt(id, 0)
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	if cli == nil {
		t.Fatal("missing CLI output")
	}
	validate(cli, true)
	if e = s.FileTreeDelete(base.Root.Tree); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = gcCollect(dir, true); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	validate(result.Root, false)
	validate(cli, true)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep after source retirement", e, v.Issues)
	}
}
