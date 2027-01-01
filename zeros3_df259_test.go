package main

// Tests of section 16zz21 (DF259): queries in a part of SQL.
import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// An interpreter of bound queries, a row at a time, that shares no operator and no evaluation with the engine.

type sqlModel struct {
	b      *sqlBinder
	rows   func(src *sqlSource) [][]TypedValue
	params []TypedValue
}

func modelRat(t TypedType, v TypedValue) *big.Rat {
	return new(big.Rat).SetFrac(tqBig(v.Num), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(t.Scale)), nil))
}

var errModel = errors.New("model: no value")

func modelCmp(at, bt TypedType, a, b TypedValue) int {
	switch {
	case sqlFloats(at):
		return tqFloatCmp(a.F, b.F)
	case at.Kind == TypedDecimal || bt.Kind == TypedDecimal:
		return modelRat(at, a).Cmp(modelRat(bt, b))
	case at.Kind == TypedText || at.Kind == TypedBinary:
		return strings.Compare(string(a.B), string(b.B))
	}
	return tqBig(a.Num).Cmp(tqBig(b.Num))
}

func modelExact(t TypedType, r *big.Rat) (TypedValue, error) { // half away from zero
	x := new(big.Rat).Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(t.Scale)), nil)))
	neg := x.Sign() < 0
	x.Abs(x)
	x.Add(x, big.NewRat(1, 2))
	n := new(big.Int).Quo(x.Num(), x.Denom())
	if neg {
		n.Neg(n)
	}
	lim := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(t.Precision)), nil)
	switch t.Kind {
	case TypedInt64, TypedTimestamp, sqlKindDate:
		if !n.IsInt64() {
			return TypedValue{}, errModel
		}
	case TypedInt32:
		if !n.IsInt64() || int64(int32(n.Int64())) != n.Int64() {
			return TypedValue{}, errModel
		}
	case TypedUint64:
		if !n.IsUint64() {
			return TypedValue{}, errModel
		}
	case TypedUint32:
		if !n.IsUint64() || n.Uint64() > math.MaxUint32 {
			return TypedValue{}, errModel
		}
	case TypedDecimal:
		if n.CmpAbs(lim) >= 0 {
			return TypedValue{}, errModel
		}
	}
	return TypedValue{State: TypedPresent, Num: sqlOfBig(n)}, nil
}

func modelLike(s, p []rune, esc string) bool {
	if len(p) == 0 {
		return len(s) == 0
	}
	if esc != "" && string(p[0]) == esc && len(p) > 1 {
		return len(s) > 0 && s[0] == p[1] && modelLike(s[1:], p[2:], esc)
	}
	switch p[0] {
	case '%':
		for len(p) > 1 && p[1] == '%' {
			p = p[1:]
		}
		for i := 0; i <= len(s); i++ {
			if modelLike(s[i:], p[1:], esc) {
				return true
			}
		}
		return false
	case '_':
		return len(s) > 0 && modelLike(s[1:], p[1:], esc)
	}
	return len(s) > 0 && s[0] == p[0] && modelLike(s[1:], p[1:], esc)
}

func (m *sqlModel) eval(e *sqlExpr, row map[int]TypedValue) (TypedValue, error) {
	null := TypedValue{State: TypedNull}
	norm := func(v TypedValue) TypedValue {
		if v.State != TypedPresent {
			return null
		}
		return v
	}
	truth := func(x int) (TypedValue, error) { // 0 false, 1 unknown, 2 true
		if x == 1 {
			return null, nil
		}
		return TypedBoolean(x == 2), nil
	}
	tri := func(v TypedValue) int {
		if v.State != TypedPresent {
			return 1
		}
		return 2 * int(v.Num.lo)
	}
	switch e.op {
	case "col":
		v, ok := row[e.col]
		if !ok {
			return v, fmt.Errorf("column %d is not there", e.col)
		}
		return norm(v), nil
	case "lit":
		return norm(e.val), nil
	case "param":
		return norm(m.params[e.col]), nil
	case "case":
		for i := 0; i+1 < len(e.kids); i += 2 {
			c, err := m.eval(e.kids[i], row)
			if err != nil {
				return c, err
			}
			if tri(c) == 2 {
				return m.eval(e.kids[i+1], row)
			}
		}
		return m.eval(e.kids[len(e.kids)-1], row)
	case "coalesce":
		for _, k := range e.kids {
			if v, err := m.eval(k, row); err != nil || v.State == TypedPresent {
				return v, err
			}
		}
		return null, nil
	case "and", "or":
		t := 2
		if e.op == "or" {
			t = 0
		}
		for _, k := range e.kids {
			v, err := m.eval(k, row)
			if err != nil {
				return v, err
			}
			if x := tri(v); e.op == "and" {
				t = min(t, x)
			} else {
				t = max(t, x)
			}
		}
		return truth(t)
	}
	var v []TypedValue
	some := false
	for _, k := range e.kids {
		x, err := m.eval(k, row)
		if err != nil {
			return x, err
		}
		v, some = append(v, x), some || x.State != TypedPresent
	}
	typ := func(i int) TypedType { return e.kids[i].typ }
	switch e.op {
	case "not":
		return truth(2 - tri(v[0]))
	case "isnull":
		return TypedBoolean(some), nil
	case "istrue":
		return TypedBoolean(tri(v[0]) == 2), nil
	case "isfalse":
		return TypedBoolean(tri(v[0]) == 0), nil
	case "in":
		if v[0].State != TypedPresent {
			return null, nil
		}
		t := 0
		for i := range v[1:] {
			if v[i+1].State != TypedPresent {
				t = max(t, 1)
			} else if modelCmp(typ(0), typ(i+1), v[0], v[i+1]) == 0 {
				t = 2
			}
		}
		return truth(t)
	}
	if some {
		return null, nil
	}
	switch e.op {
	case "=", "<>", "<", "<=", ">", ">=":
		c := modelCmp(typ(0), typ(1), v[0], v[1])
		return TypedBoolean(map[string]bool{"=": c == 0, "<>": c != 0, "<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0}[e.op]), nil
	case "+", "-", "*", "/", "%":
		if sqlFloats(e.typ) {
			a, b := v[0].F, v[1].F
			switch e.op {
			case "+":
				return TypedFloat(a + b), nil
			case "-":
				return TypedFloat(a - b), nil
			case "*":
				return TypedFloat(a * b), nil
			}
			if b == 0 {
				return null, errModel
			}
			return TypedFloat(a / b), nil
		}
		a, b := modelRat(typ(0), v[0]), modelRat(typ(1), v[1])
		switch e.op {
		case "+":
			return modelExact(e.typ, a.Add(a, b))
		case "-":
			return modelExact(e.typ, a.Sub(a, b))
		case "*":
			return modelExact(e.typ, a.Mul(a, b))
		}
		if b.Sign() == 0 {
			return null, errModel
		}
		q, r := new(big.Int).QuoRem(a.Num(), b.Num(), new(big.Int))
		if e.op == "%" {
			q = r
		}
		return modelExact(e.typ, new(big.Rat).SetInt(q))
	case "neg", "abs":
		if sqlFloats(e.typ) {
			if e.op == "abs" {
				return TypedFloat(math.Abs(v[0].F)), nil
			}
			return TypedFloat(-v[0].F), nil
		}
		x := modelRat(e.typ, v[0])
		if e.op == "abs" {
			return modelExact(e.typ, x.Abs(x))
		}
		return modelExact(e.typ, x.Neg(x))
	case "||":
		return TypedBytes(string(v[0].B) + string(v[1].B)), nil
	case "like":
		return TypedBoolean(modelLike([]rune(string(v[0].B)), []rune(string(v[1].B)), e.text)), nil
	case "length":
		return TypedInt(int64(len([]rune(string(v[0].B))))), nil
	case "substring": // the characters at from, from+1, ... for, those before the first left out
		r := []rune(string(v[0].B))
		out := ""
		for i := range r {
			at := big.NewInt(int64(i + 1))
			if at.Cmp(tqBig(v[1].Num)) < 0 {
				continue
			}
			if len(v) == 3 {
				if v[2].Int() < 0 {
					return null, errModel
				}
				if end := new(big.Int).Add(tqBig(v[1].Num), tqBig(v[2].Num)); at.Cmp(end) >= 0 {
					continue
				}
			}
			out += string(r[i])
		}
		return TypedBytes(out), nil
	case "year", "month", "day":
		t := time.Unix(v[0].Int()*86400, 0).UTC()
		if typ(0).Kind == TypedTimestamp {
			t = time.UnixMicro(v[0].Int()).UTC()
		}
		return TypedInt(map[string]int64{"year": int64(t.Year()), "month": int64(t.Month()), "day": int64(t.Day())}[e.op]), nil
	case "cast":
		f, t := typ(0), e.typ
		switch {
		case t.Kind == TypedText:
			var x []any
			if err := json.Unmarshal(append(sqlAppend([]byte{'['}, f, &v[0]), ']'), &x); err != nil {
				return null, err
			}
			if s, ok := x[0].(string); ok {
				return TypedBytes(s), nil
			}
			return TypedBytes(strings.Trim(string(sqlAppend(nil, f, &v[0])), "\"")), nil
		case sqlExact(f) && sqlExact(t):
			return modelExact(t, modelRat(f, v[0]))
		case sqlExact(f):
			x, _ := modelRat(f, v[0]).Float64()
			return TypedFloat(x), nil
		case f.Kind == sqlKindDate && t.Kind == TypedTimestamp:
			return TypedInt(v[0].Int() * 86400 * 1000000), nil
		case f.Kind == TypedTimestamp && t.Kind == sqlKindDate:
			x := time.UnixMicro(v[0].Int()).UTC()
			return TypedInt(time.Date(x.Year(), x.Month(), x.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400), nil
		case f.Kind == TypedText:
			x, err := sqlParseText(t, string(v[0].B))
			if err != nil {
				return null, errModel
			}
			return x, nil
		}
	}
	return null, fmt.Errorf("model: %s of %v", e.op, e.typ)
}

func modelKey(l []TypedValue, t []TypedType) string {
	var b strings.Builder
	for i, v := range l {
		switch {
		case v.State != TypedPresent:
			b.WriteString("n|")
		case sqlFloats(t[i]):
			if v.F == 0 {
				v.F = 0
			}
			fmt.Fprintf(&b, "%v|", v.F+0)
		case sqlExact(t[i]):
			b.WriteString(modelRat(t[i], v).RatString() + "|")
		default:
			fmt.Fprintf(&b, "%v %q|", v.Num, v.B)
		}
	}
	return b.String()
}

func modelTypes(l []*sqlExpr) (t []TypedType) {
	for _, e := range l {
		t = append(t, e.typ)
	}
	return t
}

func modelRow(out []int, vals []TypedValue, into map[int]TypedValue) map[int]TypedValue {
	if into == nil {
		into = map[int]TypedValue{}
	}
	for i, id := range out {
		into[id] = vals[i]
	}
	return into
}

func (m *sqlModel) all(l []*sqlExpr, row map[int]TypedValue) (bool, error) {
	for _, e := range l {
		if v, err := m.eval(e, row); err != nil || v.State != TypedPresent || v.Num.lo == 0 {
			return false, err
		}
	}
	return true, nil
}

func (m *sqlModel) evals(l []*sqlExpr, row map[int]TypedValue) (out []TypedValue, err error) {
	for _, e := range l {
		v, err := m.eval(e, row)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (m *sqlModel) run(r *sqlRel) (out [][]TypedValue, err error) {
	var in [][][]TypedValue
	for _, x := range r.in {
		l, err := m.run(x)
		if err != nil {
			return nil, err
		}
		in = append(in, l)
	}
	switch r.op {
	case "one":
		return [][]TypedValue{{}}, nil
	case "scan":
		for _, full := range m.rows(r.src) {
			vals := make([]TypedValue, len(r.fields))
			for i, f := range r.fields {
				vals[i] = full[f]
			}
			if ok, err := m.all(r.conj, modelRow(r.out, vals, nil)); err != nil {
				return nil, err
			} else if ok {
				out = append(out, vals)
			}
		}
	case "filter":
		for _, x := range in[0] {
			if ok, err := m.all(r.conj, modelRow(r.in[0].out, x, nil)); err != nil {
				return nil, err
			} else if ok {
				out = append(out, x)
			}
		}
	case "project":
		for _, x := range in[0] {
			v, err := m.evals(r.exprs, modelRow(r.in[0].out, x, nil))
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
	case "union":
		return slices.Concat(in...), nil
	case "sort":
		at := func(id int) int { return slices.Index(r.out, id) }
		l := slices.Clone(in[0])
		slices.SortStableFunc(l, func(a, b []TypedValue) int {
			for _, k := range r.keys {
				i := at(k.col)
				x, y := a[i], b[i]
				xn, yn := x.State != TypedPresent, y.State != TypedPresent
				c := 0
				switch {
				case xn && yn:
				case xn != yn:
					if c = 1; xn == k.first {
						c = -1
					}
				default:
					t := m.b.cols[k.col].typ
					if c = modelCmp(t, t, x, y); k.desc {
						c = -c
					}
				}
				if c != 0 {
					return c
				}
			}
			return 0
		})
		l = l[min(int64(len(l)), r.offset):]
		if r.limit >= 0 {
			l = l[:min(int64(len(l)), r.limit)]
		}
		return l, nil
	case "join":
		var lk, rk []*sqlExpr
		for _, e := range r.eq {
			lk, rk = append(lk, e[0]), append(rk, e[1])
		}
		index := map[string][][]TypedValue{}
		nulls := false
		for _, y := range in[1] {
			k, err := m.evals(rk, modelRow(r.in[1].out, y, nil))
			if err != nil {
				return nil, err
			}
			if slices.ContainsFunc(k, func(v TypedValue) bool { return v.State != TypedPresent }) {
				nulls = true
				continue
			}
			s := modelKey(k, modelTypes(rk))
			index[s] = append(index[s], y)
		}
		for _, x := range in[0] {
			row := modelRow(r.in[0].out, x, nil)
			k, err := m.evals(lk, row)
			if err != nil {
				return nil, err
			}
			unknown := slices.ContainsFunc(k, func(v TypedValue) bool { return v.State != TypedPresent })
			matched := false
			if !unknown {
				for _, y := range index[modelKey(k, modelTypes(lk))] {
					ok, err := m.all(r.conj, modelRow(r.in[1].out, y, row))
					if err != nil {
						return nil, err
					}
					if ok {
						if matched = true; r.kind == "inner" || r.kind == "left" {
							out = append(out, slices.Concat(x, y))
						}
					}
				}
			}
			switch {
			case r.kind == "left" && !matched:
				z := make([]TypedValue, len(r.in[1].out))
				for i := range z {
					z[i].State = TypedNull
				}
				out = append(out, slices.Concat(x, z))
			case r.kind == "semi" && matched, r.kind == "anti" && !matched,
				r.kind == "antinull" && !matched && (len(in[1]) == 0 || !unknown && !nulls):
				out = append(out, x)
			}
		}
	case "group":
		type group struct {
			key  []TypedValue
			rows []map[int]TypedValue
		}
		by := map[string]*group{}
		var order []*group
		if len(r.exprs) == 0 {
			by[""] = &group{}
			order = append(order, by[""])
		}
		for _, x := range in[0] {
			row := modelRow(r.in[0].out, x, nil)
			k, err := m.evals(r.exprs, row)
			if err != nil {
				return nil, err
			}
			s := modelKey(k, modelTypes(r.exprs))
			if by[s] == nil {
				by[s] = &group{key: k}
				order = append(order, by[s])
			}
			by[s].rows = append(by[s].rows, row)
		}
		for _, g := range order {
			vals := slices.Clone(g.key)
			for i, a := range r.aggs {
				v, err := m.agg(a, g.rows, m.b.cols[r.out[len(r.exprs)+i]].typ)
				if err != nil {
					return nil, err
				}
				vals = append(vals, v)
			}
			out = append(out, vals)
		}
	}
	return out, nil
}

func (m *sqlModel) agg(a sqlAgg, rows []map[int]TypedValue, to TypedType) (TypedValue, error) {
	if a.arg == nil {
		return TypedInt(int64(len(rows))), nil
	}
	t := a.arg.typ
	var l []TypedValue
	seen := map[string]bool{}
	for _, row := range rows {
		v, err := m.eval(a.arg, row)
		if err != nil {
			return v, err
		}
		if k := modelKey([]TypedValue{v}, []TypedType{t}); v.State != TypedPresent || a.distinct && seen[k] {
			continue
		} else if a.distinct {
			seen[k] = true
		}
		l = append(l, v)
	}
	if a.op == "count" {
		return TypedInt(int64(len(l))), nil
	}
	if len(l) == 0 {
		return TypedValue{State: TypedNull}, nil
	}
	switch a.op {
	case "min", "max":
		best := l[0]
		for _, v := range l[1:] {
			if c := modelCmp(t, t, v, best); a.op == "min" && c < 0 || a.op == "max" && c > 0 {
				best = v
			}
		}
		return best, nil
	}
	if sqlFloats(t) {
		sum := new(big.Rat)
		odd := 0.0 // infinities and NaN
		for _, v := range l {
			if math.IsInf(v.F, 0) || v.F != v.F {
				odd += v.F
			} else {
				sum.Add(sum, new(big.Rat).SetFloat64(v.F))
			}
		}
		if odd != 0 {
			return TypedFloat(odd), nil
		}
		if a.op == "avg" {
			sum.Quo(sum, big.NewRat(int64(len(l)), 1))
		}
		f, _ := sum.Float64()
		return TypedFloat(f), nil
	}
	sum := new(big.Rat)
	for _, v := range l {
		sum.Add(sum, modelRat(t, v))
	}
	if a.op == "avg" {
		f, _ := sum.Quo(sum, big.NewRat(int64(len(l)), 1)).Float64()
		return TypedFloat(f), nil
	}
	return modelExact(to, sum)
}

// ---- with a store -------------------------------------------------------------------------------------------

// df259Model answers a question by the interpreter, by its plan or as it was bound.
func df259Model(ctx context.Context, x *sqlQuestion, planned bool) ([][]TypedValue, error) {
	m := &sqlModel{b: x.b}
	var err error
	m.rows = func(src *sqlSource) (out [][]TypedValue) {
		rel := src.handle.(*Relation)
		rows, e := rel.s.tqSourceOf(rel.rd, &rel.query)
		if e != nil {
			err = e
			return nil
		}
		fields := rows.fields()
		all := make([]int, len(fields))
		for i := range all {
			all[i] = i
		}
		err = cmp.Or(err, rows.scan(ctx, rows.whole(), false, 1024, func(b *tqBatch) (bool, error) {
			b.cols, b.have = make([]tqCol, len(fields)), make([]bool, len(fields))
			if err := rows.decode(b, tqAll(len(b.keys)), all); err != nil {
				return true, err
			}
			for i := range b.keys {
				r := make([]TypedValue, len(fields))
				for k := range fields {
					r[k] = b.cols[k].get(fields[k].class, i)
					r[k].B = bytes.Clone(r[k].B)
				}
				out = append(out, r)
			}
			return false, ctx.Err()
		}))
		return out
	}
	before, plan := x.before, x.plan
	if !planned {
		before, plan = x.b.before, x.bound
	}
	for _, r := range before {
		l, e := m.run(r)
		if e = cmp.Or(err, e); e != nil {
			return nil, e
		}
		if len(l) > 1 {
			return nil, fmt.Errorf("%w: more than one row", errSQLValue)
		}
		v := TypedValue{State: TypedNull}
		if len(l) == 1 {
			v = l[0][0]
		}
		m.params = append(m.params, v)
	}
	out, e := m.run(plan)
	return out, cmp.Or(err, e)
}

type df259Table struct {
	Fields []struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Nullable bool   `json:"nullable,omitempty"`
	} `json:"fields"`
	Rows [][]any `json:"rows"`
}

type df259Golden struct {
	Tables  map[string]*df259Table `json:"tables"`
	Queries []struct {
		SQL     string  `json:"sql"`
		Ordered bool    `json:"ordered"`
		Rows    [][]any `json:"rows"`
	} `json:"queries"`
	Tabled []struct { // over the table t as well
		SQL     string  `json:"sql"`
		Ordered bool    `json:"ordered"`
		Rows    [][]any `json:"rows"`
		First   [][]any `json:"first"` // while it had its first file only
	} `json:"tabled"`
}

func df259Read(t testing.TB) (g df259Golden) {
	t.Helper()
	b, err := os.ReadFile("testdata/df259/golden.json")
	if err = cmp.Or(err, json.Unmarshal(b, &g)); err != nil {
		t.Fatal(err)
	}
	return g
}

func (x *df259Table) row(r []any) json.RawMessage {
	m := map[string]any{}
	for i, v := range r {
		if f := x.Fields[i]; v == nil {
			m[f.Name] = nil
		} else if s, ok := v.(string); ok && (strings.HasPrefix(f.Type, "int") || f.Type == "float64") {
			m[f.Name] = json.Number(s)
		} else {
			m[f.Name] = v
		}
	}
	b, _ := json.Marshal(m)
	return b
}

func df259Put(t *testing.T, s *Store, id string, ops ...string) *RecordsRoot {
	t.Helper()
	b := &TypedBatch{}
	for _, o := range ops {
		b.Raw = append(b.Raw, json.RawMessage(o))
	}
	r, err := s.TypedCommit(id, b)
	mustOK(t, err)
	return r.Root
}

func df259New(t *testing.T, s *Store, schema string, ops ...string) string {
	t.Helper()
	r, err := s.TypedCreate(df244Schema(t, schema), "")
	mustOK(t, err)
	if len(ops) > 0 {
		df259Put(t, s, r.ID, ops...)
	}
	return r.ID
}

// df259Load makes the tables collections and says what their names are.
func df259Load(t *testing.T, s *Store, g *df259Golden) map[string]SQLFrom {
	t.Helper()
	from := map[string]SQLFrom{}
	for name, x := range g.Tables {
		f, err := json.Marshal(map[string]any{"fields": x.Fields, "key": []string{"id"}})
		mustOK(t, err)
		var ops []string
		for _, r := range x.Rows {
			ops = append(ops, `{"op":"insert","row":`+string(x.row(r))+`}`)
		}
		from[name] = SQLFrom{Records: df259New(t, s, string(f), ops...)}
	}
	return from
}

type df259Answer struct {
	head *SQLHead
	end  *SQLEnd
	rows [][]any
}

func (a *df259Answer) text() string {
	l := make([]string, len(a.rows))
	for i, r := range a.rows {
		for k, v := range r {
			if k > 0 {
				l[i] += " "
			}
			l[i] += fmt.Sprint(v)
		}
	}
	return strings.Join(l, "|")
}

func df259Row(b []byte) (r []any, err error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return r, d.Decode(&r)
}

func df259Ask(ctx context.Context, s *Store, req *SQLRequest) (*df259Answer, error) {
	a := &df259Answer{}
	req.Version = sqlVersion
	var err error
	a.end, err = s.SQL(ctx, req, func(h *SQLHead) error { a.head = h; return nil }, func(b []byte) error {
		r, err := df259Row(b)
		a.rows = append(a.rows, r)
		return err
	})
	return a, err
}

// df259Is reports that a value of an answer is what the judge said, which has sums of floats of its own.
func df259Is(typ string, got, want any) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	if b, ok := want.(bool); ok {
		return got == b
	}
	g, w := fmt.Sprint(got), want.(string)
	switch {
	case typ == "float64":
		x, err1 := strconv.ParseFloat(g, 64)
		y, err2 := strconv.ParseFloat(w, 64)
		return err1 == nil && err2 == nil && (x == y || math.Abs(x-y) <= 1e-12*max(math.Abs(x), math.Abs(y)))
	case strings.HasPrefix(typ, "decimal"), strings.HasPrefix(typ, "int"):
		x, ok1 := new(big.Rat).SetString(g)
		y, ok2 := new(big.Rat).SetString(w)
		return ok1 && ok2 && x.Cmp(y) == 0
	}
	return g == w
}

func df259Same(a *df259Answer, want [][]any, ordered bool) bool {
	if len(a.rows) != len(want) {
		return false
	}
	is := func(x, y []any) bool {
		if len(x) != len(y) || len(x) != len(a.head.Columns) {
			return false
		}
		for i := range x {
			if !df259Is(a.head.Columns[i].Type, x[i], y[i]) {
				return false
			}
		}
		return true
	}
	left := slices.Clone(want)
	for i, r := range a.rows {
		k := 0
		if ordered && !is(r, want[i]) {
			return false
		} else if !ordered {
			if k = slices.IndexFunc(left, func(y []any) bool { return is(r, y) }); k < 0 {
				return false
			}
			left = slices.Delete(left, k, k+1)
		}
	}
	return true
}

// Answers are those of DuckDB (code/golden.py wrote them down), and the plan's are those of the query as it was bound, before anything was moved.
func TestDF259Golden(t *testing.T) {
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	defer func() { sqlEager = false }()
	for i, q := range g.Queries {
		sqlEager = i%2 == 0
		req := &SQLRequest{Version: sqlVersion, SQL: q.SQL, From: from}
		a, err := df259Ask(t.Context(), s, req)
		if err != nil || !df259Same(a, q.Rows, q.Ordered) {
			x, _ := df259Ask(t.Context(), s, &SQLRequest{SQL: q.SQL, From: from, Explain: true})
			plan := ""
			if x.head != nil {
				plan = x.head.Plan
			}
			t.Errorf("%s: %v\n got %v\nwant %v\n%s", q.SQL, err, a.rows, q.Rows, plan)
			continue
		}
		x, err := s.sqlAsk(t.Context(), req)
		mustOK(t, err)
		for _, planned := range []bool{false, true} {
			if !planned && strings.Contains(q.SQL, " t2, ") { // as it is bound it makes all combinations of many sources
				continue
			}
			rows, err := df259Model(t.Context(), x, planned)
			b := &df259Answer{head: a.head}
			for _, r := range rows {
				var j []any
				for i := range r {
					v, _ := df259Row(append(sqlAppend([]byte{'['}, x.b.cols[x.plan.out[i]].typ, &r[i]), ']'))
					j = append(j, v...)
				}
				b.rows = append(b.rows, j)
			}
			if err != nil || !df259Same(b, q.Rows, q.Ordered) {
				t.Errorf("%s: interpreted (planned: %v): %v %v", q.SQL, planned, err, b.rows)
			}
		}
		x.held.release()
	}
}

// A directory of queries, as code/random_queries.py writes them, against the interpreter: DF259_QUERIES names it. Each runs with memory to spare and with little.
func TestDF259Queries(t *testing.T) {
	dir := os.Getenv("DF259_QUERIES")
	if dir == "" {
		t.Skip("DF259_QUERIES names no directory")
	}
	sqlEager = os.Getenv("DF259_EAGER") != ""
	defer func() { sqlEager = false }()
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	l, err := os.ReadDir(dir)
	mustOK(t, err)
	some, failed := 0, 0
	for _, f := range l {
		q, err := os.ReadFile(dir + "/" + f.Name())
		mustOK(t, err)
		x, err := s.sqlAsk(t.Context(), &SQLRequest{Version: sqlVersion, SQL: string(q), From: from})
		if err != nil {
			continue
		}
		want, err := df259Model(t.Context(), x, false)
		x.held.release()
		for _, memory := range []int64{0, 5 << 20} {
			a, err2 := df259Ask(t.Context(), s, &SQLRequest{SQL: string(q), From: from, Memory: memory})
			if err != nil || err2 != nil {
				if !errors.Is(err, errModel) && !errors.Is(err, errSQLValue) || !errors.Is(err2, errSQLValue) {
					t.Errorf("%s: %s\n%v, interpreted %v", f.Name(), q, err2, err)
				}
				failed++
				continue
			}
			some += b2i(len(want) > 0)
			if !df259SameModel(x, a, want) {
				t.Errorf("%s: %s\n got %.300v\nwant %.300v", f.Name(), q, a.rows, df259Shown(x, want))
			}
		}
	}
	t.Logf("%d queries, %d answers with rows, %d that fail", len(l), some, failed)
}

func df259Shown(x *sqlQuestion, rows [][]TypedValue) (out [][]any) {
	for _, r := range rows {
		var j []any
		for i := range r {
			if t := x.b.cols[x.plan.out[i]].typ; sqlFloats(t) && r[i].State == TypedPresent && r[i].F == 0 {
				r[i].F = 0 // which of two equal ones a group or a union shows is open
			}
			v, _ := df259Row(append(sqlAppend([]byte{'['}, x.b.cols[x.plan.out[i]].typ, &r[i]), ']'))
			j = append(j, v...)
		}
		out = append(out, j)
	}
	return out
}

func df259SameModel(x *sqlQuestion, a *df259Answer, want [][]TypedValue) bool {
	if len(a.rows) != len(want) {
		return false
	}
	text := func(rows [][]any) []string {
		l := make([]string, len(rows))
		for i, r := range rows {
			for k, v := range r {
				if c := a.head.Columns[k].Type; v != nil && strings.HasPrefix(c, "float") {
					f, _ := strconv.ParseFloat(fmt.Sprint(v), 64)
					v = fmt.Sprintf("%.12g", f+0)
				}
				l[i] += fmt.Sprintf("%T %v|", v, v)
			}
		}
		slices.Sort(l)
		return l
	}
	return slices.Equal(text(a.rows), text(df259Shown(x, want)))
}

// Queries that code/golden.py asked DuckDB, in the directory that DF259_GOLDEN names: as many as one likes, which this repository does not keep.
func TestDF259Judged(t *testing.T) {
	dir := os.Getenv("DF259_GOLDEN")
	if dir == "" {
		t.Skip("DF259_GOLDEN names no directory")
	}
	defer func() { sqlEager = false }()
	b, err := os.ReadFile(dir + "/golden.json")
	mustOK(t, err)
	var g df259Golden
	mustOK(t, json.Unmarshal(b, &g))
	s := newTestStore(t)
	from := df259Load(t, s, &g)
	some := 0
	for i, q := range g.Queries {
		some += b2i(len(q.Rows) > 0)
		for _, sqlEager = range []bool{false, true} {
			if a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q.SQL, From: from}); err != nil || !df259Same(a, q.Rows, q.Ordered) {
				t.Errorf("%d: %s\n%v, eager %v, got %.300v\nwant %.300v", i, q.SQL, err, sqlEager, a.rows, q.Rows)
			}
		}
	}
	t.Logf("%d queries, %d with rows", len(g.Queries), some)
}

// Tables beside collections, by DuckDB's answers: dates, wide decimals, nulls, dictionaries; the table as it is and as its first snapshot was.
func TestDF259Tables(t *testing.T) {
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	mustOK(t, s.CreateBucket("in"))
	add := func(i int) TableAdd {
		b, err := os.ReadFile(fmt.Sprintf("testdata/df259/t-%d.parquet", i))
		mustOK(t, err)
		return df212Put(t, s, "in", fmt.Sprintf("t-%d.parquet", i), b)
	}
	first := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{add(0)}})
	from["t"] = SQLFrom{Table: first.Table}
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*) from t", From: from})
	mustOK(t, err)
	snap, cut := a.head.From[0].Snapshot, a.head.Cut
	old := maps.Clone(from)
	old["t"] = SQLFrom{Table: first.Table, Generation: a.head.From[0].Generation, Commitment: a.head.From[0].Commitment}
	df212Do(t, s, TableChange{Table: first.Table, Add: []TableAdd{add(1)}})
	for _, q := range g.Tabled {
		for _, x := range []struct {
			sql    string
			from   map[string]SQLFrom
			memory int64
			want   [][]any
		}{{q.SQL, from, 0, q.Rows}, {q.SQL, from, 5 << 20, q.Rows}, {q.SQL, old, 0, q.First},
			{"with t as (select * from s for system_version as of " + fmt.Sprint(snap) + ") " + q.SQL, map[string]SQLFrom{"s": from["t"], "a": from["a"], "c": from["c"]}, 0, q.First}} {
			if a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql, From: x.from, Memory: x.memory}); err != nil || !df259Same(a, x.want, q.Ordered) {
				t.Errorf("%s: %v\n got %v\nwant %v", x.sql, err, a.rows, x.want)
			}
		}
	}
	if a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*) from t", From: old, Cut: cut}); err != nil || a.text() != "320" || a.head.At.IsZero() == false {
		t.Errorf("the first cut: %v, %v", a.rows, err)
	}
	a, err = df259Ask(t.Context(), s, &SQLRequest{SQL: "select d, sum(v) v from t where d is not null group by d", From: from, Into: &SQLInto{Key: []string{"d"}, Current: true}})
	mustOK(t, err)
	from["kept"] = SQLFrom{Records: a.end.Into.Records}
	a, err = df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*) from kept join (select d, sum(v) v from t where d is not null group by d) x on kept.d = x.d and (kept.v = x.v or kept.v is null and x.v is null)", From: from})
	b, err2 := df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(distinct d) from t", From: from})
	if err != nil || err2 != nil || a.text() != b.text() {
		t.Errorf("dates that were kept: %v of %v (%v, %v)", a.rows, b.rows, err, err2)
	}
}

// An index that answers for the generation is used where it reads less, and changes no answer; one that is behind is not.
func TestDF259Index(t *testing.T) {
	s := newTestStore(t)
	var ops []string
	for i := range 20000 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"k":%d,"s":"%c%d","f":%d.5}}`, i, i*7919%5000, 'a'+i%26, i%1000, i%9))
	}
	id := df259New(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"k","type":"int32","nullable":true},{"name":"s","type":"text"},{"name":"f","type":"float64"}],"key":["id"]}`, ops...)
	from := map[string]SQLFrom{"t": {Records: id}}
	ask := func(q string, index bool) *df259Answer {
		t.Helper()
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from})
		mustOK(t, err)
		if used := strings.Contains(string(a.end.Stats), `"index":`); used != index {
			t.Errorf("%s: by an index: %v, want %v\n%s", q, used, index, a.end.Stats)
		}
		return a
	}
	queries := []string{
		"select id, s from t where k = 77 order by id", "select count(*) from t where k in (5, 6, 4999)", "select id from t where s like 'c10%' and f > 2 order by id",
		"select id from t where k between 100 and 103 and length(s) > 3 order by id", "select count(*) from t x join t y on x.k = y.k where x.k = 9 and y.k = 9", "select id from t where k = (select min(k) + 3 from t) order by id",
	}
	var want []string
	for _, q := range queries {
		want = append(want, ask(q, false).text())
	}
	var ix []string
	for _, f := range []string{"k", "s"} {
		r, err := s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: f}}}, IndexRefreshOptions{})
		mustOK(t, err)
		ix = append(ix, r.ID)
	}
	for i, q := range queries {
		if got := ask(q, true).text(); got != want[i] || got == "" {
			t.Errorf("%s: %s, want %s", q, got, want[i])
		}
	}
	ask("select count(*) from t where k > 10", false)
	df259Put(t, s, id, `{"op":"update","row":{"id":3,"k":77}}`)
	if got := ask(queries[0], false).text(); got == want[0] || !strings.HasPrefix(got, "3 d3") {
		t.Errorf("a change that the index does not know: %s", got)
	}
}

// Within little memory a query spills and answers the same; what may not spill, or not so much, is refused; nothing is left of any, nor of one that is cancelled.
func TestDF259Limits(t *testing.T) {
	s := newTestStore(t)
	from := map[string]SQLFrom{}
	r := rand.New(rand.NewPCG(2, 59))
	for _, name := range []string{"x", "y"} {
		var ops []string
		for i := range 40000 {
			ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"k":%d,"s":"%032x"}}`, i, r.IntN(30000), r.Uint64()))
		}
		from[name] = SQLFrom{Records: df259New(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"k","type":"int32"},{"name":"s","type":"text"}],"key":["id"]}`, ops...)}
	}
	files := func() int {
		l, err := os.ReadDir(s.root + "/tmp")
		mustOK(t, err)
		return len(l)
	}
	was, held := files(), bagGrants.held
	for n, q := range []string{ // the last two fit
		"select x.k, y.s, x.s from x join y on x.k = y.k order by y.s, x.s, x.k", "select s, count(*), min(k) from (select s, k from x union all select s, k from y) z group by s order by s",
		"select count(*), sum(x.k) from x where not exists (select 1 from y where y.k = x.k and y.s < x.s)", "select count(distinct s), count(distinct k) from x",
	} {
		var texts [2]string
		for i, m := range []int64{0, 5 << 20} {
			a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from, Memory: m})
			mustOK(t, err)
			texts[i] = a.text()
			var st sqlStats
			mustOK(t, json.Unmarshal(a.end.Stats, &st))
			if spilled := st.Spilled > 0; spilled != (i == 1 && n < 2) || st.Peak > st.Memory+st.Memory/4 {
				t.Errorf("%s: %d bytes of %d, %d spilled", q, st.Peak, st.Memory, st.Spilled)
			}
		}
		if texts[0] != texts[1] || texts[0] == "" {
			t.Errorf("%s: little memory gives another answer", q)
		}
	}
	const big = "select x.k, y.s, x.s from x join y on x.k = y.k order by y.s, x.s, x.k"
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: big, From: from, Memory: 5 << 20, Spill: 64 << 10}); !errors.Is(err, errBagSpill) {
		t.Errorf("a small spill file: %v", err)
	}
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: big, From: from, Memory: 1000}); !errors.Is(err, errBagMemory) {
		t.Errorf("no memory: %v", err)
	}
	for _, after := range []int{0, 1, 500} { // rows
		ctx, cancel := context.WithCancel(t.Context())
		n := 0
		_, err := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: big, From: from, Memory: 5 << 20}, func(*SQLHead) error {
			if after == 0 {
				cancel()
			}
			return nil
		}, func([]byte) error {
			if n++; n == after {
				cancel()
			}
			return nil
		})
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cancelled after %d rows: %v", after, err)
		}
	}
	stop := errors.New("stop")
	if _, err := s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: big, From: from}, func(*SQLHead) error { return nil }, func([]byte) error { return stop }); err != stop {
		t.Errorf("a client that is gone: %v", err)
	}
	if n := len(s.vols.readers); files() != was || n != 0 || bagGrants.held != held {
		t.Errorf("left: %d files, were %d; %d generations held; %d bytes granted, were %d", files(), was, n, bagGrants.held, held)
	}
	// Many at once.
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*), sum(x.k) from x join y on x.k = y.k and x.id % 8 <> 9", From: from, Memory: int64(5+i) << 20})
			if b, err2 := df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*), sum(x.k) from y join x on x.k = y.k", From: from}); err != nil || err2 != nil || a.text() != b.text() {
				t.Errorf("%v %v %v %v", a.rows, b.rows, err, err2)
			}
		})
	}
	wg.Wait()
}

// What is not offered, and what means nothing, is refused with its place.
func TestDF259Refused(t *testing.T) {
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	vec := df259New(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"x","type":"vector(float32,2)","nullable":true}],"key":["id"]}`, `{"op":"insert","row":{"id":1,"x":[1,2]}}`)
	from["vec"] = SQLFrom{Records: vec}
	from["A2"], from["a2"] = from["a"], from["a"]
	for _, x := range []struct {
		sql  string
		kind error
		say  string // the message has it
	}{
		{"select nope from a", errSQL, `line 1, column 8: there is no column "nope"`},
		{"select id\nfrom a,\n  c", errSQL, `line 1, column 8: "id" is ambiguous`},
		{"select a.id, x.id from a, c", errSQL, `line 1, column 14: there is no column "x.id"`},
		{"select a.nope from a", errSQL, `"a" has no column "nope"`},
		{"select id from nosuch", errSQL, `line 1, column 16: there is no source "nosuch"`},
		{"select id from a2", errSQL, `"a2" is ambiguous`},
		{"select 1 from a, a", errSQL, `two sources are called "a"`},
		{"select 1 from a join c x on true join c x on true", errSQL, `two sources are called "x"`},
		{"select k, v from a group by k", errSQL, `column "v" is neither in GROUP BY nor in an aggregate`},
		{"select * from a group by k", errSQL, "neither in GROUP BY"},
		{"select sum(sum(v)) from a", errSQL, "not nested"},
		{"select id from a where sum(v) > 1", errSQL, "does not belong here in WHERE"},
		{"select count(*) from a group by sum(v)", errSQL, "in GROUP BY"},
		{"select id from a where k = 'x'", errSQL, `"x" is no int32`},
		{"select id from a where s = 1", errSQL, "do not compare"},
		{"select id from a where k", errSQL, "a condition is a boolean"},
		{"select id from a where k like '1%'", errSQL, "LIKE of a int32"},
		{"select id from a where s like 'a\\'", errSQL, "ends with its escape"},
		{"select sum(s) from a", errSQL, "sum of a text"},
		{"select s + 1 from a", errSQL, "+ of a text"},
		{"select case when b then 1 else 'x' end from a", errSQL, `"x" is no int64`},
		{"select case when b then 1 else s end from a", errSQL, "no common type"},
		{"select cast(b as date) from a", errSQL, "does not become"},
		{"select (select id, k from a) from c", errSQL, "one column, not 2"},
		{"select id from a where id in (select id, k from a)", errSQL, "has 2 columns"},
		{"select id from a union all select id, k from a", errSQL, "1 and 2 columns"},
		{"select distinct k from a order by v", errSQL, "with DISTINCT"},
		{"select id i, k i from a order by i", errSQL, "ambiguous"},
		{"select id from a order by 3", errSQL, "columns 1 to 1"},
		{"select id from a where x = ", errSQL, "found the end"},
		{"select id from a where (k = 1", errSQL, "expected )"},
		{"select id from a limit -1", errSQL, "-"},
		{"select 'abc from a", errSQL, "does not end"},
		{"select 12ab from a", errSQL, "runs into a word"},
		{"select 123456789012345678901234567890123456789 from a", errSQL, "more than 38 digits"},
		{"select date '2021-02-30'", errSQL, "is no date"},
		{"select $1 from a", errSQL, "0 are given"},
		{"select id from a where k = 1 = true", errSQL, "parentheses"},
		{"select id a b from a", errSQL, "expected the end"},
		{"select id from a for system_version as of 99", errNoSuchRecords, "99"},
		{"select id from a for system_time as of '2020-01-01'", errSQLOffers, "SYSTEM_TIME of a collection"},
		{"select x from vec order by x", errSQL, "ordered by a vector"},
		{"select distinct x from vec", errSQL, "DISTINCT over a vector"},
		{"select id from vec where x = x", errSQL, "vectors do not compare"},

		{"delete from a", errSQLOffers, "DELETE"},
		{"insert into a values (1)", errSQLOffers, "INSERT"},
		{"select row_number() over (order by id) from a", errSQLOffers, "windows"},
		{"select count(*) filter (where b) from a", errSQLOffers, "FILTER"},
		{"select id from a full join c using (id)", errSQLOffers, "FULL JOIN"},
		{"select id from a natural join c", errSQLOffers, "NATURAL JOIN"},
		{"select id from a intersect select id from c", errSQLOffers, "INTERSECT"},
		{"with recursive t as (select 1) select * from t", errSQLOffers, "RECURSIVE"},
		{"select k from a group by rollup (k)", errSQLOffers, "ROLLUP"},
		{"select distinct on (k) id from a", errSQLOffers, "DISTINCT ON"},
		{"select id from a, lateral (select 1) x", errSQLOffers, "LATERAL"},
		{"select id from a where k > all (select k from c)", errSQLOffers, "ALL"},
		{"select id from a where id = 1 or k in (select k from c)", errSQLOffers, "condition of its own"},
		{"select id from a where id = 1 or exists (select 1 from c where c.k = a.k)", errSQLOffers, "condition of its own"},
		{"select (select c.v from c where c.k = a.k) from a", errSQLOffers, "other than an aggregate"},
		{"select (select max(c.v) from c where c.k > a.k) from a", errSQLOffers, "found by equality"},
		{"select (select max(c.v) + a.k from c where c.k = a.k) from a", errSQL, "neither an aggregate nor constant"},
		{"select id from a where exists (select 1 from c where exists (select 1 from e where e.id = a.id))", errSQLOffers, "the query around it"},
		{"select upper(s) from a", errSQLOffers, "function upper"},
		{"select extract(hour from d) from a", errSQLOffers, "EXTRACT of hour"},
		{"select d + interval '1 month' from a", errSQLOffers, "no literal"},
		{"select id from a fetch first 1 row only", errSQLOffers, "FETCH"},
		{"select id from a limit 1 + 1", errSQL, "expected the end"},
		{"select cast(k as numeric) from a", errSQLOffers, "decimal without its digits"},
		{"select * from generate_series(1, 2)", errSQLOffers, "functions as sources"},
	} {
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql, From: from})
		if !errors.Is(err, x.kind) || !strings.Contains(err.Error(), x.say) || a.head != nil {
			t.Errorf("%s: %v, want %q (%v)", x.sql, err, x.say, x.kind)
		}
	}
	for _, x := range []struct{ sql, say string }{ // found in rows
		{"select 1 / (k - k) from a", "div of 1 and 0"},
		{"select f / (f - f) from a where f < 9", "zero"},
		{"select cast(s as integer) from a", ""},
		{"select (select id from a) from c", "more than one row"},
		{"select id * 9223372036854775807 from a", ""},
		{"select cast(1000 * v as decimal(3,0)) from a", ""},
	} {
		if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql, From: from}); !errors.Is(err, errSQLValue) || !strings.Contains(err.Error(), x.say) {
			t.Errorf("%s: %v", x.sql, err)
		}
	}
	deep := strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000)
	twice := "with t0 as (select id from a)"
	for i := range 20 {
		twice += fmt.Sprintf(", t%d as (select x.id from t%d x, t%d y)", i+1, i, i)
	}
	for _, q := range []string{"select " + deep, "select " + strings.Repeat("- ", 5000) + "1", "select " + strings.Repeat("not ", 100) + "true" + strings.Repeat("+1", 5000), twice + " select * from t20", strings.Repeat("x", sqlMaxText+1)} {
		if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from}); !errors.Is(err, errSQL) {
			t.Errorf("%.60s..: %v", q, err)
		}
	}
	if n := len(s.vols.readers); n != 0 {
		t.Errorf("%d generations are still held", n)
	}
}

// Dates of literals, and functions of texts against plain ones.
func TestDF259Values(t *testing.T) {
	s := newTestStore(t)
	for _, x := range []struct{ sql, want string }{
		{"select date '2020-02-29' + interval '12 months', date '2024-01-31' + interval '1' month, date '2024-03-31' - interval '1' month", "2021-02-28 2024-02-29 2024-02-29"},
		{"select date '2023-12-31' + interval '1 day', date '2020-01-31' + interval '1 month 1 day', date '2021-01-01' - interval '2 weeks'", "2024-01-01 2020-03-01 2020-12-18"},
		{"select timestamp '2020-01-31 10:00' + interval '1 month', date '2020-01-01' + interval '90 minutes', timestamp '1969-12-31T23:00:00Z' - interval '1 year'", "2020-02-29T10:00:00Z 2020-01-01T01:30:00Z 1968-12-31T23:00:00Z"},
		{"select 7 / 2, -7 / 2, -7 % 2, 7.0 / 2, 1.10 * 3, 0.1 + 0.2, 1e0 / 4", "3 -3 -1 3.5 3.30 0.3 0.25"},
		{"select cast(2.5 as int), cast(-2.5 as int), cast('7' as bigint), cast(1.005 as decimal(5,2)), cast(timestamp '1969-12-31 13:00:00' as date)", "3 -3 7 1.01 1969-12-31"},
		{"select cast(1.50 as text), cast(true as text), cast(date '2020-01-02' as text), cast(12 as text) || 'x'", "1.50 true 2020-01-02 12x"},
		{"select 1 = 1.0, 0.1 = 1e-1, 'a' < 'B', null = null, null or true, not null and false", "true true false <nil> true false"},
		{"select count(*), sum(1), max('a') from (select 1 where false) x", "0 <nil> <nil>"},
		{"select count(*) from (select 1 union select 1.0 union select 2) x", "2"},
		{"select count(*) from (select 12345678901234567890123456789012345678 a) x join (select cast(1.5 as decimal(38,37)) b) y on a = b", "0"}, // no type has both
		{"select count(*) from (select 1.50 a union all select 2) x join (select cast(1.5 as decimal(38,37)) b) y on a = b", "1"},
	} {
		if a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql}); err != nil || a.text() != x.want {
			t.Errorf("%s: %s, want %s (%v)", x.sql, a.text(), x.want, err)
		}
	}
	r := rand.New(rand.NewPCG(5, 259))
	text := func(from string, n int) (out string) {
		for range r.IntN(n) {
			out += string([]rune(from)[r.IntN(utf8.RuneCountInString(from))])
		}
		return out
	}
	some := 0
	for range 200_000 {
		v, p := text("abé", 9), text("abé%%_", 7)
		parts, err := sqlPattern(p, "\\")
		mustOK(t, err)
		want := modelLike([]rune(v), []rune(p), "\\")
		if some += b2i(want); sqlMatch([]byte(v), parts) != want {
			t.Fatalf("%q like %q: want %v", v, p, want)
		}
		from, n := int64(r.IntN(14)-4), int64(r.IntN(8))
		w := ""
		for i, c := range []rune(v) {
			if at := int64(i + 1); at >= from && at < from+n {
				w += string(c)
			}
		}
		if got := string(sqlSubstring([]byte(v), from, n)); got != w {
			t.Fatalf("substring(%q, %d, %d): %q, want %q", v, from, n, got, w)
		}
	}
	if some < 10_000 || string(sqlSubstring([]byte("abc"), math.MinInt64, math.MaxInt64-1)) != "" || string(sqlSubstring([]byte("abc"), 2, math.MaxInt64-1)) != "bc" {
		t.Errorf("%d matches, or places at the ends of their range", some)
	}
}

// Parameters are values, never text of the query.
func TestDF259Params(t *testing.T) {
	s := newTestStore(t)
	id := df259New(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"s","type":"text"},{"name":"p","type":"decimal(9,2)"}],"key":["id"]}`,
		`{"op":"insert","row":{"id":1,"s":"x' or '1'='1","p":"1.50"}}`, `{"op":"insert","row":{"id":2,"s":"y","p":"2"}}`, `{"op":"insert","row":{"id":-3,"s":"z","p":"-2"}}`)
	for _, x := range []struct {
		sql    string
		params []string
		want   string
	}{
		{"select id from t where s = $1", []string{`"x' or '1'='1"`}, "1"},
		{"select id from t where p = $1 and id < $2", []string{"1.5", "10"}, "1"},
		{"select id from t where p = $1", []string{`"2.00"`}, "2"},
		{"select id from t where id = $1", []string{"-3"}, "-3"},
		{"select id from t where s = $1", []string{"null"}, ""},
		{"select $2, $1, $2 from t where id = 1", []string{"true", `"a"`}, "a true a"},
	} {
		req := &SQLRequest{SQL: x.sql, From: map[string]SQLFrom{"T": {Records: id}}}
		for _, p := range x.params {
			req.Params = append(req.Params, json.RawMessage(p))
		}
		a, err := df259Ask(t.Context(), s, req)
		mustOK(t, err)
		var l []string
		for _, r := range a.rows {
			w := []string{}
			for _, v := range r {
				w = append(w, fmt.Sprint(v))
			}
			l = append(l, strings.Join(w, " "))
		}
		if got := strings.Join(l, "|"); got != x.want {
			t.Errorf("%s %v: %q, want %q", x.sql, x.params, got, x.want)
		}
	}
	for _, p := range [][]string{{}, {"1", "2"}, {"[1]"}, {`{"a":1}`}, {"1 or 1"}, {`"\ud800"`}} {
		req := &SQLRequest{SQL: "select id from t where id = $1", From: map[string]SQLFrom{"t": {Records: id}}}
		for _, x := range p {
			req.Params = append(req.Params, json.RawMessage(x))
		}
		if _, err := df259Ask(t.Context(), s, req); !errors.Is(err, errSQL) {
			t.Errorf("parameters %v: %v", p, err)
		}
	}
}

// Money moves between two collections, in transactions; no query sees it in both or in neither, and what a query read can be asked for again.
func TestDF259Cut(t *testing.T) {
	s := newTestStore(t)
	schema := `{"fields":[{"name":"id","type":"int64"},{"name":"n","type":"int64"}],"key":["id"]}`
	var ids [2]string
	for i := range ids {
		var ops []string
		for k := range 40 {
			ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"n":100}}`, k))
		}
		ids[i] = df259New(t, s, schema, ops...)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			a, b := 100+i, 100-i
			q := TransactionRequest{Version: transactionVersionAPI}
			for k, n := range []int{a, b} {
				h, err := s.RecordsRootAt(ids[k], 0)
				if err != nil {
					t.Error(err)
					return
				}
				q.Roots = append(q.Roots, TransactionRoot{Records: ids[k], Expect: h.Gen, Typed: &TypedBatch{Raw: []json.RawMessage{json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"n":%d}}`, i%40, n))}}})
			}
			if _, err := s.Transact(t.Context(), q); err != nil {
				t.Error(err)
				return
			}
		}
	})
	from := map[string]SQLFrom{"x": {Records: ids[0]}, "y": {Records: ids[1]}}
	const total = "select (select sum(n) from x) + (select sum(n) from y), (select count(*) from x join y using (id) where x.n + y.n = 200)"
	type seen struct {
		cut  string
		from map[string]SQLFrom
		head []SQLSource
	}
	var all []seen
	for range 60 {
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: total, From: from})
		mustOK(t, err)
		if a.text() != "8000 40" {
			t.Fatalf("a state that never was: %s (%+v)", a.text(), a.head.From)
		}
		v := seen{a.head.Cut, map[string]SQLFrom{}, a.head.From}
		for _, f := range a.head.From {
			v.from[f.Name] = SQLFrom{Records: f.ID, Generation: f.Generation, Commitment: f.Commitment}
		}
		all = append(all, v)
	}
	close(stop)
	wg.Wait()
	if all[0].cut == all[len(all)-1].cut {
		t.Fatal("nothing changed meanwhile")
	}
	const list = "select id, x.n, y.n from x join y using (id) order by id"
	v := all[len(all)/2]
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: list, From: v.from, Cut: v.cut})
	mustOK(t, err)
	b, err := df259Ask(t.Context(), s, &SQLRequest{SQL: list, From: v.from, Cut: v.cut})
	mustOK(t, err)
	if a.text() != b.text() || !reflect.DeepEqual(a.head.From, v.head) || a.head.Cut != v.cut || len(a.rows) != 40 {
		t.Fatalf("the same cut: %v, %v", a.head, b.head)
	}
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: list, From: from, Cut: v.cut}); !errors.Is(err, errSQLCut) {
		t.Fatalf("another cut: %v", err)
	}
	wrong := maps.Clone(v.from)
	wrong["x"] = SQLFrom{Records: ids[0], Generation: v.from["x"].Generation, Commitment: v.from["y"].Commitment}
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: list, From: wrong}); !errors.Is(err, errSQLCut) {
		t.Fatalf("another commitment: %v", err)
	}
	// The instant is before the first source is opened: what is committed then is not seen, in none of them.
	testHook = func(p string) {
		if p == hookSQLCut {
			testHook = nil
			df259Put(t, s, ids[1], `{"op":"delete","key":[1]}`)
		}
	}
	a, err = df259Ask(t.Context(), s, &SQLRequest{SQL: "select count(*) from x join y using (id)", From: from})
	if testHook = nil; err != nil || a.text() != "40" {
		t.Fatalf("committed after the instant: %s, %v", a.text(), err)
	}
	// Two generations of one collection in one query.
	g := v.from["x"].Generation
	a, err = df259Ask(t.Context(), s, &SQLRequest{SQL: fmt.Sprintf("select count(*) from x now join x for system_version as of %d was using (id) where now.n <> was.n", g), From: from})
	mustOK(t, err)
	if len(a.head.From) != 2 || a.head.From[1].Name != fmt.Sprintf("x@%d", g) || a.head.From[1].Generation != g || a.text() == "0" {
		t.Fatalf("then and now: %+v %s", a.head.From, a.text())
	}
	// What is gone is an error. What a query reads is not deleted under it.
	x, err := s.sqlAsk(t.Context(), &SQLRequest{Version: sqlVersion, SQL: list, From: v.from})
	mustOK(t, err)
	_, err = s.RecordsRetain(ids[0], 1)
	mustOK(t, err)
	rows, err := df259Model(t.Context(), x, true)
	if err != nil || len(rows) != 40 {
		t.Fatalf("held: %d rows, %v", len(rows), err)
	}
	x.held.release()
	_, err = s.RecordsRetain(ids[0], 1)
	mustOK(t, err)
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: list, From: v.from}); !errors.Is(err, errNoSuchRecords) {
		t.Fatalf("a generation that is gone: %v", err)
	}
	if n := len(s.vols.readers); n != 0 {
		t.Fatalf("%d generations are still held", n)
	}
}

// An answer becomes one generation that says what it is of, or nothing happens.
func TestDF259Into(t *testing.T) {
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	list := func() []string {
		l, err := s.Records()
		mustOK(t, err)
		slices.Sort(l)
		return l
	}
	before := list()
	const q = "select k, count(*) n, sum(v) total, max(d) last, avg(u) mean from a where k is not null group by k"
	ask := func(sql string, into *SQLInto) (*df259Answer, error) {
		return df259Ask(t.Context(), s, &SQLRequest{SQL: sql, From: from, Into: into})
	}
	want, err := ask(q+" order by k", nil)
	mustOK(t, err)
	a, err := ask(q, &SQLInto{Key: []string{"k"}, Current: true})
	mustOK(t, err)
	made := a.end.Into
	if made == nil || !made.Created || made.Generation != 1 || a.end.Rows != int64(len(want.rows)) || len(a.rows) != 0 || len(list()) != len(before)+1 {
		t.Fatalf("made %+v, %d collections", a.end, len(list()))
	}
	from["kept"] = SQLFrom{Records: made.Records}
	got, err := ask("select * from kept order by k", nil)
	mustOK(t, err)
	if got.text() != want.text() || got.head.From[0].Derived != a.head.Cut {
		t.Fatalf("kept: %s (%+v), want %s", got.text(), got.head.From, want.text())
	}
	r, err := s.RecordsRootAt(made.Records, 0)
	mustOK(t, err)
	if !strings.HasPrefix(r.Note, sqlNote) || !strings.Contains(r.Note, a.head.Query) || !strings.Contains(r.Note, volKey(from["a"].Records, 2)) {
		t.Fatalf("note %q", r.Note)
	}
	_, err = s.TypedCheck(made.Records, 0)
	mustOK(t, err)
	// Bags: rows are counted.
	a, err = ask("select s from a", &SQLInto{})
	mustOK(t, err)
	from["bag"] = SQLFrom{Records: a.end.Into.Records}
	x, err := ask("select count(*), min(\"row\"), max(\"row\"), count(distinct s), count(s) from bag", nil)
	y, err2 := ask("select count(*), 1, 60, count(distinct s), count(s) from a", nil)
	if err != nil || err2 != nil || x.text() != y.text() {
		t.Fatalf("a bag: %s, want %s (%v, %v)", x.text(), y.text(), err, err2)
	}
	// Into one that is there: all its rows, or some.
	ix, err := s.IndexCreate(IndexDef{Source: made.Records, Fields: []IndexField{{Path: "n"}}}, IndexRefreshOptions{})
	mustOK(t, err)
	a, err = ask(q+" having count(*) > 7", &SQLInto{Records: made.Records, Expect: 1, Indexes: []string{ix.ID}})
	mustOK(t, err)
	n := a.end.Rows
	if got, err = ask("select count(*), min(n) from kept", nil); err != nil || n == 0 || got.rows[0][0] != json.Number(fmt.Sprint(n)) || a.end.Into.Generation != 2 {
		t.Fatalf("replaced: %v %+v, %v", got.rows, a.end, err)
	}
	rd, err := s.RecordsOpen(made.Records, 0)
	mustOK(t, err)
	if _, err := s.IndexFor(ix.ID, rd.root); err != nil {
		t.Errorf("the index did not follow: %v", err)
	}
	rd.Close()
	a, err = ask("select cast(k + 100 as int) k, 1 n, v total, d last, 0.5 mean from a where id = 3", &SQLInto{Records: made.Records, Mode: "put"})
	if got, err2 := ask("select count(*) from kept", nil); err != nil || err2 != nil || got.rows[0][0] != json.Number(fmt.Sprint(n+b2i64(a.end.Rows == 1))) {
		t.Fatalf("put: %v %v %v", got.rows, err, err2)
	}
	// An empty answer is one too.
	a, err = ask(q+" having count(*) > 7000", &SQLInto{Key: []string{"k"}})
	mustOK(t, err)
	if root, err := s.RecordsRootAt(a.end.Into.Records, 0); err != nil || root.Rows != 0 || root.Schema != 1 {
		t.Fatalf("an empty answer: %+v, %v", root, err)
	}
	after := list()
	head, err := s.RecordsRootAt(made.Records, 0)
	mustOK(t, err)
	for _, x := range []struct {
		sql  string
		into SQLInto
		kind error
	}{
		{"select k, id from a", SQLInto{Key: []string{"k"}}, errRecords}, // null, and twice
		{"select b2.w, b2.id from c b2", SQLInto{Key: []string{"w"}}, errRecords},
		{"select id, id from a", SQLInto{}, errSQL},
		{"select id from a", SQLInto{Key: []string{"nope"}}, errRecords},
		{"select id, 1 / (id - 50) x from a", SQLInto{Key: []string{"id"}}, errSQLValue},
		{q, SQLInto{Records: made.Records, Expect: 1}, errRecordsConflict},
		{q, SQLInto{Records: made.Records, Mode: "merge"}, errSQL},
		{"select k, 1 other from a", SQLInto{Records: made.Records}, errRecords},
		{q, SQLInto{Records: ix.ID}, errIndexRecords},
		{q, SQLInto{Records: newUUIDv7()}, errNoSuchRecords},
		{q, SQLInto{Mode: "put"}, errSQL},
	} {
		if _, err := ask(x.sql, &x.into); !errors.Is(err, x.kind) {
			t.Errorf("%s into %+v: %v", x.sql, x.into, err)
		}
	}
	// A source that changes meanwhile.
	testHook = func(p string) {
		if p == hookSQLStaged {
			testHook = nil
			df259Put(t, s, from["a"].Records, `{"op":"delete","key":[1]}`)
		}
	}
	if _, err := ask(q, &SQLInto{Key: []string{"k"}, Current: true}); !errors.Is(err, errTransactionCond) {
		t.Errorf("a source that changed: %v", err)
	}
	testHook = nil
	ctx, cancel := context.WithCancel(t.Context())
	testHook = func(p string) {
		if p == hookSQLStaged {
			cancel()
		}
	}
	_, err = df259Ask(ctx, s, &SQLRequest{SQL: q, From: from, Into: &SQLInto{Key: []string{"k"}}})
	testHook = nil
	if !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	if now, err := s.RecordsRootAt(made.Records, 0); err != nil || now.commit != head.commit || !slices.Equal(list(), after) {
		t.Errorf("something is left of what failed: %v, %d collections, were %d", err, len(list()), len(after))
	}
}

func b2i64(b bool) int64 { return int64(b2i(b)) }

// A crash leaves the collection that was there, or the whole answer, and a stage that can be dropped.
func TestDF259IntoCrash(t *testing.T) {
	g := df259Read(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	from := df259Load(t, s, &g)
	const q = "select k, count(*) n from a where k is not null group by k"
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q + " having count(*) < 5", From: from, Into: &SQLInto{Key: []string{"k"}}})
	mustOK(t, err)
	id, was := a.end.Into.Records, a.end.Rows
	copies := map[string]string{}
	testHook = func(p string) {
		if slices.Contains([]string{hookSQLStaged, hookVectorPart, hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced}, p) && copies[p] == "" {
			to := t.TempDir()
			mustOK(t, os.CopyFS(to, os.DirFS(dir)))
			copies[p] = to
		}
	}
	a, err = df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from, Into: &SQLInto{Records: id}})
	testHook = nil
	mustOK(t, err)
	mustOK(t, s.Close())
	if len(copies) != 6 {
		t.Fatalf("cut at %v", slices.Sorted(maps.Keys(copies)))
	}
	for p, d := range copies {
		s, err := OpenStore(d)
		mustOK(t, err)
		r, err := s.RecordsRootAt(id, 0)
		mustOK(t, err)
		want := was
		if p == hookRootTxnDecided || p == hookRootTxnInstalled || p == hookRootTxnSynced {
			want = a.end.Rows
		}
		if r.Rows != want {
			t.Errorf("%s: %d rows, want %d", p, r.Rows, want)
		}
		l, err := s.VectorLoads(id)
		mustOK(t, err)
		for _, x := range l {
			mustOK(t, s.VectorLoadDrop(x.Stage))
		}
		if all, err := s.Records(); err != nil || len(all) != len(g.Tables)+1 {
			t.Errorf("%s: %d collections, %v", p, len(all), err)
		}
		mustOK(t, s.Close())
	}
}

// Over HTTP an answer is lines; one that fails after its head says so, one that is cut off has no end, and an owner sees its own sources only.
func TestDF259Serve(t *testing.T) {
	s := newTestStore(t)
	c := df145Serve(t, s)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	ask := func(c syncClientConfig, req *SQLRequest) (*df259Answer, error) {
		req.Version = sqlVersion
		a := &df259Answer{}
		var err error
		a.end, err = sqlRemote(t.Context(), c, req, func(h *SQLHead) error { a.head = h; return nil }, func(b []byte) error {
			r, err := df259Row(b)
			a.rows = append(a.rows, r)
			return err
		})
		return a, err
	}
	for _, q := range g.Queries[:20] {
		a, err := ask(c, &SQLRequest{SQL: q.SQL, From: from})
		if err != nil || !df259Same(a, q.Rows, q.Ordered) || a.end.Rows != int64(len(a.rows)) {
			t.Fatalf("%s: %v, %v", q.SQL, a.rows, err)
		}
	}
	for _, x := range []struct{ sql, code string }{{"select nope from a", "InvalidQuery"}, {"select id from a full join c using (id)", "NotOffered"}, {"select 1 / (k - k) from a", "NoValue"}} {
		if a, err := ask(c, &SQLRequest{SQL: x.sql, From: from}); err == nil || !strings.Contains(err.Error(), x.code) && !strings.Contains(err.Error(), "line 1") || a.end != nil {
			t.Errorf("%s: %v", x.sql, err)
		}
	}
	// An answer that stops anywhere before its end is none.
	var whole []byte
	cutAt := 0
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(whole[:cutAt]) }))
	defer h.Close()
	whole = []byte(`{"head":{"cut":"","query":"","from":[],"columns":[{"name":"a","type":"int64"}]}}` + "\n[1]\n[22]\n" + `{"end":{"rows":2}}` + "\n")
	for cutAt = range len(whole) + 1 {
		if end, err := sqlRemote(t.Context(), syncClientConfig{Endpoint: h.URL, Creds: c.Creds, Region: c.Region}, &SQLRequest{}, func(*SQLHead) error { return nil }, func([]byte) error { return nil }); (err == nil) != (cutAt == len(whole)) || err == nil && end.Rows != 2 {
			t.Errorf("cut off at %d: %v", cutAt, err)
		}
	}
	// Owners.
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(c, "team"), df231At(c, "rival")
	if _, err := ask(team, &SQLRequest{SQL: "select id from a", From: from}); err == nil {
		t.Error("an owner reads a collection that is not its own")
	}
	a, err := ask(c, &SQLRequest{SQL: "select id from a for system_version as of 1", From: from})
	if err != nil || len(a.rows) != 0 {
		t.Fatalf("generation 1: %v, %v", a.rows, err)
	}
	var root struct{ ID string }
	_, err = df239Call(team, http.MethodPost, zeros3RecordsPrefix+"typed/create", url.Values{}, []byte(`{"fields":[{"name":"id","type":"int64"}],"key":["id"]}`), &root)
	mustOK(t, err)
	df259Put(t, s, root.ID, `{"op":"insert","row":{"id":7}}`)
	own := map[string]SQLFrom{"mine": {Records: root.ID}}
	if a, err := ask(team, &SQLRequest{SQL: "select * from mine", From: own}); err != nil || a.text() != "7" {
		t.Errorf("its own: %v, %v", a.rows, err)
	}
	if _, err := ask(rival, &SQLRequest{SQL: "select * from mine", From: own}); err == nil {
		t.Error("another owner reads it")
	}
	if _, err := ask(rival, &SQLRequest{SQL: `select * from "` + root.ID + `"`}); err == nil {
		t.Error("another owner reads it by its ID")
	}
	a, err = ask(team, &SQLRequest{SQL: "select id + 1 id from mine", From: own, Into: &SQLInto{Key: []string{"id"}}})
	mustOK(t, err)
	kept := map[string]SQLFrom{"kept": {Records: a.end.Into.Records}}
	if a, err := ask(team, &SQLRequest{SQL: "select * from kept", From: kept}); err != nil || a.text() != "8" {
		t.Errorf("its own answer: %v, %v", a.rows, err)
	}
	if _, err := ask(rival, &SQLRequest{SQL: "select * from kept", From: kept}); err == nil {
		t.Error("another owner reads an answer")
	}
	if _, err := ask(rival, &SQLRequest{SQL: "select 1 id", Into: &SQLInto{Records: root.ID}}); err == nil {
		t.Error("another owner replaces a collection")
	}
}

// The command, on a store and on a server: names, formats, parameters, kept answers, and what it refuses.
func TestDF259Command(t *testing.T) {
	g := df259Read(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	from := df259Load(t, s, &g)
	js := df259New(t, s, `{"fields":[{"name":"id","type":"int64"}],"key":["id"]}`)
	raw, err := s.RecordsCreate("")
	mustOK(t, err)
	_, err = s.RecordsCommit(raw.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte(`{"n":1,"s":"x, \"y\""}`)}, {Op: "put", Key: "b", Value: []byte(`{"n":null,"s":""}`)}, {Op: "put", Key: "c", Value: []byte(`{"n":3}`)}}})
	mustOK(t, err)
	mustOK(t, s.Close())
	fields, query := t.TempDir()+"/f.json", t.TempDir()+"/q.sql"
	mustOK(t, os.WriteFile(fields, []byte(`[{"name":"key","type":"text","key":1},{"name":"n","type":"int64"},{"name":"s","type":"text"}]`), 0o600))
	mustOK(t, os.WriteFile(query, []byte("select count(*) n from a"), 0o600))
	run := func(at ...string) func(args ...string) (string, string, error) {
		return func(args ...string) (string, string, error) {
			var out, errs bytes.Buffer
			err := sqlCommand(append(slices.Clone(at), args...), strings.NewReader("select 'stdin' x"), &out, &errs)
			return out.String(), errs.String(), err
		}
	}
	check := func(run func(args ...string) (string, string, error)) {
		t.Helper()
		a, j := "a="+from["a"].Records, "j="+raw.ID
		var kept struct{ Records string }
		for _, x := range []struct {
			args []string
			want string
		}{
			{[]string{"-from", a, "select id, s from a where id in ($1, $2) order by id", "-param", "1", "-param", "2"}, fmt.Sprintf("{\"id\":1,\"s\":%s}\n{\"id\":2,\"s\":%s}\n", df259Cell(&g, 1, 4), df259Cell(&g, 2, 4))},
			{[]string{"-from", a, "-file", query}, "{\"n\":60}\n"},
			{[]string{"-file", "-"}, "{\"x\":\"stdin\"}\n"},
			{[]string{"-from", a + "@1", "-file", query}, "{\"n\":0}\n"},
			{[]string{"-from", j, "-fields", "j=" + fields, "select * from j order by key", "-format", "csv"}, "key,n,s\na,1,\"x, \"\"y\"\"\"\nb,,\"\"\nc,3,\n"},
			{[]string{"select 1 a, 'b' b where false", "-format", "csv"}, "a,b\n"},
			{[]string{"select 1 a, null b, date '2020-02-03' c", "-format", "arrays"}, "[1,null,\"2020-02-03\"]\n"},
			{[]string{`select count(*) c from "` + js + `"`}, "{\"c\":0}\n"},
			{[]string{"-explain", "select 1 where 1 = 2"}, "project column1#0 = 1\n  filter where (1 = 2)\n    one\n"},
		} {
			if got, errs, err := run(x.args...); err != nil || got != x.want {
				t.Errorf("%q: %q, want %q (%v %s)", x.args, got, x.want, err, errs)
			}
		}
		_, errs, err := run("-v", "-from", a, "-file", query)
		mustOK(t, err)
		var head struct{ Cut string }
		line, _, _ := strings.Cut(errs, "\n")
		mustOK(t, json.Unmarshal([]byte(line), &head))
		if _, _, err := run("-from", a, "-file", query, "-cut", head.Cut); err != nil || len(head.Cut) != 64 {
			t.Errorf("the same cut %q: %v", head.Cut, err)
		}
		out, _, err := run("-from", a, "-into", "new", "-key", "k", "select k, count(*) n from a where k is not null group by k")
		mustOK(t, err)
		mustOK(t, json.Unmarshal([]byte(out), &kept))
		if out, _, err := run("-from", "x="+kept.Records, "select sum(n) n from x"); err != nil || !strings.HasPrefix(out, "{\"n\":") {
			t.Errorf("what was kept: %s, %v", out, err)
		}
		for _, args := range [][]string{{}, {"a", "b"}, {"select 1", "-format", "xml"}, {"select 1", "-nope"}} {
			if _, errs, err := run(args...); !errors.Is(err, flag.ErrHelp) || !strings.Contains(errs, "usage: zeros3 sql") {
				t.Errorf("%q: %v", args, err)
			}
		}
		for _, args := range [][]string{{"select x"}, {"-from", "a", "select 1"}, {"-from", "a=b", "select 1"}, {"-from", a + "@x", "select 1"}, {"select 1", "-fields", "q=" + fields}, {"-from", a, "-cut", strings.Repeat("0", 64), "-file", query}, {"-file", "/nowhere/q"}} {
			if out, _, err := run(args...); err == nil || errors.Is(err, flag.ErrHelp) || out != "" {
				t.Errorf("%q: %q, %v", args, out, err)
			}
		}
	}
	check(run("-store", dir))
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	c := df145Serve(t, s)
	check(run("-endpoint", c.Endpoint, "-access-key", c.Creds.AccessKeyID, "-secret-key", c.Creds.SecretAccessKey))
}

func df259Cell(g *df259Golden, row, col int) string {
	b, _ := json.Marshal(g.Tables["a"].Rows[row][col])
	return string(b)
}

// Whatever the text, the parser ends, and what it accepts binds or is refused with a place in the text.
func FuzzDF259Parse(f *testing.F) {
	g := df259Read(f)
	for _, q := range g.Queries {
		f.Add(q.SQL)
	}
	cols := map[string]*sqlSource{}
	for name, x := range g.Tables {
		src := &sqlSource{name: name, rows: int64(len(x.Rows))}
		for _, c := range x.Fields {
			var typ TypedType
			if err := typ.UnmarshalText([]byte(c.Type)); err != nil {
				f.Fatal(err)
			}
			src.fields = append(src.fields, sqlField{name: c.Name, typ: typ, null: c.Nullable})
		}
		cols[name] = src
	}
	f.Fuzz(func(t *testing.T, text string) {
		q, p, err := sqlParse(text, []json.RawMessage{})
		if err != nil {
			if !errors.Is(err, errSQL) && !errors.Is(err, errSQLOffers) {
				t.Fatal(err)
			}
			return
		}
		b := &sqlBinder{text: text, srcs: map[*sqlFrom]*sqlSource{}}
		for _, f := range p.names {
			if src := cols[strings.ToLower(f.name.text)]; src != nil {
				b.srcs[f] = src
			}
		}
		r, names, err := b.query(q, nil, nil)
		if err != nil {
			var at *sqlError
			if !errors.As(err, &at) || at.at < 0 || at.at > len(text) {
				t.Fatalf("%q: %v", text, err)
			}
			return
		}
		pl := &sqlPlanner{b: b, order: sqlGreedy}
		for _, x := range append(slices.Clone(b.before), r) {
			y := pl.plan(x)
			if !slices.Equal(y.out, x.out) || b.free(y) {
				t.Fatalf("%q: the plan has columns %v, want %v", text, y.out, x.out)
			}
		}
		if len(names) != len(r.out) {
			t.Fatalf("%q: %d names, %d columns", text, len(names), len(r.out))
		}
	})
}
