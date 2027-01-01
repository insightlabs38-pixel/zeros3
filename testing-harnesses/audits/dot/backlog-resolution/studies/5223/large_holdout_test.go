package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestV3DecimalExact5223(t *testing.T) {
	root := os.Getenv("ZS_ROOT5208")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	cases := []struct{ path, oracle string }{{"fixtures/iceberg5211/typed_v3", "studies/5211/out/verify.jsonl"}, {"fixtures/iceberg5212/typed_v3", "studies/5212/out/verify.jsonl"}}
	for _, c := range []string{"null", "snappy", "zstandard"} {
		cases = append(cases, struct{ path, oracle string }{"fixtures/iceberg5223/" + c + "/typed_v3", "studies/5220/out/typed-" + c + ".jsonl"})
	}
	count := 0
	for _, c := range cases {
		dir := filepath.Join(root, c.path)
		id, r := importV3Fixture5208(t, s, dir)
		f, e := os.Open(filepath.Join(root, c.oracle))
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var w struct {
				Snapshot, Seq int64
				Files         map[string][]json.RawMessage
			}
			if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
				t.Fatal(e)
			}
			p, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Gen: r.Gen, RootCommitment: hex.EncodeToString(r.commit[:]), Metadata: metadata5208(t, dir), Snapshot: w.Snapshot})
			if e != nil {
				t.Fatal(c.path, e)
			}
			if p.Snapshot != w.Snapshot || p.Sequence != w.Seq || len(p.Data) != len(w.Files) {
				t.Fatal("plan cardinality")
			}
			for _, a := range p.Data {
				name := filepath.Base(a.Path)
				x := w.Files[name]
				if len(x) != 4 {
					t.Fatal("missing expected file")
				}
				var rid *int64
				var ds, fs int64
				var want []string
				for j, d := range []any{&rid, &ds, &fs, &want} {
					if e = json.Unmarshal(x[j], d); e != nil {
						t.Fatal(e)
					}
				}
				if !equalPointer5208(a.FirstRowID, rid) || a.DataSequence != ds || a.FileSequence != fs || a.ConservativePartition {
					t.Fatal("exact row id / candidate scope", a)
				}
				got := []string{}
				for _, v := range a.Deletes {
					got = append(got, filepath.Base(v.Path))
				}
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Fatal("exact attachment", c.path, name, got, want)
				}
				expected := map[string]string{"data0.parquet": "04d2", "data1.parquet": "04d2", "data2.parquet": "fb2e", "data3.parquet": "04d2", "data4.parquet": "00", "data5.parquet": "", "data6.parquet": "00", "new0.parquet": "04d2"}[name]
				n := 0
				for _, v := range a.Partition {
					if v.Name == "d" {
						n++
						if expected == "" {
							if v.Kind != "null" || v.Value != nil {
								t.Fatal("null decimal")
							}
						} else if v.Kind != "decimal-scale-2" || v.Value != expected || !v.exact {
							t.Fatal("canonical decimal", v, expected)
						}
					}
				}
				if n != 1 {
					t.Fatal("decimal field absent")
				}
			}
			count++
			t.Logf("actual %s sequence=%d files=%d exactly scoped candidates=%d", c.path, w.Seq, len(p.Data), p.CandidateCount)
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	if count != 15 {
		t.Fatal("coverage", count)
	}
}
func TestV3DecimalBoundaries5223(t *testing.T) {
	for _, c := range []struct {
		input, want string
		p           int
		valid       bool
	}{
		{"00000000", "00", 9, true}, {"ffffffff", "ff", 9, true}, {"00000000000004d2", "04d2", 18, true}, {"fffffb2e", "fb2e", 9, true}, {"000080", "0080", 9, true}, {"ffff7f", "ff7f", 9, true}, {"00007f", "7f", 9, true}, {"ff80", "80", 9, true}, {"7f", "", 1, false}, {"", "", 9, false}, {"000000000000000000000000000000000001", "01", 9, true},
	} {
		b, _ := hex.DecodeString(c.input)
		v, ok := iceV3Decimal5223(b, c.p)
		if ok != c.valid || ok && hex.EncodeToString(v) != c.want {
			t.Fatal(c, v, ok)
		}
	}
	for _, x := range []string{`{"type":"bytes","logicalType":"decimal","precision":9,"scale":2}`, `{"type":"fixed","name":"d","size":4,"logicalType":"decimal","precision":9,"scale":2}`} {
		var schema any
		if e := json.Unmarshal([]byte(x), &schema); e != nil {
			t.Fatal(e)
		}
		p, e := bergAvroSchema(schema, map[string]*bergAvroType{}, "", 0)
		if e != nil || !p.decimal || p.precision != 9 || p.scale != 2 {
			t.Fatal(x, p, e)
		}
	}
	for _, x := range []string{`{"type":"bytes"}`, `{"type":"fixed","name":"d","size":4,"logicalType":"decimal","precision":9,"scale":19}`} {
		var schema any
		if e := json.Unmarshal([]byte(x), &schema); e != nil {
			t.Fatal(e)
		}
		p, e := bergAvroSchema(schema, map[string]*bergAvroType{}, "", 0)
		if e != nil || p.decimal {
			t.Fatal("unqualified logical type", x, p, e)
		}
	}
}
