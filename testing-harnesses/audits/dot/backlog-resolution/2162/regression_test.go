package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBacklogSparseV2ShapeConsolidated2162(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/2162"
	ctx := context.Background()
	type reg struct{ Region, SHA256 string }
	type arr struct {
		Shape, Shrink, Grow []int64
		OldSHA              string `json:"old_sha"`
		ShrinkSHA           string `json:"shrink_sha"`
		GrownSHA            string `json:"grown_sha"`
		Regions             map[string][]reg
	}
	var fx struct {
		Files  map[string]string
		Arrays map[string]arr
	}
	raw, e := os.ReadFile(base + "/fixture.json")
	must(e)
	must(json.Unmarshal(raw, &fx))
	for k, want := range fx.Files {
		b, e := os.ReadFile(filepath.Join(base, "actual", k))
		must(e)
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != want {
			t.Fatal("pinned actual source", k)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	first, e := s.ArrayImportDir(ctx, base+"/actual", "", "")
	must(e)
	check := func(gen uint64, name, phase string) {
		q := fx.Arrays[name]
		want := q.OldSHA
		shape := q.Shape
		if phase == "shrink" {
			want = q.ShrinkSHA
			shape = q.Shrink
		}
		if phase == "grow" {
			want = q.GrownSHA
			shape = q.Grow
		}
		f, e := s.arrayOpen(first.Tree, gen)
		must(e)
		a, e := f.array(name)
		must(e)
		if !reflect.DeepEqual(a.shape, shape) {
			t.Fatal("actual direct shape", name, phase, a.shape, shape)
		}
		f.close()
		if name == "huge" {
			for _, r := range q.Regions[phase] {
				b, _, e := s.ArrayRead(first.Tree, gen, name, r.Region, false)
				must(e)
				h := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != r.SHA256 {
					t.Fatal("actual huge sparse range", phase, r)
				}
			}
		} else {
			b, _, e := s.ArrayRead(first.Tree, gen, name, "", false)
			must(e)
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != want {
				t.Fatalf("actual logical %s %s got=%x want=%s", name, phase, h, want)
			}
		}
		checked, e := s.ArrayCheck(first.Tree, gen, name, name != "huge")
		must(e)
		if checked.Damaged != 0 {
			t.Fatal("actual array deep", name, checked)
		}
		rd, e := s.FileTreeOpenReader(first.Tree, gen)
		must(e)
		defer rd.Close()
		read := func(k string) ([]byte, error) {
			f, e := rd.Open(k)
			if e != nil {
				return nil, e
			}
			b := make([]byte, f.Info.Size)
			_, e = f.ReadAt(b, 0)
			return b, e
		}
		direct, e := read(path.Join(name, ".zarray"))
		must(e)
		for _, dir := range []string{"", "nested"} {
			if dir != "" && !strings.HasPrefix(name, dir+"/") {
				continue
			}
			b, e := read(path.Join(dir, ".zmetadata"))
			must(e)
			var meta struct{ Metadata map[string]json.RawMessage }
			must(json.Unmarshal(b, &meta))
			rel := name
			if dir != "" {
				rel = strings.TrimPrefix(name, dir+"/")
			}
			var x, y any
			must(json.Unmarshal(direct, &x))
			must(json.Unmarshal(meta.Metadata[path.Join(rel, ".zarray")], &y))
			if !reflect.DeepEqual(x, y) {
				t.Fatal("direct/consolidated metadata mismatch", dir, name, phase)
			}
			// Unrelated retained keep metadata is exact in the outer consolidation.
			if dir == "" {
				o, e := os.ReadFile(base + "/actual/.zmetadata")
				must(e)
				var q struct{ Metadata map[string]json.RawMessage }
				must(json.Unmarshal(o, &q))
				must(json.Unmarshal(q.Metadata["keep/.zarray"], &x))
				must(json.Unmarshal(meta.Metadata["keep/.zarray"], &y))
				if !reflect.DeepEqual(x, y) {
					t.Fatal("unrelated metadata changed")
				}
			}
		}
	}
	gen := first.Generation
	for _, n := range []string{"nested/gzip-f", "raw-c", "sparse", "external-clipped", "huge", "keep"} {
		check(gen, n, "old")
	}
	for _, n := range []string{"nested/gzip-f", "raw-c", "sparse", "external-clipped", "huge"} {
		q := fx.Arrays[n]
		for _, phase := range []string{"shrink", "grow"} {
			if n == "external-clipped" && phase == "shrink" {
				continue
			}
			shape := q.Shrink
			if phase == "grow" {
				shape = q.Grow
			}
			z, e := s.ArrayChange(ctx, ArrayChange{Tree: first.Tree, Expect: gen, Path: n, Layout: &ArrayLayout{Shape: shape}})
			must(e)
			if z.Generation != gen+1 {
				t.Fatal("one atomic generation", n, phase, z)
			}
			gen = z.Generation
			check(gen, n, phase)
			check(first.Generation, n, "old")
			t.Logf("actual native v2 shape %s %s generation=%d files=%d removed=%d encoded=%d kept=%d", n, phase, gen, z.Files, z.Removed, z.Encoded, z.Kept)
			if gen == first.Generation+1 || phase == "grow" && n == "huge" {
				rd, e := s.FileTreeOpenReader(first.Tree, gen)
				must(e)
				out, e := os.MkdirTemp(base, "native-")
				must(e)
				must(os.Remove(out))
				_, e = rd.Export("", out, false)
				must(e)
				rd.Close()
				t.Logf("actual external export %s generation=%d output=%s", phase, gen, out)
				// Label exports for exact independent postcondition.
				data, e := json.Marshal(map[string]string{"phase": phase, "node": n})
				must(e)
				must(os.WriteFile(out+".receipt.json", data, 0600))
			}
		}
	}
	// The no-op shape change must retain the exact current generation.
	same, e := s.ArrayChange(ctx, ArrayChange{Tree: first.Tree, Expect: gen, Path: "raw-c", Layout: &ArrayLayout{Shape: fx.Arrays["raw-c"].Grow}})
	must(e)
	if same.Generation != gen {
		t.Fatal("shape no-op changed generation", same)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	for _, n := range []string{"nested/gzip-f", "raw-c", "sparse", "external-clipped", "huge"} {
		check(gen, n, "grow")
		check(first.Generation, n, "old")
	}
	check(gen, "keep", "old")
}
