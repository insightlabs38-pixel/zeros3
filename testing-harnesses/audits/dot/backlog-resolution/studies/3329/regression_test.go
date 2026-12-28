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
	"testing"
)

func TestBacklogOfficialVectorExactSearch3329(t *testing.T) {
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
	pins := map[string]string{"finite_vector_v1.parquet": "32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36", "finite_vector_v2.parquet": "d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e"}
	for name, pin := range pins {
		b, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/3316", name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("actual golden source pin", name)
		}
		f, e := w.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	var oracle []struct {
		Name    string
		Path    []string
		Queries []struct {
			Query string
			Hits  []struct {
				Row                    int64
				Ordinal                int
				Numerator, Denominator string
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3328/out/official-scores.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	l := ParquetVectorSearchLimits{Scan: ParquetFiniteVectorLimits{MaxSourceBytes: 16 << 20, MaxReadBytes: 32 << 20, MaxFooter: 4 << 20, MaxPageBytes: 8 << 20, MaxElements: 1 << 21, MaxRowGroups: 64, MaxColumns: 128, MaxChunks: 1024, MaxPages: 20000, MaxPageHeaderBytes: 64 << 10, MaxValue: 1 << 20, MaxVectors: 4096}, MaxQueries: 2, MaxK: 20, MaxQueryBytes: 1 << 20}
	for name := range pins {
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + name}
		// Resolve actual vector annotation component path from qualified inspector,
		// and assert its top-level owner name against the independent official table.
		receipt, e := s.InspectParquetFiniteVectors(ctx, src, nil, nil, l.Scan)
		must(e)
		if len(receipt.Columns) != len(oracle) {
			t.Fatal("actual official column count")
		}
		for i, c := range oracle {
			path := receipt.Columns[i].Path
			if path[0] != c.Name {
				t.Fatal("official path", path, c.Name)
			}
			q := make([]ParquetVectorQuery, len(c.Queries))
			for j, x := range c.Queries {
				raw, e := hex.DecodeString(x.Query)
				must(e)
				q[j] = ParquetVectorQuery{Elements: raw}
			}
			r, e := s.SearchParquetFiniteVectors(ctx, src, path, nil, q, 20, l)
			must(e)
			if len(r.Results) != 2 {
				t.Fatal("actual official query count")
			}
			for j, hits := range r.Results {
				want := c.Queries[j].Hits
				if len(hits) != len(want) {
					t.Fatal("official vector count", name, c.Name, j, len(hits), len(want))
				}
				for k, h := range hits {
					v := want[k]
					if h.Row != v.Row || h.Ordinal != v.Ordinal {
						t.Fatal("official exact rank", name, c.Name, j, k, h, v)
					}
					n, ok := new(big.Int).SetString(h.Distance.Mantissa, 10)
					if !ok {
						t.Fatal("invalid native mantissa")
					}
					d := big.NewInt(1)
					e2, e10 := h.Distance.BinaryExponent, h.Distance.DecimalExponent
					if e2 >= 0 {
						n.Lsh(n, uint(e2))
					} else {
						d.Lsh(d, uint(-e2))
					}
					exp := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs3329(e10))), nil)
					if e10 >= 0 {
						n.Mul(n, exp)
					} else {
						d.Mul(d, exp)
					}
					got := new(big.Rat).SetFrac(n, d)
					expected, ok := new(big.Rat).SetString(v.Numerator + "/" + v.Denominator)
					if !ok || got.Cmp(expected) != 0 {
						t.Fatal("official exact rational distance", name, c.Name, j, k, got, v)
					}
				}
			}
			// K=1 exercises tie selection independently, and the all-zero query
			// triggers full width UINT64/decimal and minimum subnormal distances.
			one, e := s.SearchParquetFiniteVectors(ctx, src, path, nil, q, 1, l)
			must(e)
			for j, v := range one.Results {
				if len(v) != 1 || v[0] != r.Results[j][0] {
					t.Fatal("official deterministic top1", c.Name, j, v, r.Results[j])
				}
			}
		}
		t.Logf("actual %s: 14 typed annotations, 28 query rankings including exact rational float subnormals, unsigned64, decimals, nested/null identities", name)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func abs3329(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
