package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df245Cmp orders field values by what they are (nil pointer: missing), without the index's encoding.
func df245Cmp(a, b any) int {
	rank := func(x any) int {
		switch x.(type) {
		case df245Missing:
			return 0
		case nil:
			return 1
		}
		return 2
	}
	if c := rank(a) - rank(b); c != 0 || rank(a) < 2 {
		return c
	}
	switch x := a.(type) {
	case bool:
		if y := b.(bool); x != y {
			if y {
				return -1
			}
			return 1
		}
		return 0
	case int64:
		y := b.(int64)
		if x < y {
			return -1
		} else if x > y {
			return 1
		}
		return 0
	case float64:
		y := b.(float64)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		case math.Signbit(x) == math.Signbit(y):
			return 0
		case math.Signbit(x):
			return -1
		}
		return 1
	}
	return bytes.Compare([]byte(a.(string)), []byte(b.(string)))
}

type df245Missing struct{}

func df245Encode(x any, typ string) IndexValue {
	switch v := x.(type) {
	case df245Missing:
		return IndexMissing
	case nil:
		return IndexNull
	case bool:
		return IndexBool(v)
	case int64:
		return IndexInt64(v)
	case float64:
		return IndexFloat64(v)
	}
	if typ == "binary" {
		return IndexBinary(x.(string))
	}
	return IndexText(x.(string))
}

// Encodings order as the values do, in both directions and inside tuples; they are read back; and they give back the JSON they came from.
func TestDF245IndexValues(t *testing.T) {
	r := rand.New(rand.NewPCG(245, 1))
	texts := []string{"", "\x00", "\x00\x00", "a", "a\x00", "a\x00\xff", "a\x00b", "a\x01", "ab", "b", "\xff", "\xff\x00", "é", "a\xff"}
	pools := map[string]func() any{
		"bool": func() any { return r.IntN(2) == 0 },
		"int": func() any {
			return []int64{0, 1, -1, 255, 256, -255, -256, -257, math.MaxInt64, math.MinInt64, r.Int64(), -r.Int64N(1 << 20), r.Int64N(70000)}[r.IntN(13)]
		},
		"float64": func() any {
			return []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), 5e-324, -5e-324, math.MaxFloat64, r.NormFloat64(), r.NormFloat64() * 1e9}[r.IntN(11)]
		},
		"binary": func() any { return texts[r.IntN(len(texts))] },
		"text":   func() any { return texts[r.IntN(len(texts))] },
	}
	types := slices.Sorted(maps.Keys(pools))
	for range 40000 {
		n := 1 + r.IntN(3)
		plan := &idxPlan{}
		a, b := make([]any, n), make([]any, n)
		var ea, eb []byte
		want := 0
		for i := range n {
			typ, desc := types[r.IntN(len(types))], r.IntN(2) == 0
			plan.types, plan.desc = append(plan.types, typ), append(plan.desc, desc)
			for _, x := range []*any{&a[i], &b[i]} {
				switch r.IntN(8) {
				case 0:
					*x = df245Missing{}
				case 1:
					*x = nil
				default:
					*x = pools[typ]()
				}
			}
			if r.IntN(3) == 0 {
				b[i] = a[i]
			}
			va, vb := df245Encode(a[i], typ), df245Encode(b[i], typ)
			if !va.is(typ) || (va == vb) != (df245Cmp(a[i], b[i]) == 0) || (va < vb) != (df245Cmp(a[i], b[i]) < 0) {
				t.Fatalf("%s: %v and %v are %x and %x", typ, a[i], b[i], va, vb)
			}
			if typ != "text" && typ != "binary" && typ != "bool" || typ == "text" && !strings.ContainsAny(fmt.Sprint(a[i]), "\xff") {
				if back, err := idxJSONValue(idxToJSON(va, typ), typ); va != IndexMissing && (err != nil || back != va) {
					t.Fatalf("%s: %v is %s in JSON, and that %x, %v", typ, a[i], idxToJSON(va, typ), back, err)
				}
			}
			ea, eb = va.append(ea, desc), vb.append(eb, desc)
			if c := df245Cmp(a[i], b[i]); want == 0 {
				if want = c; desc {
					want = -c
				}
			}
		}
		ka, kb := texts[1+r.IntN(len(texts)-1)], texts[1+r.IntN(len(texts)-1)]
		if want == 0 {
			want = strings.Compare(ka, kb)
		}
		pa, pb := string(ea)+"\x01"+ka, string(eb)+"\x01"+kb
		if c := strings.Compare(pa, pb); c < 0 != (want < 0) || c > 0 != (want > 0) {
			t.Fatalf("%v %v: %v|%q and %v|%q order %d, want %d", plan.types, plan.desc, a, ka, b, kb, c, want)
		}
		vs := make([]IndexValue, n)
		at, whole, err := plan.split(pa, vs)
		if err != nil || at != len(ea) || pa[at+1:] != ka {
			t.Fatalf("split of %x: %d %v", pa, at, err)
		}
		for i := range vs {
			if vs[i] != df245Encode(a[i], plan.types[i]) || vs[i].Absent() && whole {
				t.Fatalf("split of %x: element %d is %x", pa, i, vs[i])
			}
		}
	}
	for _, bad := range []struct{ raw, typ string }{{"1.5", "int"}, {"9223372036854775808", "int"}, {"-1", "uint"}, {`"1"`, "int"}, {"1", "text"}, {"1", "bool"},
		{`"x"`, "timestamp"}, {`"2026-01-01T00:00:00.0000001Z"`, "timestamp"}, {"true", "float64"}, {"1e999", "float64"}, {`"?"`, "binary"}, {"{}", "text"}} {
		if v, err := idxJSONValue([]byte(bad.raw), bad.typ); err == nil {
			t.Errorf("%s as %s: %x", bad.raw, bad.typ, v)
		}
	}
}

// Members of JSON objects are found as encoding/json finds them, and elements are read from any bytes without reading past them.
func FuzzDF245Decode(f *testing.F) {
	f.Add([]byte(`{"a":1,"b":{"c":[1,"}"],"a":"x"},"a" : "y\"","\u0061":null}`), "a")
	f.Add([]byte(` { "k" : [ { } , "\\" ] , "" : -1.5e3 }`), "")
	f.Add([]byte("\x05a\x00\xffb\x00\x01key"), "x")
	f.Add([]byte("\xfa\x9e\xff\x00\xff\xfe"), "x")
	f.Fuzz(func(t *testing.T, b []byte, name string) {
		for _, desc := range []bool{false, true} {
			if v, n := idxTake(string(b), desc); n > 0 {
				if got := v.append(nil, desc); n > len(b) || !bytes.Equal(got, b[:n]) || idxLen(string(v), 0) != n {
					t.Fatalf("element of %x: %x, %d", b, v, n)
				}
			}
		}
		b = bytes.TrimSpace(b)
		if !json.Valid(b) || !utf8Valid(b) || len(b) == 0 || b[0] != '{' {
			return
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(b, &m) != nil {
			return
		}
		for k := range m {
			if got := idxMember(b, k); !bytes.Equal(got, m[k]) {
				t.Fatalf("member %q of %s: %s, want %s", k, b, got, m[k])
			}
		}
		if _, ok := m[name]; !ok && idxMember(b, name) != nil {
			t.Fatalf("member %q of %s is not there", name, b)
		}
	})
}

func utf8Valid(b []byte) bool { return strings.ToValidUTF8(string(b), "") == string(b) }

// df245Row is a record of the model: its fields as Go values.
type df245Row map[string]any

func (x df245Row) json() []byte {
	m := map[string]any{}
	for k, v := range x {
		if _, no := v.(df245Missing); !no {
			m[k] = v
		}
	}
	m["pad"] = strings.Repeat("p", len(m)*9)
	b, _ := json.Marshal(m)
	return b
}

func df245NewRow(r *rand.Rand) df245Row {
	x := df245Row{"status": []string{"new", "new", "new", "paid", "shipped", "closed"}[r.IntN(6)], "n": r.Int64N(40) - 20, "price": float64(r.IntN(2000)-1000) / 8,
		"ok": r.IntN(2) == 0, "name": []string{"", "a", "a\x00", "ab", "żółw", "zebra"}[r.IntN(6)] + strings.Repeat("x", r.IntN(4)*r.IntN(30))}
	for _, k := range slices.Sorted(maps.Keys(x)) { // the same rows for the same seed
		switch r.IntN(12) {
		case 0:
			x[k] = nil
		case 1:
			x[k] = df245Missing{}
		}
	}
	if r.IntN(200) == 0 {
		x["name"] = strings.Repeat("long ", 900+r.IntN(900)) // no key can hold it
	}
	return x
}

type df245Model map[string]df245Row

// df245Order is the model's whole answer in the order of an index.
func (m df245Model) order(d *IndexDef, match func(df245Row) bool) []string {
	var keys []string
	for k, x := range m {
		if match == nil || match(x) {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b string) int {
		for _, f := range d.Fields {
			c := df245Cmp(m[a][f.Path], m[b][f.Path])
			if f.Desc {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return strings.Compare(a, b)
	})
	return keys
}

func df245Must[T any](v T, err error) func(t *testing.T) T {
	return func(t *testing.T) T { t.Helper(); mustOK(t, err); return v }
}

// df245All goes through all pages of a query.
func df245All(t *testing.T, s *Store, id string, gen uint64, q IndexQuery) (keys []string, last *IndexAnswer) {
	t.Helper()
	for page := 0; ; page++ {
		ans, err := s.IndexSelect(t.Context(), id, gen, q, func(e IndexEntry) error { keys = append(keys, e.Key); return nil })
		mustOK(t, err)
		last = ans
		if ans.Next == "" {
			return keys, last
		}
		if q.After = ans.Next; page > 100000 {
			t.Fatal("the pages do not end")
		}
	}
}

// df245Queries asks an index random questions and compares every page with the model, by postings and by scan.
func df245Queries(t *testing.T, s *Store, id string, d *IndexDef, gen uint64, m df245Model, r *rand.Rand, n int) {
	t.Helper()
	if got, _ := df245All(t, s, id, gen, IndexQuery{Plan: "index"}); !slices.Equal(got, m.order(d, nil)) {
		t.Fatalf("generation %d: the index holds %d records in its order, the model %d in another", gen, len(got), len(m))
	}
	_, err := s.IndexSelect(t.Context(), id, gen, IndexQuery{Plan: "index"}, func(e IndexEntry) error {
		for i, f := range append(slices.Clone(d.Fields), d.Include...) {
			if got := append(slices.Clone(e.Tuple), e.Include...)[i]; got != df245Encode(m[e.Key][f.Path], f.Type) {
				return fmt.Errorf("record %q: %s is %x", e.Key, f.Path, got)
			}
		}
		return nil
	})
	mustOK(t, err)
	var rows []df245Row
	for _, k := range slices.Sorted(maps.Keys(m)) {
		rows = append(rows, m[k])
	}
	for range n {
		q := IndexQuery{Reverse: r.IntN(2) == 0, Values: r.IntN(3) == 0, Limit: 1 + r.IntN(40)}
		var conds []func(df245Row) bool
		pick := func(f IndexField) any {
			if len(rows) == 0 || r.IntN(5) == 0 {
				return df245NewRow(r)[f.Path]
			}
			return rows[r.IntN(len(rows))][f.Path]
		}
		eq := r.IntN(len(d.Fields) + 1)
		for _, f := range d.Fields[:eq] {
			v := pick(f)
			q.Eq = append(q.Eq, df245Encode(v, f.Type))
			conds = append(conds, func(x df245Row) bool { return df245Cmp(x[f.Path], v) == 0 })
		}
		if eq < len(d.Fields) {
			f := d.Fields[eq]
			if text, ok := pick(f).(string); ok && r.IntN(3) == 0 && f.Type == "text" {
				p := text[:r.IntN(len(text)+1)]
				if p = strings.ToValidUTF8(p, ""); p != "" || r.IntN(2) == 0 {
					q.Prefix = &p
					conds = append(conds, func(x df245Row) bool { s, ok := x[f.Path].(string); return ok && strings.HasPrefix(s, p) })
				}
			} else {
				if r.IntN(2) == 0 {
					v, ex := pick(f), r.IntN(2) == 0
					q.From = &IndexBound{df245Encode(v, f.Type), ex}
					conds = append(conds, func(x df245Row) bool { c := df245Cmp(x[f.Path], v); return c > 0 || c == 0 && !ex })
				}
				if r.IntN(2) == 0 {
					v, ex := pick(f), r.IntN(2) == 0
					q.To = &IndexBound{df245Encode(v, f.Type), ex}
					value := v != nil && v != any(df245Missing{})
					conds = append(conds, func(x df245Row) bool {
						c := df245Cmp(x[f.Path], v)
						_, missing := x[f.Path].(df245Missing)
						return (c < 0 || c == 0 && !ex) && (q.From != nil || !value || x[f.Path] != nil && !missing)
					})
				}
			}
		}
		want := m.order(d, func(x df245Row) bool {
			return !slices.ContainsFunc(conds, func(c func(df245Row) bool) bool { return !c(x) })
		})
		if q.Reverse {
			slices.Reverse(want)
		}
		if len(want)/q.Limit > 30 {
			q.Limit = len(want)/8 + 1
		}
		for _, plan := range []string{"index", "scan", ""} {
			q.Plan = plan
			if got, ans := df245All(t, s, id, gen, q); !slices.Equal(got, want) {
				t.Fatalf("generation %d, query %+v by %s: %d records, want %d\n%.300q\n%.300q", gen, q, ans.Plan, len(got), len(want), got, want)
			}
		}
	}
}

func df245Defs(source string) []IndexDef {
	f := func(path, typ string, desc bool) IndexField { return IndexField{Path: path, Type: typ, Desc: desc} }
	return []IndexDef{
		{Source: source, Fields: []IndexField{f("status", "text", false)}},
		{Source: source, Fields: []IndexField{f("status", "text", true), f("n", "int", false), f("price", "float64", true)}, Include: []IndexField{f("name", "text", false), f("ok", "bool", false)}},
		{Source: source, Fields: []IndexField{f("name", "text", false), f("n", "int", true)}},
		{Source: source, Fields: []IndexField{f("name", "text", true), f("ok", "bool", true)}},
		{Source: source, Fields: []IndexField{f("price", "float64", false)}, Include: []IndexField{f("price", "float64", false)}},
	}
}

// df245Batch changes the model and returns the batch that changes the collection so.
func df245Batch(r *rand.Rand, m df245Model, n, keys int) *RecordBatch {
	b := &RecordBatch{}
	for range n {
		k := fmt.Sprintf("k%05d", r.IntN(keys))
		if r.IntN(4) == 0 {
			k += "\x00" // right after the key that it begins with
		}
		if r.IntN(50) == 0 {
			k = string([]byte{0xff, byte(r.IntN(8))})
		}
		if slices.ContainsFunc(b.Ops, func(o RecordOp) bool { return o.Key == k }) {
			continue
		}
		if _, had := m[k]; had && r.IntN(4) == 0 {
			delete(m, k)
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
			continue
		}
		x := df245NewRow(r)
		if old, had := m[k]; had && r.IntN(2) == 0 { // one field
			if x = maps.Clone(old); r.IntN(2) == 0 {
				x["n"] = r.Int64N(40)
			} else {
				x["ok"] = r.IntN(2) == 0
			}
		}
		m[k] = x
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: x.json()})
	}
	return b
}

func df245Steps(t *testing.T, rows int) {
	a, b, c := idxStepRows, idxFoldBytes, idxRebuild
	t.Cleanup(func() { idxStepRows, idxFoldBytes, idxRebuild = a, b, c })
	idxStepRows = rows
}

// Indexes of several shapes, made at once and in many steps, kept up through sparse and dense batches: at every generation, old ones
// too, every query has the model's answer whichever way it is answered, and the index proves against its source.
func TestDF245IndexModel(t *testing.T) {
	for _, c := range []struct {
		name string
		step int
		fold int64
	}{{"whole", 1 << 15, 512}, {"steps", 90, 200}} {
		t.Run(c.name, func(t *testing.T) {
			df245Steps(t, c.step)
			idxFoldBytes = c.fold
			s := newTestStore(t)
			r := rand.New(rand.NewPCG(245, uint64(c.step)))
			src := df245Must(s.RecordsCreate(""))(t)
			m := df245Model{}
			models := map[uint64]df245Model{1: {}}
			var ids []string
			defs := df245Defs(src.ID)
			made := func(at int) { // some on the empty collection, the others on a full one
				for _, d := range defs[len(ids):at] {
					ids = append(ids, df245Must(s.IndexCreate(d, IndexRefreshOptions{}))(t).ID)
				}
			}
			made(2)
			runs, folds, how := 0, int64(0), map[string]int{}
			for gen := uint64(2); gen < 16; gen++ {
				n := 1 + r.IntN(8)
				switch gen {
				case 2:
					n = 600
				case 8:
					n = 350
				}
				root := df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, n, 900)))(t).Root
				models[root.Gen] = maps.Clone(m)
				if gen == 3 {
					made(len(defs))
				}
				for i, id := range ids {
					if gen%5 == uint64(i) {
						continue // it skips some generations
					}
					res := df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t)
					runs, folds = max(runs, len(res.State.Runs)), folds+res.Folded
					how[res.How]++
					if !res.State.Complete || res.State.Gen != root.Gen || res.State.Records != int64(len(m)) {
						t.Fatalf("after a refresh: %+v", res.State)
					}
					d := df245Must(s.IndexOpen(id, 0))(t)
					df245Queries(t, s, id, &d.def, root.Gen, m, r, 6)
					d.Close()
					df245Must(s.IndexVerify(t.Context(), id, 0))(t)
				}
			}
			if runs < 2 || folds == 0 || how["refreshed"] == 0 {
				t.Fatalf("runs %d, folded %d, %v: the workload did not reach them", runs, folds, how)
			}
			for i, id := range ids { // history: where an index generation answers, and where none does
				served := 0
				for _, gen := range slices.Sorted(maps.Keys(models)) {
					old := models[gen]
					src := df245Must(s.RecordsRootAt(src.ID, gen))(t)
					ix, err := s.IndexFor(id, src)
					if errors.Is(err, errIndexStale) {
						if _, err := s.IndexSelect(t.Context(), id, gen, IndexQuery{}, func(IndexEntry) error { return nil }); !errors.Is(err, errIndexStale) {
							t.Fatalf("generation %d without an index: %v", gen, err)
						}
						ans, err := s.IndexSelect(t.Context(), id, gen, IndexQuery{Fallback: true}, func(IndexEntry) error { return nil })
						if err != nil || ans.Plan != "scan" || ans.Rows != len(old) {
							t.Fatalf("generation %d by fallback: %+v %v", gen, ans, err)
						}
						continue
					}
					mustOK(t, err)
					df245Queries(t, s, id, &ix.def, gen, old, r, 2)
					ix.Close()
					served++
				}
				if served < 8 {
					t.Fatalf("index %d answers for %d generations only", i, served)
				}
			}
		})
	}
}

// A build and a refresh that stop after any step answer nothing until they are done; they go on where they stopped, in a store opened
// again, and end as one that was not stopped. When the generations they work between are gone, they start over.
func TestDF245IndexResume(t *testing.T) {
	df245Steps(t, 60)
	dir := t.TempDir()
	s := df245Must(OpenStore(dir))(t)
	r := rand.New(rand.NewPCG(245, 7))
	src := df245Must(s.RecordsCreate(""))(t)
	m := df245Model{}
	gen := df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 400, 700)))(t).Root.Gen
	def := df245Defs(src.ID)[1]
	reopen := func() {
		mustOK(t, s.Close())
		s = df245Must(OpenStore(dir))(t)
	}
	finish := func(id string, want uint64) *IndexResult {
		t.Helper()
		var covered string
		for range 100 {
			reopen()
			res, err := s.IndexRefresh(id, IndexRefreshOptions{Gen: want, Steps: 1})
			if err == nil {
				if res.State.Gen != want || !res.State.Complete {
					t.Fatalf("done, but %+v", res.State)
				}
				return res
			}
			if !errors.Is(err, errIndexPaused) {
				t.Fatal(err)
			}
			if st := res.State; !st.Complete {
				if string(st.Covered) <= covered {
					t.Fatalf("coverage went from %q to %q", covered, st.Covered)
				}
				covered = string(st.Covered)
				if _, err := s.IndexVerify(t.Context(), id, 0); !errors.Is(err, errIndexStale) {
					t.Fatalf("a partial index was verified: %v", err)
				}
				if _, err := s.IndexSelect(t.Context(), id, want, IndexQuery{}, func(IndexEntry) error { return nil }); !errors.Is(err, errIndexStale) {
					t.Fatalf("a partial index answered: %v", err)
				}
			}
		}
		t.Fatal("it never ends")
		return nil
	}
	res, err := s.IndexCreate(def, IndexRefreshOptions{Steps: 2})
	if !errors.Is(err, errIndexPaused) || res.State.Complete || len(res.State.Covered) == 0 {
		t.Fatalf("a build stopped after two steps: %v", err)
	}
	id := res.ID
	finish(id, gen)
	whole := df245Must(s.IndexCreate(def, IndexRefreshOptions{}))(t)
	a, b := df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t), whole
	if len(b.State.Runs) != 0 || a.State.Records != b.State.Records || a.State.IndexBinding != b.State.IndexBinding {
		t.Fatalf("stopped and not stopped: %+v, %+v", a.State, b.State)
	}
	df245Queries(t, s, id, &def, gen, m, r, 20)

	// A refresh that stops; the index still answers for the generation it had.
	old, oldGen := maps.Clone(m), gen
	gen = df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 180, 700)))(t).Root.Gen
	if _, err := s.IndexRefresh(id, IndexRefreshOptions{Steps: 1}); !errors.Is(err, errIndexPaused) {
		t.Fatalf("a refresh stopped after a step: %v", err)
	}
	df245Queries(t, s, id, &def, oldGen, old, r, 4)
	finish(id, gen)
	df245Queries(t, s, id, &def, gen, m, r, 10)

	// Stopped, and the source moves on meanwhile: first what was begun, then the rest.
	df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 180, 700)))(t)
	if _, err := s.IndexRefresh(id, IndexRefreshOptions{Steps: 1}); !errors.Is(err, errIndexPaused) {
		t.Fatal(err)
	}
	gen = df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 20, 700)))(t).Root.Gen
	if res := df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t); res.State.Gen != gen {
		t.Fatalf("%+v", res)
	}
	df245Queries(t, s, id, &def, gen, m, r, 10)

	// Stopped, and the generations it worked between are deleted: from the records alone.
	df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 180, 700)))(t)
	if _, err := s.IndexRefresh(id, IndexRefreshOptions{Steps: 1}); !errors.Is(err, errIndexPaused) {
		t.Fatal(err)
	}
	gen = df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 20, 700)))(t).Root.Gen
	df245Must(s.RecordsRetain(src.ID, 1))(t)
	if res := df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t); res.How != "rebuilt" || res.State.Gen != gen {
		t.Fatalf("%s %+v", res.How, res.State)
	}
	df245Queries(t, s, id, &def, gen, m, r, 10)
	df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	if n := df245Must(s.IndexPrune(id))(t); n == 0 || len(df245Must(s.RecordsGenerations(id))(t)) != 1 {
		t.Fatalf("pruned %d, left %v", n, df245Must(s.RecordsGenerations(id))(t))
	}
	mustOK(t, s.Close())
}

// Unique tuples: a source that breaks them gets no index; batches through IndexCommit cannot break them, in whatever order they come and
// however many write at once; absent values are free; a plain batch that does leaves the index where it was.
func TestDF245IndexUnique(t *testing.T) {
	s := newTestStore(t)
	src := df245Must(s.RecordsCreate(""))(t)
	put := func(k, v string) RecordOp { return RecordOp{Op: "put", Key: k, Value: []byte(v)} }
	commit := func(ops ...RecordOp) *RecordsRoot {
		t.Helper()
		return df245Must(s.RecordsCommit(src.ID, &RecordBatch{Ops: ops}))(t).Root
	}
	commit(put("a", `{"mail":"x","n":1}`), put("b", `{"mail":"y","n":1}`), put("c", `{"mail":null}`), put("d", `{"mail":null}`), put("e", `{}`), put("f", `{}`))
	def := IndexDef{Source: src.ID, Unique: true, Fields: []IndexField{{Path: "n", Type: "int"}}}
	before := len(df245Must(s.Records())(t))
	if _, err := s.IndexCreate(def, IndexRefreshOptions{}); !errors.Is(err, errIndexUnique) || len(df245Must(s.Records())(t)) != before {
		t.Fatalf("an index of values that are there twice: %v", err)
	}
	def.Fields[0] = IndexField{Path: "mail", Type: "text"}
	id := df245Must(s.IndexCreate(def, IndexRefreshOptions{}))(t).ID
	for _, c := range []struct {
		name string
		ops  []RecordOp
		bad  error
	}{
		{"another record's value", []RecordOp{put("g", `{"mail":"x"}`)}, errIndexUnique},
		{"twice in the batch", []RecordOp{put("g", `{"mail":"z"}`), put("h", `{"mail":"z"}`)}, errIndexUnique},
		{"swapped", []RecordOp{put("a", `{"mail":"y"}`), put("b", `{"mail":"x"}`)}, nil},
		{"freed by a delete", []RecordOp{{Op: "delete", Key: "a"}, put("g", `{"mail":"y"}`)}, nil},
		{"absent", []RecordOp{put("h", `{"mail":null}`), put("i", `{}`)}, nil},
		{"its own again", []RecordOp{put("g", `{"mail":"y","more":1}`)}, nil},
		{"another type", []RecordOp{put("g", `{"mail":1}`)}, errIndexValue},
		{"a condition", []RecordOp{{Op: "put", Key: "g", Value: []byte(`{"mail":"w"}`), If: "absent"}}, errRecordsCheck},
	} {
		head := df245Must(s.RecordsRootAt(src.ID, 0))(t).Gen
		res, err := s.IndexCommit(src.ID, &RecordBatch{Ops: c.ops}, []string{id})
		now := df245Must(s.RecordsRootAt(src.ID, 0))(t).Gen
		if c.bad != nil {
			if !errors.Is(err, c.bad) || now != head {
				t.Fatalf("%s: %v, generation %d to %d", c.name, err, head, now)
			}
			continue
		}
		if err != nil || len(res.Indexes) != 1 || res.Indexes[0].State.Gen != now || now != head+1 {
			t.Fatalf("%s: %+v %v", c.name, res, err)
		}
		df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	}
	// Writers that all want the same values: each value is won once.
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := map[string]string{}
	for w := range 4 {
		wg.Go(func() {
			for i := range 12 {
				key, mail := fmt.Sprintf("w%d/%d", w, i), fmt.Sprintf("m%d", i)
				for {
					_, err := s.IndexCommit(src.ID, &RecordBatch{Ops: []RecordOp{put(key, `{"mail":"`+mail+`"}`)}}, []string{id})
					if errors.Is(err, errRecordsConflict) {
						continue
					}
					mu.Lock()
					if err == nil && won[mail] != "" {
						t.Errorf("%s has %s and %s", mail, won[mail], key)
					} else if err == nil {
						won[mail] = key
					} else if !errors.Is(err, errIndexUnique) {
						t.Error(err)
					}
					mu.Unlock()
					break
				}
			}
		})
	}
	wg.Wait()
	df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t)
	df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	if len(won) != 12 {
		t.Fatalf("%d values won", len(won))
	}
	at := df245Must(s.IndexOpen(id, 0))(t)
	at.Close()
	root := commit(put("z", `{"mail":"m1"}`)) // a plain batch
	if _, err := s.IndexRefresh(id, IndexRefreshOptions{}); !errors.Is(err, errIndexUnique) {
		t.Fatalf("a refresh to values that are there twice: %v", err)
	}
	if _, err := s.IndexFor(id, root); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index for a generation that breaks it: %v", err)
	}
	if ix := df245Must(s.IndexOpen(id, 0))(t); ix.rd.root.Gen != at.rd.root.Gen {
		t.Fatal("the failed refresh left a generation")
	} else {
		ix.Close()
	}
}

// What an index must refuse, and what it must not take for an answer.
func TestDF245IndexRefusals(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(245, 9))
	src := df245Must(s.RecordsCreate(""))(t)
	m := df245Model{}
	head := df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 300, 500)))(t).Root
	def := df245Defs(src.ID)[1]
	id := df245Must(s.IndexCreate(def, IndexRefreshOptions{}))(t).ID
	all := func(id string, gen uint64, q IndexQuery) error {
		_, err := s.IndexSelect(t.Context(), id, gen, q, func(IndexEntry) error { return nil })
		return err
	}
	want := func(name string, err, is error) {
		t.Helper()
		if !errors.Is(err, is) {
			t.Fatalf("%s: %v, want %v", name, err, is)
		}
	}
	// An index is not written by hand, nor is a collection dressed up as one.
	_, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: idxKeyState}}})
	want("a batch on an index", err, errIndexRecords)
	_, err = s.RecordsCommit(src.ID, &RecordBatch{Note: idxNote + "ready", Ops: []RecordOp{{Op: "delete", Key: "none"}}})
	want("a note as an index has", err, errRecords)
	want("a collection that is no index", all(src.ID, 0, IndexQuery{}), errNoIndex)
	_, err = s.IndexCreate(IndexDef{Source: id, Fields: def.Fields}, IndexRefreshOptions{})
	want("an index of an index", err, errIndex)
	// A build that does not know indexes writes a generation without the note: no index any more.
	old := df245Must(s.RecordsFork(id, 0, ""))(t) // a fork of an index is one
	mustOK(t, all(old.ID, 0, IndexQuery{Plan: "index"}))
	plain := df245Must(s.RecordsFork(id, 0, "mine"))(t)
	df245Must(s.RecordsCommit(plain.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: idxBase + "x", Value: []byte("y")}}}))(t)
	want("an index that was written by hand", all(plain.ID, 0, IndexQuery{}), errNoIndex)
	// Types, definitions, queries.
	for _, d := range []IndexDef{{Source: src.ID}, {Source: "x", Fields: def.Fields}, {Source: src.ID, Fields: []IndexField{{Path: "a", Type: "varchar"}}},
		{Source: src.ID, Fields: []IndexField{{Type: "int"}}}, {Source: src.ID, Format: "xml", Fields: def.Fields}, {Source: src.ID, Version: 2, Fields: def.Fields},
		{Source: src.ID, Schema: strings.Repeat("0", 64), Fields: def.Fields}, {Source: src.ID, Fields: []IndexField{{Path: "$key", Type: "int"}}},
		{Source: src.ID, Fields: []IndexField{{Path: "a", Type: "decimal"}}}} {
		_, err := s.IndexCreate(d, IndexRefreshOptions{})
		want(fmt.Sprintf("definition %+v", d), err, errIndex)
	}
	_, err = s.IndexCreate(IndexDef{Source: src.ID, Fields: []IndexField{{Path: "name", Type: "int"}}}, IndexRefreshOptions{})
	want("a field of another type", err, errIndexValue)
	for _, q := range []IndexQuery{{Eq: []IndexValue{IndexInt64(1)}}, {Eq: []IndexValue{"", ""}}, {Limit: -1}, {Plan: "guess"}, {From: &IndexBound{Value: IndexFloat64(1)}},
		{Eq: []IndexValue{IndexNull, IndexNull, IndexNull, IndexNull}}, {Eq: []IndexValue{"\x21"}}, {Eq: []IndexValue{IndexNull, IndexNull, IndexNull}, To: &IndexBound{}}} {
		want(fmt.Sprintf("query %+v", q), all(id, 0, q), errIndex)
	}
	// Tokens are of one query on one state of the source.
	page := func(q IndexQuery) *IndexAnswer {
		t.Helper()
		return df245Must(s.IndexSelect(t.Context(), id, head.Gen, q, func(IndexEntry) error { return nil }))(t)
	}
	tok := page(IndexQuery{Limit: 5}).Next
	want("a token for another direction", all(id, 0, IndexQuery{After: tok, Reverse: true}), errIndexToken)
	want("a token for another range", all(id, 0, IndexQuery{After: tok, From: &IndexBound{Value: IndexNull}}), errIndexToken)
	want("no token", all(id, 0, IndexQuery{After: "AAAA"}), errIndexToken)
	// The same records elsewhere are the same answer; other records are not.
	fork := df245Must(s.RecordsFork(src.ID, 0, "fork"))(t)
	ix := df245Must(s.IndexFor(id, fork))(t)
	if ix.Answers(fork) != "contents" || ix.Answers(head) != "generation" {
		t.Fatalf("answers %q and %q", ix.Answers(fork), ix.Answers(head))
	}
	ix.Close()
	next := df245Must(s.RecordsCommit(src.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "new", Value: []byte("{}")}}}))(t).Root
	want("a generation that the index was not made for", all(id, 0, IndexQuery{}), errIndexStale)
	want("the same, with its plan given", all(id, 0, IndexQuery{Plan: "index", Fallback: true}), errIndexStale)
	want("a token of the generation before", all(id, 0, IndexQuery{After: tok, Fallback: true}), errIndexToken)
	back := df245Must(s.RecordsCommit(src.ID, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "new"}}}))(t).Root
	mustOK(t, all(id, back.Gen, IndexQuery{Plan: "index", After: tok, Limit: 5})) // the same records again
	if res := df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t); res.Edits != 0 || res.State.Commitment == idxHex(head.commit) || res.State.Gen != back.Gen {
		t.Fatalf("a refresh to the same records: %+v", res)
	}
	_ = next
	// A record that stops having the type: the index stays, and says which record it is.
	df245Must(s.RecordsCommit(src.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "odd", Value: []byte(`{"n":"one"}`)}}}))(t)
	if _, err := s.IndexRefresh(id, IndexRefreshOptions{}); !errors.Is(err, errIndexValue) || !strings.Contains(err.Error(), `"odd"`) {
		t.Fatalf("a record of another type: %v", err)
	}
	// Postings that say something else than the source, in a generation with a right binding.
	forge := func(edit func(ix *IndexReader) []RecordOp) string {
		f := df245Must(s.RecordsFork(id, 0, ""))(t)
		ix := df245Must(s.IndexOpen(f.ID, 0))(t)
		defer ix.Close()
		df245Must(s.RecordsCommit(f.ID, &RecordBatch{Ops: edit(ix), Note: f.Note, index: true}))(t)
		return f.ID
	}
	first := func(ix *IndexReader) idxEdit { e, _ := ix.merge(nil, "", "", false).live(); return e }
	lost := forge(func(ix *IndexReader) []RecordOp { return []RecordOp{{Op: "delete", Key: idxBase + first(ix).key}} })
	moved := forge(func(ix *IndexReader) []RecordOp {
		e := first(ix)
		vs := make([]IndexValue, 3)
		at, _, _ := ix.split(e.key, vs)
		var b []byte
		for i, v := range []IndexValue{IndexText("zzz"), vs[1], vs[2]} {
			b = v.append(b, ix.desc[i])
		}
		return []RecordOp{{Op: "delete", Key: idxBase + e.key}, {Op: "put", Key: idxBase + string(b) + e.key[at:], Value: e.val}}
	})
	for _, f := range []string{lost, moved} {
		_, err := s.IndexVerify(t.Context(), f, 0)
		want("a forged index", err, errIndexCorrupt)
	}
	want("records by a moved posting", all(moved, back.Gen, IndexQuery{Values: true, Plan: "index"}), errIndexCorrupt)
	bad := forge(func(ix *IndexReader) []RecordOp {
		st := ix.State()
		st.Records++
		return []RecordOp{idxStateOp(&st)}
	})
	if ix := df245Must(s.IndexOpen(bad, 0))(t); ix.Answers(back) != "" {
		t.Fatal("a state with other counts answers")
	} else {
		ix.Close()
	}
	// Too many postings that no key can hold.
	idxLongMax = 3
	defer func() { idxLongMax = 1024 }()
	var ops []RecordOp
	for i := range 4 {
		ops = append(ops, RecordOp{Op: "put", Key: fmt.Sprint("long", i), Value: df245Row{"name": strings.Repeat("x", 5000+i)}.json()})
	}
	ops = append(ops, RecordOp{Op: "delete", Key: "odd"})
	df245Must(s.RecordsCommit(src.ID, &RecordBatch{Ops: ops}))(t)
	_, err = s.IndexCreate(df245Defs(src.ID)[2], IndexRefreshOptions{})
	want("too many long postings", err, errIndex)
}

func idxHex(b [32]byte) string { return fmt.Sprintf("%x", b) }

// The difference of two generations as it streams is the one that recDiffTrees collects, from any key on, and it skips what they share.
func TestDF245Diff(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(245, 3))
	id := df245Must(s.RecordsCreate(""))(t).ID
	var roots []*RecordsRoot
	put := func(n, keys int) {
		b := &RecordBatch{}
		seen := map[string]bool{}
		for range n {
			k := fmt.Sprintf("%05d", r.IntN(keys))
			if seen[k] {
				continue
			}
			seen[k] = true
			if r.IntN(3) == 0 {
				b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
			} else {
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: bytes.Repeat([]byte{byte('a' + r.IntN(20))}, r.IntN(90))})
			}
		}
		roots = append(roots, df245Must(s.RecordsCommit(id, b))(t).Root)
	}
	roots = append(roots, df245Must(s.RecordsRootAt(id, 0))(t))
	for _, n := range []int{9000, 1, 3, 40, 2000, 1, 7000, 12, 2} {
		put(n, 12000)
	}
	all := &RecordBatch{}
	rd := df245Must(s.RecordsOpen(id, 0))(t)
	df245Must(rd.Scan(RecordsScan{}, func(x Record) error {
		all.Ops = append(all.Ops, RecordOp{Op: "delete", Key: x.Key})
		return nil
	}))(t)
	rd.Close()
	roots = append(roots, df245Must(s.RecordsCommit(id, &RecordBatch{Ops: all.Ops[:len(all.Ops)-5]}))(t).Root) // a tree of one level
	type row struct{ k, x, y string }
	str := func(b []byte) string { return fmt.Sprintf("%t%s", b != nil, b) }
	for i, a := range roots {
		for j, b := range roots {
			var want, got []row
			mustOK(t, s.recDiffTrees(a.tree, b.tree, &RecordsDiffResult{}, func(k string, x, y []byte) error {
				want = append(want, row{k, str(x), str(y)})
				return nil
			}))
			for _, from := range []string{"", "0", "06000", fmt.Sprintf("%05d", r.IntN(12000)), "zz"} {
				d := s.idxDiffFrom(a.tree, b.tree, from)
				got = got[:0]
				for {
					k, x, y, ok := d.next()
					if !ok {
						break
					}
					got = append(got, row{k, str(x), str(y)})
				}
				mustOK(t, d.err)
				k := slices.IndexFunc(want, func(x row) bool { return x.k >= from })
				if k < 0 {
					k = len(want)
				}
				if !slices.Equal(got, want[k:]) {
					t.Fatalf("generations %d and %d from %q: %d rows, want %d", i, j, from, len(got), len(want)-k)
				}
				if from == "" && len(want) == 1 && d.read > 2*(int(a.tree.level)+1) {
					t.Fatalf("one change read %d nodes", d.read)
				}
			}
		}
	}
}

// An index goes where its source goes: through gc, captures of space, one export file, an archive of everything; readers keep the
// generation they have while refreshes and prunes go on.
func TestDF245IndexLifecycle(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	r := rand.New(rand.NewPCG(245, 5))
	src := df245Must(s.RecordsCreate(""))(t)
	m := df245Model{}
	df245Must(s.RecordsCommit(src.ID, df245Batch(r, m, 500, 600)))(t)
	defs := df245Defs(src.ID)
	id, id2 := df245Must(s.IndexCreate(defs[1], IndexRefreshOptions{}))(t).ID, df245Must(s.IndexCreate(defs[3], IndexRefreshOptions{}))(t).ID
	old, oldGen := maps.Clone(m), df245Must(s.RecordsRootAt(src.ID, 0))(t)
	held := df245Must(s.IndexFor(id, oldGen))(t)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { // a reader of the generation it holds, all the while
		want := old.order(&defs[1], nil)
		for {
			select {
			case <-stop:
				return
			default:
			}
			var got []string
			it := held.merge(nil, "", "", false)
			for e, ok := it.live(); ok; e, ok = it.live() {
				x, err := held.entry(e)
				if err != nil {
					t.Error(err)
					return
				}
				got = append(got, x.Key)
			}
			if it.err != nil || !slices.Equal(got, want) {
				t.Errorf("a held generation: %d records, want %d: %v", len(got), len(want), it.err)
				return
			}
		}
	})
	gen := oldGen.Gen
	for range 12 {
		res := df245Must(s.IndexCommit(src.ID, df245Batch(r, m, 1+r.IntN(5), 600), []string{id, id2}))(t)
		gen = res.Root.Gen
		if len(res.Behind) > 0 || len(res.Indexes) != 2 {
			t.Fatalf("%+v", res)
		}
		df245Must(s.RecordsRetain(src.ID, 2))(t)
		df245Must(s.IndexPrune(id))(t)
		_, err := s.maintainOnline(t.Context(), b4Opts())
		mustOK(t, err)
		s.purgeReadCaches()
	}
	close(stop)
	wg.Wait()
	held.Close()
	df245Queries(t, s, id, &defs[1], gen, m, r, 10)
	if v := df245Must(s.Verify(true))(t); len(v.Issues) > 0 {
		t.Fatalf("verify: %v", v.Issues)
	}
	// One file, another store: the same commitment, and its source came the same way.
	d := newTestStore(t)
	for _, c := range []string{src.ID, id} {
		var x bytes.Buffer
		df245Must(s.RecordsExport(&x, c, 0, 0))(t)
		df245Must(d.RecordsImport(bytes.NewReader(x.Bytes()), false))(t)
	}
	df245Queries(t, d, id, &defs[1], gen, m, r, 10)
	df245Must(d.IndexVerify(t.Context(), id, 0))(t)
	// An archive of all.
	f := filepath.Join(t.TempDir(), "all.zs3a")
	w := df245Must(os.Create(f))(t)
	df245Must(writeArchive(s, nil, df245Must(s.archiveSelect(true, nil, nil))(t), w, archiveOptions{codec: archLZMA}))(t)
	mustOK(t, w.Close())
	to := t.TempDir()
	df245Must(importArchiveFiles(to, []string{f}, nil))(t)
	a := df245Must(OpenStore(to))(t)
	defer a.Close()
	df245Queries(t, a, id2, &defs[3], gen, m, r, 10)
	df245Must(a.IndexVerify(t.Context(), id2, 0))(t)
	// And it goes on there.
	gen = df245Must(a.IndexCommit(src.ID, df245Batch(r, m, 4, 600), []string{id, id2}))(t).Root.Gen
	df245Queries(t, a, id, &defs[1], gen, m, r, 5)
	mustOK(t, s.Close())
}

// The API, and its boundary: below an owner's prefix only the owner's collections are indexed, and an index that came from elsewhere and
// names another owner's collection reads nothing of it.
func TestDF245IndexServer(t *testing.T) {
	s := newTestStore(t)
	srv, _ := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(srv)
	t.Cleanup(h.Close)
	c := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	df231Owner(t, s, "a")
	df231Owner(t, s, "b")
	ca, cb := df231At(c, "a"), df231At(c, "b")
	call := func(c syncClientConfig, method, op string, q url.Values, body, out any) error {
		_, err := df239Call(c, method, zeros3RecordsPrefix+op, q, body, out)
		return err
	}
	var src RecordsRoot
	mustOK(t, call(ca, "POST", "create", nil, nil, &src))
	ops := `{"ops":[{"op":"put","key":"1","value":"{\"c\":\"x\",\"n\":3}"},{"op":"put","key":"2","value":"{\"c\":\"y\",\"n\":1}"},{"op":"put","key":"3","value":"{\"c\":\"x\"}"}]}`
	mustOK(t, call(ca, "POST", "batch", url.Values{"id": {src.ID}}, json.RawMessage(ops), nil))
	def := json.RawMessage(`{"version":1,"source":"` + src.ID + `","format":"json","fields":[{"path":"c","type":"text"},{"path":"n","type":"int","descending":true}]}`)
	var ix struct {
		ID    string     `json:"id"`
		State IndexState `json:"state"`
	}
	mustOK(t, call(ca, "POST", "index-create", url.Values{"id": {src.ID}}, def, &ix))
	if o := s.ownerOf("records", ix.ID); o == nil || o.rec.Name != "a" {
		t.Fatal("the owner's index is not the owner's")
	}
	var page struct {
		IndexAnswer
		Entries []struct {
			Key    string            `json:"key"`
			Tuple  []json.RawMessage `json:"tuple"`
			Record *Record           `json:"record"`
		} `json:"entries"`
	}
	query := func(c syncClientConfig, id, q string) error {
		page.Entries = nil
		return call(c, "GET", "index-query", url.Values{"id": {id}, "q": {q}}, nil, &page)
	}
	mustOK(t, query(ca, ix.ID, `{"eq":["x"],"values":true}`))
	if len(page.Entries) != 2 || page.Entries[0].Key != "1" || string(page.Entries[1].Tuple[1]) != `{"missing":true}` || string(page.Entries[0].Record.Value) != `{"c":"x","n":3}` {
		t.Fatalf("%+v", page)
	}
	mustOK(t, query(ca, ix.ID, `{"eq":["x"],"ge":{"missing":true},"le":null}`))
	if len(page.Entries) != 1 || page.Entries[0].Key != "3" {
		t.Fatalf("%+v", page)
	}
	var list []IndexInfo
	mustOK(t, call(ca, "GET", "index-list", url.Values{"id": {src.ID}}, nil, &list))
	if len(list) != 1 || list[0].ID != ix.ID {
		t.Fatalf("%+v", list)
	}
	mustOK(t, call(ca, "POST", "index-commit", url.Values{"id": {src.ID}}, json.RawMessage(`{"indexes":["`+ix.ID+`"],"batch":{"ops":[{"op":"delete","key":"1"}]}}`), nil))
	mustOK(t, call(ca, "GET", "index-verify", url.Values{"id": {ix.ID}}, nil, nil))
	// Another owner.
	df231Refused(t, "another owner's index", query(cb, ix.ID, `{}`))
	df231Refused(t, "an index of another owner's collection", call(cb, "POST", "index-create", url.Values{"id": {src.ID}}, def, nil))
	mustOK(t, call(cb, "GET", "index-list", nil, nil, &list))
	if len(list) != 0 {
		t.Fatalf("another owner lists %+v", list)
	}
	var file bytes.Buffer
	df245Must(s.RecordsExport(&file, ix.ID, 0, 0))(t)
	var got RecordsImportResult
	resp, data, err := cb.signAndDo(t.Context(), http.MethodPost, zeros3RecordsPrefix+"import?as_new=1", file.Bytes(), nil)
	mustOK(t, err)
	if resp.StatusCode != 200 || json.Unmarshal(data, &got) != nil {
		t.Fatalf("import: %d %s", resp.StatusCode, data)
	}
	for _, q := range []string{`{"values":true}`, `{"plan":"scan"}`, `{"fallback":true}`} {
		df231Refused(t, "an index that names another owner's collection", query(cb, got.ID, q))
	}
	df231Refused(t, "its refresh", call(cb, "POST", "index-refresh", url.Values{"id": {got.ID}}, nil, nil))
	// Errors have their codes.
	for _, x := range []struct {
		op, q, code string
	}{{"index-query", `{"eq":[5]}`, "InvalidArgument"}, {"index-query", `{"after":"AAAA"}`, "InvalidToken"}} {
		if err := query(ca, ix.ID, x.q); err == nil || !strings.Contains(err.Error(), x.code) {
			t.Fatalf("%s: %v", x.q, err)
		}
	}
	mustOK(t, call(ca, "POST", "batch", url.Values{"id": {src.ID}}, json.RawMessage(`{"ops":[{"op":"put","key":"9","value":"{}"}]}`), nil))
	if err := query(ca, ix.ID, `{}`); err == nil || !strings.Contains(err.Error(), "IndexStale") {
		t.Fatalf("a stale index: %v", err)
	}
	if err := call(ca, "POST", "batch", url.Values{"id": {ix.ID}}, json.RawMessage(ops), nil); err == nil || !strings.Contains(err.Error(), "RecordsAreIndex") {
		t.Fatalf("a batch on an index: %v", err)
	}
}

func TestDF245IndexCLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "st")
	run := func(want int, args ...string) (string, string) {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, append(append([]string{"records"}, args...), "-store", dir)...)
		if code != want {
			t.Fatalf("records %v: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out, errOut
	}
	var root struct {
		ID string `json:"id"`
	}
	out, _ := run(0, "create")
	mustOK(t, json.Unmarshal([]byte(out), &root))
	src := root.ID
	ops := filepath.Join(t.TempDir(), "ops")
	var b strings.Builder
	for i := range 40 {
		v, _ := json.Marshal(fmt.Sprintf(`{"at":"2026-12-%02dT00:00:00Z","who":{"name":"u%d"}}`, 1+i%20, i%3))
		fmt.Fprintf(&b, `{"op":"put","key":"%02d","value":%s}`+"\n", i, v)
	}
	mustOK(t, os.WriteFile(ops, []byte(b.String()), 0o644))
	run(0, "batch", src, ops)
	out, _ = run(0, "index", "create", src, "-field", "/who/name:text", "-field", "at:timestamp:desc", "-include", "$key:text")
	mustOK(t, json.Unmarshal([]byte(out), &root))
	id := root.ID
	out, how := run(0, "index", "query", id, "-eq", `"u1"`, "-ge", `"2026-12-10T00:00:00Z"`, "-limit", "3")
	if n := strings.Count(out, "\n"); n != 3 || !strings.Contains(out, `"tuple":["u1","2026-12-20T00:00:00Z"]`) || !strings.Contains(how, `"plan":"index"`) {
		t.Fatalf("query: %s %s", out, how)
	}
	var ans IndexAnswer
	mustOK(t, json.Unmarshal([]byte(how), &ans))
	out, _ = run(0, "index", "query", id, "-eq", `"u1"`, "-ge", `"2026-12-10T00:00:00Z"`, "-after", ans.Next)
	if n := strings.Count(out, "\n"); n == 0 || n > 10 {
		t.Fatalf("the next page: %s", out)
	}
	mustOK(t, os.WriteFile(ops, []byte(`{"op":"delete","key":"01"}`), 0o644))
	run(0, "index", "commit", src, ops, "-index", id)
	run(0, "index", "verify", id)
	run(0, "delete", src, "02")
	run(1, "index", "query", id)
	run(0, "index", "query", id, "-fallback")
	run(0, "index", "refresh", id)
	run(0, "index", "prune", id)
	run(0, "index", "query", id, "-prefix", "u", "-values", "-reverse")
	if out, _ = run(0, "index", "list", src); strings.Count(out, `"definition"`) != 1 {
		t.Fatalf("list: %s", out)
	}
	run(1, "index", "query", id, "-eq", "{")
	run(2, "index", "create", src)
	run(1, "put", id, "k", "v")
}

// Records that are some rows of their collection's map only, with a field that a row names and another row holds, as typed collections
// have them (section 16zz6): a format reads them by part, count and the generation they are in. And the batch that a transaction commits
// beside the source's is the one that a refresh makes.
func TestDF245IndexFormat(t *testing.T) {
	const part, large = "\x10", "\x20"
	s := newTestStore(t)
	rows := map[[32]byte]int64{}
	idxFormats["fixture"] = func(d *IndexDef) (*idxFormat, error) {
		if d.Schema != strings.Repeat("ab", 32) {
			return nil, fmt.Errorf("%w: another schema", errIndex)
		}
		return &idxFormat{part: part, val: true, count: func(r *RecordsRoot) int64 { return rows[r.tree.sum] }, extract: func(src *RecordsReader, key string, val []byte, out []IndexValue) error {
			rest := string(val) // elements in the order of their IDs, from 1
			for id := uint32(1); rest != ""; id++ {
				v, n := idxTake(rest, false)
				if n == 0 {
					return errors.New("row")
				}
				if rest = rest[n:]; id == 2 && v == IndexBinary("large") {
					b, ok, err := src.Get(large + key)
					if err != nil || !ok {
						return fmt.Errorf("a large field: %v", err)
					}
					v = IndexText(string(b))
				}
				for i, f := range slices.Concat(d.Fields, d.Include) {
					if f.ID == id {
						out[i] = v
					}
				}
			}
			return nil
		}}, nil
	}
	defer delete(idxFormats, "fixture")
	src := df245Must(s.RecordsCreate(""))(t)
	r := rand.New(rand.NewPCG(245, 11))
	type rec struct {
		n    int64
		text string
	}
	model := map[string]rec{}
	commit := func(n int) *RecordsRoot {
		b := &RecordBatch{}
		puts := map[string]*[]byte{"\x00schema": {1}}
		for range n {
			k := string(IndexInt64(r.Int64N(300)))
			if _, had := model[k]; had && r.IntN(4) == 0 {
				delete(model, k)
				puts[part+k], puts[large+k] = nil, nil
				continue
			}
			x := rec{r.Int64N(50), strings.Repeat(string(rune('a'+r.IntN(4))), 1+r.IntN(3)*700)}
			model[k] = x
			v := []byte(IndexInt64(x.n))
			if len(x.text) > 600 {
				v, puts[large+k] = append(v, IndexBinary("large")...), &[]byte{}
				*puts[large+k] = []byte(x.text)
			} else {
				v, puts[large+k] = append(v, IndexText(x.text)...), nil
			}
			puts[part+k] = &v
		}
		for k, v := range puts {
			if v == nil {
				b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
			} else {
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: *v})
			}
		}
		root := df245Must(s.RecordsCommit(src.ID, b))(t).Root
		rows[root.tree.sum] = int64(len(model))
		return root
	}
	commit(250)
	def := IndexDef{Source: src.ID, Format: "fixture", Schema: strings.Repeat("ab", 32), Fields: []IndexField{{ID: 2, Type: "text", Desc: true}, {ID: 1, Type: "int"}}}
	a := df245Must(s.IndexCreate(def, IndexRefreshOptions{}))(t).ID
	b := df245Must(s.RecordsFork(a, 0, ""))(t).ID
	for range 12 {
		root := commit(1 + r.IntN(9))
		to, head := df245Must(s.RecordsOpen(src.ID, root.Gen))(t), df245Must(s.RecordsOpen(b, 0))(t)
		batch := df245Must(s.idxFollow(head, to))(t)
		x, y := df245Must(s.IndexRefresh(a, IndexRefreshOptions{}))(t), df245Must(s.RecordsCommit(b, batch))(t)
		if x.Root.Contents() != y.Root.Contents() || x.Root.Note != y.Root.Note {
			t.Fatal("a transaction's batch and a refresh differ")
		}
		head.Close()
		to.Close()
		for _, plan := range []string{"index", "scan"} {
			var got []string
			df245Must(s.IndexSelect(t.Context(), b, root.Gen, IndexQuery{Plan: plan, Values: true}, func(e IndexEntry) error { got = append(got, e.Key); return nil }))(t)
			want := slices.SortedFunc(maps.Keys(model), func(p, q string) int {
				u, v := model[p], model[q]
				if c := strings.Compare(v.text, u.text); c != 0 {
					return c
				} else if u.n != v.n {
					return int(u.n - v.n)
				}
				return strings.Compare(p, q)
			})
			if !slices.Equal(got, want) {
				t.Fatalf("by %s: %d records, want %d", plan, len(got), len(want))
			}
		}
		df245Must(s.IndexVerify(t.Context(), b, 0))(t)
	}
	to, head := df245Must(s.RecordsOpen(src.ID, 2))(t), df245Must(s.RecordsOpen(b, 0))(t)
	defer to.Close()
	defer head.Close()
	df245Must(s.RecordsRetain(src.ID, 1))(t)
	commit(1)
	df245Must(s.RecordsRetain(src.ID, 1))(t)
	if _, err := s.idxFollow(head, to); !errors.Is(err, errIndexStale) {
		t.Fatalf("a batch from a generation that is gone: %v", err)
	}
}
