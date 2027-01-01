package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestDeriveJSONProjection5070(t *testing.T) {
	ctx := context.Background()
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
	must(s.CreateBucket("derive-json"))
	root := os.Getenv("ZS_ROOT5070")
	files := []struct {
		bucket, path, hash string
		keys               []string
	}{
		{"pypi.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz", "2c6fc6e64b343ae7a169cb163ae128e93798ab0245fd0aae651183f60b8763c2", []string{"v", "not-present", "project", "t"}},
		{"record.jsonl.gz", "fixtures/sqlite5003/base.jsonl.gz", "9dfc6822c0c3b68b858ea5a3c2834bafc62565af63161f27d8f3c290f467aa95", []string{"missing", "key"}},
		{"sidecar.jsonl.gz", "fixtures/sidecar5015/base.jsonl.gz", "7498fd85b14e0c70a925f3105f34b7748ff57210d2636c7bc8c7345d878b8818", []string{"value", "key"}},
	}
	original := map[string][]byte{}
	recipe := &DeriveRecipe{Version: 2, Inputs: []DeriveInput{{Name: "input", Bucket: "derive-json"}}}
	for _, x := range files {
		b, e := os.ReadFile(filepath.Join(root, x.path))
		must(e)
		original[x.bucket] = b
		_, e = s.PutObject("derive-json", x.bucket, b, "", nil)
		must(e)
		recipe.Steps = append(recipe.Steps, DeriveStep{Input: "input", Op: "jsonl-project", Include: []string{x.bucket}, JSONProjection: &DeriveJSONProjection{Keys: x.keys, Codec: "gzip"}})
	}
	_, e = s.PutObject("derive-json", "pypi-mirror.jsonl.gz", original["pypi.jsonl.gz"], "", nil)
	must(e)
	recipe.Steps[0].Include = []string{"pypi*.jsonl.gz"}
	gz, e := gzip.NewReader(bytes.NewReader(original["sidecar.jsonl.gz"]))
	must(e)
	plain, e := io.ReadAll(gz)
	must(e)
	must(gz.Close())
	_, e = s.PutObject("derive-json", "plain.jsonl", plain, "", nil)
	must(e)
	recipe.Steps = append(recipe.Steps, DeriveStep{Input: "input", Op: "jsonl-project", Include: []string{"plain.jsonl"}, JSONProjection: &DeriveJSONProjection{Keys: []string{"key", "value"}, Codec: "none"}})

	a, e := s.Derive(ctx, &DeriveRequest{Version: 1, New: true, Operation: newUUIDv7(), Recipe: recipe})
	must(e)
	if !a.Complete || a.Version != 2 || a.Work.Made != 4 || a.Work.Moved != 1 || a.Units != 5 {
		t.Fatalf("first %+v", a)
	}
	verify := func(r *DeriveResult) {
		t.Helper()
		proof, e := s.DeriveVerify(r.Series, r.Generation)
		must(e)
		if !proof.OK {
			t.Fatal(proof)
		}
		rd, e := s.FileTreeOpenReader(r.Output.Tree, r.Output.Generation)
		must(e)
		defer rd.Close()
		for _, x := range files {
			names := []string{x.bucket[:len(x.bucket)-3]}
			if x.bucket == "pypi.jsonl.gz" {
				names = append(names, "pypi-mirror.jsonl")
			}
			if x.bucket == "sidecar.jsonl.gz" {
				names = append(names, "plain.jsonl")
			}
			for _, p := range names {
				f, e := rd.Open(p)
				must(e)
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				h := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != x.hash {
					t.Fatal("native projection mismatch", p, hex.EncodeToString(h[:]))
				}
				if e = os.WriteFile(filepath.Join(os.Getenv("ZS_DERIVE5070"), p), b, 0644); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	verify(a)
	same, e := s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7()})
	must(e)
	if !same.Present || same.Generation != a.Generation {
		t.Fatal("repeat", same.Work)
	}
	verify(same)
	// Corrupted late gzip must not publish a complete or partial current
	// generation under the default checkpoint threshold.
	bad := bytes.Clone(original["pypi.jsonl.gz"])
	bad[len(bad)-7] ^= 1
	_, e = s.PutObject("derive-json", "pypi.jsonl.gz", bad, "", nil)
	must(e)
	if _, e = s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7()}); e == nil {
		t.Fatal("bad gzip accepted")
	}
	head, e := s.DeriveAt(a.Series, 0)
	must(e)
	if head.Generation != same.Generation || head.Commitment != same.Commitment {
		t.Fatal("failed operation advanced head")
	}
	verify(head)
	_, e = s.PutObject("derive-json", "pypi.jsonl.gz", original["pypi.jsonl.gz"], "", nil)
	must(e)
	// Recipe budget identity must not reuse a previously produced larger file.
	limited := *recipe
	limited.Steps = append([]DeriveStep(nil), recipe.Steps...)
	p := *limited.Steps[0].JSONProjection
	p.OutputBytes = 64
	limited.Steps[0].JSONProjection = &p
	if _, e = s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7(), Recipe: &limited}); e == nil {
		t.Fatal("new budget bypassed by reuse")
	}
	head, e = s.DeriveAt(a.Series, 0)
	must(e)
	if head.Generation != same.Generation {
		t.Fatal("budget failure advanced head")
	}
	verify(head)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
func TestDeriveJSONVersion5070(t *testing.T) {
	v1 := DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "input", Bucket: "source"}}, Steps: []DeriveStep{{Input: "input", Op: "copy"}}}
	if e := v1.check(); e != nil {
		t.Fatal(e)
	}
	if v1.id() != v1.stockID5070() {
		t.Fatal("v1 changed")
	}
	v2 := DeriveRecipe{Version: 2, Inputs: []DeriveInput{{Name: "input", Bucket: "source"}}, Steps: []DeriveStep{{Input: "input", Op: "parquet-project", Projection: &DeriveProjection{Columns: []string{"a"}, Groups: []int{0}}}}}
	if e := v2.check(); e != nil {
		t.Fatal(e)
	}
	if v2.id() != v2.parentID5070() {
		t.Fatal("parent parquet v2 identity changed")
	}
	mk := func(keys []string) *DeriveRecipe {
		return &DeriveRecipe{Version: 2, Inputs: []DeriveInput{{Name: "input", Bucket: "source"}}, Steps: []DeriveStep{{Input: "input", Op: "jsonl-project", JSONProjection: &DeriveJSONProjection{Keys: keys}}}}
	}
	a, b := mk([]string{"b", "a"}), mk([]string{"a", "b"})
	if e := a.check(); e != nil {
		t.Fatal(e)
	}
	if e := b.check(); e != nil {
		t.Fatal(e)
	}
	if a.id() != b.id() {
		t.Fatal("canonical selector")
	}
	b.Steps[0].JSONProjection.OutputBytes = 64
	if a.id() == b.id() {
		t.Fatal("budget identity")
	}
	empty := mk([]string{})
	if e := empty.check(); e != nil {
		t.Fatal(e)
	}
	if empty.id() == a.id() {
		t.Fatal("empty identity")
	}
	for _, x := range []*DeriveRecipe{mk(nil), mk([]string{"a", "a"})} {
		if x.check() == nil {
			t.Fatal("bad selector")
		}
	}
	a.Version = 1
	if a.check() == nil {
		t.Fatal("v1 accepts json projection")
	}
}
