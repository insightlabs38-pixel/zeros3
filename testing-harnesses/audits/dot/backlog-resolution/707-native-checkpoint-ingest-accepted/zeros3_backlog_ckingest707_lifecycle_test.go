package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogCheckpointIngestLifecycle707(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_707_BASE"))
	if e != nil || len(raw) < 2048 {
		t.Fatal(e)
	}
	type tensor struct {
		decl CheckpointStreamTensor
		data []byte
	}
	cube, vec, scalar := raw[:1024], raw[1024:1055], raw[1055:1056]
	tt := []tensor{{CheckpointStreamTensor{"vector", "U8", []int64{31}, 0}, vec}, {CheckpointStreamTensor{"cube", "BF16", []int64{4, 8, 16}, 2}, cube}, {CheckpointStreamTensor{"scalar", "U8", []int64{}, -1}, scalar}, {CheckpointStreamTensor{"empty", "BF16", []int64{0, 5}, 0}, nil}}
	req := CheckpointStreamRequest{Version: 1, Ranks: 4}
	for _, x := range tt {
		req.Tensors = append(req.Tensors, x.decl)
	}
	// Independent documented element-width/name ordering: cube, empty, scalar, vector.
	var p []byte
	for r := 0; r < 4; r++ {
		for row := 0; row < 4*8; row++ {
			p = append(p, cube[row*32+r*8:row*32+(r+1)*8]...)
		}
		if r == 0 {
			p = append(p, scalar...)
		}
		p = append(p, vec[31*r/4:31*(r+1)/4]...)
	}
	sum := sha256.Sum256(p)
	req.SHA256 = hex.EncodeToString(sum[:])
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	res, e := s.CheckpointIngest(t.Context(), bytes.NewReader(p), req)
	if e != nil || res.Root == nil || res.Payload != int64(len(p)) || res.SHA256 != req.SHA256 {
		t.Fatal("native multi-axis per tensor", res, e)
	}
	verify := func(root *FileTreeRoot) {
		c, e := s.CheckpointOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		if !c.Status().Complete {
			t.Fatal(c.Status())
		}
		want := map[string]tensor{}
		for _, x := range tt {
			want[x.decl.Name] = x
		}
		for _, x := range c.Tensors() {
			w, ok := want[x.Name]
			if !ok || x.DType != w.decl.DType || !slices.Equal(x.Shape, w.decl.Shape) {
				t.Fatal("actual exact shape", x.Name, x.Shape)
			}
			var b bytes.Buffer
			if e = c.Write(&b, &x, nil, nil); e != nil || !bytes.Equal(b.Bytes(), w.data) {
				t.Fatal("actual exact logical body", x.Name, e)
			}
			delete(want, x.Name)
		}
		if len(want) != 0 {
			t.Fatal("inventory")
		}
	}
	verify(res.Root)
	without := req
	without.SHA256 = ""
	computed, e := s.CheckpointIngest(t.Context(), bytes.NewReader(p), without)
	if e != nil || computed.Root == nil || computed.SHA256 != req.SHA256 {
		t.Fatal("computed stream identity", computed, e)
	}
	verify(computed.Root)
	before, e := s.FileTrees()
	if e != nil {
		t.Fatal(e)
	}
	for _, input := range [][]byte{p[:len(p)-1], append(bytes.Clone(p), 1)} {
		if got, e := s.CheckpointIngest(t.Context(), bytes.NewReader(input), req); e == nil || got.Root != nil {
			t.Fatal("ordinary payload extent refusal", got, e)
		}
	}
	bad := req
	bad.SHA256 = hex.EncodeToString(make([]byte, 32))
	if got, e := s.CheckpointIngest(t.Context(), bytes.NewReader(p), bad); e == nil || got.Root != nil {
		t.Fatal("ordinary digest refusal", got, e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, e := s.CheckpointIngest(ctx, bytes.NewReader(p), req); !errors.Is(e, context.Canceled) || got.Root != nil {
		t.Fatal("cancel", got, e)
	}
	after, e := s.FileTrees()
	if e != nil || len(after) != len(before) {
		t.Fatal("failed stream publication", e, len(after), len(before))
	}
	meta, e := json.Marshal(req)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "recipe.json")
	if e = os.WriteFile(path, meta, 0600); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = s.checkpointIngestCommand(path, bytes.NewReader(p), &out); e != nil {
		t.Fatal("CLI stream handler", e)
	}
	after, e = s.FileTrees()
	if e != nil || len(after) != len(before)+1 {
		t.Fatal("new CLI root", e)
	}
	var cli *FileTreeRoot
	for _, id := range after {
		if !slices.Contains(before, id) {
			cli, e = s.FileTreeRootAt(id, 0)
			if e != nil {
				t.Fatal(e)
			}
		}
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
	verify(res.Root)
	verify(cli)
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep after rejected staging GC/reopen", e, v.Issues)
	}
}
