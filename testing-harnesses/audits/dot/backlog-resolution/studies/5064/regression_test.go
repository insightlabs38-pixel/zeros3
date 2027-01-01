package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDeriveProjectionVersion5064(t *testing.T) {
	old := DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "Input", Bucket: "source"}}, Steps: []DeriveStep{{Input: "Input", Op: "copy", Include: []string{"*.parquet"}, To: "out"}}}
	if e := old.check(); e != nil {
		t.Fatal(e)
	}
	if old.id() != old.stockID5064() {
		t.Fatal("old exact recipe identity")
	}
	mk := func(g []int) DeriveRecipe {
		return DeriveRecipe{Version: 2, Inputs: []DeriveInput{{Name: "input", Bucket: "source"}}, Steps: []DeriveStep{{Input: "input", Op: "parquet-project", Projection: &DeriveProjection{Columns: []string{"z", "a"}, Groups: g}}}}
	}
	a, b := mk(nil), mk([]int{})
	if e := a.check(); e != nil {
		t.Fatal(e)
	}
	if e := b.check(); e != nil {
		t.Fatal(e)
	}
	if a.id() == b.id() || !slices.Equal(a.Steps[0].Projection.Columns, []string{"a", "z"}) {
		t.Fatal("projection canonicalization or nil/empty groups")
	}
	bad := mk(nil)
	bad.Version = 1
	if bad.check() == nil {
		t.Fatal("legacy projection recipe")
	}
	bad = mk(nil)
	bad.Steps[0].Projection.Columns = []string{"x", "x"}
	if bad.check() == nil {
		t.Fatal("duplicate columns")
	}
	bad = mk([]int{2, 1})
	if bad.check() == nil {
		t.Fatal("unordered groups")
	}
}
func TestDeriveParquetProjection5064(t *testing.T) {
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
	root := os.Getenv("ZS_SELECT5039")
	out := os.Getenv("ZS_DERIVE5064")
	ow, e := os.ReadFile(filepath.Join(root, "owid-zstd.parquet"))
	must(e)
	goRaw, e := os.ReadFile(filepath.Join(root, "go-zstd.parquet"))
	must(e)
	changed, e := os.ReadFile(filepath.Join("/tmp/zs-derive5063", "owid-zstd-unselected-change.parquet"))
	must(e)
	must(s.CreateBucket("derive-projection"))
	put := func(name string, b []byte) { _, e = s.PutObject("derive-projection", name, b, "", nil); must(e) }
	put("owid.parquet", ow)
	put("owid-mirror.parquet", ow)
	put("go.parquet", goRaw)
	recipe := func(second string) *DeriveRecipe {
		return &DeriveRecipe{Version: 2, Inputs: []DeriveInput{{Name: "input", Bucket: "derive-projection"}}, Steps: []DeriveStep{
			{Input: "input", Op: "parquet-project", Include: []string{"owid*.parquet"}, Projection: &DeriveProjection{Columns: []string{"iso_code", second}, Groups: []int{0, 1}}},
			{Input: "input", Op: "parquet-project", Include: []string{"go.parquet"}, Projection: &DeriveProjection{Columns: []string{"path", "bytes"}}},
		}}
	}
	sameProjection := recipe("new_cases")
	a, e := s.Derive(ctx, &DeriveRequest{Version: 1, New: true, Operation: newUUIDv7(), Recipe: sameProjection})
	must(e)
	if !a.Complete || a.Version != 2 || a.Units != 3 || a.Work.Made != 2 || a.Work.Moved != 1 {
		t.Fatalf("first %+v", a)
	}
	validate := func(phase int, r *DeriveResult, actual []byte, second string) {
		t.Helper()
		verified, e := s.DeriveVerify(r.Series, r.Generation)
		must(e)
		if !verified.OK {
			t.Fatal(verified)
		}
		rd, e := s.FileTreeOpenReader(r.Output.Tree, r.Output.Generation)
		must(e)
		defer rd.Close()
		for _, x := range []struct {
			name   string
			data   []byte
			cols   []string
			groups []int
		}{
			{"owid.parquet", actual, []string{"iso_code", second}, []int{0, 1}},
			{"owid-mirror.parquet", ow, []string{"iso_code", second}, []int{0, 1}},
			{"go.parquet", goRaw, []string{"path", "bytes"}, nil},
		} {
			b := x.data
			raw, n, e := pqProject(int64(len(b)), func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
					return nil, errPQDamaged
				}
				return b[off : off+n], nil
			}, x.cols, x.groups)
			must(e)
			var expected bytes.Buffer
			for _, q := range raw {
				if q.Source == nil {
					expected.Write(q.Data)
				} else {
					expected.Write(b[q.Offset : q.Offset+*q.Length])
				}
			}
			if int64(expected.Len()) != n {
				t.Fatal("expected size")
			}
			f, e := rd.Open(x.name)
			must(e)
			got, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if !bytes.Equal(got, expected.Bytes()) {
				t.Fatal("native derived exact projection", x.name)
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%s", phase, x.name)), got, 0600))
		}
		t.Logf("phase=%d version=%d made=%d kept=%d moved=%d named=%d written=%d read=%d exact=true", phase, r.Version, r.Work.Made, r.Work.Kept, r.Work.Moved, r.Work.Named, r.Work.Written, r.Work.Read)
	}
	validate(0, a, ow, "new_cases")
	rep, e := s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7()})
	must(e)
	if !rep.Present || rep.Generation != a.Generation {
		t.Fatal("unchanged derivation did not reuse")
	}
	put("owid.parquet", changed)
	b, e := s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7()})
	must(e)
	if b.Generation <= a.Generation || b.Work.Kept != 2 || b.Work.Made != 1 {
		t.Fatal("changed physical source", b.Work)
	}
	validate(1, b, changed, "new_cases")
	c, e := s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7(), Recipe: recipe("positive_rate")})
	must(e)
	if c.Generation <= b.Generation || c.RecipeID == b.RecipeID || c.Work.Kept != 1 {
		t.Fatal("configuration identity", c.Work)
	}
	validate(2, c, changed, "positive_rate")
	// Previous immutable output still verifies after changed operator config.
	old, e := s.DeriveVerify(a.Series, a.Generation)
	must(e)
	if !old.OK {
		t.Fatal("old projection", old)
	}
	if _, e = s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.Series, Operation: newUUIDv7(), Recipe: recipe("not-a-real-column")}); e == nil {
		t.Fatal("missing column accepted")
	}
	head, e := s.DeriveAt(a.Series, 0)
	must(e)
	if head.Generation != c.Generation || head.Commitment != c.Commitment {
		t.Fatal("failed projection published")
	}
	vv, e := s.Verify(true)
	must(e)
	if !vv.OK() {
		t.Fatal(vv)
	}
}
