package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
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
func TestVectorDistributionNative5312(t *testing.T) {
	o := readOracle5311(t)
	opts := DistributionOptions{Seed: o.Seed, Directions: o.Directions, Bins: o.Bins}
	ctx := context.Background()
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	m := map[string]VectorDistributionReceipt{}
	var first *VectorDistributionReceipt
	var firstRoot *RecordsRoot
	for _, f := range o.Fixtures {
		b := fixtureBytes5311(t, f)
		var schema TypedSchema
		if e = json.Unmarshal([]byte(fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)","nullable":true}],"key":["id"]}`, f.Dim)), &schema); e != nil {
			t.Fatal(e)
		}
		root, e := s.TypedCreate(&schema, "distribution-reference")
		if e != nil {
			t.Fatal(e)
		}
		rd, e := s.TypedOpen(root.ID, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		field, ok := rd.Schema().Field("v")
		if !ok {
			t.Fatal("field")
		}
		rd.Close()
		ops := make([]TypedOp, 0, f.Rows+1)
		for i := 0; i < f.Rows; i++ {
			raw := b[i*f.Dim*4 : (i+1)*f.Dim*4]
			v := make([]float64, f.Dim)
			for j := range v {
				v[j] = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[j*4 : j*4+4])))
			}
			value, e := VectorValue(field.Type, v)
			if e != nil || !bytes.Equal(value.B, raw) {
				t.Fatal("vector source encoding", e)
			}
			ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: field.ID, TypedValue: value}}})
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(f.Rows))}, Set: []TypedCell{{ID: field.ID, TypedValue: TypedValue{State: TypedNull}}}})
		result, e := s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: ops})
		if e != nil {
			t.Fatal(e)
		}
		root = result.Root
		got, e := s.VectorDistribution(ctx, root.ID, root.Gen, "v", opts)
		if e != nil {
			t.Fatal(e)
		}
		if got.Source != root.ID || got.Generation != root.Gen || got.Commitment != fmt.Sprintf("%x", root.commit) || got.SchemaSHA != fmt.Sprintf("%x", root.SchemaHash) || got.SourceRows != int64(f.Rows+1) || got.FieldID != field.ID {
			t.Fatal("source receipt", got.Source)
		}
		compareSummary5311(t, f, got.Summary)
		m[f.Family+"-"+f.Label] = got
		if first == nil {
			v := got
			first = &v
			firstRoot = root
		}
		bad := opts
		bad.MaxBytes = 1
		if _, e = s.VectorDistribution(ctx, root.ID, root.Gen, "v", bad); e == nil {
			t.Fatal("memory budget")
		}
		t.Logf("%s native dense rows=%d null=%d exact axes=%d", f.Name, got.Summary.Rows, got.SourceRows-got.Summary.Rows, len(got.Summary.Axes))
	}
	for _, c := range o.Comparisons {
		x, e := CompareVectorDistributionReceipts(m[c.Family+"-base"], m[c.Family+"-"+c.Label])
		if e != nil {
			t.Fatal(e)
		}
		if math.Abs(x.Estimate-c.Estimate) > 1e-11 || math.Abs(x.Uncertainty-c.Bound) > 1e-10 || x.Lower > c.Exact+1e-12 || x.Upper < c.Exact-1e-12 {
			t.Fatal("native distribution comparison", c, x)
		}
	}
	if len(m) != 8 || first == nil {
		t.Fatal("native source count")
	}
	result, e := s.TypedCommit(firstRoot.ID, &TypedBatch{Expect: firstRoot.Gen, Ops: []TypedOp{{Op: "delete", Key: []TypedValue{TypedInt(0)}}}})
	if e != nil {
		t.Fatal(e)
	}
	newR, e := s.VectorDistribution(ctx, result.Root.ID, result.Root.Gen, "v", opts)
	if e != nil || newR.Summary.Rows != first.Summary.Rows-1 || newR.Summary.ProjectionSHA == first.Summary.ProjectionSHA {
		t.Fatal("new generation", e)
	}
	oldR, e := s.VectorDistribution(ctx, firstRoot.ID, firstRoot.Gen, "v", opts)
	if e != nil || oldR.Summary.ProjectionSHA != first.Summary.ProjectionSHA || oldR.Commitment != first.Commitment {
		t.Fatal("old pin", e)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = s.VectorDistribution(canceled, firstRoot.ID, firstRoot.Gen, "v", opts); e == nil {
		t.Fatal("cancellation")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestVectorDistributionCLIHelper5312$", "--", "distribution", "--store", db, "--gen", fmt.Sprint(firstRoot.Gen), "--field", "v", "--seed", fmt.Sprint(opts.Seed), "--directions", fmt.Sprint(opts.Directions), "--bins", fmt.Sprint(opts.Bins), firstRoot.ID)
	cmd.Env = append(os.Environ(), "ZS_DIST5312_CLI=1")
	b, e := cmd.Output()
	if e != nil {
		t.Fatal("summary CLI", e)
	}
	var cli VectorDistributionReceipt
	if e = json.Unmarshal(b, &cli); e != nil || cli.Summary.ProjectionSHA != first.Summary.ProjectionSHA || cli.Commitment != first.Commitment {
		t.Fatal("CLI receipt", e)
	}
	aPath, bPath := filepath.Join(t.TempDir(), "a.json"), filepath.Join(t.TempDir(), "b.json")
	if e = os.WriteFile(aPath, b, 0600); e != nil {
		t.Fatal(e)
	}
	b, e = json.Marshal(m["fashion-stable"])
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(bPath, b, 0600); e != nil {
		t.Fatal(e)
	}
	cmd = exec.Command(os.Args[0], "-test.run", "^TestVectorDistributionCLIHelper5312$", "--", "compare-distribution", aPath, bPath)
	cmd.Env = append(os.Environ(), "ZS_DIST5312_CLI=1")
	b, e = cmd.Output()
	if e != nil {
		t.Fatal("compare CLI", e)
	}
	var cmp DistributionComparison
	if e = json.Unmarshal(b, &cmp); e != nil || math.Abs(cmp.Estimate-o.Comparisons[0].Estimate) > 1e-11 {
		t.Fatal("comparison CLI", e, cmp)
	}
}
func TestVectorDistributionCLIHelper5312(t *testing.T) {
	if os.Getenv("ZS_DIST5312_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runVectors(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing args")
}
