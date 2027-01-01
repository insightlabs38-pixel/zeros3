package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type fixture5311 struct {
	Family, Label, Name string
	Rows, Dim           int
	SHA256              string
	SignSHA             string `json:"sign_sha256"`
	Lo, Hi, Error       []float64
	Counts              [][]int64
}
type comparison5311 struct {
	Family, Label          string
	Exact, Estimate, Bound float64
}
type oracle5311 struct {
	Seed             uint64
	Directions, Bins int
	Fixtures         []fixture5311
	Comparisons      []comparison5311
}

func readOracle5311(t *testing.T) oracle5311 {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_DIST_ROOT5311"), "studies/5311/out/oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var o oracle5311
	if e = json.Unmarshal(b, &o); e != nil {
		t.Fatal(e)
	}
	return o
}
func fixtureBytes5311(t *testing.T, f fixture5311) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join("/tmp/zs-vector-dist5311", f.Name))
	if e != nil || len(b) != f.Rows*f.Dim*4 || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
		t.Fatal("fixture", f.Name, e)
	}
	return b
}
func compareSummary5311(t *testing.T, f fixture5311, m DistributionSummary) {
	t.Helper()
	if m.Rows != int64(f.Rows) || m.Dim != f.Dim || m.SignSHA != f.SignSHA {
		t.Fatal("summary identity", f.Name)
	}
	for j, a := range m.Axes {
		if math.Abs(a.Lo-f.Lo[j]) > 1e-11 || math.Abs(a.Hi-f.Hi[j]) > 1e-11 || !slices.Equal(a.Counts, f.Counts[j]) || math.Abs(a.Residual-f.Error[j]) > 1e-10 || a.Residual+1e-13 < f.Error[j] {
			t.Fatal("axis", f.Name, j, a.Lo, f.Lo[j], a.Hi, f.Hi[j], a.Residual, f.Error[j])
		}
	}
}
func TestDistributionActual5311(t *testing.T) {
	o := readOracle5311(t)
	m := map[string]DistributionSummary{}
	for _, f := range o.Fixtures {
		b := fixtureBytes5311(t, f)
		scan := func(emit func([]float64) error) error {
			row := make([]float64, f.Dim)
			for i := 0; i < f.Rows; i++ {
				for j := range row {
					p := (i*f.Dim + j) * 4
					row[j] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[p : p+4])))
				}
				if e := emit(row); e != nil {
					return e
				}
			}
			return nil
		}
		s, e := BuildVectorDistribution(context.Background(), f.Dim, scan, DistributionOptions{Seed: o.Seed, Directions: o.Directions, Bins: o.Bins})
		if e != nil {
			t.Fatal(e)
		}
		compareSummary5311(t, f, s)
		m[f.Family+"-"+f.Label] = s
		t.Logf("%s rows=%d dim=%d exact histogram axes=%d", f.Name, f.Rows, f.Dim, len(s.Axes))
	}
	for _, c := range o.Comparisons {
		x, e := CompareVectorDistribution(m[c.Family+"-base"], m[c.Family+"-"+c.Label])
		if e != nil {
			t.Fatal(e)
		}
		if math.Abs(x.Estimate-c.Estimate) > 1e-11 || math.Abs(x.Uncertainty-c.Bound) > 1e-10 || x.Lower > c.Exact+1e-12 || x.Upper < c.Exact-1e-12 {
			t.Fatal("comparison", c, x)
		}
		t.Logf("%s %s estimate=%.8f bound=%.8f exact=%.8f", c.Family, c.Label, x.Estimate, x.Uncertainty, c.Exact)
	}
}
func TestDistributionFiniteControls5311(t *testing.T) {
	ctx := context.Background()
	scan := func(emit func([]float64) error) error {
		for i := 0; i < 3; i++ {
			if e := emit([]float64{2, 2}); e != nil {
				return e
			}
		}
		return nil
	}
	a, e := BuildVectorDistribution(ctx, 2, scan, DistributionOptions{Seed: 1, Directions: 2, Bins: 8})
	if e != nil {
		t.Fatal(e)
	}
	x, e := CompareVectorDistribution(a, a)
	if e != nil || x.Estimate != 0 || x.Lower != 0 || x.Upper > 1e-12 {
		t.Fatal("constant", x, e)
	}
	if _, e = BuildVectorDistribution(ctx, 2, scan, DistributionOptions{MaxBytes: 1}); e == nil {
		t.Fatal("budget")
	}
	pass := 0
	change := func(emit func([]float64) error) error { pass++; return emit([]float64{float64(pass), 2}) }
	if _, e = BuildVectorDistribution(ctx, 2, change, DistributionOptions{Directions: 2, Bins: 8}); e == nil {
		t.Fatal("changed source accepted")
	}
	b := a
	b.Seed++
	if _, e = CompareVectorDistribution(a, b); e == nil {
		t.Fatal("different projection")
	}
}
