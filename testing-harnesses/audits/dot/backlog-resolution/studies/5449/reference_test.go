// Exact owner DF259 TestDF258Learned plus verbatim focused helper excerpts.
// Minimal generic harness unwrap below preserves failure on any error.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func must2[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func df244Schema(t testing.TB, s string) *TypedSchema {
	t.Helper()
	x := &TypedSchema{}
	if err := x.UnmarshalJSON([]byte(s)); err != nil {
		t.Fatal(err)
	}
	return x
}
func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func df258Ask(t *testing.T, s *Store, q *PlanRequest) ([]string, *PlanResult, error) {
	t.Helper()
	var out []string
	res, err := s.RecordsPlan(t.Context(), q, func(x *PlanResult, r *QueryRow) (bool, error) {
		out = append(out, string((&QueryResult{Fields: x.Fields}).AppendRow(nil, r)))
		return false, nil
	})
	return out, res, err
}

// df258Load makes a typed collection of n rows that row gives as JSON.
func df258Load(t *testing.T, s *Store, schema string, n int, row func(i int) string) *RecordsRoot {
	t.Helper()
	root := must2(s.TypedCreate(df244Schema(t, schema), ""))
	b := &TypedBatch{}
	for i := range n {
		b.Raw = append(b.Raw, json.RawMessage(`{"op":"put","row":`+row(i)+`}`))
	}
	return must2(s.TypedCommit(root.ID, b)).Root
}

const df258Events = `{"fields":[{"name":"id","type":"int64"},{"name":"at","type":"int64"},{"name":"kind","type":"int32"},{"name":"note","type":"text","nullable":true}],"key":["id"]}`

func df258One(t *testing.T, s *Store, text string, args ...any) ([]string, *PlanResult) {
	t.Helper()
	var q PlanRequest
	mustOK(t, json.Unmarshal(fmt.Appendf(nil, text, args...), &q))
	got, res, err := df258Ask(t, s, &q)
	if err != nil {
		t.Fatalf("%s: %v", fmt.Sprintf(text, args...), err)
	}
	return got, res
}

// What a scan learned is used by the next plan, in another process too; a change forgets only what it touched, and never what matters: the
// row that it put where none was is found. Facts of another schema, and damaged ones, say nothing.
func TestDF258Learned(t *testing.T) {
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	defer func() { s.Close() }()
	root := df258Load(t, s, df258Events, 20_000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":"%0100d"}`, i, i*10, i%7, i) })
	ask := func(gen uint64) ([]string, *PlanNode, *PlanResult) {
		got, res := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q,"generation":%d},"where":{"and":[{"field":"kind","op":"eq","value":3},{"field":"at","op":"ge","value":70000},{"field":"at","op":"lt","value":70300}]}}],"select":["e.id"],"limit":100}`, root.ID, gen)
		return got, res.Plan, res
	}
	first, n, _ := ask(0)
	if len(first) != 4 || n.LeftOut != 0 || n.RowsRead != 20_000 {
		t.Fatalf("%v %+v", first, n)
	}
	got, n, res := ask(0)
	if !slices.Equal(got, first) || n.RowsRead > 500 || n.LeftOut < 200 || res.Statistics[0].Facts != "all" {
		t.Fatalf("%v %+v %+v", got, n, res.Statistics)
	}
	s.Close()
	s = must2(OpenStore(dir))
	if got, n, _ = ask(0); !slices.Equal(got, first) || n.RowsRead > 500 {
		t.Fatalf("after a restart %v %+v", got, n)
	}
	// One row is moved into the range, far from it.
	next := must2(s.TypedCommit(root.ID, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"id":15000,"at":70001,"kind":3,"note":null}}`)}})).Root
	got, n, res = ask(next.Gen)
	if n.Estimate.exact() {
		t.Fatalf("a count of another generation: %v", n.Estimate)
	}
	if want := append(slices.Clone(first), `{"e.id":15000}`); !slices.Equal(got, want) || n.RowsRead < 500 || n.RowsRead > 15_000 || res.Statistics[0].Facts != "some" {
		t.Fatalf("after a change %v %+v %+v", got, n, res.Statistics)
	}
	if got, n, _ = ask(root.Gen); !slices.Equal(got, first) || n.RowsRead > 500 {
		t.Fatalf("the older generation %v %+v", got, n)
	}
	// A schema that reads the same bytes otherwise: what was missing has a value now.
	e := &TypedBatch{Evolve: make([]TypedChange, 1)}
	mustOK(t, json.Unmarshal([]byte(`{"op":"add","field":{"name":"late","type":"int32","default":5}}`), &e.Evolve[0]))
	must2(s.TypedCommit(root.ID, e))
	for _, x := range []struct {
		v, rows int
	}{{5, 20_000}, {6, 0}, {5, 20_000}, {6, 0}} {
		_, res := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"late","op":"eq","value":%d}}],"aggregate":[{"op":"count"}]}`, root.ID, x.v)
		if string(res.Aggregates[0]) != fmt.Sprint(x.rows) {
			t.Fatalf("late = %d: %s rows", x.v, res.Aggregates[0])
		}
	}
	// A scan that saw a part of a leaf says nothing of it: the row before its range is there.
	few := `{"version":1,"tables":[{"as":"e","from":{"id":%q,"generation":2},"where":{"and":[{"field":"kind","op":"%s","value":0},{"field":"id","op":"ge","value":%d}]}}],"aggregate":[{"op":"count"}]}`
	part := df258Load(t, s, df258Events, 1000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":0,"kind":%d,"note":null}`, i, b2i(i > 0)) })
	df258One(t, s, few, part.ID, "eq", 1)
	if _, res := df258One(t, s, few, part.ID, "eq", 0); string(res.Aggregates[0]) != "1" {
		t.Fatalf("the first row is not found: %s", res.Aggregates[0])
	}
	// A wider type: the same bytes are other values in an order, in nodes that the change left as they were.
	wide := df258Load(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"f","type":"float32"},{"name":"pad","type":"text"}],"key":["id"]}`, 12_000, func(i int) string {
		return fmt.Sprintf(`{"id":%d,"f":%d.5,"pad":"%0100d"}`, i, i, i)
	})
	more := `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"f","op":"ge","value":11990}}],"aggregate":[{"op":"count"}]}`
	df258One(t, s, more, wide.ID)
	mustOK(t, json.Unmarshal([]byte(`{"op":"alter","name":"f","type":"float64"}`), &e.Evolve[0]))
	must2(s.TypedCommit(wide.ID, e))
	if _, res := df258One(t, s, more, wide.ID); string(res.Aggregates[0]) != "10" {
		t.Fatalf("after the type was widened: %s rows", res.Aggregates[0])
	}
	// Damage.
	s.Close()
	for _, name := range []string{factsFile, factsOldFile} {
		p := filepath.Join(dir, rgPlanCacheDir, name)
		if b, err := os.ReadFile(p); err == nil {
			for i := 40; i < len(b); i += 50 {
				b[i] ^= 0x41
			}
			mustOK(t, os.WriteFile(p, b, 0o644))
		}
	}
	s = must2(OpenStore(dir))
	if got, n, _ = ask(root.Gen); !slices.Equal(got, first) || n.RowsRead != 20_000 {
		t.Fatalf("with damaged facts %v %+v", got, n)
	}
}
