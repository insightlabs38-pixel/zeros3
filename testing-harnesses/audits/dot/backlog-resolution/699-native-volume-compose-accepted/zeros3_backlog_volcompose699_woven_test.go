package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogVolumeComposeWoven699(t *testing.T) {
	tt := woven677Load(t, filepath.Join(os.Getenv("ZEROS3_BACKLOG_699_ROOT"), "fused684-study/qkv.safetensors"))
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dir := t.TempDir()
	woven677Write(t, filepath.Join(dir, "full"), tt, 1)
	r, e := s.CheckpointSave(filepath.Join(dir, "full"), "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	src := woven677Write(t, filepath.Join(dir, "ranked"), tt, 4)
	q, e := s.CheckpointSave(filepath.Join(dir, "ranked"), r.Root.Tree, 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	if !q.Root.woven || q.Stats.Woven == 0 {
		t.Fatal("native woven checkpoint source")
	}
	name := "rank-01.safetensors"
	w := src[name]
	sum := sha256.Sum256(w)
	got, e := s.VolumeCompose(t.Context(), VolumeComposeRequest{Version: 1, Sources: []ComposeSource{{Tree: q.Root.Tree, Generation: q.Root.Gen, Path: name}}, SHA256: hex.EncodeToString(sum[:])}, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil || got.Root == nil || got.Copied+got.Mapped != int64(len(w)) || got.Copied == 0 {
		t.Fatal("native woven fallback", got, e)
	}
	rd, e := s.VolumeOpenReader(got.Root.Volume, got.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	b := make([]byte, len(w))
	n, e := rd.ReadAt(b, 0)
	if e != nil && e != io.EOF || n != len(w) || !bytes.Equal(b, w) {
		t.Fatal("exact original rank file", n, e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	t.Logf("woven fallback target=%d mapped=%d copied=%d", len(w), got.Mapped, got.Copied)
}
