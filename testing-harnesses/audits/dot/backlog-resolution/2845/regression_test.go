package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type externalArrayFacts2836 struct {
	Dtype string `json:"dtype"`
	Files []struct {
		Path   string
		Bytes  int64
		SHA256 string
	}
	Regions map[string]ArrayNumericFacts
}

func TestBacklogNativeArrayFacts2836(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2835/out/oracle.json")
	must(e)
	var oracle map[string]externalArrayFacts2836
	must(json.Unmarshal(raw, &oracle))
	base := "/tmp/zs-resume/studies/2835/fixtures"
	compare := func(name, region string, got ArrayNumericFacts, want ArrayNumericFacts) {
		t.Helper()
		if got.Finite > 0 && (got.Min == "" || got.Max == "") {
			t.Fatal("missing finite representation", name, region)
		}
		got.Min, got.Max = "", ""
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s %s native=%+v external=%+v", name, region, got, want)
		}
	}
	for _, name := range []string{"f16-big", "f32-shard", "f64-shard", "i16-weather", "i64-bits", "u64-bits", "bool-weather", "u8-weather"} {
		path := filepath.Join(base, name)
		expected := oracle[name]
		for _, entry := range expected.Files {
			p := filepath.Join(path, entry.Path)
			b, e := os.ReadFile(p)
			must(e)
			if int64(len(b)) != entry.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != entry.SHA256 {
				t.Fatal("external producer file pin", name, entry.Path)
			}
		}
		home := t.TempDir()
		s, e := OpenStore(home)
		must(e)
		root, e := s.ArrayImportDir(t.Context(), path, "", "")
		must(e)
		for _, panel := range []struct{ name, region string }{{"whole", ""}, {"strided", "1:511:3,2:19:4"}, {"empty", "0:0,:"}} {
			start := time.Now()
			result, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", panel.region)
			must(e)
			if result.Generation != root.Generation || result.Commitment != root.Commitment || result.DataType != expected.Dtype {
				t.Fatal("actual immutable selection identity", result)
			}
			compare(name, panel.name, *result.ArrayNumericFacts, expected.Regions[panel.name])
			if result.ExaminedElements+result.AnalyticalFill != result.Elements {
				t.Fatal("selected count", result)
			}
			t.Logf("%s %s exact elements=%d finite=%d analytical fill=%d stored cells=%d encoded read=%d exponent=%d wall=%s", name, panel.name, result.Elements, result.Finite, result.AnalyticalFill, result.StoredCells, result.EncodedBytes, result.NormExponent, time.Since(start))
		}
		if name == "f64-shard" {
			want, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", "1:511:3,2:19:4")
			must(e)
			cred := Credentials{AccessKeyID: "LOCAL2836", SecretAccessKey: "OwnedArrayFactsFixture"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
			q := url.Values{"tree": {root.Tree}, "generation": {fmt.Sprint(root.Generation)}, "region": {"1:511:3,2:19:4"}}
			resp, b, e := cfg.signAndDo(t.Context(), http.MethodGet, zeros3ArrayPrefix+"facts?"+q.Encode(), nil, nil)
			must(e)
			if resp.StatusCode != 200 {
				t.Fatal("actual signed local facts", resp.StatusCode, string(b))
			}
			var got ArrayFactsResult
			must(json.Unmarshal(b, &got))
			if !reflect.DeepEqual(*want, got) {
				t.Fatal("signed native exact result")
			}
			srv.Close()
			owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "facts-owner"})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"tree:" + root.Tree}})
			must(e)
			o, e := s.ownFind(owner.ID)
			must(e)
			if _, e = s.arrayOp(t.Context(), o, "GET facts", q.Encode(), nil); e != nil {
				t.Fatal("owned facts", e)
			}
			other, e := s.ArrayImportDir(t.Context(), path, "", "")
			must(e)
			q.Set("tree", other.Tree)
			if _, e = s.arrayOp(t.Context(), o, "GET facts", q.Encode(), nil); e == nil {
				t.Fatal("ordinary owner scope refused")
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e = s.ArrayFacts(ctx, root.Tree, root.Generation, "", ""); e == nil {
			t.Fatal("cancelled facts")
		}
		must(s.Close())
		if name == "i64-bits" {
			c := exec.Command(os.Args[0], "-test.run=^TestBacklogArrayFactsCLIHelper2836$", "--", "facts", "-store", home, "-gen", fmt.Sprint(root.Generation), "-box", "1:511:3,2:19:4", root.Tree, "/")
			c.Env = append(os.Environ(), "ZERO_ARRAY_FACTS_2836=1")
			var stderr bytes.Buffer
			c.Stderr = &stderr
			b, e := c.Output()
			if e != nil {
				t.Fatalf("actual CLI: %v %s", e, stderr.String())
			}
			var got ArrayFactsResult
			must(json.Unmarshal(b, &got))
			compare(name, "CLI", *got.ArrayNumericFacts, expected.Regions["strided"])
		}
	}
	// Native billion-element sparse logical array uses only two actual T5 units.
	source := "/tmp/zs-resume/studies/1937/data/t5-zstd-base"
	huge := t.TempDir()
	meta, e := os.ReadFile(filepath.Join(source, "zarr.json"))
	must(e)
	var obj map[string]any
	must(json.Unmarshal(meta, &obj))
	obj["shape"] = []int64{1 << 25, 32}
	obj["fill_value"] = 3.5
	meta, e = json.Marshal(obj)
	must(e)
	must(os.WriteFile(filepath.Join(huge, "zarr.json"), meta, 0600))
	cell, e := os.ReadFile(filepath.Join(source, "c", "0", "0"))
	must(e)
	for _, key := range []string{"0", "131071"} {
		p := filepath.Join(huge, "c", key)
		must(os.MkdirAll(p, 0700))
		must(os.WriteFile(filepath.Join(p, "0"), cell, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.ArrayImportDir(t.Context(), huge, "", "")
	must(e)
	for _, p := range []struct {
		name, region string
		examined     uint64
	}{{"whole", "", 16384}, {"strided", "0:33554432:2,0:32:2", 4096}} {
		start := time.Now()
		r, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", p.region)
		must(e)
		compare("huge-f32", p.name, *r.ArrayNumericFacts, oracle["huge-f32"].Regions[p.name])
		if r.StoredCells != 2 || r.ExaminedElements != p.examined || r.EncodedBytes != 60832 {
			t.Fatal("native sparse projection", r)
		}
		t.Logf("actual huge %s elements=%d examined=%d analytical fill=%d encoded bytes=%d wall=%s", p.name, r.Elements, r.ExaminedElements, r.AnalyticalFill, r.EncodedBytes, time.Since(start))
	}
	absent, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", "12345,5")
	must(e)
	var exact big.Int
	exact.SetUint64(49)
	exact.Lsh(&exact, 296)
	if absent.DirectCellLookups != 1 || absent.StoredCells != 0 || absent.Elements != 1 || absent.AnalyticalFill != 1 || absent.NormCoefficientHex != exact.Text(16) || absent.MinBits != "40600000" {
		t.Fatal("direct missing sparse fill", absent)
	}
}
func TestBacklogArrayFactsCLIHelper2836(t *testing.T) {
	if os.Getenv("ZERO_ARRAY_FACTS_2836") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runArray(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(97)
}

type externalComplexFacts2839 struct {
	Dtype string `json:"dtype"`
	Files []struct {
		Path   string
		Bytes  int64
		SHA256 string
	}
	Regions map[string]ArrayComplexFacts
}

func TestBacklogComplexArrayFacts2839(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2838/out/oracle.json")
	must(e)
	var oracle map[string]externalComplexFacts2839
	must(json.Unmarshal(raw, &oracle))
	base := "/tmp/zs-resume/studies/2838/fixtures"
	compare := func(name, region string, got *ArrayFactsResult, want ArrayComplexFacts) {
		t.Helper()
		if got.ArrayNumericFacts != nil || got.Complex == nil {
			t.Fatal("complex output has fictitious scalar ordering")
		}
		x := *got.Complex
		for _, f := range []*ArrayNumericFacts{&x.Real, &x.Imag} {
			if f.Finite > 0 && (f.Min == "" || f.Max == "") {
				t.Fatal("component finite extrema")
			}
			f.Min, f.Max = "", ""
		}
		if !reflect.DeepEqual(x, want) {
			t.Fatalf("%s %s native=%+v external=%+v", name, region, x, want)
		}
		if got.ExaminedElements+got.AnalyticalFill != x.Elements {
			t.Fatal("exact complex pair count")
		}
	}
	for _, name := range []string{"c64-gzip-big", "c128-shard"} {
		path := filepath.Join(base, name)
		expected := oracle[name]
		for _, entry := range expected.Files {
			b, e := os.ReadFile(filepath.Join(path, entry.Path))
			must(e)
			if int64(len(b)) != entry.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != entry.SHA256 {
				t.Fatal("external producer pin")
			}
		}
		s, e := OpenStore(t.TempDir())
		must(e)
		r, e := s.ArrayImportDir(t.Context(), path, "", "")
		must(e)
		for _, p := range []struct{ name, region string }{{"whole", ""}, {"strided", "1:15:2,1:25:3,2:27:4"}, {"empty", "0:0,:,:"}} {
			start := time.Now()
			got, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", p.region)
			must(e)
			if got.Commitment != r.Commitment || got.DataType != expected.Dtype {
				t.Fatal("immutable source")
			}
			compare(name, p.name, got, expected.Regions[p.name])
			t.Logf("%s %s exact pairs=%d finite=%d NaN=%d infinity=%d encoded read=%d wall=%s", name, p.name, got.Complex.Elements, got.Complex.FinitePairs, got.Complex.NaNPairs, got.Complex.InfinitePairs, got.EncodedBytes, time.Since(start))
		}
		if name == "c128-shard" {
			cred := Credentials{AccessKeyID: "LOCAL2839", SecretAccessKey: "OwnedComplexArrayFixture"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
			q := url.Values{"tree": {r.Tree}, "generation": {fmt.Sprint(r.Generation)}}
			resp, b, e := cfg.signAndDo(t.Context(), http.MethodGet, zeros3ArrayPrefix+"facts?"+q.Encode(), nil, nil)
			must(e)
			if resp.StatusCode != 200 {
				t.Fatal("signed complex facts", resp.StatusCode, string(b))
			}
			var got ArrayFactsResult
			must(json.Unmarshal(b, &got))
			compare(name, "signed", &got, expected.Regions["whole"])
			srv.Close()
		}
		must(s.Close())
	}
	// Actual two encoded scientific complex chunks in a 1.2-billion-element
	// sparse logical array, nonzero complex fill counted arithmetically.
	source := filepath.Join(base, "c64-gzip-big")
	huge := t.TempDir()
	meta, e := os.ReadFile(filepath.Join(source, "zarr.json"))
	must(e)
	var obj map[string]any
	must(json.Unmarshal(meta, &obj))
	obj["shape"] = []int64{1 << 24, 8, 9}
	obj["fill_value"] = []float64{3.5, -2}
	meta, e = json.Marshal(obj)
	must(e)
	must(os.WriteFile(filepath.Join(huge, "zarr.json"), meta, 0600))
	cell, e := os.ReadFile(filepath.Join(source, "c", "0", "0", "0"))
	must(e)
	for _, key := range []string{"0", "4194303"} {
		d := filepath.Join(huge, "c", key, "0")
		must(os.MkdirAll(d, 0700))
		must(os.WriteFile(filepath.Join(d, "0"), cell, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.ArrayImportDir(t.Context(), huge, "", "")
	must(e)
	start := time.Now()
	got, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", "")
	must(e)
	compare("huge-c64", "whole", got, oracle["huge-c64"].Regions["whole"])
	if got.StoredCells != 2 || got.ExaminedElements != 576 || got.EncodedBytes != int64(2*len(cell)) {
		t.Fatal("sparse complex native inputs", got)
	}
	t.Logf("actual huge complex pairs=%d examined=%d analytical fill=%d encoded bytes=%d wall=%s", got.Complex.Elements, got.ExaminedElements, got.AnalyticalFill, got.EncodedBytes, time.Since(start))
	// Largest representable repeated pair count, no 2*count uint64 overflow.
	a, e := newArrayComplexAccum(arrayDType{"complex128", 16, 'c'})
	must(e)
	b := make([]byte, 16)
	binary.LittleEndian.PutUint64(b, math.Float64bits(1))
	binary.LittleEndian.PutUint64(b[8:], math.Float64bits(2))
	must(a.add(b, math.MaxUint64))
	v := a.finish()
	var want big.Int
	want.SetUint64(math.MaxUint64)
	want.Mul(&want, big.NewInt(5))
	want.Lsh(&want, 2148)
	if v.FinitePairs != math.MaxUint64 || v.Real.Elements != math.MaxUint64 || v.Imag.Elements != math.MaxUint64 || v.FinitePairNormCoefficientHex != want.Text(16) {
		t.Fatal("maximum pair count")
	}
}

func TestBacklogArrayDirectCellGeometry2844(t *testing.T) {
	rng := rand.New(rand.NewPCG(2844, 123))
	for trial := 0; trial < 512; trial++ {
		nd := rng.IntN(4)
		shape := make([]int64, nd)
		chunk := make([]int64, nd)
		p := arraySel{start: make([]int64, nd), step: make([]int64, nd), count: make([]int64, nd)}
		for i := range shape {
			shape[i] = int64(1 + rng.IntN(50))
			chunk[i] = int64(1 + rng.IntN(13))
			p.start[i] = int64(rng.IntN(int(shape[i])))
			p.step[i] = int64(1 + rng.IntN(25))
			maxCount := (shape[i]-p.start[i]-1)/p.step[i] + 1
			p.count[i] = int64(rng.IntN(int(maxCount + 1)))
		}
		a := &arrayNode{shape: shape, chunk: chunk}
		direct, ok := arrayFactsDirectCells(a, p, 512)
		var native [][]int64
		if e := a.cellsOf(p, func(c []int64) error { native = append(native, slices.Clone(c)); return nil }); e != nil {
			t.Fatal(e)
		}
		if !ok {
			if len(native) <= 512 {
				t.Fatal("false direct decline", trial)
			}
			continue
		}
		if len(direct) != len(native) {
			t.Fatal("cell count", trial, shape, chunk, p, direct, native)
		}
		for i := range direct {
			if !slices.Equal(direct[i], native[i]) {
				t.Fatal("exact cell coordinate", trial, i, direct[i], native[i])
			}
		}
	}
}

func TestBacklogNativeDirectArrayFacts2844(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	path := "/workspace/scratch/59970b1bf780/zs-weather2841-fixtures"
	b, e := os.ReadFile("/tmp/zs-resume/studies/2841/out/oracle.json")
	must(e)
	var oracle struct {
		Files          int
		Logical        int64
		ManifestSHA256 string `json:"manifest_sha256"`
		ArraySHA       string `json:"array_sha"`
		Regions        map[string]ArrayNumericFacts
	}
	must(json.Unmarshal(b, &oracle))
	h := sha256.New()
	var count int
	var logical int64
	must(filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(path, p)
		if e != nil {
			return e
		}
		fmt.Fprintf(h, "%s\t%d\t%x\n", filepath.ToSlash(rel), len(b), sha256.Sum256(b))
		count++
		logical += int64(len(b))
		return nil
	}))
	if count != oracle.Files || logical != oracle.Logical || fmt.Sprintf("%x", h.Sum(nil)) != oracle.ManifestSHA256 {
		t.Fatal("actual source manifest")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.ArrayImportDir(t.Context(), path, "", "")
	must(e)
	for _, p := range []struct {
		name, region string
		lookups      uint64
		encoded      int64
	}{{"one", "1000,12,24", 1, 400}, {"tiny", "1000:1008,10:15,20:25", 1, 400}, {"dispersed", "0:2920:1000,0:25:10,0:53:20", 27, 10800}, {"medium", "1000:1064,:,:", 440, 176000}, {"whole", "", 0, 0}} {
		for i := 0; i < 2; i++ {
			start := time.Now()
			v, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", p.region)
			must(e)
			got := *v.ArrayNumericFacts
			got.Min, got.Max = "", ""
			if !reflect.DeepEqual(got, oracle.Regions[p.name]) || v.DirectCellLookups != p.lookups || p.encoded > 0 && v.EncodedBytes != p.encoded {
				t.Fatal("actual direct exact facts", p, v)
			}
			t.Logf("native real weather %s repeat=%d direct lookups=%d stored=%d exact elements=%d encoded=%d wall=%s", p.name, i, v.DirectCellLookups, v.StoredCells, v.Elements, v.EncodedBytes, time.Since(start))
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

func TestBacklogNativeArrayFactsMemo2845(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type root struct {
		tree string
		gen  uint64
		want *ArrayFactsResult
	}
	roots := map[string]root{}
	for _, q := range []struct{ name, path string }{
		{"base", "/tmp/zs-resume/studies/1937/data/t5-zstd-base"},
		{"edit", "/tmp/zs-resume/studies/1937/data/t5-zstd-edit"},
		{"shard", "/tmp/zs-resume/studies/1937/data/t5-shard-edit"},
		{"complex", "/tmp/zs-resume/studies/2838/fixtures/c128-shard"},
	} {
		r, e := s.ArrayImportDir(t.Context(), q.path, "", "")
		must(e)
		s.arrayMemo = arrayFactsMemo{}
		s.purgeServingCaches()
		v, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", "")
		must(e)
		roots[q.name] = root{r.Tree, r.Generation, v}
	}
	s.arrayMemo = arrayFactsMemo{}
	s.purgeServingCaches()
	cmp := func(g, w *ArrayFactsResult) {
		t.Helper()
		if !reflect.DeepEqual(g.ArrayNumericFacts, w.ArrayNumericFacts) || !reflect.DeepEqual(g.Complex, w.Complex) || g.ExaminedElements != w.ExaminedElements || g.AnalyticalFill != w.AnalyticalFill || g.StoredCells != w.StoredCells {
			t.Fatalf("memo exact facts mismatch got=%+v want=%+v", g, w)
		}
	}
	for _, p := range []struct {
		phase, name string
		purge       bool
	}{
		{"cold", "base", false}, {"second", "base", false}, {"warm", "base", false},
		{"edit", "edit", false}, {"edit-repeat", "edit", false},
		{"shard-first", "shard", false}, {"shard-second", "shard", false}, {"shard-warm", "shard", false},
		{"shard-purged", "shard", true},
		{"complex-first", "complex", false}, {"complex-second", "complex", false}, {"complex-warm", "complex", false},
		{"complex-purged", "complex", true},
	} {
		if p.purge {
			s.purgeServingCaches()
		}
		r := roots[p.name]
		start := time.Now()
		g, e := s.ArrayFacts(t.Context(), r.tree, r.gen, "", "")
		must(e)
		cmp(g, r.want)
		if g.EncodedBytes+g.MemoEncodedAvoided != r.want.EncodedBytes {
			t.Fatal("encoded accounting", p.phase, g, r.want)
		}
		if p.phase == "cold" && g.MemoHits != 0 {
			t.Fatal("cold memo hit")
		}
		if p.phase == "warm" && g.MemoHits < 100 {
			t.Fatal("expected actual verified warm reuse", g.MemoHits)
		}
		if p.purge && g.MemoHits != 0 {
			t.Fatal("purge did not revoke verified warm eligibility", p.phase, g.MemoHits)
		}
		t.Logf("actual native %s selected=%d stored=%d warm hits=%d after decode=%d encoded=%d avoided=%d wall=%s", p.phase, g.ExaminedElements, g.StoredCells, g.MemoHits, g.MemoAfterDecode, g.EncodedBytes, g.MemoEncodedAvoided, time.Since(start))
	}
	// A different local selection of the same immutable encoded cell is not
	// the same result. Compare its repeated use to a fresh independent scan.
	r := roots["base"]
	region := "2:32100:2,1:32:2"
	s.arrayMemo = arrayFactsMemo{}
	s.purgeServingCaches()
	w, e := s.ArrayFacts(t.Context(), r.tree, r.gen, "", region)
	must(e)
	for i := 0; i < 3; i++ {
		g, e := s.ArrayFacts(t.Context(), r.tree, r.gen, "", region)
		must(e)
		cmp(g, w)
	}
	// Bound memory and ensure exact count/coeff merging for genuine complex
	// data, including the fully independent oracle runs above.
	if s.arrayMemo.used < 0 || s.arrayMemo.used > arrayFactsMemoBudget {
		t.Fatal("memo budget", s.arrayMemo.used)
	}
}
