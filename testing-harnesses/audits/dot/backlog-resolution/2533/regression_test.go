package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func testBloscLZActual2533(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2533"
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	var fix struct {
		Arrays map[string]struct {
			LogicalSHA string `json:"logical_sha256"`
			UpdatedSHA string `json:"updated_sha256"`
			Dtype      string
			Shape      []int64
		}
		Files []struct {
			Path   string
			Size   int
			SHA256 string
		}
	}
	must(json.Unmarshal(b, &fix))
	for _, f := range fix.Files {
		v, e := os.ReadFile(filepath.Join(dir, "v3", f.Path))
		must(e)
		h := sha256.Sum256(v)
		if len(v) != f.Size || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("actual producer file identity")
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.ArrayImportDir(context.Background(), filepath.Join(dir, "v3"), "", "")
	must(e)
	before := root.Generation
	check := func(s *Store, tree string, gen uint64, updated bool) {
		t.Helper()
		x, e := s.ArrayCheck(tree, gen, "", true)
		must(e)
		if x.Damaged != 0 || len(x.Arrays) != len(fix.Arrays) {
			t.Fatalf("complete actual arrays %+v", x)
		}
		for _, a := range x.Arrays {
			want, ok := fix.Arrays[a.Path]
			if !ok || a.Opaque != "" {
				t.Fatalf("actual opaque array %+v", a)
			}
			sha := want.LogicalSHA
			if updated {
				sha = want.UpdatedSHA
			}
			if a.Digest != sha {
				t.Fatalf("NumPy %s %s != %s", a.Path, a.Digest, sha)
			}
			t.Logf("actual v3 Blosc path=%s updated=%t stored-files=%d units=%d digest=%s", a.Path, updated, a.Files, a.Units, a.Digest)
		}
	}
	check(s, root.Tree, before, false)
	for _, name := range []string{"blosclz-byte", "blosclz-bit", "blosclz-multi", "blosclz-none-big", "sharded"} {
		q := fix.Arrays[name]
		data := []byte{}
		for i := 0; i < 3*4*6; i++ {
			if q.Dtype == "float32" {
				data = binary.LittleEndian.AppendUint32(data, math.Float32bits(17))
			} else {
				data = binary.LittleEndian.AppendUint16(data, 17)
			}
		}
		r, e := s.ArrayChange(context.Background(), ArrayChange{Tree: root.Tree, Path: name, Write: &ArrayWrite{Region: "1:4,2:6,3:9", Data: data}})
		must(e)
		if r.Generation <= before || r.Encoded == 0 {
			t.Fatalf("actual write %+v", r)
		}
	}
	check(s, root.Tree, 0, true)
	diff, e := s.ArrayDiffs(root.Tree, before, root.Tree, 0, "")
	must(e)
	if len(diff.Arrays) != 5 {
		t.Fatal("actual diff count")
	}
	rd, e := s.FileTreeOpenReader(root.Tree, 0)
	must(e)
	for name := range fix.Arrays {
		f, e := rd.Open(name + "/zarr.json")
		must(e)
		v := make([]byte, f.Info.Size)
		n, e := f.ReadAt(v, 0)
		must(e)
		if n != len(v) {
			t.Fatal("native metadata short")
		}
		src, e := os.ReadFile(filepath.Join(dir, "v3", name, "zarr.json"))
		must(e)
		if !bytes.Equal(v, src) {
			t.Fatal("ordinary write changed codec metadata")
		}
	}
	gen := rd.root.Gen
	commit := rd.root.Commitment()
	rd.Close()
	var bundle bytes.Buffer
	_, e = s.FileTreeBundleExport(root.Tree, gen, 0, &bundle, 2)
	must(e)
	destStore, e := OpenStore(t.TempDir())
	must(e)
	defer destStore.Close()
	imported, e := destStore.FileTreeBundleImport(bytes.NewReader(bundle.Bytes()), false)
	must(e)
	if imported.Root.Commitment() != commit {
		t.Fatal("exact bundle commitment")
	}
	check(destStore, imported.Root.Tree, imported.Root.Gen, true)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	v, e = destStore.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	out, e := os.MkdirTemp(dir, "native-")
	must(e)
	outReader, e := destStore.FileTreeOpenReader(imported.Root.Tree, imported.Root.Gen)
	must(e)
	_, e = outReader.Export("", filepath.Join(out, "restored"), false)
	must(e)
	outReader.Close()
	// Actual native emitted frames for external independent decoder, with
	// ordinary aligned/unaligned, random, repetitive and memcpy controls.
	framesDir := filepath.Join(out, "frames")
	must(os.Mkdir(framesDir, 0700))
	type frameResult struct {
		Name  string `json:"name"`
		SHA   string `json:"sha256"`
		Bytes int    `json:"bytes"`
	}
	var manifest []frameResult
	raw := make([]byte, 32768)
	rand.New(rand.NewSource(2533)).Read(raw)
	inputs := [][]byte{raw, raw[:32764], bytes.Repeat([]byte("abcdefgh"), 4096), make([]byte, 32768), []byte{7}}
	for _, cname := range []string{"blosclz"} {
		for _, sh := range []string{"noshuffle", "shuffle", "bitshuffle"} {
			for _, level := range []int{0, 3, 9} {
				for i, p := range inputs {
					cfg := arrayBloscOptions{cname: cname, shuffle: sh, typesize: 4, level: level, blocksize: 4096}
					code, e := arrayBloscEncode(p, cfg)
					must(e)
					r, e := arrayBloscDecode(code, int64(len(p)))
					must(e)
					if !bytes.Equal(r, p) {
						t.Fatal("native exact Blosc frame")
					}
					name := fmt.Sprintf("%s-%s-%d-%d.blosc", cname, sh, level, i)
					must(os.WriteFile(filepath.Join(framesDir, name), code, 0600))
					manifest = append(manifest, frameResult{name, fmt.Sprintf("%x", sha256.Sum256(p)), len(p)})
				}
			}
		}
	}
	j, e := json.MarshalIndent(manifest, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(out, "frames.json"), j, 0600))
	t.Logf("actual native Blosc five arrays written and exact ordinary bundle recovered, external fixture %s and %d frames", out, len(manifest))
}

func testBloscPrior2533(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2105"
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	var fix struct {
		Arrays map[string]struct {
			LogicalSHA string `json:"logical_sha256"`
			UpdatedSHA string `json:"updated_sha256"`
			Dtype      string
			Shape      []int64
		}
		Files []struct {
			Path   string
			Size   int
			SHA256 string
		}
	}
	must(json.Unmarshal(b, &fix))
	for _, f := range fix.Files {
		v, e := os.ReadFile(filepath.Join(dir, "v3", f.Path))
		must(e)
		h := sha256.Sum256(v)
		if len(v) != f.Size || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("actual producer file identity")
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.ArrayImportDir(context.Background(), filepath.Join(dir, "v3"), "", "")
	must(e)
	before := root.Generation
	check := func(s *Store, tree string, gen uint64, updated bool) {
		t.Helper()
		x, e := s.ArrayCheck(tree, gen, "", true)
		must(e)
		if x.Damaged != 0 || len(x.Arrays) != len(fix.Arrays) {
			t.Fatalf("complete actual arrays %+v", x)
		}
		for _, a := range x.Arrays {
			want, ok := fix.Arrays[a.Path]
			if !ok || a.Opaque != "" {
				t.Fatalf("actual opaque array %+v", a)
			}
			sha := want.LogicalSHA
			if updated {
				sha = want.UpdatedSHA
			}
			if a.Digest != sha {
				t.Fatalf("NumPy %s %s != %s", a.Path, a.Digest, sha)
			}
			t.Logf("actual v3 Blosc path=%s updated=%t stored-files=%d units=%d digest=%s", a.Path, updated, a.Files, a.Units, a.Digest)
		}
	}
	check(s, root.Tree, before, false)
	for _, name := range []string{"lz4-byte", "zstd-bit", "zstd-multi", "lz4-none-big", "sharded"} {
		q := fix.Arrays[name]
		data := []byte{}
		for i := 0; i < 3*4*6; i++ {
			if q.Dtype == "float32" {
				data = binary.LittleEndian.AppendUint32(data, math.Float32bits(17))
			} else {
				data = binary.LittleEndian.AppendUint16(data, 17)
			}
		}
		r, e := s.ArrayChange(context.Background(), ArrayChange{Tree: root.Tree, Path: name, Write: &ArrayWrite{Region: "1:4,2:6,3:9", Data: data}})
		must(e)
		if r.Generation <= before || r.Encoded == 0 {
			t.Fatalf("actual write %+v", r)
		}
	}
	check(s, root.Tree, 0, true)
	diff, e := s.ArrayDiffs(root.Tree, before, root.Tree, 0, "")
	must(e)
	if len(diff.Arrays) != 5 {
		t.Fatal("actual diff count")
	}
	rd, e := s.FileTreeOpenReader(root.Tree, 0)
	must(e)
	for name := range fix.Arrays {
		f, e := rd.Open(name + "/zarr.json")
		must(e)
		v := make([]byte, f.Info.Size)
		n, e := f.ReadAt(v, 0)
		must(e)
		if n != len(v) {
			t.Fatal("native metadata short")
		}
		src, e := os.ReadFile(filepath.Join(dir, "v3", name, "zarr.json"))
		must(e)
		if !bytes.Equal(v, src) {
			t.Fatal("ordinary write changed codec metadata")
		}
	}
	gen := rd.root.Gen
	commit := rd.root.Commitment()
	rd.Close()
	var bundle bytes.Buffer
	_, e = s.FileTreeBundleExport(root.Tree, gen, 0, &bundle, 2)
	must(e)
	destStore, e := OpenStore(t.TempDir())
	must(e)
	defer destStore.Close()
	imported, e := destStore.FileTreeBundleImport(bytes.NewReader(bundle.Bytes()), false)
	must(e)
	if imported.Root.Commitment() != commit {
		t.Fatal("exact bundle commitment")
	}
	check(destStore, imported.Root.Tree, imported.Root.Gen, true)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	v, e = destStore.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	out, e := os.MkdirTemp(dir, "native-")
	must(e)
	outReader, e := destStore.FileTreeOpenReader(imported.Root.Tree, imported.Root.Gen)
	must(e)
	_, e = outReader.Export("", filepath.Join(out, "restored"), false)
	must(e)
	outReader.Close()
	// Actual native emitted frames for external independent decoder, with
	// ordinary aligned/unaligned, random, repetitive and memcpy controls.
	framesDir := filepath.Join(out, "frames")
	must(os.Mkdir(framesDir, 0700))
	type frameResult struct {
		Name  string `json:"name"`
		SHA   string `json:"sha256"`
		Bytes int    `json:"bytes"`
	}
	var manifest []frameResult
	raw := make([]byte, 32768)
	rand.New(rand.NewSource(2105)).Read(raw)
	inputs := [][]byte{raw, raw[:32764], bytes.Repeat([]byte("abcdefgh"), 4096), make([]byte, 32768), []byte{7}}
	for _, cname := range []string{"lz4", "lz4hc", "zstd"} {
		for _, sh := range []string{"noshuffle", "shuffle", "bitshuffle"} {
			for _, level := range []int{0, 3, 9} {
				for i, p := range inputs {
					cfg := arrayBloscOptions{cname: cname, shuffle: sh, typesize: 4, level: level, blocksize: 4096}
					code, e := arrayBloscEncode(p, cfg)
					must(e)
					r, e := arrayBloscDecode(code, int64(len(p)))
					must(e)
					if !bytes.Equal(r, p) {
						t.Fatal("native exact Blosc frame")
					}
					name := fmt.Sprintf("%s-%s-%d-%d.blosc", cname, sh, level, i)
					must(os.WriteFile(filepath.Join(framesDir, name), code, 0600))
					manifest = append(manifest, frameResult{name, fmt.Sprintf("%x", sha256.Sum256(p)), len(p)})
				}
			}
		}
	}
	j, e := json.MarshalIndent(manifest, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(out, "frames.json"), j, 0600))
	t.Logf("actual native Blosc five arrays written and exact ordinary bundle recovered, external fixture %s and %d frames", out, len(manifest))
}

func TestBacklogNativeBloscLZ2533(t *testing.T) {
	t.Run("new", testBloscLZActual2533)
	t.Run("prior", testBloscPrior2533)
}
