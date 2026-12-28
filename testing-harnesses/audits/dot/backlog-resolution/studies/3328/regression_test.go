package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeFiniteVector3326(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var official []struct {
		Name                string
		Dim, MaxDef, MaxRep int
		Levels              []int
		Values              []string
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3316/expected.json")
	must(e)
	must(json.Unmarshal(raw, &official))
	var fashion struct {
		Receipts []struct {
			Mode, File, SHA string
			Rows, Groups    int
		}
		ExpectedSHA string `json:"expected_sha"`
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3319/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &fashion))
	type expect struct {
		N      int64
		SHA    string
		Finite bool
	}
	var exp map[string][]*expect
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3319/expected.json")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != fashion.ExpectedSHA {
		t.Fatal("fashion expected pin")
	}
	must(json.Unmarshal(raw, &exp))
	put := func(p, n, pin string) {
		b, e := os.ReadFile(p)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("actual source pin", n)
		}
		f, e := w.OpenFile("/"+n, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		k, e := f.WriteAt(b, 0)
		must(e)
		if k != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
	}
	names := []string{"finite_vector_v1.parquet", "finite_vector_v2.parquet"}
	pins := []string{"32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36", "d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e"}
	for i, n := range names {
		put(filepath.Join("/tmp/zs-resume/studies/3316", n), n, pins[i])
	}
	for _, f := range fashion.Receipts {
		put(filepath.Join("/workspace/scratch/59970b1bf780/zs-fv-fashion3319", f.File), f.File, f.SHA)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	tree := func(name string) ComposeSource {
		return ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + name}
	}
	l := ParquetFiniteVectorLimits{MaxSourceBytes: 16 << 20, MaxReadBytes: 32 << 20, MaxFooter: 4 << 20, MaxPageBytes: 8 << 20, MaxElements: 1 << 21, MaxRowGroups: 64, MaxColumns: 128, MaxChunks: 1024, MaxPages: 20000, MaxPageHeaderBytes: 64 << 10, MaxValue: 1 << 20, MaxVectors: 4096}
	for _, name := range names {
		r, e := s.InspectParquetFiniteVectors(ctx, tree(name), nil, nil, l)
		must(e)
		if r.Source.Generation != root.Gen || len(r.Columns) != 14 {
			t.Fatal("actual vector schema", name)
		}
		for i, c := range r.Columns {
			x := official[i]
			if c.Dimension != int64(x.Dim) || c.Path[0] != x.Name {
				t.Fatal("actual dimension", c.Path, c.Dimension)
			}
			at := 0
			var null int
			for _, v := range c.Values {
				if v.Null {
					null++
					continue
				}
				if v.Elements != int64(x.Dim) || at+x.Dim > len(x.Values) {
					t.Fatal("vector element count", c.Path, v)
				}
				h := sha256.New()
				for _, hex0 := range x.Values[at : at+x.Dim] {
					b, e := hex.DecodeString(hex0)
					must(e)
					h.Write(b)
				}
				at += x.Dim
				if v.SHA256 != fmt.Sprintf("%x", h.Sum(nil)) {
					t.Fatal("vector raw bits", c.Path, v)
				}
			}
			if at != len(x.Values) {
				t.Fatal("native value count", c.Path, at, len(x.Values))
			}
			wantNull, wantAbsent := 0, int64(0)
			switch x.Name {
			case "vector_nested":
				wantAbsent = 2
			case "vector_nullable":
				wantNull = 2
			case "vector_list":
				wantNull, wantAbsent = 3, 1
				var rows, ords []int
				var nulls []bool
				for _, v := range c.Values {
					rows = append(rows, int(v.Row))
					ords = append(ords, v.Ordinal)
					nulls = append(nulls, v.Null)
				}
				if !slices.Equal(rows, []int{1, 2, 3, 3, 4, 4, 5, 5, 5}) || !slices.Equal(ords, []int{0, 0, 0, 1, 0, 1, 0, 1, 2}) || !slices.Equal(nulls, []bool{true, false, false, false, true, false, false, true, false}) {
					t.Fatal("nested vector row identity", rows, ords, nulls)
				}
			}
			if null != wantNull || c.NullVectors != int64(wantNull) || c.AbsentPositions != wantAbsent {
				t.Fatal("null/absent vector semantics", c.Path, null, c.AbsentPositions)
			}
		}
		t.Logf("actual %s columns=%d elements=%d logical read=%d", name, len(r.Columns), r.Elements, r.ReadBytes)
	}
	for _, x := range fashion.Receipts {
		if x.Mode != "u8" && x.Mode != "f32" && x.Mode != "f16" {
			if _, e = s.InspectParquetFiniteVectors(ctx, tree(x.File), nil, nil, l); e == nil {
				t.Fatal("actual controlled invalid FINITE_VECTOR accepted", x.Mode)
			}
			continue
		}
		r, e := s.InspectParquetFiniteVectors(ctx, tree(x.File), [][]string{{"embedding"}}, nil, l)
		must(e)
		if len(r.Columns) != 1 || len(r.Columns[0].Values) != x.Rows || r.Columns[0].Dimension != 784 {
			t.Fatal("actual corpus size", x.Mode)
		}
		for i, v := range r.Columns[0].Values {
			w := exp[x.Mode][i]
			if w == nil {
				if !v.Null {
					t.Fatal("actual null vector", i)
				}
				continue
			}
			if v.Null || v.Row != int64(i) || v.Elements != w.N || v.SHA256 != w.SHA || !w.Finite {
				t.Fatal("actual fashion vector bits", x.Mode, i, v, w)
			}
		}
		part, e := s.InspectParquetFiniteVectors(ctx, tree(x.File), nil, []int{7, 0}, l)
		must(e)
		if len(part.Columns) != 1 || len(part.Columns[0].Values) != 128 || part.Columns[0].Values[0].Row != 448 || part.Columns[0].Values[64].Row != 0 || part.ReadBytes >= r.ReadBytes {
			t.Fatal("actual selected vector groups", x.Mode, part.ReadBytes, r.ReadBytes)
		}
		t.Logf("actual Fashion vectors %s count=%d elements=%d full read=%d selected=%d", x.Mode, len(r.Columns[0].Values), r.Elements, r.ReadBytes, part.ReadBytes)
	}
	// Finite raw-bit checks distinguish all signed infinities and NaN from subnormals and negative zero.
	for _, z := range []struct {
		elem           pqFiniteElement
		valid, invalid []string
	}{{pqFiniteElement{phys: repPQTFloat, width: 4}, []string{"00000080", "01000000"}, []string{"0000807f", "000080ff", "0000c07f"}}, {pqFiniteElement{phys: repPQTDouble, width: 8}, []string{"0000000000000080", "0100000000000000"}, []string{"000000000000f07f", "000000000000f0ff", "000000000000f87f"}}, {pqFiniteElement{phys: repPQTFixedLen, width: 2}, []string{"0080", "0100"}, []string{"007c", "00fc", "007e"}}} {
		for _, h := range z.valid {
			b, e := hex.DecodeString(h)
			must(e)
			if !z.elem.valid(b) {
				t.Fatal("finite bits rejected", h)
			}
		}
		for _, h := range z.invalid {
			b, e := hex.DecodeString(h)
			must(e)
			if z.elem.valid(b) {
				t.Fatal("nonfinite bits accepted", h)
			}
		}
	}
	for _, q := range []ParquetFiniteVectorLimits{func() ParquetFiniteVectorLimits { x := l; x.MaxVectors = 1; return x }(), func() ParquetFiniteVectorLimits { x := l; x.MaxElements = 783; return x }(), func() ParquetFiniteVectorLimits { x := l; x.MaxReadBytes = 10; return x }()} {
		if _, e = s.InspectParquetFiniteVectors(ctx, tree("f32.parquet"), nil, nil, q); e == nil {
			t.Fatal("vector budget ignored", q)
		}
	}
	if _, e = s.InspectParquetFiniteVectors(ctx, tree(names[0]), [][]string{{"absent"}}, nil, l); e == nil {
		t.Fatal("absent vector path")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogNativeVectorSearch3328(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var corpus struct {
		Receipts []struct{ Mode, File, SHA string }
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3319/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &corpus))
	files := map[string]string{}
	for _, x := range corpus.Receipts {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-fv-fashion3319", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("real fixture pin")
		}
		f, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
		files[x.Mode] = x.File
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	src := func(mode string) ComposeSource {
		return ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + files[mode]}
	}
	var query []struct {
		Mode    string
		Queries []struct{ Query string }
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3322/out/oracle.json")
	must(e)
	must(json.Unmarshal(raw, &query))
	var oracle struct {
		Modes []struct {
			Mode   string
			Exp    int        `json:"common_binary_exponent"`
			Rows   [][]int    `json:"exact_top_rows"`
			Scores [][]string `json:"exact_top_mantissas"`
		}
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3328/out/exact-scores.json")
	must(e)
	must(json.Unmarshal(raw, &oracle))
	l := ParquetVectorSearchLimits{Scan: ParquetFiniteVectorLimits{MaxSourceBytes: 16 << 20, MaxReadBytes: 32 << 20, MaxFooter: 4 << 20, MaxPageBytes: 8 << 20, MaxElements: 1 << 21, MaxRowGroups: 64, MaxColumns: 128, MaxChunks: 1024, MaxPages: 20000, MaxPageHeaderBytes: 64 << 10, MaxValue: 1 << 20, MaxVectors: 4096}, MaxQueries: 8, MaxK: 128, MaxQueryBytes: 1 << 20}
	for _, m := range query {
		j := slices.IndexFunc(oracle.Modes, func(v struct {
			Mode   string
			Exp    int        `json:"common_binary_exponent"`
			Rows   [][]int    `json:"exact_top_rows"`
			Scores [][]string `json:"exact_top_mantissas"`
		}) bool { return v.Mode == m.Mode })
		if j < 0 {
			t.Fatal("oracle mode")
		}
		o := oracle.Modes[j]
		qs := make([]ParquetVectorQuery, len(m.Queries))
		for i, q := range m.Queries {
			b, e := hex.DecodeString(q.Query)
			must(e)
			qs[i] = ParquetVectorQuery{Elements: b}
		}
		start := time.Now()
		batch, e := s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, nil, qs, 10, l)
		must(e)
		wall := time.Since(start)
		if batch.Source.Generation != root.Gen || batch.Dimension != 784 || batch.Components != 496*784 || len(batch.Results) != 8 || batch.Evaluations >= batch.Components*8 {
			t.Fatal("actual batch geometry", m.Mode, batch.Components, batch.Evaluations)
		}
		var sepBytes int64
		for i, q := range qs {
			r, e := s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, nil, []ParquetVectorQuery{q}, 10, l)
			must(e)
			sepBytes += r.ReadBytes
			if !reflect.DeepEqual(batch.Results[i], r.Results[0]) {
				t.Fatal("batched rank/distance differs", m.Mode, i)
			}
			if len(batch.Results[i]) != 10 {
				t.Fatal("topk count")
			}
			for k, h := range batch.Results[i] {
				if h.Row != int64(o.Rows[i][k]) || h.Ordinal != 0 || h.Distance.DecimalExponent != 0 {
					t.Fatal("independent exact rank", m.Mode, i, k, h)
				}
				a, ok := new(big.Int).SetString(h.Distance.Mantissa, 10)
				if !ok {
					t.Fatal("mantissa")
				}
				b, ok := new(big.Int).SetString(o.Scores[i][k], 10)
				if !ok {
					t.Fatal("oracle mantissa")
				}
				ae, be := h.Distance.BinaryExponent, 2*o.Exp
				ex := min(ae, be)
				a.Lsh(a, uint(ae-ex))
				b.Lsh(b, uint(be-ex))
				if a.Cmp(b) != 0 {
					t.Fatal("independent exact distance", m.Mode, i, k, h.Distance, b.String())
				}
			}
		}
		if sepBytes != batch.ReadBytes*8 {
			t.Fatal("batch read sharing", m.Mode, sepBytes, batch.ReadBytes)
		}
		rev := []int{7, 6, 5, 4, 3, 2, 1, 0}
		r, e := s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, rev, qs, 10, l)
		must(e)
		// Exact mantissas can be represented at different exponents only if different component order; vector component order is unchanged.
		if !reflect.DeepEqual(r.Results, batch.Results) {
			t.Fatal("reversed row group ranking differs", m.Mode)
		}
		part, e := s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, []int{7, 0}, qs[:1], 10, l)
		must(e)
		if part.ReadBytes >= batch.ReadBytes {
			t.Fatal("selected groups read")
		}
		for _, h := range part.Results[0] {
			if h.Group != 0 && h.Group != 7 {
				t.Fatal("selected group hit")
			}
		}
		t.Logf("actual %s exact 8 queries: separate/batch logical=%d/%d evaluations=%d/%d wall=%v all80 exact scores", m.Mode, sepBytes, batch.ReadBytes, batch.Evaluations, batch.Components*8, wall)
		low := l
		low.MaxQueryBytes = 1
		if _, e = s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, nil, qs, 10, low); e == nil {
			t.Fatal("query budget ignored")
		}
		bad := []ParquetVectorQuery{{Elements: qs[0].Elements[:1]}}
		if _, e = s.SearchParquetFiniteVectors(ctx, src(m.Mode), []string{"embedding"}, nil, bad, 10, l); e == nil {
			t.Fatal("query dimension ignored")
		}
		c, cancel := context.WithCancel(ctx)
		cancel()
		if _, e = s.SearchParquetFiniteVectors(c, src(m.Mode), []string{"embedding"}, nil, qs, 10, l); e == nil {
			t.Fatal("cancel ignored")
		}
		for mode := range files {
			if mode != "u8" && mode != "f32" && mode != "f16" && m.Mode == "f32" {
				if _, e = s.SearchParquetFiniteVectors(ctx, src(mode), []string{"embedding"}, nil, qs, 10, l); e == nil {
					t.Fatal("invalid or mismatched semantic source", mode)
				}
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
