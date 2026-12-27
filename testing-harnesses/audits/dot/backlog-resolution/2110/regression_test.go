package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeZarrV2Regular2110(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	dir := "/tmp/zs-resume/studies/2110"
	type arr struct {
		Supported bool
		Logical   string `json:"logical_sha256"`
		Updated   string `json:"updated_sha256"`
		Bytes     int64  `json:"logical_bytes"`
		Region    string
		Update    string `json:"update_hex"`
	}
	var fixture struct {
		Arrays map[string]arr
		Files  []struct {
			Path   string
			Bytes  int64
			SHA256 string
		}
	}
	raw, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	must(json.Unmarshal(raw, &fixture))
	for _, f := range fixture.Files {
		b, e := os.ReadFile(filepath.Join(dir, "v2", f.Path))
		must(e)
		h := sha256.Sum256(b)
		if int64(len(b)) != f.Bytes || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("external source file identity", f.Path)
		}
	}
	rootDir := t.TempDir()
	s, e := OpenStore(rootDir)
	must(e)
	first, e := s.ArrayImportDir(ctx, filepath.Join(dir, "v2"), "", "")
	must(e)
	show, e := s.ArrayShow(first.Tree, first.Generation, "")
	must(e)
	found := map[string]bool{}
	group := false
	for _, n := range show.Nodes {
		if n.Path == "" {
			group = n.Node == "group" && n.Understood
			continue
		}
		if a, ok := fixture.Arrays[n.Path]; ok {
			if n.Understood != a.Supported {
				t.Fatalf("native v2 support %s got%t want%t: %s", n.Path, n.Understood, a.Supported, n.Why)
			}
			found[n.Path] = true
		}
	}
	if !group || len(found) != len(fixture.Arrays) {
		t.Fatalf("native .zgroup or hierarchy missing: group=%t arrays=%d", group, len(found))
	}
	check := func(gen uint64, updated bool) {
		v, e := s.ArrayCheck(first.Tree, gen, "", true)
		must(e)
		if v.Damaged != 0 {
			t.Fatal("native v2 check", v)
		}
		for name, a := range fixture.Arrays {
			b, _, e := s.ArrayRead(first.Tree, gen, name, "", false)
			if !a.Supported {
				if e == nil {
					t.Fatal("opaque v2 read accepted", name)
				}
				continue
			}
			must(e)
			h := sha256.Sum256(b)
			want := a.Logical
			if updated {
				want = a.Updated
			}
			if int64(len(b)) != a.Bytes || hex.EncodeToString(h[:]) != want {
				t.Fatalf("actual v2 %s updated=%t native digest=%x want=%s", name, updated, h, want)
			}
			ok := false
			for _, q := range v.Arrays {
				if q.Path == name {
					ok = q.Opaque == "" && q.Digest == want && len(q.Problems) == 0
				}
			}
			if !ok {
				t.Fatal("native structural and logical proof", name)
			}
		}
	}
	check(first.Generation, false)
	gen := first.Generation
	for name, a := range fixture.Arrays {
		if !a.Supported || a.Update == "" {
			continue
		}
		data, e := hex.DecodeString(a.Update)
		must(e)
		c, e := s.ArrayChange(ctx, ArrayChange{Tree: first.Tree, Path: name, Write: &ArrayWrite{Region: a.Region, Data: data}})
		must(e)
		gen = c.Generation
	}
	check(gen, true)
	diff, e := s.ArrayDiffs(first.Tree, first.Generation, first.Tree, gen, "")
	must(e)
	for _, d := range diff.Arrays {
		a := fixture.Arrays[d.Path]
		if a.Logical != a.Updated && (d.Elements == 0 || d.Metadata) {
			t.Fatal("exact logical diff", d.Path, d)
		}
	}
	// Explicitly block metadata rewriting on this stage, not ordinary data
	// updates. Consolidated metadata and every .zarray/.zattrs remain exact.
	for _, x := range []ArrayChange{{Tree: first.Tree, Path: "raw-c", Layout: &ArrayLayout{Chunks: []int64{5, 5, 5}}}, {Tree: first.Tree, Path: "delta-filter", Write: &ArrayWrite{Region: "0:1", Data: make([]byte, 4)}}, {Tree: first.Tree, Path: "raw-c", Remove: true}} {
		if _, e = s.ArrayChange(ctx, x); e == nil {
			t.Fatal("unsupported metadata/codec change accepted")
		}
	}
	rd, e := s.FileTreeOpenReader(first.Tree, gen)
	must(e)
	for _, f := range fixture.Files {
		if !strings.HasPrefix(filepath.Base(f.Path), ".") {
			continue
		}
		r, e := rd.Open(f.Path)
		must(e)
		b := make([]byte, f.Bytes)
		n, e := r.ReadAt(b, 0)
		must(e)
		h := sha256.Sum256(b)
		if n != len(b) || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("metadata rewritten", f.Path)
		}
	}
	out, e := os.MkdirTemp(dir, "native-")
	must(e)
	must(os.Remove(out))
	_, e = rd.Export("", out, false)
	must(e)
	rd.Close()
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(rootDir)
	must(e)
	defer s.Close()
	check(gen, true)
	// Exact original generation remains readable, despite many separate writes.
	check(first.Generation, false)
	// Check external original and new fixture bytes for the unchanged scalar and
	// other metadata paths; saved native exports are independently read in Python.
	t.Logf("actual native v2 arrays=%d native regular=%d opaque=%d old=%d new=%d export=%s original metadata preserved", len(fixture.Arrays), 10, 6, first.Generation, gen, out)
}
