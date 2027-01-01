package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type v3ExpectedFile5208 struct {
	File      string            `json:"file"`
	Status    int64             `json:"status"`
	DataSeq   int64             `json:"data_seq"`
	FileSeq   int64             `json:"file_seq"`
	Spec      int64             `json:"spec"`
	Partition map[string]*int64 `json:"partition"`
	Rows      int64             `json:"rows"`
	Size      int64             `json:"size"`
	Format    string            `json:"format"`
	First     *int64            `json:"first"`
}
type v3ExpectedDV5208 struct {
	v3ExpectedFile5208
	Ref    string `json:"ref"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}
type v3ExpectedPlan5208 struct {
	Case     string               `json:"case"`
	Snapshot int64                `json:"snapshot"`
	Seq      int64                `json:"seq"`
	Schema   int64                `json:"schema"`
	Data     []v3ExpectedFile5208 `json:"data"`
	DVs      []v3ExpectedDV5208   `json:"dvs"`
}
type openedV35208 struct {
	gen    uint64
	commit string
	plan   func(IcebergV3LocalPlanOptions) (*IcebergV3LocalPlan, error)
}

func equalPointer5208(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
func checkFile5208(t *testing.T, a *IcebergV3FilePlan, b v3ExpectedFile5208) {
	t.Helper()
	if filepath.Base(a.Path) != b.File || a.Status != b.Status || a.DataSequence != b.DataSeq || a.FileSequence != b.FileSeq || a.Spec != b.Spec || a.Rows != b.Rows || a.Size != b.Size || a.Format != b.Format || !equalPointer5208(a.FirstRowID, b.First) {
		t.Fatalf("file-plan metadata %+v vs %+v", a, b)
	}
	if len(a.Partition) != len(b.Partition) {
		t.Fatal("partition count")
	}
	for _, x := range a.Partition {
		v, ok := b.Partition[strconv.Itoa(x.ID)]
		if !ok {
			t.Fatal("partition ID")
		}
		if v == nil {
			if x.Value != nil || x.Kind != "null" {
				t.Fatal("explicit null")
			}
		} else {
			if k, ok := x.Value.(int64); !ok || k != *v {
				t.Fatal("partition value", x, v)
			}
		}
	}
}
func metadata5208(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(p, "metadata/current.txt"))
	if e == nil {
		n := strings.TrimSpace(string(b))
		if n == "" || filepath.Base(n) != n {
			t.Fatal("metadata pointer")
		}
		return "metadata/" + n
	}
	files, e := filepath.Glob(filepath.Join(p, "metadata/v*.metadata.json"))
	if e != nil || len(files) == 0 {
		t.Fatal("metadata path", e)
	}
	maxV := 0
	name := ""
	for _, f := range files {
		v, e := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "v"), ".metadata.json"))
		if e != nil {
			t.Fatal(e)
		}
		if v > maxV {
			maxV = v
			name = filepath.Base(f)
		}
	}
	return "metadata/" + name
}
func exerciseV35208(t *testing.T, open func(*testing.T, string) openedV35208) {
	root := os.Getenv("ZS_ROOT5208")
	cache := map[string]openedV35208{}
	get := func(dir string) openedV35208 {
		if o, ok := cache[dir]; ok {
			return o
		}
		o := open(t, dir)
		cache[dir] = o
		return o
	}
	count := 0
	for _, g := range []struct{ fixture, oracle string }{{"impala5072", "studies/5194/out/oracle.jsonl"}, {"iceberg5195", "studies/5195/out/plan-oracle.jsonl"}, {"iceberg5196", "studies/5196/out/plan-oracle.jsonl"}} {
		f, e := os.Open(filepath.Join(root, g.oracle))
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 4096), 1<<20)
		for sc.Scan() {
			var w v3ExpectedPlan5208
			if e := json.Unmarshal(sc.Bytes(), &w); e != nil {
				t.Fatal(e)
			}
			dir := filepath.Join(root, "fixtures", g.fixture, w.Case)
			o := get(dir)
			opt := IcebergV3LocalPlanOptions{Gen: o.gen, Metadata: metadata5208(t, dir), RootCommitment: o.commit, Snapshot: w.Snapshot}
			p, e := o.plan(opt)
			if e != nil {
				t.Fatal(g.fixture, w.Case, w.Snapshot, e)
			}
			if p.RootCommitment != o.commit || p.Generation != o.gen || p.Snapshot != w.Snapshot || p.Sequence != w.Seq || p.SnapshotSchema == nil || *p.SnapshotSchema != w.Schema || len(p.Data) != len(w.Data) {
				t.Fatal("snapshot binding", p, w)
			}
			data := map[string]*IcebergV3FilePlan{}
			for _, x := range p.Data {
				data[filepath.Base(x.Path)] = x
				if x.ConservativePartition {
					t.Fatal("integer partition unexpectedly uncertain")
				}
			}
			for _, x := range w.Data {
				a := data[x.File]
				if a == nil {
					t.Fatal("data missing")
				}
				checkFile5208(t, a, x)
				var dv []v3ExpectedDV5208
				for _, d := range w.DVs {
					if d.Ref == x.File {
						dv = append(dv, d)
					}
				}
				if len(a.Deletes) != len(dv) {
					t.Fatal("DV candidate count", x.File, a.Deletes, dv)
				}
				for i, b := range dv {
					c := a.Deletes[i]
					checkFile5208(t, c, b.v3ExpectedFile5208)
					if filepath.Base(c.ReferencedDataFile) != b.Ref || c.Offset != b.Offset || c.Length != b.Length {
						t.Fatal("exact DV slice")
					}
				}
			}
			count++
		}
		if e := sc.Err(); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	for _, g := range []struct {
		fixture, caseName, oracle string
		spec                      bool
	}{{"iceberg5198", "legacy_delete_upgrade", "studies/5198/out/verify.jsonl", false}, {"iceberg5200", "dv_precedence", "studies/5200/out/verify.jsonl", false}, {"iceberg5207", "partition_evolution", "studies/5207/out/verify.jsonl", true}} {
		dir := filepath.Join(root, "fixtures", g.fixture, g.caseName)
		o := get(dir)
		f, e := os.Open(filepath.Join(root, g.oracle))
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var w struct {
				Snapshot   int64                        `json:"snapshot"`
				Seq        int64                        `json:"seq"`
				Candidates map[string][]json.RawMessage `json:"candidates"`
			}
			if e := json.Unmarshal(sc.Bytes(), &w); e != nil {
				t.Fatal(e)
			}
			p, e := o.plan(IcebergV3LocalPlanOptions{Gen: o.gen, Metadata: metadata5208(t, dir), RootCommitment: o.commit, Snapshot: w.Snapshot})
			if e != nil {
				t.Fatal(g.caseName, w.Snapshot, e)
			}
			if len(p.Data) != len(w.Candidates) || p.Snapshot != w.Snapshot || p.Sequence != w.Seq {
				t.Fatal("candidate snapshot")
			}
			for _, a := range p.Data {
				r := w.Candidates[filepath.Base(a.Path)]
				if len(r) != 4 && !g.spec || len(r) != 5 && g.spec {
					t.Fatal("candidate file")
				}
				var rid *int64
				var ds, fs, sp int64
				var names []string
				for i, v := range []any{&rid, &ds, &fs} {
					if e := json.Unmarshal(r[i], v); e != nil {
						t.Fatal(e)
					}
				}
				n := 3
				if g.spec {
					if e := json.Unmarshal(r[3], &sp); e != nil {
						t.Fatal(e)
					}
					n = 4
				}
				if e := json.Unmarshal(r[n], &names); e != nil {
					t.Fatal(e)
				}
				if !equalPointer5208(a.FirstRowID, rid) || a.DataSequence != ds || a.FileSequence != fs || a.Spec != sp {
					t.Fatal("candidate lineage", a)
				}
				actual := []string{}
				for _, d := range a.Deletes {
					actual = append(actual, filepath.Base(d.Path))
				}
				slices.Sort(actual)
				if !slices.Equal(actual, names) || a.ConservativePartition {
					t.Fatal("expected Java delete candidates", actual, names, a.ConservativePartition)
				}
			}
			count++
		}
		if e := sc.Err(); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	if count != 48 {
		t.Fatal("actual history coverage", count)
	}
	dir := filepath.Join(root, "fixtures/iceberg5196/branch_upgrade")
	o := get(dir)
	opt := IcebergV3LocalPlanOptions{Gen: o.gen, Metadata: metadata5208(t, dir), RootCommitment: o.commit}
	a := opt
	a.Ref = "left"
	left, e := o.plan(a)
	if e != nil {
		t.Fatal(e)
	}
	a.Ref = "right"
	right, e := o.plan(a)
	if e != nil {
		t.Fatal(e)
	}
	if left.Snapshot == right.Snapshot || len(left.Data) != 3 || len(right.Data) != 3 {
		t.Fatal("branch selection")
	}
	for i, x := range left.Data {
		y := right.Data[i]
		if x.URI != y.URI || x.FirstRowID == nil || y.FirstRowID == nil || *x.FirstRowID == *y.FirstRowID {
			t.Fatal("branch-specific row IDs")
		}
	}
	bad := []IcebergV3LocalPlanOptions{opt, opt, opt, opt, opt, opt}
	bad[0].Metadata = "../metadata"
	bad[1].RootCommitment = strings.Repeat("0", 64)
	bad[2].Ref = "no-such-ref"
	bad[3].Snapshot = left.Snapshot
	bad[3].Ref = "right"
	bad[4].MaxEntries = 1
	bad[4].Ref = "right"
	bad[5].MaxMetadataBytes = 1
	for i, x := range bad {
		if _, e := o.plan(x); e == nil {
			t.Fatal("missing refusal", i)
		}
	}
	legacyDir := filepath.Join(root, "fixtures/iceberg5198/legacy_delete_upgrade")
	lo := get(legacyDir)
	if _, e := lo.plan(IcebergV3LocalPlanOptions{Gen: lo.gen, Metadata: metadata5208(t, legacyDir), MaxCandidates: 1}); e == nil {
		t.Fatal("delete candidate budget")
	}
	emptyDir := filepath.Join(root, "fixtures/iceberg5208/empty_v3")
	empty := get(emptyDir)
	p, e := empty.plan(IcebergV3LocalPlanOptions{Gen: empty.gen, Metadata: metadata5208(t, emptyDir), RootCommitment: empty.commit})
	if e != nil || p.Snapshot != 0 || len(p.Data) != 0 || p.NextRowID != 0 {
		t.Fatal("genuine empty V3 table", p, e)
	}
	t.Logf("actual read-only file plans=%d plus genuine empty and branch/budget controls exact", count)
}
