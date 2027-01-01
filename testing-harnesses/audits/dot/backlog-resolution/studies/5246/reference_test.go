package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestActualEightRankCut5246(t *testing.T) {
	src, dump := os.Getenv("ZS_CUT5246"), os.Getenv("ZS_DUMP5246")
	disk := t.TempDir()
	s, e := OpenStore(disk)
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	roots := []*FileTreeRoot{}
	receipts := []*CheckpointCutReceipt{}
	tree := ""
	var gen uint64
	for step := 0; step < 3; step++ {
		dir := filepath.Join(src, fmt.Sprintf("v%d", step))
		manifest, e := os.ReadFile(filepath.Join(src, fmt.Sprintf("v%d.manifest.json", step)))
		must(e)
		if step == 1 {
			bad := t.TempDir()
			for i := 0; i < 8; i++ {
				name := fmt.Sprintf("rank%d.safetensors", i)
				b, e := os.ReadFile(filepath.Join(dir, name))
				must(e)
				must(os.WriteFile(filepath.Join(bad, name), b, 0600))
			}
			old, e := os.ReadFile(filepath.Join(src, "v0", "rank0.safetensors"))
			must(e)
			cur, e := os.ReadFile(filepath.Join(dir, "rank0.safetensors"))
			must(e)
			if len(old) != len(cur) || bytes.Equal(old, cur) {
				t.Fatal("same size stale rank fixture")
			}
			must(os.WriteFile(filepath.Join(bad, "rank0.safetensors"), old, 0600))
			before, e := s.FileTreeGenerations(tree)
			must(e)
			if _, e = s.CheckpointSaveCut(bad, tree, gen, nil, manifest); e == nil {
				t.Fatal("mixed actual rank accepted")
			}
			after, e := s.FileTreeGenerations(tree)
			must(e)
			if !slices.Equal(before, after) {
				t.Fatal("mixed published")
			}
		}
		v, e := s.CheckpointSaveCut(dir, tree, gen, nil, manifest)
		must(e)
		if v.Cut == nil || v.Cut.Parts != 8 || v.Cut.Files != 8 || v.Cut.Step != uint64(step) || !v.Status.Complete {
			t.Fatal("actual cut receipt", v.Cut, v.Status)
		}
		tree, gen = v.Root.Tree, v.Root.Gen
		roots = append(roots, v.Root)
		receipts = append(receipts, v.Cut)
		c, e := s.CheckpointOpen(tree, gen)
		must(e)
		seen := false
		for _, tensor := range c.Tensors() {
			if tensor.Name == "state" {
				seen = true
				if tensor.Parts != 8 || len(tensor.Shape) != 0 {
					t.Fatal("rank-local tensors must not assert unproven whole shape", tensor.Parts, tensor.Shape)
				}
			}
		}
		if !seen {
			t.Fatal("rank tensor inventory")
		}
		must(c.Close())
		t.Logf("actual step=%d ranks=%d bytes=%d complete=%t", step, v.Cut.Parts, v.Cut.Bytes, v.Status.Complete)
	}
	must(s.Close())
	s, e = OpenStore(disk)
	must(e)
	defer s.Close()
	for step, root := range roots {
		dir := filepath.Join(src, fmt.Sprintf("v%d", step))
		manifest, e := os.ReadFile(filepath.Join(src, fmt.Sprintf("v%d.manifest.json", step)))
		must(e)
		p, e := s.CheckpointVerifyCut(tree, root.Gen, manifest)
		must(e)
		if !reflect.DeepEqual(p, receipts[step]) {
			t.Fatal("reopened exact receipt", step)
		}
		rd, e := s.FileTreeOpenReader(tree, root.Gen)
		must(e)
		dest := filepath.Join(dump, fmt.Sprintf("v%d", step))
		must(os.MkdirAll(dest, 0700))
		for i := 0; i < 8; i++ {
			name := fmt.Sprintf("rank%d.safetensors", i)
			want, e := os.ReadFile(filepath.Join(dir, name))
			must(e)
			info, e := rd.Stat(name)
			must(e)
			f, e := rd.Open(name)
			must(e)
			raw, e := io.ReadAll(io.NewSectionReader(f, 0, info.Size))
			must(e)
			if !bytes.Equal(raw, want) {
				t.Fatal("exported exact source rank", step, i)
			}
			must(os.WriteFile(filepath.Join(dest, name), raw, 0600))
			t.Logf("selected native export step=%d rank=%d bytes=%d sha=%x", step, i, len(raw), sha256.Sum256(raw))
		}
		must(rd.Close())
		must(os.WriteFile(filepath.Join(dump, fmt.Sprintf("v%d.manifest.json", step)), manifest, 0600))
	}
}
