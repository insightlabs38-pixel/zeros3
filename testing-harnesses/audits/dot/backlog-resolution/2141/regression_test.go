package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBacklogV2ConsolidatedRemoval2141(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/tmp/zs-resume/studies/2141"
	ctx := context.Background()
	var fix struct {
		Files   map[string]string
		Logical map[string]string
	}
	raw, e := os.ReadFile(base + "/fixture.json")
	must(e)
	must(json.Unmarshal(raw, &fix))
	for k, want := range fix.Files {
		b, e := os.ReadFile(filepath.Join(base, "actual", k))
		must(e)
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != want {
			t.Fatal("exact external source", k)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	first, e := s.ArrayImportDir(ctx, base+"/actual", "", "")
	must(e)
	check := func(gen uint64, removed string) {
		rd, e := s.FileTreeOpenReader(first.Tree, gen)
		must(e)
		defer rd.Close()
		exists := func(path string) bool { _, e := rd.Stat(path); return e == nil }
		for k, want := range fix.Files {
			gone := removed != "" && (k == removed || strings.HasPrefix(k, removed+"/"))
			if gone {
				if exists(k) {
					t.Fatal("removed native file still exists", gen, k)
				}
				continue
			}
			f, e := rd.Open(k)
			must(e)
			b := make([]byte, f.Info.Size)
			_, e = f.ReadAt(b, 0)
			must(e)
			if removed != "" && (k == ".zmetadata" || k == "nested/.zmetadata") {
				original, e := os.ReadFile(filepath.Join(base, "actual", k))
				must(e)
				var a, c map[string]any
				must(json.Unmarshal(original, &a))
				must(json.Unmarshal(b, &c))
				prefix := removed
				if k == "nested/.zmetadata" {
					prefix = strings.TrimPrefix(removed, "nested/")
				}
				m := a["metadata"].(map[string]any)
				for x := range m {
					if x == prefix || strings.HasPrefix(x, prefix+"/") {
						delete(m, x)
					}
				}
				if !reflect.DeepEqual(a, c) {
					t.Fatal("exact unrelated consolidated metadata", k, gen)
				}
			} else {
				h := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != want {
					t.Fatal("unchanged original physical file", gen, k)
				}
			}
		}
		for k, want := range fix.Logical {
			if removed != "" && (k == removed || strings.HasPrefix(k, removed+"/")) {
				if _, _, e := s.ArrayRead(first.Tree, gen, k, "", false); e == nil {
					t.Fatal("removed array readable", k)
				}
				continue
			}
			b, _, e := s.ArrayRead(first.Tree, gen, k, "", false)
			must(e)
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != want {
				t.Fatal("native logical exact", gen, k)
			}
		}
		q, e := s.ArrayCheck(first.Tree, gen, "", true)
		must(e)
		if q.Damaged != 0 {
			t.Fatal("native deep array check", q)
		}
		out, e := os.MkdirTemp(base, "native-")
		must(e)
		must(os.Remove(out))
		_, e = rd.Export("", out, false)
		must(e)
		t.Logf("actual native v2 consolidated generation=%d removed=%s output=%s", gen, removed, out)
	}
	check(first.Generation, "")
	a, e := s.ArrayChange(ctx, ArrayChange{Tree: first.Tree, Expect: first.Generation, Path: "nested/gzip-f", Remove: true})
	must(e)
	if a.Generation != first.Generation+1 || a.Files != 2 {
		t.Fatal("two consolidation indexes, one generation", a)
	}
	check(a.Generation, "nested/gzip-f")
	b, e := s.ArrayChange(ctx, ArrayChange{Tree: first.Tree, Expect: a.Generation, Path: "nested", Remove: true})
	must(e)
	if b.Generation != a.Generation+1 || b.Files != 1 {
		t.Fatal("root consolidation only", b)
	}
	check(b.Generation, "nested")
	check(first.Generation, "")
	broken := filepath.Join(t.TempDir(), "broken")
	must(os.Mkdir(broken, 0700))
	must(os.CopyFS(broken, os.DirFS(base+"/actual")))
	must(os.WriteFile(filepath.Join(broken, ".zmetadata"), []byte("{broken"), 0600))
	bad, e := s.ArrayImportDir(ctx, broken, "", "")
	must(e)
	if _, e = s.ArrayChange(ctx, ArrayChange{Tree: bad.Tree, Expect: bad.Generation, Path: "nested/gzip-f", Remove: true}); e == nil {
		t.Fatal("accepted malformed outer index")
	}
	gens, e := s.FileTreeGenerations(bad.Tree)
	must(e)
	if len(gens) != 1 || gens[0] != bad.Generation {
		t.Fatal("failed change published", gens)
	}
	rd, e := s.FileTreeOpenReader(bad.Tree, bad.Generation)
	must(e)
	f, e := rd.Open("nested/.zmetadata")
	must(e)
	v := make([]byte, f.Info.Size)
	_, e = f.ReadAt(v, 0)
	must(e)
	rd.Close()
	orig, e := os.ReadFile(base + "/actual/nested/.zmetadata")
	must(e)
	if !bytes.Equal(v, orig) {
		t.Fatal("staged inner consolidation mutated on failure")
	}
	plain := filepath.Join(t.TempDir(), "plain")
	must(os.Mkdir(plain, 0700))
	must(os.CopyFS(plain, os.DirFS(base+"/actual")))
	must(os.Remove(filepath.Join(plain, ".zmetadata")))
	must(os.Remove(filepath.Join(plain, "nested/.zmetadata")))
	p, e := s.ArrayImportDir(ctx, plain, "", "")
	must(e)
	p2, e := s.ArrayChange(ctx, ArrayChange{Tree: p.Tree, Expect: p.Generation, Path: "nested/gzip-f", Remove: true})
	must(e)
	if p2.Files != 0 {
		t.Fatal("invented index", p2)
	}
	rd, e = s.FileTreeOpenReader(p.Tree, p2.Generation)
	must(e)
	if _, e = rd.Stat(".zmetadata"); e == nil {
		t.Fatal("unexpected consolidation")
	}
	rd.Close()
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	q, e := s.Verify(true)
	must(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
	check(b.Generation, "nested")
}
