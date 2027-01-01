package main

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// The reference: rows as plain Go values (nil: null; not in the map: missing) and an evaluator that shares nothing with the engine.
type df247Row map[string]any

type df247Ref struct {
	keys []string
	rows map[string]df247Row
}

var df247Fields = []tqField{{Name: "id", Type: TypedType{Kind: TypedText}, Key: 1}, {Name: "qty", Type: TypedType{Kind: TypedInt64}},
	{Name: "price", Type: TypedType{Kind: TypedDecimal, Precision: 12, Scale: 2}}, {Name: "ratio", Type: TypedType{Kind: TypedFloat64}}, {Name: "city", Type: TypedType{Kind: TypedText}},
	{Name: "blob", Type: TypedType{Kind: TypedBinary}}, {Name: "open", Type: TypedType{Kind: TypedBool}}, {Name: "big", Type: TypedType{Kind: TypedUint64}}}

// df247Typed is a typed collection with the same rows as an opaque one.
func df247Typed(t *testing.T, s *Store, ref *df247Ref) *RecordsRoot {
	t.Helper()
	x := &TypedSchema{}
	text := `{"key":["id"],"fields":[`
	for i, f := range df247Fields {
		if i > 0 {
			text += ","
		}
		text += fmt.Sprintf(`{"name":%q,"type":%q,"nullable":%t,"optional":%t}`, f.Name, f.Type, i > 0, i > 0)
	}
	mustOK(t, x.UnmarshalJSON([]byte(text+"]}")))
	root, err := s.TypedCreate(x, "")
	mustOK(t, err)
	b := &TypedBatch{}
	for _, k := range ref.keys {
		b.Raw = append(b.Raw, df247Put1(ref.rows[k]))
	}
	res, err := s.TypedCommit(root.ID, b)
	mustOK(t, err)
	return res.Root
}

func df247Put1(row df247Row) json.RawMessage {
	j := row.json()
	sep := ","
	if len(j) == 2 {
		sep = ""
	}
	return json.RawMessage(`{"op":"put","row":{"id":` + string(df247JSON("id", row["id"])) + sep + string(j[1:]) + `}`)
}

func df247Index(t *testing.T, s *Store, source string, unique bool, fields ...IndexField) *IndexResult {
	t.Helper()
	x, err := s.IndexCreate(IndexDef{Source: source, Fields: fields, Unique: unique}, IndexRefreshOptions{})
	mustOK(t, err)
	return x
}

// df247Cmp compares reference values: *big.Rat, float64, string, bool.
func df247Cmp(a, b any) int {
	switch x := a.(type) {
	case *big.Rat:
		return x.Cmp(b.(*big.Rat))
	case float64:
		y := b.(float64)
		if math.IsNaN(x) || math.IsNaN(y) {
			return cmp.Compare(map[bool]int{true: 1}[math.IsNaN(x)], map[bool]int{true: 1}[math.IsNaN(y)])
		}
		return cmp.Compare(x, y)
	case string:
		return strings.Compare(x, b.(string))
	case bool:
		return cmp.Compare(map[bool]int{true: 1}[x], map[bool]int{true: 1}[b.(bool)])
	}
	panic("type")
}

func df247JSON(f string, v any) json.RawMessage {
	var x any = v
	switch y := v.(type) {
	case *big.Rat:
		if f == "price" {
			x = y.FloatString(2)
		} else {
			x = json.Number(y.Num().String())
		}
	case float64:
		if math.IsNaN(y) {
			x = "NaN"
		} else if math.IsInf(y, 0) {
			x = map[bool]string{true: "Infinity", false: "-Infinity"}[y > 0]
		} else if y == 0 && math.Signbit(y) {
			x = json.Number("-0.0")
		}
	case string:
		if f == "blob" {
			x = base64.StdEncoding.EncodeToString([]byte(y))
		}
	}
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return b
}

func df247Value(r *rand.Rand, f string) any {
	switch f {
	case "id":
		k := fmt.Sprintf("k%03d", r.IntN(200)) // keys that begin with others
		return k + []string{"", "", "", "\x00", "0", "k"}[r.IntN(6)]
	case "qty":
		return new(big.Rat).SetInt64([]int64{int64(r.IntN(20)) - 10, math.MaxInt64, math.MinInt64}[max(0, r.IntN(30)-27)])
	case "big":
		return new(big.Rat).SetInt(new(big.Int).SetUint64([]uint64{uint64(r.IntN(9)), math.MaxUint64}[r.IntN(2)]))
	case "price":
		return big.NewRat(int64(r.IntN(2000))-500, 100)
	case "ratio":
		return []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, math.Copysign(0, -1), 1e300, -1e300, 1e-310, 0.1, float64(r.IntN(50)) / 7}[r.IntN(10)]
	case "city":
		return []string{"", "Oslo", "Os", "Osl\x00o", "Zürich", "Bern", "bern"}[r.IntN(7)]
	case "blob":
		return []string{"", "\xff", "\xff\xff", "\x00", "ab", "abc"}[r.IntN(6)]
	}
	return r.IntN(2) == 0
}

func df247Table(r *rand.Rand, n int) *df247Ref {
	t := &df247Ref{rows: map[string]df247Row{}}
	for range n {
		id := df247Value(r, "id").(string)
		row := df247Row{"id": id}
		for _, f := range df247Fields[1:] {
			switch r.IntN(8) {
			case 0: // missing
			case 1:
				row[f.Name] = nil
			default:
				row[f.Name] = df247Value(r, f.Name)
			}
		}
		t.rows[id] = row
	}
	for id := range t.rows {
		t.keys = append(t.keys, id)
	}
	slices.Sort(t.keys)
	return t
}

func (row df247Row) json() []byte {
	b := []byte{'{'}
	for _, f := range df247Fields[1:] {
		if v, ok := row[f.Name]; ok {
			if len(b) > 1 {
				b = append(b, ',')
			}
			b = append(append(b, fmt.Sprintf("%q:", f.Name)...), df247JSON(f.Name, v)...)
		}
	}
	return append(b, '}')
}

// df247Expr makes an expression and what it means: 1 true, -1 false, 0 neither.
func df247Expr(r *rand.Rand, depth int) (QueryExpr, func(df247Row) int) {
	if depth > 0 && r.IntN(3) > 0 {
		switch r.IntN(5) {
		case 0:
			e, f := df247Expr(r, depth-1)
			return QueryExpr{Not: &e}, func(x df247Row) int { return -f(x) }
		case 1, 2:
			var l []QueryExpr
			var fs []func(df247Row) int
			for range 1 + r.IntN(3) {
				e, f := df247Expr(r, depth-1)
				l, fs = append(l, e), append(fs, f)
			}
			return QueryExpr{Or: l}, func(x df247Row) int {
				v := -1
				for _, f := range fs {
					v = max(v, f(x))
				}
				return v
			}
		}
		var l []QueryExpr
		var fs []func(df247Row) int
		for range 1 + r.IntN(3) {
			e, f := df247Expr(r, depth-1)
			l, fs = append(l, e), append(fs, f)
		}
		return QueryExpr{And: l}, func(x df247Row) int {
			v := 1
			for _, f := range fs {
				v = min(v, f(x))
			}
			return v
		}
	}
	sign := func(ok bool) int {
		if ok {
			return 1
		}
		return -1
	}
	f := df247Fields[r.IntN(len(df247Fields))].Name
	if r.IntN(3) == 0 {
		f = "id"
	}
	e := QueryExpr{Field: f}
	switch k := r.IntN(12); {
	case k == 0:
		e.Op, e.State = "is", []string{"missing", "null", "empty", "value"}[r.IntN(4)]
		return e, func(x df247Row) int {
			v, ok := x[f]
			return sign(e.State == "missing" && !ok || e.State == "null" && ok && v == nil || e.State == "empty" && v == nil || e.State == "value" && v != nil)
		}
	case k == 1 && (f == "id" || f == "city" || f == "blob"):
		p := df247Value(r, f).(string)
		p = p[:r.IntN(len(p)+1)]
		e.Op, e.Value = "prefix", df247JSON(f, p)
		if f != "blob" && strings.ToValidUTF8(p, "") != p {
			p = ""
			e.Value = json.RawMessage(`""`)
		}
		return e, func(x df247Row) int {
			if x[f] == nil {
				return 0
			}
			return sign(strings.HasPrefix(x[f].(string), p))
		}
	case k < 4:
		e.Op, e.Values = "in", []json.RawMessage{}
		var l []any
		for range r.IntN(5) {
			var v any
			if r.IntN(8) > 0 {
				v = df247Value(r, f)
			}
			l, e.Values = append(l, v), append(e.Values, df247JSON(f, v))
		}
		return e, func(x df247Row) int {
			if x[f] == nil {
				return 0
			}
			out := -1
			for _, v := range l {
				if v == nil {
					out = max(out, 0)
				} else if df247Cmp(x[f], v) == 0 {
					out = 1
				}
			}
			return out
		}
	}
	e.Op = []string{"eq", "ne", "lt", "le", "gt", "ge"}[r.IntN(6)]
	holds := func(c int) bool {
		return map[string]bool{"eq": c == 0, "ne": c != 0, "lt": c < 0, "le": c <= 0, "gt": c > 0, "ge": c >= 0}[e.Op]
	}
	if r.IntN(8) == 0 && (f == "qty" || f == "big" || f == "city" || f == "id") {
		e.Other = map[string]string{"qty": "big", "big": "qty", "city": "id", "id": "city"}[f]
		return e, func(x df247Row) int {
			if x[f] == nil || x[e.Other] == nil {
				return 0
			}
			return sign(holds(df247Cmp(x[f], x[e.Other])))
		}
	}
	v := df247Value(r, f)
	if r.IntN(20) == 0 {
		v = nil
	}
	e.Value = df247JSON(f, v)
	return e, func(x df247Row) int {
		if x[f] == nil || v == nil {
			return 0
		}
		return sign(holds(df247Cmp(x[f], v)))
	}
}

// df247Order sorts keys as an order asks.
func (t *df247Ref) order(keys []string, o []QueryOrder) []string {
	keys = slices.Clone(keys)
	rank := func(x df247Row, f string) int {
		if v, ok := x[f]; !ok {
			return 0
		} else if v == nil {
			return 1
		}
		return 2
	}
	slices.SortStableFunc(keys, func(a, b string) int {
		x, y := t.rows[a], t.rows[b]
		for _, q := range o {
			c := cmp.Compare(rank(x, q.Field), rank(y, q.Field))
			if c == 0 && rank(x, q.Field) == 2 {
				if c = df247Cmp(x[q.Field], y[q.Field]); c == 0 && q.Field == "ratio" {
					c = cmp.Compare(map[bool]int{false: 1}[math.Signbit(x["ratio"].(float64))], map[bool]int{false: 1}[math.Signbit(y["ratio"].(float64))])
					if math.IsNaN(x["ratio"].(float64)) {
						c = 0
					}
				}
			}
			if q.Desc {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
	return keys
}

// Random tables, expressions, orders and page sizes: every answer, page by page while the collection goes on, is the reference's;
// aggregates are exact.
func TestDF247QueryModel(t *testing.T) {
	s := newTestStore(t)
	paths := map[string]int{}
	for seed := range 6 {
		r := rand.New(rand.NewPCG(uint64(seed), 2470))
		ref := df247Table(r, 20+seed*25)
		root, err := s.RecordsCreate("")
		mustOK(t, err)
		b := &RecordBatch{}
		for _, k := range ref.keys {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: ref.rows[k].json()})
		}
		res, err := s.RecordsCommit(root.ID, b)
		mustOK(t, err)
		at := RecordsAt{ID: root.ID, Generation: res.Root.Gen, Commitment: fmt.Sprintf("%x", res.Root.commit)}
		// The same rows with a schema, and indexes of both: whatever way a query takes, the answer is one.
		tr := df247Typed(t, s, ref)
		tat := RecordsAt{ID: tr.ID, Generation: tr.Gen, Commitment: fmt.Sprintf("%x", tr.commit)}
		var old []string
		for _, l := range [][]IndexField{{{Path: "qty"}}, {{Path: "city"}, {Path: "price", Desc: true}}, {{Path: "ratio", Desc: true}}, {{Path: "open"}, {Path: "big"}, {Path: "city", Desc: true}}} {
			old = append(old, df247Index(t, s, tr.ID, false, l...).ID)
		}
		jx := df247Index(t, s, root.ID, false, IndexField{Path: "city", Type: "text"}, IndexField{Path: "qty", Type: "int", Desc: true})
		_, err = s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "k000", Value: []byte("no JSON")}}}) // the queries do not see it
		mustOK(t, err)
		for n := range 60 {
			q := RecordsQuery{Version: 1, From: at, Fields: df247Fields}
			if n%3 > 0 {
				q.From, q.Fields = tat, nil
			}
			e, truth := df247Expr(r, 3)
			if r.IntN(10) > 0 {
				q.Where = &e
			} else {
				truth = func(df247Row) int { return 1 }
			}
			for _, f := range r.Perm(len(df247Fields))[:r.IntN(3)] {
				q.Order = append(q.Order, QueryOrder{df247Fields[f].Name, r.IntN(2) == 0})
			}
			text, _ := json.Marshal(q)
			var want []string
			for _, k := range ref.keys {
				if truth(ref.rows[k]) == 1 {
					want = append(want, k)
				}
			}
			count := len(want)
			want = ref.order(want, q.Order)
			var fields []string
			for _, f := range r.Perm(len(df247Fields))[:1+r.IntN(4)] {
				fields = append(fields, df247Fields[f].Name)
			}
			q.Select = fields
			if n%3 == 2 || n%6 == 0 { // and by an index that it would not choose, if that can answer
				if q.Index = jx.ID; n%3 == 2 {
					q.Index = old[r.IntN(len(old))]
				}
				if p, err := s.RecordsQuery(t.Context(), func() *RecordsQuery { x := q; x.Explain = true; return &x }(), nil); errors.Is(err, errQuery) {
					q.Index = "none"
				} else if err != nil || p.Stats.Path != "index" && p.Stats.Path != "none" {
					t.Fatalf("%s: %+v %v", text, p, err)
				}
			}
			if n%12 == 0 { // in the order of the index on records: cities are few, so its pages end between records of one city
				q.Order = []QueryOrder{{"city", false}, {"qty", true}}
				slices.Sort(want)
				want = ref.order(want, q.Order)
				text, _ = json.Marshal(q)
			}
			q.Limit = []int{0, 1, 7, 64, 1000}[r.IntN(5)]
			var got []string
			for page := 0; ; page++ {
				stop := 1 + r.IntN(1+count)
				res, err := s.RecordsQuery(t.Context(), &q, func(x *QueryResult, row *QueryRow) (bool, error) {
					key := row.key
					if q.Fields == nil { // the key of a typed row is its tuple
						v, _, ok := typedReadOrder([]byte(key[1:]), df247Fields[0].Type)
						if key = string(v.B); !ok {
							return true, errors.New("no tuple")
						}
					}
					got = append(got, key)
					var m map[string]json.RawMessage
					line := x.AppendRow(nil, row)
					if err := json.Unmarshal(line, &m); err != nil {
						return true, fmt.Errorf("%s: %v", line, err)
					}
					n := 0
					for _, f := range fields {
						v, ok := ref.rows[key][f]
						if !ok {
							continue
						}
						n++
						f := df247Fields[slices.IndexFunc(df247Fields, func(x tqField) bool { return x.Name == f })]
						f.seal()
						a, err := f.value(m[f.Name])
						mustOK(t, err)
						w, err := f.value(df247JSON(f.Name, v))
						mustOK(t, err)
						if a.State != w.State || tqCompare(f.class, &a, &w) != 0 {
							return true, fmt.Errorf("row %s field %s: %s, want %v", key, f.Name, m[f.Name], v)
						}
					}
					if n != len(m) {
						return true, fmt.Errorf("row %s has other fields than %v: %s", key, fields, line)
					}
					stop--
					return stop == 0, nil
				})
				if err != nil {
					t.Fatalf("seed %d: %s: %v", seed, text, err)
				}
				paths[res.Stats.Path]++
				if res.Stats.Path == "index" && !res.Stats.Sorted {
					paths["in order"]++
				}
				if q.After = res.Next; q.After == "" {
					break
				}
				if page > count+2 {
					t.Fatal("no end")
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("seed %d: %s limit %d\n got %v\nwant %v", seed, text, q.Limit, got, want)
			}
			// What is read is what the key's bounds leave, whichever way.
			lo, hi := df247Value(r, "id").(string), df247Value(r, "id").(string)
			in := 0
			for _, k := range ref.keys {
				if k > lo && k <= hi {
					in++
				}
			}
			for _, desc := range []bool{false, true} {
				x := RecordsQuery{Version: 1, From: q.From, Fields: q.Fields, Index: "none", Order: []QueryOrder{{"id", desc}}, Where: &QueryExpr{And: []QueryExpr{
					{Field: "id", Op: "gt", Value: df247JSON("id", lo)}, {Field: "id", Op: "le", Value: df247JSON("id", hi)}}}}
				n := 0
				res, err := s.RecordsQuery(t.Context(), &x, func(*QueryResult, *QueryRow) (bool, error) { n++; return false, nil })
				if err != nil || n != in || res.Stats.RowsRead != int64(in) || res.Stats.Sorted {
					t.Fatalf("keys in (%q, %q]: %d of %d, %+v %v", lo, hi, n, in, res.Stats, err)
				}
			}
			a := RecordsQuery{Version: 1, From: q.From, Fields: q.Fields, Where: q.Where, Aggregate: []QueryAggregate{{Op: "count"}, {"count", "qty"}, {"sum", "qty"}, {"sum", "price"},
				{"min", "city"}, {"max", "price"}, {"sum", "big"}, {"max", "ratio"}}}
			ares, err := s.RecordsQuery(t.Context(), &a, nil)
			if err != nil {
				t.Fatalf("%s: %v", text, err)
			}
			pick := func(f string) (l []any) {
				for _, k := range want {
					if v := ref.rows[k][f]; v != nil {
						l = append(l, v)
					}
				}
				return l
			}
			sum := func(f string) string {
				x := new(big.Rat)
				l := pick(f)
				for _, v := range l {
					x.Add(x, v.(*big.Rat))
				}
				if len(l) == 0 {
					return "null"
				}
				if f == "price" {
					return `"` + x.FloatString(2) + `"`
				}
				return x.Num().String()
			}
			ext := func(f string, max bool) string {
				l := pick(f)
				if len(l) == 0 {
					return "null"
				}
				if max {
					return string(df247JSON(f, slices.MaxFunc(l, df247Cmp)))
				}
				return string(df247JSON(f, slices.MinFunc(l, df247Cmp)))
			}
			wantAgg := []string{fmt.Sprint(count), fmt.Sprint(len(pick("qty"))), sum("qty"), sum("price"), ext("city", false), ext("price", true), sum("big"), ""}
			for i, w := range wantAgg[:7] {
				if g := string(ares.Aggregates[i]); g != w && !(strings.HasPrefix(w, `"`) && strings.Contains(w, "\\u")) {
					t.Fatalf("%s: %+v: %s, want %s", text, a.Aggregate[i], g, w)
				}
			}
		}
	}
	for _, p := range []string{"keys", "all", "none", "index", "in order"} {
		if paths[p] == 0 {
			t.Fatalf("no query read %s: %v", p, paths)
		}
	}
}

// The sum of floats is the exact one, rounded once: in any order, across cancellation, subnormals and sums beyond the largest float.
func TestDF247FloatSum(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		var l []float64
		want := new(big.Rat)
		for range 1 + r.IntN(60) {
			x := math.Float64frombits(r.Uint64())
			if r.IntN(4) == 0 {
				x = []float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, 0x1p-1022, 1, -0.0}[r.IntN(6)]
			}
			if math.IsNaN(x) || math.IsInf(x, 0) {
				continue
			}
			l = append(l, x)
			if r.IntN(3) == 0 {
				l = append(l, -x)
			}
		}
		s := &tqFloatSum{}
		if r.IntN(2) == 0 {
			s.n = 1<<30 - 1 - r.IntN(len(l)+1) // the carries come while adding
		}
		for _, x := range l {
			want.Add(want, new(big.Rat).SetFloat64(x))
			s.add(x)
		}
		w, _ := want.Float64()
		if g := s.value(); g != w {
			t.Fatalf("%v: %g, want %g", l, g, w)
		}
	}
}

// What a query cannot mean, or may not do, is refused by name; a token is good for its query and generation alone.
func TestDF247QueryRefused(t *testing.T) {
	s := newTestStore(t)
	root, err := s.RecordsCreate("")
	mustOK(t, err)
	b := &RecordBatch{}
	for i := range 3000 {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("k%04d", i), Value: fmt.Appendf(nil, `{"qty":%d,"city":"c%d"}`, i, i%7)})
	}
	_, err = s.RecordsCommit(root.ID, b)
	mustOK(t, err)
	srv, _ := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(srv)
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	call := func(q string, want int, code string) []byte {
		t.Helper()
		body := strings.Replace(q, "{", `{"version":1,"from":{"id":"`+root.ID+`"},"fields":[{"name":"id","type":"text","key":1},{"name":"qty","type":"int64"},{"name":"city","type":"text"}],`, 1)
		resp, data, err := cfg.signAndDo(t.Context(), "POST", zeros3RecordsPrefix+"query", []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want || !bytes.Contains(data, []byte(code)) {
			t.Fatalf("%s: %d %s, want %d %s", q, resp.StatusCode, data, want, code)
		}
		return data
	}
	for _, q := range []string{
		`{"where":{"field":"no","op":"eq","value":1}}`, `{"where":{"field":"qty","op":"like","value":1}}`, `{"where":{"field":"qty","op":"eq"}}`,
		`{"where":{"field":"qty","op":"eq","value":"x"}}`, `{"where":{"field":"qty","op":"eq","value":1.5}}`, `{"where":{"field":"qty","op":"eq","other":"city"}}`,
		`{"where":{"and":[]}}`, `{"where":{}}`, `{"where":{"field":"qty","op":"eq","value":1,"not":{"field":"qty","op":"eq","value":1}}}`,
		`{"where":{"field":"qty","op":"prefix","value":1}}`, `{"where":{"field":"qty","op":"is","state":"odd"}}`, `{"select":["qty","qty"]}`, `{"order":[{"field":"no"}]}`,
		`{"aggregate":[{"op":"avg","field":"qty"}]}`, `{"aggregate":[{"op":"sum","field":"city"}]}`, `{"aggregate":[{"op":"sum"}]}`, `{"aggregate":[{"op":"count"}],"limit":3}`,
		`{"limit":-1}`, `{"join":1}`, `{"where":{"field":"city","op":"eq","value":"\ud800"}}`, // a decoder would ask for another text
	} {
		call(q, 400, "")
	}
	call(`{"where":{"field":"qty","op":"eq","value":7},"max_read":100}`, 400, "QueryTooBroad")
	call(`{"where":{"and":[{"field":"qty","op":"eq","value":7},{"field":"id","op":"lt","value":"k0050"}]},"max_read":100}`, 200, `"qty":7`)
	var r struct {
		QueryResult
		Rows []json.RawMessage
	}
	mustOK(t, json.Unmarshal(call(`{"where":{"field":"city","op":"eq","value":"c3"},"limit":5,"order":[{"field":"qty","desc":true}]}`, 200, ""), &r))
	if len(r.Rows) != 5 || r.Next == "" || string(r.Rows[0]) != `{"id":"k2999","qty":2999,"city":"c3"}` {
		t.Fatalf("%s", r.Rows)
	}
	next := r.Next
	mustOK(t, json.Unmarshal(call(`{"where":{"field":"city","op":"eq","value":"c3"},"limit":1,"order":[{"field":"qty","desc":true}],"after":"`+next+`"}`, 200, ""), &r))
	if string(r.Rows[0]) != `{"id":"k2964","qty":2964,"city":"c3"}` {
		t.Fatalf("%s", r.Rows)
	}
	call(`{"where":{"field":"city","op":"eq","value":"c4"},"limit":5,"order":[{"field":"qty","desc":true}],"after":"`+next+`"}`, 400, "InvalidToken")
	call(`{"after":"AAAA"}`, 400, "InvalidToken")
	_, err = s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "z", Value: []byte(`{"qty":"x"}`)}}})
	mustOK(t, err)
	call(`{"where":{"field":"city","op":"eq","value":"c3"},"limit":5,"order":[{"field":"qty","desc":true}],"after":"`+next+`"}`, 400, "InvalidToken") // the head is another now
	call(`{"aggregate":[{"op":"sum","field":"qty"}]}`, 409, "RowsAreNotAsDeclared")
	call(`{"aggregate":[{"op":"count"}]}`, 200, `"aggregates":[3001]`)
	if _, err := s.RecordsQuery(t.Context(), &RecordsQuery{Version: 1, From: RecordsAt{ID: root.ID, Generation: 2, Commitment: strings.Repeat("0", 64)}, Fields: df247Fields}, nil); !errors.Is(err, errRecordsConflict) {
		t.Fatalf("another commitment: %v", err)
	}
}

// A page by an index ends between records of equal values, one key of which begins the next: nothing is left out or given twice.
func TestDF247IndexPages(t *testing.T) {
	s := newTestStore(t)
	root, err := s.RecordsCreate("")
	mustOK(t, err)
	b := &RecordBatch{}
	want := []string{"a", "a\x00", "a0", "a00", "aa", "b"}
	for _, k := range want {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: []byte(`{"city":"x"}`)})
	}
	_, err = s.RecordsCommit(root.ID, b)
	mustOK(t, err)
	ix := df247Index(t, s, root.ID, false, IndexField{Path: "city", Type: "text"})
	for _, order := range [][]QueryOrder{nil, {{"city", false}}} {
		q := RecordsQuery{Version: 1, From: RecordsAt{ID: root.ID}, Fields: []tqField{{Name: "city", Type: TypedType{Kind: TypedText}}}, Index: ix.ID, Limit: 1, Order: order,
			Where: &QueryExpr{Field: "city", Op: "ge", Value: json.RawMessage(`"x"`)}}
		var got []string
		for {
			res, err := s.RecordsQuery(t.Context(), &q, func(_ *QueryResult, r *QueryRow) (bool, error) { got = append(got, r.key); return false, nil })
			mustOK(t, err)
			if q.After = res.Next; q.After == "" {
				break
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("order %v: %q", order, got)
		}
	}
}
