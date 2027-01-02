package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df258Table is a table of a request and its rows in the reference.
type df258Table struct {
	as    string
	from  RecordsAt
	json  bool
	ref   *df247Ref
	where *QueryExpr
	truth func(df247Row) int
}

func df258Field(name string) tqField {
	f := df247Fields[slices.IndexFunc(df247Fields, func(x tqField) bool { return x.Name == name })]
	f.seal()
	return f
}

// df258Join is the reference: nested loops over plain rows, without the engine's values, comparisons or order.
func df258Join(tabs []df258Table, on [][4]string) (out [][]string) {
	at := func(as string) int { return slices.IndexFunc(tabs, func(t df258Table) bool { return t.as == as }) }
	row := make([]string, len(tabs))
	var down func(i int)
	down = func(i int) {
		if i == len(tabs) {
			out = append(out, slices.Clone(row))
			return
		}
	keys:
		for _, k := range tabs[i].ref.keys {
			if tabs[i].truth(tabs[i].ref.rows[k]) != 1 {
				continue
			}
			row[i] = k
			for _, e := range on {
				a, b := at(e[0]), at(e[2])
				if max(a, b) != i {
					continue
				}
				x, y := tabs[a].ref.rows[row[a]][e[1]], tabs[b].ref.rows[row[b]][e[3]]
				if x == nil || y == nil || df247Cmp(x, y) != 0 {
					continue keys
				}
			}
			down(i + 1)
		}
	}
	down(0)
	return out
}

func df258Cmp(tabs []df258Table, order [][2]any, a, b []string) int {
	rank := func(x df247Row, f string) int {
		if v, ok := x[f]; !ok {
			return 0
		} else if v == nil {
			return 1
		}
		return 2
	}
	for _, o := range order {
		name := o[0].([2]any)
		i, f := name[0].(int), name[1].(string)
		x, y := tabs[i].ref.rows[a[i]], tabs[i].ref.rows[b[i]]
		c := cmp.Compare(rank(x, f), rank(y, f))
		if c == 0 && rank(x, f) == 2 {
			if c = df247Cmp(x[f], y[f]); c == 0 && f == "ratio" && !math.IsNaN(x[f].(float64)) {
				s := func(v any) int { return map[bool]int{false: 1}[math.Signbit(v.(float64))] }
				c = cmp.Compare(s(x[f]), s(y[f]))
			}
		}
		if o[1].(bool) {
			c = -c
		}
		if c != 0 {
			return c
		}
	}
	return slices.Compare(a, b)
}

func df258Line(tabs []df258Table, sel [][2]any, row []string) string {
	b := []byte{'{'}
	for _, s := range sel {
		i, name := s[0].(int), s[1].(string)
		v, ok := tabs[i].ref.rows[row[i]][name]
		if !ok {
			continue
		}
		if len(b) > 1 {
			b = append(b, ',')
		}
		f := df258Field(name)
		x, err := f.value(df247JSON(name, v))
		if err != nil {
			panic(err)
		}
		b = f.Type.appendJSON(fmt.Appendf(b, "%q:", tabs[i].as+"."+name), &x)
	}
	return string(append(b, '}'))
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

func (n *PlanNode) each(fn func(*PlanNode)) {
	if n != nil {
		fn(n)
		n.Probe.each(fn)
		n.Build.each(fn)
	}
}

// Random tables, with and without a schema and with indexes, at older and newer generations; random expressions, joins, orders and limits; and
// every way that can be forced, with little memory too: each answer is that of nested loops over plain values.
func TestDF258PlanModel(t *testing.T) {
	old := qpLeastMemory
	qpLeastMemory = 1 << 11
	t.Cleanup(func() { qpLeastMemory = old })
	saw := map[string]int{}
	t.Cleanup(func() { qpHashMask = ^uint64(0) })
	for seed := range 5 {
		qpHashMask = []uint64{^uint64(0), 7}[seed%2] // different keys share a hash
		s := newTestStore(t)
		r := rand.New(rand.NewPCG(uint64(seed), 258))
		var have []df258Table
		for i, n := range []int{12, 60, 160, 420} {
			ref := df247Table(r, n)
			if i == 1 {
				root, err := s.RecordsCreate("")
				mustOK(t, err)
				b := &RecordBatch{}
				for _, k := range ref.keys {
					b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: ref.rows[k].json()})
				}
				res, err := s.RecordsCommit(root.ID, b)
				mustOK(t, err)
				df247Index(t, s, root.ID, false, IndexField{Path: "city", Type: "text"}, IndexField{Path: "qty", Type: "int", Desc: true})
				have = append(have, df258Table{from: RecordsAt{ID: root.ID, Generation: res.Root.Gen}, json: true, ref: ref})
				continue
			}
			root := df247Typed(t, s, ref)
			for _, l := range [][]IndexField{{{Path: "qty"}}, {{Path: "city"}, {Path: "price", Desc: true}}, {{Path: "big", Desc: true}, {Path: "city"}}} {
				df247Index(t, s, root.ID, false, l...)
			}
			have = append(have, df258Table{from: RecordsAt{ID: root.ID, Generation: root.Gen}, ref: ref})
			// The next generation: a few rows less and others more.
			next := &df247Ref{rows: map[string]df247Row{}}
			b := &TypedBatch{}
			for k, v := range ref.rows {
				next.rows[k] = v
			}
			for range 1 + n/20 {
				k := ref.keys[r.IntN(len(ref.keys))]
				if _, ok := next.rows[k]; ok {
					delete(next.rows, k)
					b.Raw = append(b.Raw, json.RawMessage(`{"op":"delete","key":[`+string(df247JSON("id", k))+`]}`))
				}
			}
			more := df247Table(r, 1+n/20)
			for _, k := range more.keys {
				if _, ok := ref.rows[k]; !ok {
					next.rows[k] = more.rows[k]
					b.Raw = append(b.Raw, df247Put1(more.rows[k]))
				}
			}
			for k := range next.rows {
				next.keys = append(next.keys, k)
			}
			slices.Sort(next.keys)
			res, err := s.TypedCommit(root.ID, b)
			mustOK(t, err)
			have = append(have, df258Table{from: RecordsAt{ID: root.ID, Generation: res.Root.Gen}, ref: next})
		}
		for n := range 90 {
			var tabs []df258Table
			q := PlanRequest{Version: 1}
			for i := range 1 + r.IntN(4) {
				x := have[r.IntN(len(have))]
				if i > 1 && len(x.ref.keys) > 100 { // what the loops can do
					x = have[0]
				}
				x.as = fmt.Sprintf("t%d", i)
				e, truth := df247Expr(r, 2)
				if x.truth = func(df247Row) int { return 1 }; r.IntN(3) > 0 {
					x.where, x.truth = &e, truth
				}
				y := PlanTable{As: x.as, From: x.from, Where: x.where}
				if x.json {
					y.Fields = df247Fields
				}
				tabs, q.Tables = append(tabs, x), append(q.Tables, y)
			}
			var on [][4]string
			for i := 1; i < len(tabs); i++ {
				for range 1 + r.IntN(5)/4 {
					f := [][2]string{{"id", "id"}, {"id", "id"}, {"qty", "qty"}, {"city", "city"}, {"ratio", "ratio"}, {"qty", "big"}, {"big", "qty"}, {"city", "id"}, {"id", "city"}, {"price", "price"}, {"open", "open"}, {"blob", "blob"}}[r.IntN(12)]
					e := [4]string{tabs[r.IntN(i)].as, f[0], tabs[i].as, f[1]}
					on = append(on, e)
					x := PlanEqual{e[0] + "." + e[1], e[2] + "." + e[3]}
					if r.IntN(2) == 0 {
						x.Left, x.Right = x.Right, x.Left
					}
					q.Join = append(q.Join, x)
				}
			}
			rows := df258Join(tabs, on)
			if len(rows) > 40_000 {
				continue
			}
			var sel, order [][2]any
			pick := func() [2]any { return [2]any{r.IntN(len(tabs)), df247Fields[r.IntN(len(df247Fields))].Name} }
			agg := r.IntN(6) == 0
			if !agg {
				for range 1 + r.IntN(6) {
					if x := pick(); !slices.Contains(sel, x) {
						sel = append(sel, x)
						q.Select = append(q.Select, tabs[x[0].(int)].as+"."+x[1].(string))
					}
				}
				for range r.IntN(3) {
					x := pick()
					if slices.ContainsFunc(order, func(o [2]any) bool { return o[0] == any(x) }) {
						continue
					}
					desc := r.IntN(2) == 0
					order = append(order, [2]any{x, desc})
					q.Order = append(q.Order, QueryOrder{tabs[x[0].(int)].as + "." + x[1].(string), desc})
				}
				q.Limit = []int{0, 0, 1, 5, 70, 2000}[r.IntN(6)]
			} else {
				q.Aggregate = []QueryAggregate{{Op: "count"}, {Op: "count", Field: tabs[0].as + ".qty"}, {Op: "sum", Field: tabs[0].as + ".price"}, {Op: "min", Field: tabs[0].as + ".id"}, {Op: "max", Field: tabs[len(tabs)-1].as + ".city"}}
			}
			var want []string
			if sorted := len(order) > 0 || q.Limit > 0; !agg {
				if sorted {
					slices.SortFunc(rows, func(a, b []string) int { return df258Cmp(tabs, order, a, b) })
				}
				for i, x := range rows {
					if q.Limit == 0 || i < q.Limit {
						want = append(want, df258Line(tabs, sel, x))
					}
				}
			} else {
				count, sum := 0, new(big.Rat)
				var least, most []string
				for _, x := range rows {
					first := tabs[0].ref.rows[x[0]]
					if first["qty"] != nil {
						count++
					}
					if v, _ := first["price"].(*big.Rat); v != nil {
						sum.Add(sum, v)
						least = append(least, "") // there is a sum
					}
					if v, ok := tabs[len(tabs)-1].ref.rows[x[len(tabs)-1]]["city"].(string); ok {
						most = append(most, v)
					}
				}
				want = []string{fmt.Sprint(len(rows)), fmt.Sprint(count), "null", "null", "null"}
				if len(least) > 0 {
					want[2] = `"` + sum.FloatString(2) + `"`
				}
				if len(rows) > 0 {
					want[3] = string(df247JSON("id", slices.MinFunc(rows, func(a, b []string) int { return strings.Compare(a[0], b[0]) })[0]))
				}
				if len(most) > 0 {
					want[4] = string(df247JSON("city", slices.Max(most)))
				}
			}
			for try := range 7 {
				ask := q
				f := &PlanForce{Access: map[string]string{}}
				switch try {
				case 0:
				case 1:
					ask.Sample, ask.Prices = -1, "fixed"
				case 2:
					ask.MaxMemory = int64(1 << (11 + r.IntN(4)))
					f.Join = "hash"
				default:
					f.Join = []string{"", "hash", "lookup"}[r.IntN(3)]
					f.Fields = []string{"", "before", "with", "after"}[r.IntN(4)]
					if ask.Sample = []int{0, -1, 2, 5}[r.IntN(4)]; try == 3 {
						f.Access[tabs[r.IntN(len(tabs))].as] = []string{"all", "keys", "index"}[r.IntN(3)]
					}
				}
				if try > 1 {
					ask.Force = f
				}
				text, _ := json.Marshal(ask)
				got, res, err := df258Ask(t, s, &ask)
				if errors.Is(err, errQuery) && strings.Contains(err.Error(), "force") || errors.Is(err, errPlanMemory) && try == 2 {
					saw[map[bool]string{true: "refused memory", false: "refused force"}[try == 2]]++
					continue
				}
				if err != nil {
					t.Fatalf("seed %d.%d: %s: %v", seed, n, text, err)
				}
				if agg {
					for _, x := range res.Aggregates {
						got = append(got, string(x))
					}
				} else if len(order) == 0 && q.Limit == 0 {
					slices.Sort(got)
					slices.Sort(want)
				}
				if !slices.Equal(got, want) {
					i := 0
					for i < min(len(got), len(want)) && got[i] == want[i] {
						i++
					}
					t.Fatalf("seed %d.%d.%d: %s\n%s %d rows, want %d; first other at %d\n got %v\nwant %v", seed, n, try, text, res.Plan.planText(nil, 0, true), len(got), len(want), i, got[i:min(len(got), i+2)], want[i:min(len(want), i+2)])
				}
				if !agg && (q.Limit == 0 || len(rows) < q.Limit) && res.More {
					t.Fatalf("%s: says that there is more", text)
				}
				res.Plan.each(func(n *PlanNode) {
					saw[n.Op+" "+n.Access]++
					saw["switched"] += b2i(n.Switched)
					saw["passes"] += b2i(n.Passes > 1)
					saw["left out"] += b2i(n.LeftOut > 0)
				})
				saw["after"] += b2i(len(res.After) > 0)
				for _, x := range res.Statistics {
					saw["stale"] += b2i(x.Stale != "")
				}
			}
		}
	}
	t.Log(saw)
	for _, k := range []string{"scan all", "scan keys", "scan index", "scan none", "hash ", "lookup key", "lookup index", "switched", "passes", "left out", "after", "stale", "refused force"} {
		if saw[k] == 0 {
			t.Errorf("no plan had %q", k)
		}
	}
}

// Facts never exclude a leaf that has a row for which the expression is true, whatever they know; and they exclude most that have none.
func TestDF258Facts(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 258))
	c := tqCompiler{fields: slices.Clone(df247Fields), byName: map[string]int{}}
	for i := range c.fields {
		c.fields[i].seal()
		c.byName[c.fields[i].Name] = i
	}
	out, could := 0, 0
	for range 6000 {
		ref := df247Table(r, 1+r.IntN(4))
		if r.IntN(3) == 0 { // text that is longer than what is kept of it
			for _, k := range ref.keys {
				ref.rows[k]["city"] = strings.Repeat("a", 22+r.IntN(4)) + []string{"", "b", "\x00", "\U0010ffff"}[r.IntN(4)]
				ref.rows[k]["blob"] = strings.Repeat("\xff", 20+r.IntN(8))
			}
		}
		known := map[int]*qpFact{}
		all := map[int]*qpFact{}
		for f := range c.fields {
			col := &tqCol{}
			col.reset(c.fields[f].class, len(ref.keys))
			for i, k := range ref.keys {
				if v, ok := ref.rows[k][c.fields[f].Name]; ok {
					x := must2(c.fields[f].value(df247JSON(c.fields[f].Name, v)))
					col.set(c.fields[f].class, i, &x)
				}
			}
			a := qpFactOf(c.fields[f].Type, c.fields[f].class, col, 0, 1)
			b := qpFactOf(c.fields[f].Type, c.fields[f].class, col, 1, len(ref.keys))
			g := &qpGroup{leaves: []qpFact{a, b}}
			if g = qpGroupDecode(g.encode(), 2); g == nil || g.leaves[0] != a || g.leaves[1] != b {
				t.Fatal("facts do not come back")
			}
			if all[f] = &g.all; r.IntN(4) > 0 {
				known[f] = &g.all
			}
		}
		e, truth := df247Expr(r, 2)
		if n := len(ref.keys); r.IntN(4) == 0 { // a value that is there, or the longest beginning
			v, _ := ref.rows[ref.keys[r.IntN(n)]]["city"].(string)
			op := []string{"eq", "prefix", "le", "ge", "lt", "gt", "ne"}[r.IntN(7)]
			e = QueryExpr{Field: "city", Op: op, Value: df247JSON("city", v)}
			truth = func(x df247Row) int {
				y, ok := x["city"].(string)
				if !ok {
					return 0
				}
				c := strings.Compare(y, v)
				if map[string]bool{"eq": c == 0, "prefix": strings.HasPrefix(y, v), "le": c <= 0, "ge": c >= 0, "lt": c < 0, "gt": c > 0, "ne": c != 0}[op] {
					return 1
				}
				return -1
			}
		}
		if r.IntN(10) == 0 { // the two zeros are equal
			z := []float64{0, math.Copysign(0, -1)}
			v, w := z[r.IntN(2)], z[r.IntN(2)]
			for _, k := range ref.keys {
				ref.rows[k]["ratio"] = v
			}
			g := df258Field("ratio")
			x := must2(g.value(df247JSON("ratio", v)))
			col := &tqCol{}
			col.reset(tqClassFloat, 1)
			col.set(tqClassFloat, 0, &x)
			f := qpFactOf(g.Type, tqClassFloat, col, 0, 1)
			known[c.byName["ratio"]], all[c.byName["ratio"]] = &f, &f
			op := []string{"eq", "le", "ge", "in", "lt", "gt", "ne"}[r.IntN(7)]
			e = QueryExpr{Field: "ratio", Op: op, Value: df247JSON("ratio", w)}
			if op == "in" {
				e.Value, e.Values = nil, []json.RawMessage{df247JSON("ratio", w)}
			}
			truth = func(df247Row) int { return 2*b2i(op == "eq" || op == "le" || op == "ge" || op == "in") - 1 }
		}
		c.nodes = 0
		n, err := c.expr(&e, 1)
		mustOK(t, err)
		test, some := qpTestOf(n, c.fields), false
		for _, k := range ref.keys {
			some = some || truth(ref.rows[k]) == 1
		}
		if may := test.may(func(f int) *qpFact { return known[f] }); some && !may {
			b, _ := json.Marshal(e)
			t.Fatalf("%s: facts exclude %v", b, ref.rows)
		}
		if !some {
			could++
			out += b2i(!test.may(func(f int) *qpFact { return all[f] }))
		}
	}
	if t.Logf("%d of %d leaves without such a row excluded", out, could); out < could/2 {
		t.Fatal("facts exclude too little")
	}
	good := (&qpGroup{leaves: make([]qpFact, 3)}).encode()
	for i := range good {
		qpGroupDecode(good[:i], 3)
	}
	if qpGroupDecode(good, 2) != nil || qpGroupDecode(append(good, 0), 3) != nil || qpGroupDecode(nil, 0) != nil {
		t.Fatal("damaged facts are taken")
	}
}

func FuzzDF258Facts(f *testing.F) {
	f.Add((&qpGroup{leaves: []qpFact{{n: [3]uint32{1, 2, 3}, lo: "a", hi: "b"}, {}}}).encode(), 2)
	f.Fuzz(func(t *testing.T, b []byte, n int) {
		if g := qpGroupDecode(b, n); g != nil && (len(g.leaves) != n || !bytes.Equal(g.encode(), b) && len(g.encode()) > len(b)) {
			t.Fatal("other facts")
		}
	})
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

// Analyze says exactly what the rows hold, and plans then know it.
func TestDF258Analyze(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 258))
	ref := df247Table(r, 900)
	root := df247Typed(t, s, ref)
	for _, k := range ref.keys[:5] { // large ones are not read
		ref.rows[k]["city"] = strings.Repeat("x", 5000)
	}
	b := &TypedBatch{}
	for _, k := range ref.keys[:5] {
		b.Raw = append(b.Raw, df247Put1(ref.rows[k]))
	}
	root = must2(s.TypedCommit(root.ID, b)).Root
	st, err := s.RecordsAnalyze(t.Context(), RecordsAt{ID: root.ID}, nil)
	mustOK(t, err)
	if st.Rows != int64(len(ref.keys)) || len(st.Fields) != len(df247Fields) {
		t.Fatalf("%+v", st)
	}
	for _, x := range st.Fields {
		var missing, null, values, large int64
		var lo, hi any
		different := map[string]bool{}
		for _, k := range ref.keys {
			v, ok := ref.rows[k][x.Name]
			if !ok {
				missing++
				continue
			} else if v == nil {
				null++
				continue
			}
			values++
			if y, ok := v.(string); ok && len(y) > 1000 {
				large++
				continue
			}
			if f, ok := v.(float64); ok && f == 0 {
				different["0"] = true
			} else {
				different[string(df247JSON(x.Name, v))] = true
			}
			if lo == nil || df247Cmp(v, lo) < 0 {
				lo = v
			}
			if hi == nil || df247Cmp(v, hi) > 0 {
				hi = v
			}
		}
		if x.Missing != missing || x.Null != null || x.Values != values || x.Large != large || math.Abs(float64(x.Distinct)-float64(len(different))) > .05*float64(len(different))+1 {
			t.Errorf("%+v: want %d missing, %d null, %d values, %d large, %d different", x, missing, null, values, large, len(different))
		}
		f := df258Field(x.Name)
		for i, w := range []any{lo, hi} {
			a := must2(f.value([]json.RawMessage{x.Least, x.Greatest}[i]))
			b := must2(f.value(df247JSON(x.Name, w)))
			if !tqSame(f.class, &a, &b) {
				t.Errorf("%s: %s..%s, want %v..%v", x.Name, x.Least, x.Greatest, lo, hi)
			}
		}
	}
	_, res := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"price","op":"gt","value":"99.00"}}],"select":["e.id"]}`, root.ID)
	if res.Statistics[0].Facts != "all" {
		t.Fatalf("%+v %+v", res.Plan, res.Statistics)
	}
	if got, _ := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"city","op":"prefix","value":"xxx"}}],"select":["e.id"]}`, root.ID); len(got) != 5 {
		t.Fatalf("%d rows with large values, which nothing is known of", len(got))
	}
}

// Estimates: what was there lies in the range that was said, nearly always; expressions of two tables that have to do with each other are
// seen together; a lookup that gets many more rows than were expected reads all instead.
func TestDF258Estimates(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(5, 258))
	const n = 30_000
	day := make([]int, n)
	for i := range day {
		day[i] = r.IntN(1000)
	}
	zipf := rand.NewZipf(r, 1.3, 1, 499)
	orders := df258Load(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"day","type":"int32"},{"name":"who","type":"int32"}],"key":["id"]}`, n, func(i int) string {
		return fmt.Sprintf(`{"id":%d,"day":%d,"who":%d}`, i, day[i], zipf.Uint64())
	})
	lines := df258Load(t, s, `{"fields":[{"name":"order","type":"int64"},{"name":"no","type":"int32"},{"name":"sent","type":"int32"},{"name":"who","type":"int32"}],"key":["order","no"]}`, 3*n, func(i int) string {
		return fmt.Sprintf(`{"order":%d,"no":%d,"sent":%d,"who":%d}`, i/3, i%3, day[i/3]+r.IntN(20), zipf.Uint64())
	})
	good, all := 0, 0
	for range 40 {
		lo := r.IntN(900)
		_, res := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"and":[{"field":"day","op":"ge","value":%d},{"field":"day","op":"lt","value":%d}]}}],"aggregate":[{"op":"count"}]}`, orders.ID, lo, lo+10+r.IntN(90))
		e := res.Plan.Estimate
		good, all = good+b2i(float64(res.Plan.Rows) >= e[0] && float64(res.Plan.Rows) <= e[2]), all+1
	}
	if good < all*3/4 {
		t.Errorf("%d of %d counts are in the range that was estimated", good, all)
	}
	// Orders before a day whose lines were sent after it: a fiftieth of what two expressions apart would give.
	join := `{"version":1,"tables":[{"as":"o","from":{"id":%q},"where":{"field":"day","op":"lt","value":500}},{"as":"l","from":{"id":%q},"where":{"field":"sent","op":"gt","value":500}}],"join":[{"left":"l.order","right":"o.id"}],"aggregate":[{"op":"count"}],"explain":%t}`
	_, res := df258One(t, s, join, orders.ID, lines.ID, true)
	_, run := df258One(t, s, join, orders.ID, lines.ID, false)
	if e := res.Plan.Estimate[1]; e > 6*float64(run.Rows) || e < float64(run.Rows)/6 {
		t.Errorf("%.0f rows expected of %d", e, run.Rows)
	}
	if run.Rows == 0 {
		t.Error("no rows")
	}
	_, res = df258One(t, s, join, orders.ID, lines.ID, true)
	if e := res.Plan.Estimate; !e.exact() || e[1] != float64(run.Rows) { // counted
		t.Errorf("%v after it was counted: %d", e, run.Rows)
	}
	// Frequent values meet: skew on both sides.
	_, res = df258One(t, s, `{"version":1,"tables":[{"as":"o","from":{"id":%q},"where":{"field":"day","op":"lt","value":30}},{"as":"l","from":{"id":%q},"where":{"field":"sent","op":"lt","value":30}}],"join":[{"left":"l.who","right":"o.who"}],"aggregate":[{"op":"count"}]}`, orders.ID, lines.ID)
	if e := res.Plan.Estimate[1]; e > 5*float64(res.Rows) || e < float64(res.Rows)/5 {
		t.Errorf("skewed join: %.0f rows expected of %d", e, res.Rows)
	}
	// An older sample says that nothing matches; then everything does.
	small := df258Load(t, s, df258Events, 4000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":0,"note":null}`, i, i) })
	ask := `{"version":1,"sample":%d,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"kind","op":"eq","value":1}},{"as":"o","from":{"id":%q}}],"join":[{"left":"e.at","right":"o.id"}],"aggregate":[{"op":"count"}],"force":{"order":["e","o"]}}`
	df258One(t, s, ask, 0, small.ID, orders.ID)
	b := &TypedBatch{}
	for i := range 4000 {
		b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"at":%d,"kind":1,"note":null}}`, i, i*7)))
	}
	must2(s.TypedCommit(small.ID, b))
	_, res = df258One(t, s, ask, -1, small.ID, orders.ID)
	if res.Rows != 4000 || res.Statistics[0].Stale == "" {
		t.Errorf("%d rows, %+v", res.Rows, res.Statistics)
	}
}

// What a request bounds is kept, and what it cannot mean is refused.
func TestDF258Refused(t *testing.T) {
	old := qpLeastMemory
	qpLeastMemory = 1 << 10
	t.Cleanup(func() { qpLeastMemory = old })
	s := newTestStore(t)
	a := df258Load(t, s, df258Events, 3000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":"n%d"}`, i, i, i%3, i) })
	at := must2(json.Marshal(RecordsAt{ID: a.ID, Generation: a.Gen, Commitment: fmt.Sprintf("%x", a.commit)}))
	two := `"tables":[{"as":"x","from":` + string(at) + `},{"as":"y","from":` + string(at) + `}]`
	for _, c := range []struct {
		text string
		want error
	}{
		{`{"version":2,` + two + `,"join":[{"left":"x.id","right":"y.id"}]}`, errQuery},
		{`{"version":1,` + two + `}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.note"}]}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"x.at"}]}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"z.id"}]}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"select":["id"]}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"aggregate":[{"op":"sum","field":"x.note"}]}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"aggregate":[{"op":"count"}],"limit":3}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"force":{"order":["x"]}}`, errQuery},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"max_read":5999,"force":{"join":"hash"}}`, errQueryBudget},
		{`{"version":1,` + two + `,"join":[{"left":"x.kind","right":"y.kind"}],"max_memory":1100,"aggregate":[{"op":"count"}]}`, nil},
		{`{"version":1,` + two + `,"join":[{"left":"x.id","right":"y.id"}],"max_memory":2000,"order":[{"field":"x.note"}],"limit":500}`, errPlanMemory},
		{`{"version":1,"tables":[{"as":"x","from":{"id":"` + a.ID + `","commitment":"` + strings.Repeat("0", 64) + `"}}]}`, errRecordsConflict},
		{`{"version":1,"tables":[{"as":"x","from":{"id":"` + a.ID + `","generation":9}}]}`, errNoSuchRecords},
	} {
		var q PlanRequest
		mustOK(t, json.Unmarshal([]byte(c.text), &q))
		if got, res, err := df258Ask(t, s, &q); !errors.Is(err, c.want) || c.want == nil && string(res.Aggregates[0]) != "3000000" {
			t.Errorf("%s: %d rows, %v, want %v", c.text, len(got), err, c.want)
		}
	}
	for _, text := range []string{`{"version":1,"tabels":[]}`, `{"version":1,"limit":"3"}`} {
		if json.Unmarshal([]byte(text), &PlanRequest{}) == nil {
			t.Errorf("%s is taken", text)
		}
	}
	// The table in memory is as large as it says, its text too, and no larger than it may be.
	long := df258Load(t, s, df258Events, 1000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":0,"note":"%0800d"}`, i, i, i) })
	for _, most := range []int64{1 << 24, 300_000} {
		_, res := df258One(t, s, `{"version":1,"max_memory":%d,"force":{"join":"hash","order":["a","b"],"fields":"with"},"tables":[{"as":"a","from":{"id":%q}},{"as":"b","from":{"id":%q}}],"join":[{"left":"a.id","right":"b.at"}],"select":["a.note","b.note"]}`, most, long.ID, long.ID)
		if n := res.Plan; res.Rows != 1000 || n.Memory > most || n.Memory < min(most/2, 800_000) || most < 1<<20 && n.Passes < 3 {
			t.Errorf("%d rows, %d bytes of %d, %d passes", res.Rows, n.Memory, most, n.Passes)
		}
	}
	// A request that is given up ends, and holds nothing.
	ctx, cancel := context.WithCancel(t.Context())
	q := PlanRequest{}
	mustOK(t, json.Unmarshal([]byte(`{"version":1,`+two+`,"join":[{"left":"x.kind","right":"y.kind"}],"select":["x.id"]}`), &q))
	n := 0
	_, err := s.RecordsPlan(ctx, &q, func(*PlanResult, *QueryRow) (bool, error) {
		if n++; n == 2000 {
			cancel()
		}
		return false, nil
	})
	if !errors.Is(err, context.Canceled) || n > 20_000 {
		t.Errorf("%d rows, %v", n, err)
	}
	s.vols.mu.Lock()
	defer s.vols.mu.Unlock()
	if len(s.vols.readers) != 0 {
		t.Errorf("open readers: %v", s.vols.readers)
	}
}

// Prices fixed, a plan is a function of the request and of what is known: two stores with the same rows make the same one.
func TestDF258Reproducible(t *testing.T) {
	var plans []string
	for range 2 {
		s := newTestStore(t)
		a := df258Load(t, s, df258Events, 9000, func(i int) string {
			return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":"n%d"}`, i, i*7919%9000, i%30, i)
		})
		b := df258Load(t, s, df258Events, 2000, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":null}`, i, i, i%3) })
		for range 2 {
			_, res := df258One(t, s, `{"version":1,"prices":"fixed","tables":[{"as":"a","from":{"id":%q},"where":{"field":"kind","op":"lt","value":7}},{"as":"b","from":{"id":%q},"where":{"field":"kind","op":"eq","value":1}}],"join":[{"left":"a.at","right":"b.id"}],"select":["a.note","b.at"],"order":[{"field":"a.at"}],"limit":9}`, a.ID, b.ID)
			text := strings.NewReplacer(a.ID, "A", b.ID, "B").Replace(string(must2(json.Marshal([]any{res.Plan, res.After}))))
			plans = append(plans, text)
		}
	}
	if plans[0] != plans[2] || plans[1] != plans[3] {
		t.Fatalf("other plans:\n%s", strings.Join(plans, "\n"))
	}
}

// Large values far away: read last, of the rows of the answer alone, and asked for together.
func TestDF258Remote(t *testing.T) {
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	r := rand.New(rand.NewPCG(7, 258))
	note := func(i int) string {
		b := make([]byte, 9000)
		x := rand.New(rand.NewPCG(uint64(i), 9))
		for j := range b {
			b[j] = 'a' + byte(x.IntN(26))
		}
		return string(b)
	}
	rank := r.Perm(1500)
	a := df258Load(t, s, df258Events, 1500, func(i int) string {
		return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":%q}`, i, rank[i], i%5, note(i))
	})
	mustOK(t, s.Close())
	net := df255Cold(t, dir, true)
	cost := map[string][2]int64{}
	var answer []string
	// On a busy host reads that go out at once are answered late, and a few are asked for twice: 19 or 20 requests become up to 24, for each way alike. So a way costs the least of what it took, and is measured again if that is too much.
	dear := func() bool { return cost[""][1]*4 > cost["with"][1] || cost[""][0] > cost["after"][0]+2 }
	for round := 0; round == 0 || round < 6 && dear(); round++ {
		for _, how := range []string{"", "with", "after"} {
			s := df255Fresh(t, dir, net)
			got, res := df258One(t, s, `{"version":1,"tables":[{"as":"e","from":{"id":%q},"where":{"field":"kind","op":"lt","value":4}}],"select":["e.id","e.note"],"order":[{"field":"e.at"}],"limit":10,"force":{"fields":%q}}`, a.ID, how)
			now := [2]int64{net.gets.Load(), net.bytes.Load()}
			if was, ok := cost[how]; ok {
				now = [2]int64{min(now[0], was[0]), min(now[1], was[1])}
			}
			if cost[how] = now; len(got) != 10 || answer != nil && !slices.Equal(got, answer) {
				t.Fatalf("%s: %d rows", how, len(got))
			}
			if answer = got; how != "with" && (!slices.Contains(res.After, "e.note") || res.Remote == nil || res.Remote.Requests == 0) {
				t.Fatalf("%q: %+v %+v", how, res.After, res.Remote)
			}
			mustOK(t, s.Close())
		}
	}
	for i, l := range answer {
		var x struct {
			ID   int    `json:"e.id"`
			Note string `json:"e.note"`
		}
		mustOK(t, json.Unmarshal([]byte(l), &x))
		if x.Note != note(x.ID) || x.ID%5 == 4 {
			t.Fatalf("row %d: another note", i)
		}
	}
	if t.Log(cost); dear() {
		t.Fatalf("requests and bytes: %v", cost)
	}
}

// Through a server: below an owner's prefix only the owner's collections are read, as tables too; the command prints what the store said.
func TestDF258Served(t *testing.T) {
	s := newTestStore(t)
	c := df145Serve(t, s)
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(c, "team"), df231At(c, "rival")
	make1 := func(at syncClientConfig) string {
		t.Helper()
		var root RecordsRoot
		must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"typed/create", nil, df244Schema(t, df258Events), &root))
		b := TypedBatch{}
		for i := range 50 {
			b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"at":%d,"kind":%d,"note":null}}`, i, 49-i, i%3)))
		}
		must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"typed/batch", url.Values{"id": {root.ID}}, b, nil))
		return root.ID
	}
	mine, other := make1(team), make1(rival)
	ask := func(x, y string) *PlanRequest {
		q := &PlanRequest{}
		mustOK(t, json.Unmarshal(fmt.Appendf(nil, `{"version":1,"tables":[{"as":"x","from":{"id":%q}},{"as":"y","from":{"id":%q},"where":{"field":"kind","op":"eq","value":2}}],"join":[{"left":"x.at","right":"y.id"}],"select":["x.id","y.kind"],"order":[{"field":"x.id"}],"limit":3}`, x, y), q))
		return q
	}
	data, err := df239Call(team, http.MethodPost, zeros3RecordsPrefix+"plan", nil, ask(mine, mine), nil)
	mustOK(t, err)
	var out, side bytes.Buffer
	mustOK(t, runPlan(ask(mine, mine), true, &out, &side, data))
	if want := "{\"x.id\":2,\"y.kind\":2}\n{\"x.id\":5,\"y.kind\":2}\n{\"x.id\":8,\"y.kind\":2}\n"; out.String() != want || !strings.Contains(side.String(), "scan x all") {
		t.Fatalf("%s%s", out.String(), side.String())
	}
	for _, q := range []*PlanRequest{ask(mine, other), ask(other, mine)} {
		if _, err := df239Call(team, http.MethodPost, zeros3RecordsPrefix+"plan", nil, q, nil); err == nil || !strings.Contains(err.Error(), "NoSuch") {
			t.Fatalf("another owner's rows: %v", err)
		}
	}
	if _, err := df239Call(team, http.MethodPost, zeros3RecordsPrefix+"analyze", nil, recordsAnalyzeJSON{From: RecordsAt{ID: other}}, nil); err == nil {
		t.Fatal("another owner's statistics")
	}
	var st struct {
		Fields []struct {
			Name     string `json:"name"`
			Distinct int64  `json:"distinct"`
		} `json:"fields"`
	}
	must2(df239Call(team, http.MethodPost, zeros3RecordsPrefix+"analyze", nil, recordsAnalyzeJSON{From: RecordsAt{ID: mine}}, &st))
	if len(st.Fields) != 4 || st.Fields[2].Distinct != 3 {
		t.Fatalf("%+v", st)
	}
}

// Plans side by side share samples, facts and prices while the collection goes on, and forget them when they are too many: each answers
// for its own generation.
func TestDF258Concurrent(t *testing.T) {
	old := qpKnownBytes
	qpKnownBytes = 200 << 10
	t.Cleanup(func() { qpKnownBytes = old })
	s := newTestStore(t)
	const n = 3000
	a := df258Load(t, s, df258Events, n, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":0,"note":"%040d"}`, i, i, i) })
	var wg sync.WaitGroup
	for w := range 6 {
		wg.Go(func() {
			for i := range 25 {
				gen := a.Gen + uint64((w*7+i)%(1+i/3)) // those that are there by then, or not yet
				if r, err := s.RecordsRootAt(a.ID, 0); err != nil || r.Gen < gen {
					gen = a.Gen
				}
				var q PlanRequest
				lo := (w*1000 + i*37) % (n - 100)
				if err := json.Unmarshal(fmt.Appendf(nil, `{"version":1,"tables":[{"as":"x","from":{"id":%q,"generation":%d},"where":{"and":[{"field":"at","op":"ge","value":%d},{"field":"at","op":"lt","value":%d}]}},{"as":"y","from":{"id":%q,"generation":%d}}],"join":[{"left":"x.at","right":"y.id"}],"aggregate":[{"op":"count"},{"op":"max","field":"x.kind"}]}`, a.ID, gen, lo, lo+100, a.ID, gen), &q); err != nil {
					t.Error(err)
				}
				res, err := s.RecordsPlan(t.Context(), &q, nil)
				if err != nil {
					t.Error(err)
					return
				}
				if got := string(res.Aggregates[0]) + " " + string(res.Aggregates[1]); got != fmt.Sprintf("100 %d", gen-a.Gen) {
					t.Errorf("generation %d: %s", gen, got)
				}
			}
		})
	}
	for g := range 8 { // every row says which generation it is of
		b := &TypedBatch{}
		for i := range n {
			b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"id":%d,"kind":%d}}`, i, g+1)))
		}
		if _, err := s.TypedCommit(a.ID, b); err != nil {
			t.Error(err)
			break
		}
	}
	wg.Wait()
}

// The order for operators that are not ours: from the same samples it is that of a plan; conditions are judged once, as soon as they can be; and nothing known
// is an order as well.
func TestDF258Order(t *testing.T) {
	s := newTestStore(t)
	load := func(n, mod int) (*RecordsReader, tqSource) {
		root := df258Load(t, s, df258Events, n, func(i int) string { return fmt.Sprintf(`{"id":%d,"at":%d,"kind":%d,"note":null}`, i, i*31%mod, i%50) })
		rd := must2(s.RecordsOpen(root.ID, 0))
		t.Cleanup(func() { rd.Close() })
		return rd, must2(s.tqSourceOf(rd, &RecordsQuery{}))
	}
	var in []PlanInput
	text := `{"version":1,"prices":"fixed","explain":true,"force":{"join":"hash"},"aggregate":[{"op":"count"}],"join":[{"left":"b.at","right":"m.id"},{"left":"m.at","right":"s.id"}],"tables":[`
	for i, x := range []struct {
		name   string
		n, mod int
	}{{"b", 20_000, 3000}, {"m", 3000, 200}, {"s", 200, 200}} {
		rd, src := load(x.n, x.mod)
		y := PlanInput{Name: x.name, Fields: src.fields(), Rows: float64(src.count()), Key: []int{0}, Sample: must2(s.PlanSampleOf(rd, src, []int{0, 1, 2}))}
		if x.name == "s" { // its condition is known to the caller alone
			for r := range y.Sample.Cols[2].n {
				y.Sample.Hit = append(y.Sample.Hit, float64(b2i(y.Sample.Cols[2].n[r].lo == 7)))
			}
		}
		in = append(in, y)
		text += fmt.Sprintf(`%s{"as":%q,"from":{"id":%q}%s}`, map[bool]string{true: ","}[i > 0], x.name, rd.root.ID, map[bool]string{true: `,"where":{"field":"kind","op":"eq","value":7}`}[x.name == "s"])
	}
	edges := []PlanEdge{{0, 1, 1, 0}, {1, 1, 2, 0}}
	_, res := df258One(t, s, `%s]}`, text)
	var of func(n *PlanNode) string
	of = func(n *PlanNode) string {
		if n.Op == "scan" {
			return n.Table
		}
		return "(" + of(n.Probe) + " " + of(n.Build) + ")"
	}
	var say func(x *PlanStep) string
	say = func(x *PlanStep) string {
		if x.Input >= 0 {
			return in[x.Input].Name
		}
		return "(" + say(x.Probe) + " " + say(x.Build) + ")" + map[bool]string{true: "?"}[len(x.Filters) > 0]
	}
	x := must2(s.PlanOrder(in, edges, nil, 0, true))
	if say(x) != "(b (m s))" || of(res.Plan) != say(x) {
		t.Fatalf("%s, and as a plan %s", say(x), of(res.Plan))
	}
	if x.Rows[0] > 400 || x.Rows[2] < 400 || x.Rows[1] < 100 || x.Rows[1] > 1600 { // it has 400
		t.Fatalf("%v rows", x.Rows)
	}
	if x = must2(s.PlanOrder(in, edges, []PlanFilter{{Inputs: []int{1, 2}, Part: PlanRange{.01, .02, .05}}, {Inputs: []int{0, 2}}}, 0, true)); say(x) != "(b (m s)?)?" || x.Filters[0] != 1 {
		t.Fatalf("with conditions %s %v", say(x), x.Filters)
	}
	for i := range in {
		in[i].Sample = nil
	}
	if x = must2(s.PlanOrder(in, edges, nil, 0, true)); x.Rows[0] != 0 || strings.Count(say(x), "(") != 2 {
		t.Fatalf("of nothing known %s %v", say(x), x.Rows)
	}
	if _, err := s.PlanOrder(in, edges[:1], nil, 0, true); !errors.Is(err, errPlanApart) {
		t.Fatal(err)
	}
	for _, e := range []PlanEdge{{0, 1, 1, 3}, {0, 9, 1, 0}, {0, 0, 0, 1}, {0, 0, 3, 0}} {
		if _, err := s.PlanOrder(in, append(edges[:2:2], e), nil, 0, true); !errors.Is(err, errQuery) {
			t.Fatalf("%v: %v", e, err)
		}
	}
}
