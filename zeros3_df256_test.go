package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- expressions against a reference that has one row at a time and numbers without bounds ----------------------------

var errDF256 = errors.New("no value")

type df256Col struct {
	name string
	typ  TypedType
	gen  func(r *rand.Rand) any // *big.Rat, float64, string, bool
}

func df256T(s string) (t TypedType) {
	if err := t.UnmarshalText([]byte(s)); err != nil {
		panic(err)
	}
	return t
}

func df256Int(l ...int64) func(r *rand.Rand) any {
	return func(r *rand.Rand) any {
		if r.IntN(3) == 0 {
			return new(big.Rat).SetInt64(l[r.IntN(len(l))])
		}
		return new(big.Rat).SetInt64(int64(r.IntN(21)) - 10)
	}
}

var df256Cols = []df256Col{
	{"a", df256T("int32"), df256Int(math.MaxInt32, math.MinInt32)}, {"b", df256T("int64"), df256Int(math.MaxInt64, math.MinInt64, 1<<53+1)},
	{"u", df256T("uint64"), func(r *rand.Rand) any {
		return new(big.Rat).SetInt(new(big.Int).SetUint64([]uint64{uint64(r.IntN(9)), 1 << 63, math.MaxUint64}[r.IntN(3)]))
	}},
	{"d", df256T("decimal(9,2)"), func(r *rand.Rand) any { return big.NewRat(int64(r.IntN(2000))-1000, 100) }},
	{"e", df256T("decimal(38,3)"), func(r *rand.Rand) any {
		if r.IntN(4) == 0 {
			x, _ := new(big.Rat).SetString("99999999999999999999999999999999999.999")
			return x
		}
		return big.NewRat(int64(r.IntN(20000))-10000, 1000)
	}},
	{"f", df256T("float64"), func(r *rand.Rand) any {
		return []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, math.Copysign(0, -1), 1 << 53, 0.1, float64(r.IntN(50)) / 4}[r.IntN(8)]
	}},
	{"s", df256T("text"), func(r *rand.Rand) any { return []string{"", "ab", "abc", "b", "é", "a\x00b"}[r.IntN(6)] }},
	{"p", df256T("bool"), func(r *rand.Rand) any { return r.IntN(2) == 0 }},
	{"q", df256T("bool"), func(r *rand.Rand) any { return r.IntN(2) == 0 }},
}

type df256Fn func(row []any) (any, error) // nil: null

func df256Value(t TypedType, v any) TypedValue {
	switch x := v.(type) {
	case nil:
		return TypedValue{State: TypedNull}
	case float64:
		return TypedFloat(x)
	case string:
		return TypedBytes(x)
	case bool:
		return TypedBoolean(x)
	case *big.Rat:
		_, s := relDigits(t)
		n := new(big.Rat).Mul(x, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s)), nil)))
		if !n.IsInt() {
			panic("scale")
		}
		y := TypedValue{State: TypedPresent}
		y.Num.hi, y.Num.lo = new(big.Int).Rsh(n.Num(), 64).Int64(), new(big.Int).And(n.Num(), new(big.Int).SetUint64(math.MaxUint64)).Uint64()
		return y
	}
	panic("value")
}

// df256Compare orders two numbers of any kind, texts or truths.
func df256Compare(a, b any) int {
	x, xf := a.(float64)
	y, yf := b.(float64)
	switch {
	case xf && yf:
		return df247Cmp(x, y)
	case yf:
		return -df256Compare(b, a)
	case !xf:
		return df247Cmp(a, b)
	case x != x || math.IsInf(x, 1):
		return 1
	case math.IsInf(x, -1):
		return -1
	}
	return new(big.Rat).SetFloat64(x).Cmp(b.(*big.Rat))
}

func df256Float(v any) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	f, _ := v.(*big.Rat).Float64()
	return f
}

// df256Fits reports that a number is a value of an integer or decimal type.
func df256Fits(t string, x *big.Rat) bool {
	lim := func(lo, hi string) bool {
		a, _ := new(big.Rat).SetString(lo)
		b, _ := new(big.Rat).SetString(hi)
		return x.Cmp(a) >= 0 && x.Cmp(b) <= 0
	}
	switch t {
	case "int32":
		return lim("-2147483648", "2147483647")
	case "int64":
		return lim("-9223372036854775808", "9223372036854775807")
	case "uint64":
		return lim("0", "18446744073709551615")
	case "decimal(9,2)":
		return lim("-9999999.99", "9999999.99")
	}
	return lim("-99999999999999999999999999999999999999", "99999999999999999999999999999999999999") // 38 digits, without its scale
}

// df256Num makes an expression of numbers, its type and its meaning.
func df256Num(r *rand.Rand, depth int) (RelExpr, TypedType, df256Fn) {
	field := func(k int) (RelExpr, TypedType, df256Fn) {
		return RelName(df256Cols[k].name), df256Cols[k].typ, func(row []any) (any, error) { return row[k], nil }
	}
	if depth == 0 || r.IntN(4) == 0 {
		return field(r.IntN(6))
	}
	two := func(f func(x, y any) (any, error), a, b df256Fn) df256Fn {
		return func(row []any) (any, error) {
			x, err := a(row)
			if err != nil {
				return nil, err
			}
			y, err := b(row)
			if err != nil || x == nil || y == nil {
				return nil, err
			}
			return f(x, y)
		}
	}
	fit := func(t TypedType, x *big.Rat) (any, error) {
		y := x
		if t.Kind == TypedDecimal {
			y = new(big.Rat).Mul(x, tqRatPow(int(t.Scale)))
		}
		if !df256Fits(t.String(), y) && !(t.String() == "decimal(9,2)" && df256Fits(t.String(), x)) {
			return nil, errDF256
		}
		return x, nil
	}
	switch k := r.IntN(8); k {
	case 0, 1, 2: // add, sub, mul
		a, ta, fa := df256Num(r, depth-1)
		b, tb, fb := df256Num(r, depth-1)
		op := []string{"add", "sub", "mul"}[k]
		n := &relNode{typ: ta}
		t, _, ok := relArith(op, n, &relNode{typ: tb})
		if !ok {
			return field(1)
		}
		return RelOf(op, a, b), t, two(func(x, y any) (any, error) {
			if t.relFloat() {
				u, v := df256Float(x), df256Float(y)
				return []float64{u + v, u - v, u * v}[k], nil
			}
			u, v, z := x.(*big.Rat), y.(*big.Rat), new(big.Rat)
			return fit(t, []func(a, b *big.Rat) *big.Rat{z.Add, z.Sub, z.Mul}[k](u, v))
		}, fa, fb)
	case 3, 4: // div, mod of integers
		a, _, fa := field(r.IntN(2))
		b, _, fb := field(r.IntN(2))
		op := []string{"div", "mod"}[k-3]
		return RelOf(op, a, b), df256T("int64"), two(func(x, y any) (any, error) {
			u, v := x.(*big.Rat).Num(), y.(*big.Rat).Num()
			if v.Sign() == 0 {
				return nil, errDF256
			}
			q, m := new(big.Int).QuoRem(u, v, new(big.Int))
			if k == 4 {
				return new(big.Rat).SetInt(m), nil
			}
			return fit(df256T("int64"), new(big.Rat).SetInt(q))
		}, fa, fb)
	case 5: // if
		c, fc := df256Truth(r, depth-1)
		a, t, fa := df256Num(r, depth-1)
		return RelOf("if", c, a, RelLit("null")), t, func(row []any) (any, error) {
			if x, err := fc(row); err != nil || x != true {
				return nil, err
			}
			return fa(row)
		}
	case 6: // coalesce with a literal
		a, t, fa := field(r.IntN(2))
		return RelOf("coalesce", a, RelLit("7")), t, func(row []any) (any, error) {
			if x, err := fa(row); x != nil || err != nil {
				return x, err
			}
			return big.NewRat(7, 1), nil
		}
	}
	a, ta, fa := df256Num(r, depth-1)
	to := []string{"int32", "int64", "uint64", "decimal(9,2)", "float64"}[r.IntN(5)]
	op := []string{"cast", "try_cast"}[r.IntN(2)]
	t := df256T(to)
	e := RelCast(a, t)
	e.Op = op
	return e, t, func(row []any) (any, error) {
		x, err := fa(row)
		if x == nil || err != nil {
			return nil, err
		}
		if ta == t {
			return x, nil
		}
		if to == "float64" {
			return df256Float(x), nil
		}
		f, isFloat := x.(float64)
		bad := isFloat && (f != f || math.IsInf(f, 0))
		var y *big.Rat
		if !bad {
			if isFloat {
				x = new(big.Rat).SetFloat64(f)
			}
			scale := int64(1)
			if to == "decimal(9,2)" {
				scale = 100
			}
			z := new(big.Rat).Mul(x.(*big.Rat), big.NewRat(scale, 1))
			floor := new(big.Int).Div(z.Num(), z.Denom())
			rest := new(big.Rat).Sub(z, new(big.Rat).SetInt(floor))
			c := rest.Cmp(big.NewRat(1, 2))
			if up := c > 0 || c == 0 && (isFloat && scale == 1 && floor.Bit(0) == 1 || !(isFloat && scale == 1) && z.Sign() > 0); up {
				floor.Add(floor, big.NewInt(1))
			}
			y = new(big.Rat).SetFrac(floor, big.NewInt(scale))
			bad = !df256Fits(to, y)
		}
		if bad {
			if op == "cast" {
				return nil, errDF256
			}
			return nil, nil
		}
		return y, nil
	}
}

func tqRatPow(s int) *big.Rat {
	return new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s)), nil))
}

func df256Truth(r *rand.Rand, depth int) (RelExpr, df256Fn) {
	if depth > 0 && r.IntN(2) == 0 {
		op := []string{"and", "or", "not"}[r.IntN(3)]
		n := 1
		if op != "not" {
			n += r.IntN(3)
		}
		var l []RelExpr
		var fs []df256Fn
		for range n {
			e, f := df256Truth(r, depth-1)
			l, fs = append(l, e), append(fs, f)
		}
		return RelOf(op, l...), func(row []any) (any, error) {
			if op == "not" {
				x, err := fs[0](row)
				if x == nil || err != nil {
					return nil, err
				}
				return !x.(bool), nil
			}
			var out any = op == "and"
			for _, f := range fs {
				x, err := f(row)
				if err != nil {
					return nil, err
				}
				if x == nil {
					out = nil
				} else if x == (op == "or") {
					return x, nil
				}
			}
			return out, nil
		}
	}
	switch r.IntN(8) {
	case 0:
		k := 7 + r.IntN(2)
		return RelName(df256Cols[k].name), func(row []any) (any, error) { return row[k], nil }
	case 1:
		k := r.IntN(len(df256Cols))
		op := []string{"is_null", "is_present"}[r.IntN(2)]
		return RelOf(op, RelName(df256Cols[k].name)), func(row []any) (any, error) { return (row[k] == nil) == (op == "is_null"), nil }
	case 2:
		op, w := []string{"prefix", "suffix", "contains"}[r.IntN(3)], []string{"", "a", "b", "é"}[r.IntN(4)]
		return RelOf(op, RelName("s"), relText(w)), func(row []any) (any, error) {
			if row[6] == nil {
				return nil, nil
			}
			return map[string]func(a, b string) bool{"prefix": strings.HasPrefix, "suffix": strings.HasSuffix, "contains": strings.Contains}[op](row[6].(string), w), nil
		}
	case 3:
		k := r.IntN(7)
		e := RelOf("in", RelName(df256Cols[k].name))
		var vals []any
		for range 1 + r.IntN(4) {
			if r.IntN(6) == 0 {
				vals, e.Args = append(vals, nil), append(e.Args, RelLit("null"))
				continue
			}
			v := df256Cols[k].gen(r)
			x := df256Value(df256Cols[k].typ, v)
			vals, e.Args = append(vals, v), append(e.Args, RelExpr{Value: df256Cols[k].typ.appendJSON(nil, &x)})
		}
		return e, func(row []any) (any, error) {
			if row[k] == nil {
				return nil, nil
			}
			var out any = false
			for _, v := range vals {
				if v == nil {
					out = nil
				} else if df256Compare(row[k], v) == 0 {
					return true, nil
				}
			}
			return out, nil
		}
	}
	op := []string{"eq", "ne", "lt", "le", "gt", "ge"}[r.IntN(6)]
	var a, b RelExpr
	var fa, fb df256Fn
	if r.IntN(4) == 0 {
		a, b = RelName("s"), relText("ab")
		fa, fb = func(row []any) (any, error) { return row[6], nil }, func(row []any) (any, error) { return "ab", nil }
	} else {
		a, _, fa = df256Num(r, depth)
		b, _, fb = df256Num(r, depth)
		if r.IntN(2) == 0 {
			v := r.IntN(12) - 4
			b, fb = RelLit(fmt.Sprint(v)), func([]any) (any, error) { return new(big.Rat).SetInt64(int64(v)), nil }
		}
	}
	return RelOf(op, a, b), func(row []any) (any, error) {
		x, err := fa(row)
		if err != nil {
			return nil, err
		}
		y, err := fb(row)
		if x == nil || y == nil || err != nil {
			return nil, err
		}
		return tqHolds(op, df256Compare(x, y)), nil
	}
}

// A filter and a projection over rows of every type give what the reference gives row by row, in every size of batch: the rows
// before the first one that has no value, and then the error, which names that row.
func TestDF256Expressions(t *testing.T) {
	r := rand.New(rand.NewPCG(256, 1))
	var fields []RelField
	for _, c := range df256Cols {
		fields = append(fields, RelField{Name: c.name, Type: c.typ})
	}
	failed, selected := 0, 0
	for round := range 1500 {
		n := r.IntN(60)
		rows, vals := make([][]any, n), make([][]TypedValue, n)
		nulls := r.IntN(4)
		for i := range rows {
			for _, c := range df256Cols {
				var v any
				if nulls == 0 || r.IntN(2+2*nulls) > 0 {
					v = c.gen(r)
				}
				x := df256Value(c.typ, v)
				if v == nil && r.IntN(2) == 0 {
					x.State = TypedMissing
				}
				rows[i], vals[i] = append(rows[i], v), append(vals[i], x)
			}
		}
		// A condition stops at the first conjunct that is not true, be it unknown.
		where := RelExpr{Op: "and"}
		var conj []df256Fn
		for range 1 + r.IntN(3) {
			e, f := df256Truth(r, 3)
			for e.Op == "and" {
				e, f = df256Truth(r, 3)
			}
			where.Args, conj = append(where.Args, e), append(conj, f)
		}
		keep := func(row []any) (x any, err error) {
			for _, f := range conj {
				if x, err = f(row); err != nil || x != true {
					return nil, err
				}
			}
			return true, nil
		}
		out, typ, num := df256Num(r, 3)
		truth, tf := df256Truth(r, 2)
		var want []string
		bad := -1
		line := func(f RelField, v TypedValue) string {
			if v.State != TypedPresent {
				return "null"
			}
			return string(f.Type.appendJSON(nil, &v))
		}
		for i, row := range rows {
			k, err := keep(row)
			if err == nil && k == true {
				var x, y any
				if x, err = num(row); err == nil {
					y, err = tf(row)
				}
				if err == nil {
					want = append(want, fmt.Sprint(i, line(RelField{Type: typ}, df256Value(typ, x)), line(RelField{Type: relBool}, df256Value(relBool, y))))
				}
			}
			if err != nil {
				bad = i
				break
			}
		}
		for _, size := range []int{1, 2, 7, 64} {
			op, err := RelWhere(RelRows(fields, vals, size), where)
			if err == nil {
				op, err = RelProject(op, []RelOut{{Name: "x", Expr: out}, {Name: "y", Expr: truth}})
			}
			if err != nil {
				t.Fatalf("round %d: %v\n%s", round, err, must2(json.Marshal(where)))
			}
			if op.Fields()[0].Type != typ {
				t.Fatalf("type %s, want %s", op.Fields()[0].Type, typ)
			}
			var got []string
			for {
				b, err := op.Next(context.Background())
				if err != nil {
					if bad < 0 || !errors.Is(err, errRelValue) || !strings.Contains(err.Error(), fmt.Sprintf("row %d:", bad)) {
						t.Fatalf("round %d, size %d: %v; first bad row %d\n%s\n%s", round, size, err, bad, must2(json.Marshal(where)), must2(json.Marshal(out)))
					}
					failed++
					break
				}
				if b == nil {
					if bad >= 0 {
						t.Fatalf("round %d, size %d: no error, but row %d has none\n%s\n%s", round, size, bad, must2(json.Marshal(where)), must2(json.Marshal(out)))
					}
					break
				}
				for _, p := range b.Places() {
					got = append(got, fmt.Sprint(b.Row(p).Pos, line(op.Fields()[0], b.Cols[0].Value(typ, p)), line(op.Fields()[1], b.Cols[1].Value(relBool, p))))
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("round %d, size %d:\n%v\nwant\n%v\n%s\n%s", round, size, got, want, must2(json.Marshal(where)), must2(json.Marshal(out)))
			}
			selected += len(got)
		}
	}
	if failed < 300 || selected < 10000 {
		t.Fatalf("%d failures and %d rows say little", failed, selected)
	}
}

func TestDF256ExpressionRules(t *testing.T) {
	fields := []RelField{{Name: "i", Type: df256T("int64")}, {Name: "d", Type: df256T("decimal(18,2)")}, {Name: "w", Type: df256T("decimal(30,10)")}, {Name: "f", Type: df256T("float64")}, {Name: "s", Type: df256T("text")},
		{Name: "b", Type: df256T("binary")}, {Name: "t", Type: df256T("timestamp")}, {Name: "v", Type: df256T("vector(float32,2)")}, {Name: "p", Type: df256T("bool")}, {Name: "two", Type: df256T("bool")}, {Name: "two", Type: df256T("bool")}}
	day := must2(time.Parse(time.RFC3339, "2024-02-29T12:00:00Z"))
	row := []TypedValue{TypedInt(7), TypedInt(-150), TypedInt(0), TypedFloat(2.5), TypedBytes(" 2024-03-01 "), TypedBytes("\xff"), TypedTime(day), {State: TypedNull}, TypedBoolean(true), {}, {}}
	get := func(text string) (string, error) {
		var e RelExpr
		if err := json.Unmarshal([]byte(text), &e); err != nil {
			return "", err
		}
		op, err := RelProject(RelRows(fields, [][]TypedValue{row}, 1), []RelOut{{Expr: e}})
		if err != nil {
			return "", err
		}
		b, err := op.Next(context.Background())
		if err != nil {
			return "", err
		}
		f := op.Fields()[0]
		v := b.Cols[0].Value(f.Type, 0)
		return f.Type.String() + " " + string(f.Type.appendJSON(nil, &v)), nil
	}
	for text, want := range map[string]string{
		`{"value":1}`: "int64 1", `{"value":18446744073709551615}`: "uint64 18446744073709551615", `{"value":1.50}`: `decimal(3,2) "1.50"`, `{"value":0.05}`: `decimal(2,2) "0.05"`, `{"value":1e3}`: "float64 1000.0",
		`{"value":"x"}`: `text "x"`, `{"value":null}`: "text null", `{"value":"1.5","type":"decimal(5,1)"}`: `decimal(5,1) "1.5"`, `{"value":123456789012345678901234567890}`: `decimal(38,0) "123456789012345678901234567890"`,
		`{"op":"add","args":[{"field":"d"},{"value":0.005}]}`:                                                               `decimal(20,3) "-1.495"`,
		`{"op":"mul","args":[{"field":"d"},{"field":"d"}]}`:                                                                 `decimal(36,4) "2.2500"`,
		`{"op":"cast","args":[{"field":"d"}],"to":"int64"}`:                                                                 "int64 -2",
		`{"op":"cast","args":[{"field":"f"}],"to":"int64"}`:                                                                 "int64 2",
		`{"op":"cast","args":[{"field":"d"}],"to":"decimal(4,1)"}`:                                                          `decimal(4,1) "-1.5"`,
		`{"op":"cast","args":[{"field":"d"}],"to":"text"}`:                                                                  `text "-1.50"`,
		`{"op":"cast","args":[{"field":"s"}],"to":"timestamp"}`:                                                             `timestamp "2024-03-01T00:00:00Z"`,
		`{"op":"cast","args":[{"field":"t"}],"to":"text"}`:                                                                  `text "2024-02-29T12:00:00Z"`,
		`{"op":"try_cast","args":[{"field":"b"}],"to":"text"}`:                                                              "text null",
		`{"op":"sub","args":[{"field":"t"},{"value":"2024-02-29"}]}`:                                                        "int64 43200000000",
		`{"op":"add","args":[{"field":"t"},{"value":1000000}]}`:                                                             `timestamp "2024-02-29T12:00:01Z"`,
		`{"op":"lt","args":[{"field":"t"},{"value":"2024-02-29 12:00:00.000001"}]}`:                                         "bool true",
		`{"op":"eq","args":[{"field":"i"},{"value":7.0}]}`:                                                                  "bool true",
		`{"op":"gt","args":[{"field":"i"},{"value":6.9}]}`:                                                                  "bool true",
		`{"op":"in","args":[{"field":"i"},{"value":7.5},{"value":8}]}`:                                                      "bool false",
		`{"op":"in","args":[{"field":"d"},{"value":-1.5}]}`:                                                                 "bool true",
		`{"op":"bytes","args":[{"field":"s"}]}`:                                                                             "int64 12",
		`{"op":"is_null","args":[{"field":"v"}]}`:                                                                           "bool true",
		`{"op":"neg","args":[{"field":"w"}]}`:                                                                               `decimal(30,10) "0.0000000000"`,
		`{"op":"if","args":[{"field":"p"},{"value":1},{"field":"d"}]}`:                                                      `decimal(18,2) "1.00"`,
		`{"op":"coalesce","args":[{"value":null},{"field":"i"},{"field":"f"}]}`:                                             "float64 7.0",
		`{"op":"or","args":[{"field":"p"},{"op":"eq","args":[{"op":"div","args":[{"value":1},{"value":0}]},{"value":1}]}]}`: "bool true",
	} {
		if got, err := get(text); got != want || err != nil {
			t.Errorf("%s: %s %v, want %s", text, got, err, want)
		}
	}
	for text, want := range map[string]error{
		`{"op":"add","args":[{"field":"i"},{"field":"s"}]}`: errRel, `{"op":"eq","args":[{"field":"i"},{"value":"x"}]}`: errRel, `{"op":"eq","args":[{"field":"v"},{"field":"v"}]}`: errRel, `{"field":"x"}`: errRel, `{"field":"two"}`: errRel,
		`{"op":"and","args":[{"field":"i"}]}`: errRel, `{"op":"what","args":[{"field":"i"}]}`: errRel, `{"op":"eq","args":[{"field":"i"}]}`: errRel, `{"op":"div","args":[{"field":"d"},{"value":2}]}`: errRel,
		`{"op":"mul","args":[{"field":"w"},{"op":"mul","args":[{"field":"w"},{"op":"mul","args":[{"field":"w"},{"field":"w"}]}]}]}`: errRel, `{"field":"i","value":1}`: errRel, `{"value":1,"type":"vector(float32,2)"}`: errRel,
		`{"op":"cast","args":[{"field":"p"}],"to":"float64"}`: errRel, `{"op":"cast","args":[{"field":"i"}]}`: errRel, `{"op":"not","args":[{"field":"p"}],"to":"int64"}`: errRel, `{"op":"if","args":[{"field":"p"},{"field":"i"},{"field":"s"}]}`: errRel,
		`{"op":"in","args":[{"field":"i"},{"field":"i"}]}`: errRel, `{"value":[1]}`: errRel, `{}`: errRel, `{"field":"i","what":1}`: errRecords,
		`{"op":"cast","args":[{"field":"b"}],"to":"text"}`: errRelValue, `{"op":"cast","args":[{"field":"s"}],"to":"int64"}`: errRelValue, `{"op":"add","args":[{"field":"t"},{"value":9223372036854775807}]}`: errRelValue,
		`{"op":"div","args":[{"field":"i"},{"value":0}]}`: errRelValue, `{"op":"mul","args":[{"value":-1},{"value":-9223372036854775808}]}`: errRelValue, `{"op":"mul","args":[{"value":-9223372036854775808},{"value":-1}]}`: errRelValue,
		`{"op":"div","args":[{"value":-9223372036854775808},{"value":-1}]}`: errRelValue, `{"op":"neg","args":[{"value":-9223372036854775808}]}`: errRelValue,
	} {
		if got, err := get(text); !errors.Is(err, want) {
			t.Errorf("%s: %s %v, want %v", text, got, err, want)
		}
	}
	deep := `{"field":"p"}`
	for range relMaxDepth {
		deep = `{"op":"not","args":[` + deep + `]}`
	}
	if _, err := get(deep); !errors.Is(err, errRel) {
		t.Error(err)
	}
}

// ---- Parquet files ----------------------------------------------------------------------------------------

// df256Tree is a tree with files, and its ID.
func df256Tree(t *testing.T, s *Store, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for p, b := range files {
		mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(dir, p), b, 0o644))
	}
	root := must2(s.FileTreeCreate())
	tr := must2(s.FileTreeOpen(root.Tree, 0))
	_, err := tr.SyncDir(dir, "", FileTreeSyncOptions{})
	mustOK(t, err)
	must2(tr.Commit())
	mustOK(t, tr.Close())
	return root.Tree
}

// df256All are the rows of an operator, with their names.
func df256All(t *testing.T, op RelOp, err error) (out []string) {
	t.Helper()
	mustOK(t, err)
	defer op.Close()
	out, err = df256Some(op)
	mustOK(t, err)
	return out
}

func df256Some(op RelOp) (out []string, err error) {
	res := &RelResult{Fields: op.Fields()}
	for {
		b, err := op.Next(context.Background())
		if b == nil || err != nil {
			return out, err
		}
		if b.Rows() == 0 {
			return out, errors.New("an empty batch")
		}
		for _, r := range b.Places() {
			out = append(out, b.Row(r).String()+" "+string(res.AppendRow(nil, b, r)))
		}
	}
}

// df256Flat are the rows of a file by the other decoder (pqDecodeFlat), in the form of df256All, for columns without a unit.
func df256Flat(t *testing.T, b []byte, part int, fields []RelField) (out []string) {
	t.Helper()
	m := df213Meta(t, b)
	f := must2(repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits()))
	row := int64(0)
	for g := range f.RowGroups {
		type col struct {
			c    *pqFlat
			at   int
			leaf relLeaf
		}
		cols := make([]*col, len(fields))
		for i, l := range m.selLeaves() {
			for k, x := range fields {
				if x.Name == l.name {
					el := 0
					for _, e := range m.schema[1:] {
						if kids, _ := tcGet[int64](e, 5); kids > 0 {
							continue
						}
						if el == i {
							cols[k] = &col{c: must2(pqDecodeFlat(bytes.NewReader(b), f, &f.RowGroups[g].Chunks[i])), leaf: relLeafOf(e, &l)}
						}
						el++
					}
				}
			}
		}
		for r := range int(f.RowGroups[g].NumRows) {
			line := fmt.Sprintf("file %d, row %d {", part, row)
			n := 0
			for k, c := range cols {
				if c == nil {
					continue
				}
				if n++; n > 1 {
					line += ","
				}
				v := TypedValue{State: TypedNull}
				if raw := c.c.value(r, &c.at); raw != nil {
					v.State = TypedPresent
					le := binary.LittleEndian
					switch phys := c.leaf.t.phys; {
					case phys == repPQTBoolean:
						v.Num.lo = uint64(raw[0])
					case c.leaf.typ.Kind == TypedDecimal && (phys == repPQTFixedLen || phys == repPQTByteArr):
						if phys == repPQTByteArr {
							raw = raw[4:]
						}
						x := new(big.Int).SetBytes(raw)
						if raw[0]&0x80 != 0 {
							x.Sub(x, new(big.Int).Lsh(big.NewInt(1), uint(8*len(raw))))
						}
						v.Num.hi, v.Num.lo = new(big.Int).Rsh(x, 64).Int64(), new(big.Int).And(x, new(big.Int).SetUint64(math.MaxUint64)).Uint64()
					case phys == repPQTInt32 && c.leaf.t.class == 'u':
						v.Num.lo = uint64(le.Uint32(raw))
					case phys == repPQTInt32:
						v.Num = typedOfInt(int64(int32(le.Uint32(raw))))
					case phys == repPQTInt64 && c.leaf.t.class == 'u':
						v.Num.lo = le.Uint64(raw)
					case phys == repPQTInt64:
						v.Num = typedOfInt(int64(le.Uint64(raw)))
					case phys == repPQTFloat:
						v.F = float64(math.Float32frombits(le.Uint32(raw)))
					case phys == repPQTDouble:
						v.F = math.Float64frombits(le.Uint64(raw))
					case phys == repPQTInt96:
						v.Num = typedOfInt((int64(le.Uint32(raw[8:]))-2440588)*86400e6 + int64(le.Uint64(raw))/1000)
					case phys == repPQTByteArr:
						v.B = raw[4:]
					default:
						v.B = raw
					}
					switch c.leaf.unit {
					case -1:
						v.Num = typedOfInt(v.Int() * 86400e6)
					case 1000:
						v.Num = typedOfInt(v.Int() * 1000)
					case 1e9:
						v.Num = typedOfInt(v.Int() / 1000)
					}
				}
				line += fmt.Sprintf("%q:", fields[k].Name) + string(fields[k].Type.appendJSON(nil, &v))
			}
			out = append(out, line+"}")
			row++
		}
	}
	return out
}

// Files of five writers, with every codec and encoding of section 16ze2's fixtures: a scan gives what the other decoder gives, for any
// size of batch, number of workers, kind of parallel reading, and for rows that a condition leaves here and there.
func TestDF256Files(t *testing.T) {
	files, _ := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	id := df256Tree(t, s, files)
	r := rand.New(rand.NewPCG(256, 2))
	defer func(n int64) { relGroupRows = n }(relGroupRows)
	for name, raw := range files {
		rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: name}))
		var fields []RelField
		var cols []string
		file := must2(repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits()))
		for _, f := range rel.Fields() {
			i := slices.IndexFunc(file.Columns, func(c repPQColumn) bool { return strings.Join(c.Path, ".") == f.Name })
			if slices.ContainsFunc(file.RowGroups, func(g repPQRowGroup) bool {
				_, err := pqDecodeFlat(bytes.NewReader(raw), file, &g.Chunks[i])
				return err != nil
			}) {
				t.Log(name, f.Name, "is not read by the other decoder")
				continue
			}
			fields, cols = append(fields, f), append(cols, f.Name)
		}
		if len(rel.Fields())+len(rel.Unreadable()) != len(df213Meta(t, raw).selLeaves()) || len(fields) < 7 {
			t.Fatalf("%s: %d fields, unreadable %v", name, len(fields), rel.Unreadable())
		}
		want := df256Flat(t, raw, 0, fields)
		if int64(len(want)) != rel.Rows() {
			t.Fatal(len(want), rel.Rows())
		}
		for _, o := range []RelScanOptions{{Batch: 1}, {Batch: 3, Bytes: 1}, {}, {Batch: 5000, Workers: 3}, {Workers: 4, Batch: 50}} {
			for _, rows := range []int64{0, 1 << 40} {
				if relGroupRows = rows; rows > 0 && o.Workers == 0 {
					continue
				}
				o.Columns = cols
				op, err := rel.Scan(o)
				if got := df256All(t, op, err); !slices.Equal(got, want) {
					i := 0
					for i < len(got) && i < len(want) && got[i] == want[i] {
						i++
					}
					t.Fatalf("%s %+v: %d rows of %d, other at %d:\n%.1500s\n%.1500s", name, o, len(got), len(want), i, append(got, "-")[i], append(want, "-")[i])
				}
			}
		}
		// Some columns for some rows: by position, which the condition cannot say, so after a place.
		for range 12 {
			k := r.IntN(len(cols))
			at := r.IntN(len(want))
			op, err := rel.Scan(RelScanOptions{Columns: cols[k : k+1], After: &RelRow{Pos: int64(at)}, Batch: 1 + r.IntN(300)})
			some := df256Flat(t, raw, 0, fields[k:k+1])
			if got := df256All(t, op, err); !slices.Equal(got, some[at+1:]) {
				t.Fatalf("%s after %d: %d rows, want %d", name, at, len(got), len(some)-at-1)
			}
		}
		mustOK(t, rel.Close())
	}
	// All of them are not one relation: a column has two types. A column of one kind in some and absent in others is missing there.
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: "part=new"}))
	if rel.Rows() == 0 || len(rel.files) != 3 {
		t.Fatal(rel.files)
	}
	var all []string
	for name, why := range rel.Unreadable() {
		t.Log("part=new:", name, why)
	}
	for i, f := range rel.files {
		b := files["part=new/"+filepath.Base(f.path)]
		all = append(all, df256Flat(t, b, i, rel.Fields())...)
	}
	var cols []string
	for _, f := range rel.Fields() {
		cols = append(cols, f.Name)
	}
	op, err := rel.Scan(RelScanOptions{Columns: cols, Workers: 2})
	if got := df256All(t, op, err); !slices.Equal(got, all) {
		t.Fatalf("%d rows, want %d, unreadable %v", len(got), len(all), rel.Unreadable())
	}
	mustOK(t, rel.Close())
}

// The conditions of section 16ze2's fixtures, which DuckDB judged: as many rows, whatever leaves out row groups.
func TestDF256Conditions(t *testing.T) {
	files, x := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	id := df256Tree(t, s, files)
	checked, left := 0, int64(0)
	refused := map[string]error{}
	for _, facts := range []string{"none", "", "make", "", "statistics"} {
		rels := map[string]*Relation{}
		for p := range files {
			rels[p] = must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: p}))
		}
		for _, c := range x.Conditions {
			e := df256Where(c.Where)
			for p, rel := range rels {
				if slices.ContainsFunc(e.names(nil), func(n string) bool {
					return !slices.ContainsFunc(rel.Fields(), func(f RelField) bool { return f.Name == n })
				}) {
					continue // a column of other files, or of the path
				}
				op, err := rel.Scan(RelScanOptions{Where: e, Facts: facts})
				if err != nil { // compared otherwise than here
					refused[c.Where] = err
					continue
				}
				m := df213Meta(t, files[p])
				var groups []int
				end, g := m.groups[0].rows, 0
				for {
					b, err := op.Next(context.Background())
					mustOK(t, err)
					if b == nil {
						break
					}
					for _, r := range b.Places() {
						for b.Row(r).Pos >= end {
							g++
							end += m.groups[g].rows
						}
						if len(groups) == 0 || groups[len(groups)-1] != g {
							groups = append(groups, g)
						}
					}
				}
				mustOK(t, op.Close())
				left += op.(*relScan).p.stats.Left
				want := c.Groups[p]
				if c.Where == "nan > 1000" { // NaN is greater; DuckDB says so of tables, and loses these rows by the footers of files
					want = nil
					for g := range m.groups {
						want = append(want, g)
					}
				}
				if checked++; !slices.Equal(groups, want) {
					t.Errorf("%q in %s, facts %q: rows in row groups %v, DuckDB %v", c.Where, p, facts, groups, want)
				}
			}
		}
		for _, r := range rels {
			mustOK(t, r.Close())
		}
	}
	t.Log(checked, "conditions of files,", left, "row groups left out; refused:", refused)
	if checked < 2000 || left < 1000 {
		t.Fatal(checked, left)
	}
}

func df256Where(text string) *RelExpr {
	e := must2(RelOfText(text))
	return &e
}

// A conjunct that can fail is not hidden by one after it, nor by facts; one before it may leave out its row group.
func TestDF256Failures(t *testing.T) {
	s := df163Open(t, t.TempDir())
	d := df242Rows{0, 900, 3, "a", 7}
	id := df256Tree(t, s, map[string][]byte{"x.parquet": d.bytes()})
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
	defer rel.Close()
	op, err := rel.Scan(RelScanOptions{Where: df256Where("id < 0"), Facts: "make"})
	if n := len(df256All(t, op, err)); n != 0 {
		t.Fatal(n)
	}
	fails := RelOf("eq", RelOf("div", RelName("id"), RelOf("sub", RelName("id"), RelLit("650"))), RelLit("0")) // at row 650, in the last row group
	late := RelOf("lt", RelName("id"), RelLit("100"))
	for _, x := range []struct {
		where RelExpr
		rows  int
		fail  bool
		left  int64
	}{{RelOf("and", fails, late), 100, true, 0}, {RelOf("and", late, fails), 100, false, 2}, {RelOf("and", RelOf("gt", RelName("id"), RelLit("600")), fails), 0, true, 2}} {
		for _, batch := range []int{1, 64, 1024} {
			for _, workers := range []int{1, 3} {
				op := must2(rel.Scan(RelScanOptions{Columns: []string{"id"}, Where: &x.where, Batch: batch, Workers: workers}))
				got, err := df256Some(op)
				mustOK(t, op.Close())
				var st RelStats
				if g, ok := op.(*relGather); ok {
					st = g.p.stats
				} else {
					st = op.(*relScan).p.stats
				}
				if len(got) != x.rows || (err != nil) != x.fail || x.fail && (!errors.Is(err, errRelValue) || !strings.Contains(err.Error(), "file 0, row 650")) || workers == 1 && st.Left != x.left {
					t.Errorf("batch %d, workers %d: %d rows, %v, %+v; want %+v", batch, workers, len(got), err, st, x)
				}
			}
		}
	}
	// A limit that is reached first hides it, as if rows came one by one.
	for _, batch := range []int{1, 64, 1024} {
		op, err := rel.Scan(RelScanOptions{Columns: []string{"id"}, Where: &fails, Batch: batch})
		if n := len(df256All(t, RelLimit(op, 20, 30), err)); n != 30 {
			t.Error(n)
		}
	}
}

// Damage is found when it is read, and only then; a wrong checksum is damage.
func TestDF256Damage(t *testing.T) {
	files, _ := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	r := rand.New(rand.NewPCG(256, 3))
	caught, same := 0, 0
	for _, name := range []string{"part=old/b-delta.parquet", "part=old/g-types.parquet", "part=new/i-plain.parquet", "part=old/f-int96.parquet"} {
		raw := files[name]
		m := df213Meta(t, raw)
		leaves := m.selLeaves()
		bad := map[string][]byte{"good.parquet": raw}
		var hit []int
		for i := range 60 {
			leaf := r.IntN(len(leaves))
			c := m.groups[0].cols[leaf]
			b := bytes.Clone(raw)
			at := c.off + r.Int64N(c.size)
			b[at] ^= byte(1 + r.IntN(255))
			hit = append(hit, leaf)
			bad[fmt.Sprintf("b%02d.parquet", i)] = b
		}
		id := df256Tree(t, s, bad)
		good := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: "good.parquet"}))
		for i, leaf := range hit {
			rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: fmt.Sprintf("b%02d.parquet", i)}))
			for k, f := range rel.Fields() {
				if k%4 != i%4 && f.Name != leaves[leaf].name {
					continue
				}
				o := RelScanOptions{Columns: []string{f.Name}, Workers: 1 + i%2*3}
				want := df256All(t, must2(good.Scan(o)), nil)
				op := must2(rel.Scan(o))
				got, err := df256Some(op)
				mustOK(t, op.Close())
				switch {
				case f.Name != leaves[leaf].name:
					if err != nil || !slices.Equal(got, want) {
						t.Fatalf("%s: damage in %s is seen in %s: %v", name, leaves[leaf].name, f.Name, err)
					}
				case err != nil:
					if caught++; !errors.Is(err, errRelRead) {
						t.Fatalf("%s: %v", f.Name, err)
					}
				default:
					same++ // a value that is another one: the store's digests are of what was stored
				}
			}
			mustOK(t, rel.Close())
		}
		mustOK(t, good.Close())
	}
	t.Log(caught, "errors,", same, "other values")
	if caught < 20 {
		t.Fatal(caught)
	}
}

// A relation goes on with its generation while the tree changes; a batch's copy outlives it; an early end leaves no goroutine.
func TestDF256Life(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a, b := df242Rows{0, 50000, 20, "a", 3}, df242Rows{70000, 10, 1, "b", 0}
	id := df256Tree(t, s, map[string][]byte{"t/a.parquet": a.bytes()})
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: "t"}))
	before := runtime.NumGoroutine()
	defer func(n int64) { relGroupRows = n }(relGroupRows)
	for i := range 30 {
		relGroupRows = int64(i%2) << 40
		op := must2(rel.Scan(RelScanOptions{Columns: []string{"id", "cat", "v"}, Workers: 4, Batch: 100}))
		ctx, cancel := context.WithCancel(context.Background())
		for range i % 7 {
			if _, err := op.Next(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if i%3 == 0 {
			cancel()
			var err error
			for err == nil { // what is ready may still come
				_, err = op.Next(ctx)
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		}
		mustOK(t, op.Close())
		if x, ok := op.(*relScan); ok && len(x.help.slots) > 0 {
			t.Fatal("pages are still read")
		}
		mustOK(t, op.Close())
		cancel()
		if x, err := op.Next(context.Background()); x != nil {
			t.Fatal("a closed scan goes on", err)
		}
	}
	for i := 0; runtime.NumGoroutine() > before; i++ {
		if i > 100 {
			t.Fatalf("%d goroutines, before %d", runtime.NumGoroutine(), before)
		}
		time.Sleep(10 * time.Millisecond)
	}
	relGroupRows = 1 << 18
	// A scan that is closed while the next page is under way waits for it.
	var long [][]byte
	for i := range 6 {
		long = append(long, bytes.Repeat([]byte{byte(i)}, 2<<20))
	}
	big := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: df256Tree(t, s, map[string][]byte{"x.parquet": df256File(t, long, 1)})}))
	for i := range 30 {
		op := must2(big.Scan(RelScanOptions{Columns: []string{"x"}, Workers: 2, few: true}))
		must2(op.Next(context.Background()))
		time.Sleep(time.Duration(i) * 20 * time.Microsecond)
		x := op.(*relScan)
		if mustOK(t, op.Close()); len(x.help.slots) > 0 {
			t.Fatal("a page is still read")
		}
	}
	mustOK(t, big.Close())
	// Another generation, and the old one dropped as far as the store lets go of it.
	tr := must2(s.FileTreeOpen(id, 0))
	mustOK(t, tr.Remove("t/a.parquet"))
	h := must2(tr.OpenFile("t/b.parquet", os.O_CREATE|os.O_RDWR, 0o644))
	must2(h.WriteAt(b.bytes(), 0))
	mustOK(t, h.Close())
	must2(tr.Commit())
	mustOK(t, tr.Close())
	s.FileTreeRetain(id, 1)
	now := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: "t"}))
	if now.Rows() != 10 || rel.Rows() != 50000 || now.Pin().Commitment == rel.Pin().Commitment {
		t.Fatal(now.Rows(), rel.Rows())
	}
	op := must2(rel.Scan(RelScanOptions{Columns: []string{"cat", "id", "v"}, Where: df256Where("id >= 49000 and v is not null")}))
	var held []*RelBatch
	for {
		x, err := op.Next(context.Background())
		mustOK(t, err)
		if x == nil {
			break
		}
		c := &RelBatch{}
		x.CopyTo(c, op.Fields())
		if c.Rows() != x.Rows() || c.Held() <= 0 {
			t.Fatal(c.Rows())
		}
		held = append(held, c)
	}
	mustOK(t, op.Close())
	mustOK(t, rel.Close())
	mustOK(t, now.Close())
	k := int64(49000)
	for _, c := range held {
		for r := range int32(c.N) {
			if k%3 == 0 {
				k++
			}
			if v := c.Cols[1].I[r]; v != k || string(c.Cols[0].Bytes(r)) != "a" || c.Row(r) != (RelRow{Pos: k}) || c.Cols[2].I[r] != k%97 {
				t.Fatalf("row %d: %v", k, c.Row(r))
			}
			k++
		}
	}
	if k != 50000 {
		t.Fatal(k)
	}
	for _, f := range []RelFrom{{Kind: "tree", ID: id, Path: "no"}, {Kind: "tree", ID: id, Path: "t", Commitment: strings.Repeat("ab", 32)}, {Kind: "table", ID: id}, {Kind: "what", ID: id}, {Kind: "tree", ID: "x"}, {Kind: "tree", ID: id, Ref: "main"}} {
		if x, err := s.RelationOpen(f); err == nil {
			x.Close()
			t.Errorf("%+v is opened", f)
		}
	}
}

// ---- tables ---------------------------------------------------------------------------------------------------

// A table's rows are those of its snapshot without what deletes delete, under the names and types that fields have then, and positions are of the files.
func TestDF256Tables(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a, b, c := df242Rows{0, 1000, 3, "a", 0}, df242Rows{1000, 1000, 3, "b", 7}, df242Rows{2000, 500, 2, "c", 0}
	id, by := df242Table(t, s, a, b, c)
	addr := map[string]string{}
	for p, d := range by {
		addr[d.cat] = p
	}
	put := func(key string, b []byte) ComposeSource {
		df212Put(t, s, "in", key, b)
		return ComposeSource{Bucket: "in", Key: key}
	}
	first := must2(s.TableScan(id, TableScanOptions{}))
	df212Do(t, s, TableChange{Table: id, AddDeletes: []TableAddDelete{
		{From: put("p", tableWritePositions([]tablePosition{{addr["a"], 0}, {addr["a"], 333}, {addr["a"], 334}, {addr["a"], 999}}))},
		{From: put("e", df242Equality("v", repPQTInt32, 3, [][]byte{binary.LittleEndian.AppendUint32(nil, 5), nil})), Equality: []string{"v"}, Partition: map[string]*string{"cat": ptr("b")}},
	}})
	read := func(f RelFrom, o RelScanOptions) (map[int64]string, *Relation) {
		t.Helper()
		rel := must2(s.RelationOpen(f))
		defer rel.Close()
		out := map[int64]string{}
		op := must2(rel.Scan(o))
		defer op.Close()
		for {
			x, err := op.Next(context.Background())
			mustOK(t, err)
			if x == nil {
				return out, rel
			}
			for _, r := range x.Places() {
				k := x.Cols[0].I[r]
				v := x.Cols[1].Value(op.Fields()[1].Type, r)
				w := x.Row(r)
				if file := rel.files[w.Part]; by[file.del.at].start+w.Pos != k {
					t.Fatalf("row %v is %d", w, k)
				}
				out[k] = string(op.Fields()[1].Type.appendJSON(nil, &v))
			}
		}
	}
	live := df242Live(t, s, id, TableScanOptions{}, by)
	for _, o := range []RelScanOptions{{}, {Workers: 3, Batch: 100}, {Batch: 1, Where: df256Where("id >= 0")}} {
		o.Columns = []string{"id", "v"}
		got, rel := read(RelFrom{Kind: "table", ID: id}, o)
		if len(got) != len(live) || rel.Rows() != 2500 {
			t.Fatalf("%d rows, want %d", len(got), len(live))
		}
		for k := range live {
			if _, ok := got[k]; !ok {
				t.Fatal("row", k)
			}
		}
	}
	// The snapshot before the deletes; then another name and a wider type, with files of before.
	if got, _ := read(RelFrom{Kind: "table", ID: id, Snapshot: first.Snapshot}, RelScanOptions{Columns: []string{"id", "v"}}); len(got) != 2500 {
		t.Fatal(len(got))
	}
	old := must2(s.RelationOpen(RelFrom{Kind: "table", ID: id}))
	defer old.Close()
	df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: "v", To: "w"}, {Op: "widen", Path: "w", Type: &iceType{kind: "long"}}, {Op: "add", Path: "v", Type: &iceType{kind: "string"}}}})
	got, rel := read(RelFrom{Kind: "table", ID: id}, RelScanOptions{Columns: []string{"id", "w"}, Where: df256Where("w = 6 and id < 1200")})
	if f := rel.Fields()[2]; f.Name != "w" || f.Type.Kind != TypedInt64 || f.ID != 3 {
		t.Fatalf("%+v", rel.Fields())
	}
	want := 0
	for k := range live {
		if d := b; k < 1200 && k%97 == 6 && (k < 1000 || k%d.nullEvery != 0) {
			want++
			if got[k] != "6" {
				t.Fatal(k, got[k])
			}
		}
	}
	if want == 0 || len(got) != want {
		t.Fatal(len(got), want)
	}
	if got, _ := read(RelFrom{Kind: "table", ID: id}, RelScanOptions{Columns: []string{"id", "v"}, Where: df256Where("v is null")}); len(got) != len(live) || got[7] != "null" {
		t.Fatal(len(got), got[7])
	}
	if got, _ := read(RelFrom{Kind: "table", ID: id}, RelScanOptions{Columns: []string{"id", "v"}, Where: df256Where("v = '6'")}); len(got) != 0 {
		t.Fatal("a new field has the values of one that had its name")
	}
	if n := len(df256All(t, must2(old.Scan(RelScanOptions{Columns: []string{"v"}})), nil)); n != len(live) {
		t.Fatal("the relation does not keep its generation", n)
	}
	// Facts that leave out row groups, and no row.
	for range 2 {
		for _, facts := range []string{"make", "", "statistics"} {
			if got, _ := read(RelFrom{Kind: "table", ID: id}, RelScanOptions{Columns: []string{"id", "w"}, Facts: facts, Where: df256Where("id between 1500 and 1503 or id = 334 or id = 2")}); len(got) != 4+1-b2i(!live[1500])-b2i(!live[1501])-b2i(!live[1502])-b2i(!live[1503]) {
				t.Fatal(facts, got)
			}
		}
	}
}

// A file without the column that its table is partitioned by: its rows have the value of the partition, and conditions see it.
func TestDF256Partition(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("in"))
	long := func(l ...int64) []byte {
		var b []byte
		for _, v := range l {
			b = binary.LittleEndian.AppendUint64(b, uint64(v))
		}
		return df256Column(repPQTInt64, -1, []df256Page{{typ: repPQPageData, n: len(l), body: append([]byte{2, 0, 0, 0, byte(len(l) << 1), 1}, b...)}}, true)
	}
	r := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{df212Put(t, s, "in", "a.parquet", long(1, 2))}})
	day := &iceType{kind: "date"}
	df212Do(t, s, TableChange{Table: r.Table, Evolve: []TableEvolve{{Op: "add", Path: "c", Type: &iceType{kind: "string"}}, {Op: "add", Path: "d", Type: day}, {Op: "add", Path: "m", Type: &iceType{kind: "decimal", p: 9, s: 2}}},
		Partition: &[]TablePartition{{Column: "c", Transform: "identity"}, {Column: "d", Transform: "identity"}, {Column: "m", Transform: "identity"}}})
	add := df212Put(t, s, "in", "b.parquet", long(3, 4, 5))
	add.Path = "data/b.parquet" // which says nothing of the partition
	add.Partition = map[string]*string{"c": ptr("k"), "d": ptr("2024-02-29"), "m": ptr("-1.25")}
	df212Do(t, s, TableChange{Table: r.Table, Add: []TableAdd{add}})
	rel := must2(s.RelationOpen(RelFrom{Kind: "table", ID: r.Table}))
	defer rel.Close()
	old := `{"x":1}|{"x":2}`
	now := `{"x":3,"c":"k","d":"2024-02-29T00:00:00Z","m":"-1.25"}|{"x":4,"c":"k","d":"2024-02-29T00:00:00Z","m":"-1.25"}|{"x":5,"c":"k","d":"2024-02-29T00:00:00Z","m":"-1.25"}`
	for text, want := range map[string]string{"x > 0": "both", "c = 'k'": now, "c = 'x'": "", "c is null": old, "c is not null and d = '2024-02-29'": now, "m < 0 and x > 0": now, "m >= 0": "", "d < '2024-02-29' or x = 2": `{"x":2}`} {
		for _, facts := range []string{"none", "make", "statistics", ""} {
			for _, batch := range []int{1, 100} {
				op, err := rel.Scan(RelScanOptions{Columns: []string{"x", "c", "d", "m"}, Where: df256Where(text), Facts: facts, Batch: batch})
				var got []string
				for _, l := range df256All(t, op, err) {
					_, l, _ = strings.Cut(l, " {")
					got = append(got, "{"+l)
				}
				slices.SortFunc(got, func(a, b string) int { return strings.Compare(a[:6], b[:6]) })
				if x := strings.Join(got, "|"); x != want && !(want == "both" && x == old+"|"+now) {
					t.Errorf("%s, facts %q: %s", text, facts, x)
				}
			}
		}
	}
}

// ---- record collections -----------------------------------------------------------------------------------------------

// Typed and JSON collections under the conditions of section 16zz9's reference: the same rows as the reference and as RecordsQuery, page by page while the
// collection goes on.
func TestDF256Records(t *testing.T) {
	r := rand.New(rand.NewPCG(256, 4))
	s := df163Open(t, t.TempDir())
	ctx := context.Background()
	ranges := 0
	for round := range 12 {
		ref := df247Table(r, 1+r.IntN(400))
		typed := df247Typed(t, s, ref)
		plain := must2(s.RecordsCreate(""))
		b := &RecordBatch{}
		for _, k := range ref.keys {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: ref.rows[k].json()})
		}
		mustOK(t, second(s.RecordsCommit(plain.ID, b)))
		from := []RelFrom{{Kind: "records", ID: typed.ID}, {Kind: "records", ID: plain.ID, Fields: df247Fields}}
		for i := range from { // pinned: what comes later is not seen
			rel := must2(s.RelationOpen(from[i]))
			from[i] = rel.Pin()
			if rel.Rows() != int64(len(ref.keys)) || rel.Fields()[0].Key != 1 {
				t.Fatal(rel.Rows())
			}
			mustOK(t, rel.Close())
		}
		mustOK(t, second(s.TypedCommit(typed.ID, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"id":"k000later"}}`)}})))
		for range 60 {
			e, f := df247Expr(r, 3)
			x, err := RelOfQuery(&e)
			mustOK(t, err)
			var want []string
			for _, k := range ref.keys {
				if f(ref.rows[k]) == 1 {
					want = append(want, k)
				}
			}
			for i := range from {
				q := RelRequest{Version: relVersion, From: from[i], Where: &x, Batch: 1 + r.IntN(200), Limit: int64(r.IntN(3) * (1 + r.IntN(90)))}
				if r.IntN(4) == 0 {
					q.Facts = "none"
				}
				var got []string
				for left := 1000; ; left-- {
					res, err := s.RelationRead(ctx, &q, func(res *RelResult, b *RelBatch) (int, error) {
						for _, p := range b.Places() {
							id := string(b.Cols[0].Bytes(p))
							row := df247Row{"id": ""}
							mustOK(t, json.Unmarshal(res.AppendRow(nil, b, p), &row))
							if len(row) != len(ref.rows[id]) {
								t.Fatalf("%q has %d fields, want %d", id, len(row), len(ref.rows[id]))
							}
							got = append(got, id)
						}
						return b.Rows(), nil
					})
					if err != nil {
						t.Fatalf("round %d: %v\n%s", round, err, must2(json.Marshal(x)))
					}
					ranges += b2i(res.Stats.Ranges != 1 || res.Stats.Rows < int64(len(ref.keys)))
					if res.Next == "" || left == 0 {
						break
					}
					q.After = res.Next
				}
				if !slices.Equal(got, want) {
					t.Fatalf("round %d, %d: %q\nwant %q\n%s", round, i, got, want, must2(json.Marshal(x)))
				}
			}
		}
	}
	if ranges < 50 {
		t.Fatal("no ranges of keys", ranges)
	}
}

func second[A, B any](_ A, b B) B { return b }

// Values that are long: a batch has as many rows as fit, and all rows come, also where the condition itself reads them.
func TestDF256Wide(t *testing.T) {
	s := df163Open(t, t.TempDir())
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"note","type":"text","nullable":true},{"name":"body","type":"binary","nullable":true}]}`)))
	root := must2(s.TypedCreate(x, ""))
	r := rand.New(rand.NewPCG(256, 5))
	size := func(i int) int { return []int{0, 10, 3000, 200000}[i*7%4] }
	b := &TypedBatch{}
	want := 0
	for i := range 300 {
		body := make([]byte, size(i))
		for k := range body {
			body[k] = byte(r.Uint32())
		}
		v := "null"
		if i%5 > 0 {
			y := TypedBytes(body)
			v = string(TypedType{Kind: TypedBinary}.appendJSON(nil, &y))
			want += b2i(size(i) >= 3000)
		}
		b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"note":%q,"body":%s}}`, i, strings.Repeat("n", i%9), v)))
	}
	mustOK(t, second(s.TypedCommit(root.ID, b)))
	rel := must2(s.RelationOpen(RelFrom{Kind: "records", ID: root.ID}))
	defer rel.Close()
	long := RelOf("ge", RelOf("bytes", RelName("body")), RelLit("3000"))
	for _, o := range []RelScanOptions{{Columns: []string{"id", "body"}}, {Columns: []string{"id", "body"}, Where: &long}, {Columns: []string{"id"}, Where: &long}} {
		o.Bytes = 500_000
		op := must2(rel.Scan(o))
		rows, batches, most := 0, 0, 0
		last := int64(-1)
		for {
			b, err := op.Next(context.Background())
			mustOK(t, err)
			if b == nil {
				break
			}
			batches++
			n := 0
			for _, p := range b.Places() {
				id := b.Cols[0].I[p]
				if rows++; id <= last {
					t.Fatal("order", id, last)
				}
				if last = id; len(o.Columns) == 2 && b.Cols[1].At(p) {
					if n += len(b.Cols[1].Bytes(p)); len(b.Cols[1].Bytes(p)) != size(int(id)) {
						t.Fatal(id)
					}
				}
			}
			most = max(most, n)
		}
		mustOK(t, op.Close())
		if w := map[bool]int{true: 300, false: want}[o.Where == nil]; rows != w || most > 500_000 || batches < 10 && len(o.Columns) == 2 {
			t.Fatalf("%d rows of %d, %d batches, %d bytes", rows, w, batches, most)
		}
	}
	// The same in Parquet: pages of long values.
	vals := make([][]byte, 200)
	for i := range vals {
		vals[i] = bytes.Repeat([]byte{byte(i)}, 10000)
	}
	file := df256File(t, vals, 5)
	id := df256Tree(t, s, map[string][]byte{"w.parquet": file})
	w := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
	defer w.Close()
	for _, where := range []*RelExpr{nil, ptr(RelOf("gt", RelName("x"), RelExpr{Value: json.RawMessage(`"ZA=="`)}))} {
		op := must2(w.Scan(RelScanOptions{Columns: []string{"x"}, Bytes: 120_000, Where: where}))
		n, i := 0, 0
		if where != nil {
			i = 100
		}
		for {
			b, err := op.Next(context.Background())
			mustOK(t, err)
			if b == nil {
				break
			}
			if n++; b.Rows() > 15 {
				t.Fatal("rows of a batch:", b.Rows())
			}
			for _, p := range b.Places() {
				if !bytes.Equal(b.Cols[0].Bytes(p), vals[i]) {
					t.Fatal(i)
				}
				i++
			}
		}
		mustOK(t, op.Close())
		if i != 200 || n < 7 {
			t.Fatal(i, n)
		}
	}
}

// df256Page is a page to be written: its type, encoding, values and body; sum 1: with its checksum, 2: with another.
type df256Page struct {
	typ, enc int64
	n        int
	body     []byte
	sum      int
}

// df256File is a Parquet file of one required column x of BYTE_ARRAY, in pages of some values.
func df256File(t *testing.T, vals [][]byte, page int) []byte {
	t.Helper()
	var l []df256Page
	for i := 0; i < len(vals); i += page {
		some := vals[i:min(len(vals), i+page)]
		l = append(l, df256Page{typ: repPQPageData, n: len(some), body: df256Plain(some)})
	}
	return df256Column(repPQTByteArr, -1, l)
}

func df256Plain(l [][]byte) (b []byte) {
	for _, v := range l {
		b = append(binary.LittleEndian.AppendUint32(b, uint32(len(v))), v...)
	}
	return b
}

// df256Column is a Parquet file of one required column x in one row group, made of pages as they are given.
func df256Column(phys, conv int64, l []df256Page, optional ...bool) []byte {
	out := []byte("PAR1")
	rows := 0
	for _, p := range l {
		h, dh := &tcFields{}, &tcFields{}
		dh.set(1, tcI32, int64(p.n))
		dh.set(2, tcI32, p.enc)
		h.set(1, tcI32, p.typ)
		h.set(2, tcI32, int64(len(p.body)))
		h.set(3, tcI32, int64(len(p.body)))
		if p.sum > 0 {
			h.set(4, tcI32, int64(int32(crc32.ChecksumIEEE(p.body)))^int64(p.sum-1))
		}
		if p.typ == repPQPageDict {
			h.set(7, tcStruct, dh)
		} else {
			dh.set(3, tcI32, int64(repPQEncRLE))
			dh.set(4, tcI32, int64(repPQEncRLE))
			h.set(5, tcStruct, dh)
			rows += p.n
		}
		out = append(append(out, tcAppendFields(nil, h)...), p.body...)
	}
	size := int64(len(out) - 4)
	el, root := &tcFields{}, &tcFields{}
	root.set(4, tcBinary, []byte("schema"))
	root.set(5, tcI32, int64(1))
	el.set(1, tcI32, phys)
	el.set(3, tcI32, int64(len(optional)))
	el.set(4, tcBinary, []byte("x"))
	if conv >= 0 {
		el.set(6, tcI32, conv)
	} else if conv == -2 { // a timestamp in nanoseconds
		unit, at, u := &tcFields{}, &tcFields{}, &tcFields{}
		unit.set(3, tcStruct, &tcFields{})
		at.set(1, tcTrue, true)
		at.set(2, tcStruct, unit)
		u.set(8, tcStruct, at)
		el.set(10, tcStruct, u)
	}
	md, cc, g, meta := &tcFields{}, &tcFields{}, &tcFields{}, &tcFields{}
	md.set(1, tcI32, phys)
	md.set(2, tcListType, &tcList{t: tcI32, items: []any{int64(0)}})
	md.set(3, tcListType, &tcList{t: tcBinary, items: []any{[]byte("x")}})
	md.set(4, tcI32, int64(0))
	md.set(5, tcI64, int64(rows))
	md.set(6, tcI64, size)
	md.set(7, tcI64, size)
	md.set(9, tcI64, int64(4))
	cc.set(2, tcI64, int64(4))
	cc.set(3, tcStruct, md)
	g.set(1, tcListType, &tcList{t: tcStruct, items: []any{cc}})
	g.set(2, tcI64, size)
	g.set(3, tcI64, int64(rows))
	meta.set(1, tcI32, int64(1))
	meta.set(2, tcListType, &tcList{t: tcStruct, items: []any{root, el}})
	meta.set(3, tcI64, int64(rows))
	meta.set(4, tcListType, &tcList{t: tcStruct, items: []any{g}})
	foot := tcAppendFields(nil, meta)
	return append(binary.LittleEndian.AppendUint32(append(out, foot...), uint32(len(foot))), "PAR1"...)
}

// A writer gives up its dictionary within a row group: batches over the border have both kinds of page; and copies have nothing of either.
func TestDF256Fallback(t *testing.T) {
	s := df163Open(t, t.TempDir())
	r := rand.New(rand.NewPCG(256, 6))
	dict := [][]byte{[]byte("zero"), []byte(""), []byte("two"), bytes.Repeat([]byte("3"), 300)}
	var want []string
	pages := []df256Page{{typ: repPQPageDict, n: len(dict), body: df256Plain(dict)}}
	for range 40 {
		n := 1 + r.IntN(40)
		if r.IntN(2) == 0 {
			b := []byte{2}
			for range n {
				k := r.IntN(4)
				b = append(b, 2, byte(k)) // a run of one
				want = append(want, string(dict[k]))
			}
			pages = append(pages, df256Page{typ: repPQPageData, enc: repPQEncRLEDict, n: n, body: b})
			continue
		}
		var l [][]byte
		for range n {
			l = append(l, []byte(fmt.Sprint("plain ", r.IntN(50))))
			want = append(want, string(l[len(l)-1]))
		}
		pages = append(pages, df256Page{typ: repPQPageData, n: n, body: df256Plain(l)})
	}
	id := df256Tree(t, s, map[string][]byte{"x.parquet": df256Column(repPQTByteArr, 0, pages)})
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
	defer rel.Close()
	two := RelOf("or", RelOf("eq", RelName("x"), relText("two")), RelOf("suffix", RelName("x"), relText("7")))
	for _, where := range []*RelExpr{nil, &two} {
		for _, batch := range []int{1, 13, 64, 5000} {
			op := must2(rel.Scan(RelScanOptions{Columns: []string{"x"}, Batch: batch, Where: where}))
			var got []string
			var copies []*RelBatch
			for {
				b, err := op.Next(context.Background())
				mustOK(t, err)
				if b == nil {
					break
				}
				c := &RelBatch{}
				b.CopyTo(c, op.Fields())
				copies = append(copies, c)
				for i, p := range b.Places() {
					v := b.Cols[0].Bytes(p)
					got = append(got, string(v))
					if w := c.Cols[0].Bytes(int32(i)); c.Cols[0].Dict == nil && len(v) > 0 && &v[0] == &w[0] {
						t.Fatal("a copy lends the page")
					}
				}
			}
			mustOK(t, op.Close())
			all := want
			if where != nil {
				all = slices.DeleteFunc(slices.Clone(want), func(v string) bool { return v != "two" && !strings.HasSuffix(v, "7") })
			}
			var later []string
			for _, c := range copies {
				for i := range int32(c.N) {
					later = append(later, string(c.Cols[0].Bytes(i)))
				}
			}
			if !slices.Equal(got, all) || !slices.Equal(later, all) {
				t.Fatalf("batch %d: %d and %d rows, want %d", batch, len(got), len(later), len(all))
			}
		}
	}
}

// Nulls anywhere, in columns of each form and encoding: any run of rows, begun anywhere, and rows that are picked.
func TestDF256Nulls(t *testing.T) {
	s := df163Open(t, t.TempDir())
	r := rand.New(rand.NewPCG(256, 8))
	dict := []string{"zero", "", "two", "three"}
	for _, kind := range []string{"int64", "text", "codes", "bool", "double", "fixed"} {
		var want []string
		var pages []df256Page
		phys, conv := int64(repPQTByteArr), int64(0)
		switch kind {
		case "int64":
			phys, conv = repPQTInt64, -1
		case "bool":
			phys, conv = repPQTBoolean, -1
		case "double":
			phys, conv = repPQTDouble, -1
		case "fixed": // a decimal of two bytes
			phys, conv = repPQTByteArr, 5
		case "codes":
			var l [][]byte
			for _, v := range dict {
				l = append(l, []byte(v))
			}
			pages = append(pages, df256Page{typ: repPQPageDict, n: 4, body: df256Plain(l)})
		}
		for range 30 {
			n := 1 + r.IntN(300)
			var levels, body, bits []byte
			var seen []uint32
			nulls := r.IntN(4)
			for range n {
				if r.IntN(4) < nulls {
					want, seen = append(want, "null"), append(seen, 0)
					continue
				}
				seen = append(seen, 1)
				k := r.IntN(100)
				switch kind {
				case "int64":
					body = binary.LittleEndian.AppendUint64(body, uint64(k))
					want = append(want, fmt.Sprint(k))
				case "double":
					body = binary.LittleEndian.AppendUint64(body, math.Float64bits(float64(k)/4))
					want = append(want, string(df256T("float64").appendJSON(nil, ptr(TypedFloat(float64(k)/4)))))
				case "bool":
					bits = append(bits, byte(k&1))
					want = append(want, fmt.Sprint(k&1 == 1))
				case "text":
					v := strings.Repeat("v", k%7) + fmt.Sprint(k)
					body = append(body, df256Plain([][]byte{[]byte(v)})...)
					want = append(want, fmt.Sprintf("%q", v))
				case "fixed":
					body = append(body, df256Plain([][]byte{{255, byte(k)}})...)
					want = append(want, fmt.Sprintf("%q", typedDecimalText(typedOfInt(int64(k)-256), 1)))
				default:
					body = append(body, 2, byte(k%4))
					want = append(want, fmt.Sprintf("%q", dict[k%4]))
				}
			}
			if kind == "bool" {
				body = make([]byte, (len(bits)+7)/8)
				for i, b := range bits {
					body[i/8] |= b << (i % 8)
				}
			}
			for len(seen) > 0 { // packed groups and runs
				if k := 1 + r.IntN(len(seen)); r.IntN(2) == 0 && len(seen) >= 8 {
					levels = append(levels, 3, 0)
					for i := range 8 {
						levels[len(levels)-1] |= byte(seen[i]) << i
					}
					seen = seen[8:]
				} else {
					j := 1
					for j < k && seen[j] == seen[0] {
						j++
					}
					levels = append(binary.AppendUvarint(levels, uint64(j)<<1), byte(seen[0]))
					seen = seen[j:]
				}
			}
			enc := int64(repPQEncPlain)
			if kind == "codes" {
				enc = repPQEncRLEDict
				body = append([]byte{2}, body...)
			}
			pages = append(pages, df256Page{typ: repPQPageData, enc: enc, n: n, body: append(append(binary.LittleEndian.AppendUint32(nil, uint32(len(levels))), levels...), body...)})
		}
		raw := df256Column(phys, conv, pages, true)
		if kind == "fixed" { // its digits
			raw = df256Digits(raw, 5, 1)
		}
		id := df256Tree(t, s, map[string][]byte{"x.parquet": raw})
		rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
		for range 60 {
			at := r.IntN(len(want))
			o := RelScanOptions{Columns: []string{"x"}, After: &RelRow{Pos: int64(at)}, Batch: 1 + r.IntN(700), Workers: 1 + r.IntN(2), few: true}
			op := must2(rel.Scan(o))
			// Rows that another source picks are read by the same function: every third place of a batch, with gaps of up to 40.
			k := at + 1
			if r.IntN(2) == 0 {
				for {
					b, err := op.Next(context.Background())
					mustOK(t, err)
					if b == nil {
						break
					}
					for _, p := range b.Places() {
						v := b.Cols[0].Value(op.Fields()[0].Type, p)
						if got := string(op.Fields()[0].Type.appendJSON(nil, &v)); got != want[k] || b.Row(p).Pos != int64(k) {
							t.Fatalf("%s, row %d: %s, want %s", kind, k, got, want[k])
						}
						k++
					}
				}
				if mustOK(t, op.Close()); k != len(want) {
					t.Fatal(k)
				}
				continue
			}
			x := op.(*relScan)
			src := must2(x.open(must2(x.take())))
			for {
				b, _, err := src.next(o.Batch, nil)
				mustOK(t, err)
				if b.N == 0 {
					break
				}
				var sel []int32
				for p := int32(r.IntN(3)); int(p) < b.N; p += 1 + int32(r.IntN(40)) {
					sel = append(sel, p)
				}
				b.Cols = make([]RelCol, 1)
				if n := must2(src.load([]int{0}, &b, sel)); n != len(sel) {
					t.Fatal(n)
				}
				for _, p := range sel {
					v := b.Cols[0].Value(rel.fields[0].Type, p)
					if got := string(rel.fields[0].Type.appendJSON(nil, &v)); got != want[k+int(p)] {
						t.Fatalf("%s, row %d, picked: %s, want %s", kind, k+int(p), got, want[k+int(p)])
					}
				}
				k += b.N
			}
			mustOK(t, op.Close())
		}
		mustOK(t, rel.Close())
	}
}

// df256Digits gives column x of a file of df256Column the digits of a decimal.
func df256Digits(b []byte, p, scale int64) []byte {
	n := len(b) - 8 - int(binary.LittleEndian.Uint32(b[len(b)-8:]))
	r := &tcReader{b: b[n : len(b)-8]}
	meta := r.fields(0)
	schema, _ := meta.list(2)
	schema[1].set(7, tcI32, scale)
	schema[1].set(8, tcI32, p)
	foot := tcAppendFields(nil, meta)
	return append(binary.LittleEndian.AppendUint32(append(slices.Clone(b[:n]), foot...), uint32(len(foot))), "PAR1"...)
}

// Checksums, and values that are none of their type: found if their row is wanted.
func TestDF256Checksum(t *testing.T) {
	s := df163Open(t, t.TempDir())
	texts := func(l ...string) (b []byte) {
		for _, v := range l {
			b = append(b, df256Plain([][]byte{[]byte(v)})...)
		}
		return b
	}
	long := func(l ...int64) (b []byte) {
		for _, v := range l {
			b = binary.LittleEndian.AppendUint64(b, uint64(v))
		}
		return b
	}
	dict := df256Page{typ: repPQPageDict, n: 2, body: texts("ok", "\xff")}
	for name, x := range map[string]struct {
		phys, conv int64
		pages      []df256Page
		rows       int // before the error; -1: none
	}{
		"good":  {repPQTByteArr, 0, []df256Page{{n: 2, body: texts("a", "b"), sum: 1}, {n: 1, body: texts("c"), sum: 1}}, -1},
		"sum":   {repPQTByteArr, 0, []df256Page{{n: 2, body: texts("a", "b"), sum: 1}, {n: 1, body: texts("c"), sum: 2}}, 2},
		"utf8":  {repPQTByteArr, 0, []df256Page{{n: 3, body: texts("a", "b", "\xff")}}, 2},
		"bytes": {repPQTByteArr, -1, []df256Page{{n: 3, body: texts("a", "b", "\xff")}}, -1},
		"codes": {repPQTByteArr, 0, []df256Page{dict, {enc: repPQEncRLEDict, n: 4, body: []byte{1, 6, 0, 2, 1}}}, 3},
		"index": {repPQTByteArr, 0, []df256Page{dict, {enc: repPQEncRLEDict, n: 2, body: []byte{2, 2, 0, 2, 3}}}, 1},
		"nanos": {repPQTInt64, -2, []df256Page{{n: 3, body: long(1000, 0, 1)}}, 2},
		"range": {repPQTInt64, 9, []df256Page{{n: 2, body: long(5, 1<<60)}}, 1},
		"many":  {repPQTInt64, -1, []df256Page{{n: 3, body: long(1, 2)}}, 0},
	} {
		id := df256Tree(t, s, map[string][]byte{"x.parquet": df256Column(x.phys, x.conv, x.pages)})
		rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
		op := must2(rel.Scan(RelScanOptions{Columns: []string{"x"}, Batch: 1}))
		got, err := df256Some(op)
		if x.rows < 0 && (err != nil || int64(len(got)) != rel.Rows()) || x.rows >= 0 && (len(got) != x.rows || !errors.Is(err, errRelRead)) {
			t.Errorf("%s: %d rows, %v", name, len(got), err)
		}
		mustOK(t, op.Close())
		mustOK(t, rel.Close())
	}
}

// Conditions of every form that says something about a row group, over values that are there: whatever facts leave out, the rows are the same.
func TestDF256Judged(t *testing.T) {
	files, _ := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	id := df256Tree(t, s, files)
	r := rand.New(rand.NewPCG(256, 7))
	left, some := int64(0), 0
	for _, name := range []string{"part=new/i-plain.parquet", "part=old/g-types.parquet", "part=old/h-types.parquet", "part=old/f-int96.parquet"} {
		rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id, Path: name}))
		var cols []string
		for _, f := range rel.Fields() {
			cols = append(cols, f.Name)
		}
		var vals [][]json.RawMessage // of some rows
		op := must2(rel.Scan(RelScanOptions{Columns: cols}))
		for {
			b, err := op.Next(context.Background())
			mustOK(t, err)
			if b == nil {
				break
			}
			for _, p := range b.Places() {
				if r.IntN(20) == 0 {
					var row []json.RawMessage
					for i, f := range rel.Fields() {
						v := b.Cols[i].Value(f.Type, p)
						row = append(row, f.Type.appendJSON(nil, &v))
					}
					vals = append(vals, row)
				}
			}
		}
		mustOK(t, op.Close())
		var cond func(depth int) RelExpr
		cond = func(depth int) RelExpr {
			if depth > 0 && r.IntN(2) == 0 {
				return RelOf([]string{"and", "or", "or"}[r.IntN(3)], cond(depth-1), cond(depth-1))
			}
			k := r.IntN(len(cols))
			lit := func() RelExpr { return RelExpr{Value: vals[r.IntN(len(vals))][k]} }
			switch r.IntN(6) {
			case 0:
				return RelOf("in", RelName(cols[k]), lit(), lit())
			case 1:
				return RelOf([]string{"is_null", "is_present"}[r.IntN(2)], RelName(cols[k]))
			case 2:
				return RelOf("not", RelOf("eq", RelName(cols[k]), lit()))
			case 3, 4:
				return RelOf([]string{"eq", "ne", "lt", "le", "gt", "ge"}[r.IntN(6)], lit(), RelName(cols[k]))
			}
			return RelOf([]string{"eq", "ne", "lt", "le", "gt", "ge"}[r.IntN(6)], RelName(cols[k]), lit())
		}
		for range 120 {
			e := cond(2)
			var want []string
			for i, facts := range []string{"none", "make", "statistics", ""} {
				op, err := rel.Scan(RelScanOptions{Columns: cols[:1], Where: &e, Facts: facts})
				got := df256All(t, op, err)
				if left += op.(*relScan).p.stats.Left; i == 0 {
					want = got
					some += b2i(len(got) > 0)
				} else if !slices.Equal(got, want) {
					t.Fatalf("%s, facts %q: %d rows, want %d\n%s", name, facts, len(got), len(want), must2(json.Marshal(e)))
				}
			}
		}
		mustOK(t, rel.Close())
	}
	if t.Log(left, "row groups left out,", some, "conditions with rows"); left < 200 || some < 200 {
		t.Fatal(left, some)
	}
}

// ---- requests and the command --------------------------------------------------------------------------------------------

func TestDF256Requests(t *testing.T) {
	s := df163Open(t, t.TempDir())
	files, _ := df213Fixtures(t)
	id := df256Tree(t, s, files)
	cfg := s.viewClient()
	name := "part=old/g-types.parquet"
	from := RelFrom{Kind: "tree", ID: id, Path: name}
	rel := must2(s.RelationOpen(from))
	var cols []string
	for _, f := range rel.Fields() {
		cols = append(cols, f.Name)
	}
	var want bytes.Buffer
	mustOK(t, relationPrint(s, &RelRequest{Version: relVersion, From: from}, &want, false))
	if n := bytes.Count(want.Bytes(), []byte("\n")); int64(n) != rel.Rows() {
		t.Fatal(n)
	}
	mustOK(t, rel.Close())
	// Pages of a server are the whole, for any size of page, and a token is of one request and one state.
	call := func(b []byte) (json.RawMessage, error) {
		resp, data, err := cfg.signAndDo(context.Background(), "POST", zeros3RecordsPrefix+"relation", b, nil)
		if err == nil {
			err = volReplyError("relation", resp, data)
		}
		return data, err
	}
	for _, limit := range []int{1, 77, 4000} {
		var got bytes.Buffer
		mustOK(t, relationPages(&RelRequest{Version: relVersion, From: from, Workers: 2}, &got, false, func(b []byte) (json.RawMessage, error) {
			var q RelRequest
			mustOK(t, json.Unmarshal(b, &q))
			q.Limit = int64(limit)
			if limit == 1 && q.After != "" && got.Len() == 0 {
				q.Limit = 500
			}
			return call(must2(json.Marshal(&q)))
		}))
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("pages of %d: %d bytes, want %d", limit, got.Len(), want.Len())
		}
	}
	q := RelRequest{Version: relVersion, From: from, Limit: 3, Select: []RelOut{{Expr: RelName(cols[0])}}}
	res := must2(s.relationReply(context.Background(), &q))
	if res.Next == "" || res.From.Commitment == "" {
		t.Fatalf("%+v", res)
	}
	again := RelRequest{Version: relVersion, From: from, After: res.Next, Select: []RelOut{{Expr: RelName(cols[0])}}}
	if x := must2(s.relationReply(context.Background(), &again)); int64(strings.Count(string(x.Rows), "},")+1) != rel.Rows()-3 {
		t.Fatal(strings.Count(string(x.Rows), "},"))
	}
	again.Select = []RelOut{{Expr: RelName(cols[1])}}
	for _, x := range []RelRequest{again, {Version: relVersion, From: from, After: "AAAA"}} {
		if _, err := s.relationReply(context.Background(), &x); !errors.Is(err, errRelToken) {
			t.Error(err)
		}
	}
	if _, err := s.relationReply(context.Background(), &RelRequest{Version: relVersion, From: from, Workers: 1000}); err != nil { // as many as the host has
		t.Error(err)
	}
	for _, x := range []RelRequest{{From: from}, {Version: relVersion, From: from, Limit: -1}, {Version: relVersion, From: from, Batch: 1 << 20}, {Version: relVersion, From: from, Facts: "all"}, {Version: relVersion, From: from, Select: []RelOut{{Expr: RelName("nope")}}}} {
		if _, err := s.relationReply(context.Background(), &x); !errors.Is(err, errRel) {
			t.Errorf("%+v: %v", x, err)
		}
	}
	// Conditions as text.
	for text, want := range map[string]string{"a < 1. and b >= .5": `{"op":"and","args":[{"op":"lt","args":[{"field":"a"},{"value":1}]},{"op":"ge","args":[{"field":"b"},{"value":0.5}]}]}`,
		"a = -007": `{"op":"eq","args":[{"field":"a"},{"value":-7}]}`, "a not in (1,'x')": `{"op":"and","args":[{"op":"ne","args":[{"field":"a"},{"value":1}]},{"op":"ne","args":[{"field":"a"},{"value":"x"}]}]}`,
		`"q r" is null or c between 1 and 2`: `{"op":"or","args":[{"op":"is_null","args":[{"field":"q r"}]},{"op":"and","args":[{"op":"ge","args":[{"field":"c"},{"value":1}]},{"op":"le","args":[{"field":"c"},{"value":2}]}]}]}`} {
		if got := string(must2(json.Marshal(must2(RelOfText(text))))); got != want {
			t.Errorf("%s: %s", text, got)
		}
	}
}

// A column chunk of any bytes is read as the other decoder reads it, or refused; never wrongly, and never with a panic.
func FuzzDF256Column(f *testing.F) {
	files, _ := df213Fixtures(f)
	for _, b := range files {
		m := df213Meta(f, b)
		for i, l := range m.selLeaves() {
			c := &m.groups[0].cols[i]
			if c.size < 1<<12 {
				f.Add(b[c.off:][:c.size], c.codec, c.values, byte(l.t.phys), byte(l.t.tlen), byte(l.t.maxDef), byte(7))
			}
		}
	}
	f.Fuzz(func(t *testing.T, b []byte, codec, values int64, phys, tlen, def, step byte) {
		ty := selType{phys: int(phys % 8), tlen: int(tlen), maxDef: int(def % 4)}
		if values < 1 || values > 1<<12 || len(b) > 1<<16 || ty.phys == repPQTFixedLen && tlen == 0 {
			return
		}
		leaf := relLeaf{t: ty}
		switch ty.phys {
		case repPQTBoolean:
			leaf.typ.Kind = TypedBool
		case repPQTInt32:
			leaf.typ.Kind = TypedInt32
		case repPQTInt64:
			leaf.typ.Kind = TypedInt64
		case repPQTInt96:
			leaf.typ.Kind, leaf.unit = TypedTimestamp, -2
		case repPQTFloat:
			leaf.typ.Kind = TypedFloat32
		case repPQTDouble:
			leaf.typ.Kind = TypedFloat64
		default:
			leaf.typ.Kind = TypedBinary
		}
		c := &relColumn{r: bytes.NewReader(b), leaf: leaf, typ: leaf.typ, form: relForm(leaf.typ), codec: codec, end: int64(len(b)), rows: values, dictN: -1, last: -1, name: "x"}
		var out RelCol
		var states []TypedState
		var got [][]byte
		var err error
		for at := int64(0); at < values && err == nil; {
			n := int(min(values-at, int64(step)+1))
			if err = c.fill(&out, &states, at, relAll(n), n); err != nil {
				break
			}
			for r := range int32(n) {
				var v []byte
				if out.At(r) {
					v = []byte{}
					switch c.form {
					case 'i':
						v = binary.LittleEndian.AppendUint64(v, uint64(out.I[r]))
					case 'f':
						v = binary.LittleEndian.AppendUint64(v, math.Float64bits(out.F[r]))
					default:
						v = append(v, out.Bytes(r)...)
					}
				}
				got = append(got, v)
			}
			at += int64(n)
		}
		file := &repPQFile{Size: int64(len(b)), lim: repStructuredParquetLimits()}
		file.Columns = []repPQColumn{{Path: []string{"x"}, Phys: ty.phys, TypeLen: ty.tlen, MaxDef: ty.maxDef}}
		flat, ferr := pqDecodeFlat(bytes.NewReader(b), file, &repPQChunk{Codec: int(codec), NumValues: values, Start: 0, End: int64(len(b)), TotalComp: int64(len(b))})
		if err != nil {
			return // this one may refuse more: a checksum, a time without a microsecond
		}
		if ferr != nil {
			if step == 255 && os.Getenv("DF256_STRICT") != "" {
				t.Fatal(ferr)
			}
			return // or that one: what follows the last page that is needed is not read here
		}
		k := 0
		for r := range flat.rows {
			v := flat.value(r, &k)
			if (v == nil) != (got[r] == nil) {
				t.Fatalf("row %d: %x, want %x", r, got[r], v)
			}
			if v == nil {
				continue
			}
			w := got[r]
			switch ty.phys {
			case repPQTByteArr:
				v = v[4:]
			case repPQTBoolean:
				w = w[:1]
			case repPQTInt32:
				w = w[:4]
			case repPQTInt96:
				x := (int64(binary.LittleEndian.Uint32(v[8:]))-2440588)*86400e6 + int64(binary.LittleEndian.Uint64(v))/1000
				v = binary.LittleEndian.AppendUint64(nil, uint64(x))
			case repPQTFloat:
				x := math.Float32frombits(binary.LittleEndian.Uint32(v))
				if v = binary.LittleEndian.AppendUint64(nil, math.Float64bits(float64(x))); x != x {
					continue
				}
			}
			if !bytes.Equal(w, v) {
				t.Fatalf("row %d: %x, want %x", r, w, v)
			}
		}
	})
}

// One relation under many scans, each alone in its state; and below an owner's prefix only what is the owner's.
func TestDF256Concurrent(t *testing.T) {
	s := df163Open(t, t.TempDir())
	id := df256Tree(t, s, map[string][]byte{"a.parquet": df242Rows{0, 3000, 6, "a", 5}.bytes(), "b.parquet": df242Rows{3000, 2000, 2, "b", 0}.bytes()})
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: id}))
	defer rel.Close()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 6 {
				lo := 400 * ((i + k) % 11)
				o := RelScanOptions{Columns: []string{"cat", "id"}, Where: df256Where(fmt.Sprintf("id >= %d and cat in ('a', 'b')", lo)), Workers: 1 + i%4, Batch: 10 + 97*i, Facts: []string{"", "make", "none"}[k%3]}
				op, err := rel.Scan(o)
				if err != nil {
					t.Error(err)
					return
				}
				if i%4 == 3 {
					op = RelLimit(op, 0, 700)
				}
				n, want := 0, int64(lo)
				for {
					b, err := op.Next(context.Background())
					if err != nil {
						t.Error(err)
					}
					if b == nil || err != nil {
						break
					}
					for _, r := range b.Places() {
						cat := "a"
						if want >= 3000 {
							cat = "b"
						}
						if b.Cols[1].I[r] != want || string(b.Cols[0].Bytes(r)) != cat {
							t.Errorf("row %v is %d, want %d", b.Row(r), b.Cols[1].I[r], want)
							return
						}
						want++
						n++
					}
				}
				if all := 5000 - lo; n != all && !(i%4 == 3 && n == min(700, all)) {
					t.Errorf("%d rows from %d", n, lo)
				}
				op.Close()
			}
		}()
	}
	wg.Wait()
	c := df145Serve(t, s)
	df231Owner(t, s, "team")
	team := df231At(c, "team")
	ask := func(at syncClientConfig, f RelFrom) error {
		_, err := df239Call(at, "POST", zeros3RecordsPrefix+"relation", nil, &RelRequest{Version: relVersion, From: f, Limit: 1}, nil)
		return err
	}
	recs := must2(s.RecordsCreate(""))
	from := RelFrom{Kind: "records", ID: recs.ID, Fields: df247Fields}
	mustOK(t, ask(c, RelFrom{Kind: "tree", ID: id}))
	mustOK(t, ask(c, from))
	for _, f := range []RelFrom{{Kind: "tree", ID: id}, {Kind: "table", ID: id}, from} {
		if err := ask(team, f); err == nil {
			t.Errorf("%+v is read by another owner", f)
		}
	}
}
