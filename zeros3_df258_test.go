package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	"strings"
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
	for seed := range 5 {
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

var _ = bytes.Equal
