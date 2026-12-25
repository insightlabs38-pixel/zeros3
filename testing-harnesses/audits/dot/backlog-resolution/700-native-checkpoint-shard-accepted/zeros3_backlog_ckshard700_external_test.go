package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogCheckpointShardExternal700(t *testing.T) {
	out := os.Getenv("ZEROS3_BACKLOG_700_EXPORT")
	if out == "" {
		t.Skip("external-reader fixture requested separately")
	}
	tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_700_BASE"))
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	host := t.TempDir()
	woven677Write(t, filepath.Join(host, "source"), tt, 1)
	r, e := s.CheckpointSave(filepath.Join(host, "source"), "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	woven677Write(t, filepath.Join(host, "woven"), tt, 8)
	v, e := s.CheckpointSave(filepath.Join(host, "woven"), r.Root.Tree, 0, nil, false, false)
	if e != nil || !v.Root.woven {
		t.Fatal("woven source", e)
	}
	result, e := s.CheckpointShard(t.Context(), v.Root.Tree, v.Root.Gen, 4, 1, "", "safetensors")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.FileTreeOpenReader(result.Root.Tree, result.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	if e = os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 4; i++ {
		name := fmt.Sprintf("rank-%05d.safetensors", i)
		f, e := rd.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		p := make([]byte, f.Info.Size)
		n, e := f.ReadAt(p, 0)
		if e != nil && e != io.EOF || n != len(p) {
			t.Fatal("native fixture", n, e)
		}
		if e = os.WriteFile(filepath.Join(out, name), p, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
