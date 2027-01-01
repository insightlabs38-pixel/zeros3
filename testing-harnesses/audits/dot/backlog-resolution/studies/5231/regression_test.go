package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func copyCut5231(t *testing.T, src, dst string) {
	t.Helper()
	e := os.MkdirAll(dst, 0700)
	if e != nil {
		t.Fatal(e)
	}
	files, e := os.ReadDir(src)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range files {
		if !f.Type().IsRegular() {
			t.Fatal("fixture file type")
		}
		b, e := os.ReadFile(filepath.Join(src, f.Name()))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dst, f.Name()), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
func TestActualCheckpointCut5231(t *testing.T) {
	path := filepath.Join(os.Getenv("ZS_ROOT5231"), "fixtures/iceberg5230-checkpoints")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(v int) []byte {
		b, e := os.ReadFile(filepath.Join(path, fmt.Sprintf("v%d.manifest.json", v)))
		must(e)
		return b
	}
	var first *FileTreeRoot
	var receipts []*CheckpointCutReceipt
	tree := ""
	var head uint64
	failAtHead := func(d string, manifest []byte, expect uint64) {
		t.Helper()
		before, e := s.FileTrees()
		must(e)
		var gens []uint64
		if tree != "" {
			gens, e = s.FileTreeGenerations(tree)
			must(e)
		}
		if _, e = s.CheckpointSaveCut(d, tree, expect, nil, manifest); e == nil {
			t.Fatal("unexpected successful cut")
		}
		after, e := s.FileTrees()
		must(e)
		if !slices.Equal(before, after) {
			t.Fatal("published tree on rejection")
		}
		if tree != "" {
			g, e := s.FileTreeGenerations(tree)
			must(e)
			if !slices.Equal(g, gens) {
				t.Fatal("published generation on rejection")
			}
		}
	}
	for v := 1; v <= 3; v++ {
		d := filepath.Join(path, fmt.Sprintf("v%d", v))
		m := read(v)
		if v == 2 {
			bad := t.TempDir()
			copyCut5231(t, d, bad)
			// Same-size independently valid Safetensors rank0 from earlier step,
			// so host path/size passes. Native staged exact SHA must reject.
			old, e := os.ReadFile(filepath.Join(path, "v1", "rank0.safetensors"))
			must(e)
			current, e := os.ReadFile(filepath.Join(bad, "rank0.safetensors"))
			must(e)
			if len(old) != len(current) || bytes.Equal(old, current) {
				t.Fatal("same-size actual mixed control", len(old), len(current))
			}
			must(os.WriteFile(filepath.Join(bad, "rank0.safetensors"), old, 0600))
			failAtHead(bad, m, head)
			must(os.WriteFile(filepath.Join(bad, "rank0.safetensors"), current, 0600))
			must(os.WriteFile(filepath.Join(bad, "extra.safetensors"), old, 0600))
			failAtHead(bad, m, head)
			must(os.Remove(filepath.Join(bad, "extra.safetensors")))
			must(os.Remove(filepath.Join(bad, "rank0.safetensors")))
			failAtHead(bad, m, head)
			must(os.WriteFile(filepath.Join(bad, "rank0.safetensors"), current, 0600))
			must(os.Symlink("rank0.safetensors", filepath.Join(bad, "link")))
			failAtHead(bad, m, head)
			must(os.Remove(filepath.Join(bad, "link")))
			var raw ckCutManifest
			must(json.Unmarshal(m, &raw))
			wrong := uint64(999)
			raw.Parts[1].Step = &wrong
			b, e := json.Marshal(raw)
			must(e)
			failAtHead(d, b, head)
			must(json.Unmarshal(m, &raw))
			raw.Parts[1].Files[0].Path = raw.Parts[0].Files[0].Path
			b, e = json.Marshal(raw)
			must(e)
			failAtHead(d, b, head)
			failAtHead(d, bytes.Replace(m, []byte(`"version":1`), []byte(`"version":1,"version":1`), 1), head)
			for _, alias := range [][2]string{{`"format"`, `"Format"`}, {`"step"`, `"Step"`}, {`"path"`, `"Path"`}, {`"sha256"`, `"SHA256"`}, {`"version":1`, `"version":1,"Version":1`}} {
				changed := bytes.Replace(m, []byte(alias[0]), []byte(alias[1]), 1)
				if bytes.Equal(changed, m) {
					t.Fatal("alias control unchanged")
				}
				failAtHead(d, changed, head)
			}

			failAtHead(d, m, head+1)
		}
		result, e := s.CheckpointSaveCut(d, tree, head, nil, m)
		must(e)
		if result.Root == nil || result.Cut == nil || !result.Status.Complete || result.Cut.Step != uint64(v-1) || result.Cut.Parts != 2 || result.Cut.Files != 2 || result.Cut.RootCommitment != fmt.Sprintf("%x", result.Root.commit) {
			t.Fatal("receipt", result.Cut)
		}
		if v == 1 {
			first = result.Root
		}
		tree = result.Root.Tree
		head = result.Root.Gen
		receipts = append(receipts, result.Cut)
		got, e := s.CheckpointVerifyCut(tree, head, m)
		must(e)
		if !reflect.DeepEqual(got, result.Cut) {
			t.Fatal("receipt replay", got, result.Cut)
		}
		t.Logf("actual producer step=%d files=%d bytes=%d exact cut and native tensor completeness", result.Cut.Step, result.Cut.Files, result.Cut.Bytes)
	}
	old, e := s.CheckpointVerifyCut(tree, first.Gen, read(1))
	must(e)
	if !reflect.DeepEqual(old, receipts[0]) {
		t.Fatal("old generation cut")
	}
	if _, e = s.CheckpointVerifyCut(tree, head, read(1)); e == nil {
		t.Fatal("wrong manifest accepted")
	}
	// Exact pinned historical recheck after reopen.
	root := s.root
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	old, e = s.CheckpointVerifyCut(tree, first.Gen, read(1))
	must(e)
	if !reflect.DeepEqual(old, receipts[0]) {
		t.Fatal("reopened old receipt")
	}
}
func TestCheckpointCutCLIHelper5231(t *testing.T) {
	if os.Getenv("ZS_CUT5231") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runCheckpoint(os.Args[i+1:])
	os.Exit(0)
}
func TestCheckpointCutCLI5231(t *testing.T) {
	root := filepath.Join(os.Getenv("ZS_ROOT5231"), "fixtures/iceberg5230-checkpoints")
	dir := t.TempDir()
	// initialize store before CLI to use exact established offline lock path.
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cli := func(ok bool, args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestCheckpointCutCLIHelper5231$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_CUT5231=1")
		b, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	manifest := filepath.Join(root, "v1.manifest.json")
	b := cli(true, "save-cut", filepath.Join(root, "v1"), "-manifest", manifest, "-store", dir)
	var r CheckpointResult
	if e = json.Unmarshal(b, &r); e != nil || r.Root == nil || r.Cut == nil {
		t.Fatal("save output", e, string(b))
	}
	got := cli(true, "verify-cut", r.Root.Tree, "-manifest", manifest, "-store", dir, "-gen", fmt.Sprint(r.Cut.Generation))
	var x CheckpointCutReceipt
	if e = json.Unmarshal(got, &x); e != nil || !reflect.DeepEqual(&x, r.Cut) {
		t.Fatal("verified cut", e, x, r.Cut)
	}
	cli(false, "verify-cut", r.Root.Tree, "-store", dir, "-manifest", filepath.Join(root, "v2.manifest.json"))
	cli(false, "verify-cut", r.Root.Tree, "-endpoint", "http://127.0.0.1:1", "-manifest", manifest)
}
