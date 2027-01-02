package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// df244Val is a value of the independent model: its JSON text as a reader must give it, and what it orders by.
type df244Val struct {
	json string
	num  *big.Int // integers, timestamps (microseconds), decimals (unscaled)
	f    float64
	s    string
}

// df244Cmp is the order of values of one type, without the code under test: integers as integers, floats by sign, magnitude and NaN
// last with -0 before +0, text and binary as bytes.
func df244Cmp(kind string, a, b df244Val) int {
	switch {
	case a.num != nil:
		return a.num.Cmp(b.num)
	case strings.HasPrefix(kind, "float"):
		rank := func(f float64) int { return b2i(f != f) }
		if c := cmp.Compare(rank(a.f), rank(b.f)); c != 0 || a.f != a.f {
			return c
		}
		if a.f == 0 && b.f == 0 {
			return cmp.Compare(b2i(math.Signbit(b.f)), b2i(math.Signbit(a.f)))
		}
		return cmp.Compare(a.f, b.f)
	}
	return strings.Compare(a.s, b.s)
}

// df244Gen makes values of a type, edges often.
func df244Gen(r *rand.Rand, kind string) df244Val {
	integer := func(lo, hi *big.Int) df244Val {
		n := new(big.Int)
		switch r.IntN(6) {
		case 0:
			n.Set(lo)
		case 1:
			n.Set(hi)
		case 2:
			n.SetInt64(int64(r.IntN(5) - 2))
		case 3: // around a power of two, where the number of bytes changes
			n.Lsh(big.NewInt(1), uint(r.IntN(hi.BitLen())))
			n.Add(n, big.NewInt(int64(r.IntN(3)-1)))
			if r.IntN(2) == 0 {
				n.Neg(n)
			}
		default:
			n.SetInt64(r.Int64N(1 << 20))
		}
		if n.Cmp(lo) < 0 || n.Cmp(hi) > 0 {
			n.SetInt64(7)
		}
		return df244Val{num: n, json: n.String()}
	}
	two := func(bits int, minus int64) *big.Int {
		n := new(big.Int).Lsh(big.NewInt(1), uint(bits))
		return n.Sub(n, big.NewInt(minus))
	}
	switch kind {
	case "int32":
		return integer(new(big.Int).Neg(two(31, 0)), two(31, 1))
	case "int64":
		return integer(new(big.Int).Neg(two(63, 0)), two(63, 1))
	case "uint32":
		return integer(big.NewInt(0), two(32, 1))
	case "uint64":
		return integer(big.NewInt(0), two(64, 1))
	case "bool":
		b := r.IntN(2)
		return df244Val{num: big.NewInt(int64(b)), json: fmt.Sprint(b == 1)}
	case "float64", "float32":
		fixed := []struct {
			f float64
			j string
		}{{math.NaN(), `"NaN"`}, {math.Inf(1), `"Infinity"`}, {math.Inf(-1), `"-Infinity"`}, {0, "0.0"}, {math.Copysign(0, -1), "-0.0"}, {17.75, "17.75"}, {-2.5, "-2.5"},
			{1e21, "1e+21"}, {3, "3.0"}, {0.5, "0.5"}}
		if x := r.IntN(2 * len(fixed)); x < len(fixed) {
			return df244Val{f: fixed[x].f, json: fixed[x].j}
		}
		if kind == "float32" {
			f := float64(r.IntN(1<<20)) / 64
			b, _ := json.Marshal(float32(f))
			if !bytes.ContainsAny(b, ".e") {
				b = append(b, ".0"...)
			}
			return df244Val{f: f, json: string(b)}
		}
		f := []float64{float64(r.IntN(1e6)) / 100, r.Float64(), float64(r.Int64N(1 << 60)), 1 / float64(1+r.IntN(1000))}[r.IntN(4)]
		b, _ := json.Marshal(f)
		if !bytes.ContainsAny(b, ".e") {
			b = append(b, ".0"...)
		}
		return df244Val{f: f, json: string(b)}
	case "text", "binary":
		n := []int{0, 1, 3, 20, 200, 900, 3000, 40000}[min(7, r.IntN(20))]
		if r.IntN(3) > 0 {
			n = r.IntN(6)
		}
		b := make([]byte, n)
		for i := range b {
			b[i] = []byte{0, 1, 'a', 'b', 'z', 0x7f}[r.IntN(6)]
			if kind == "binary" && r.IntN(3) == 0 {
				b[i] = byte(r.IntN(256))
			}
		}
		s := string(b)
		if kind == "text" {
			if r.IntN(4) == 0 {
				s += "é漢😀"
			}
			j, _ := json.Marshal(s)
			return df244Val{s: s, json: string(j)}
		}
		return df244Val{s: s, json: `"` + base64.StdEncoding.EncodeToString(b) + `"`}
	case "timestamp":
		at := time.Date(1+r.IntN(9999), time.Month(1+r.IntN(12)), 1+r.IntN(28), r.IntN(24), r.IntN(60), r.IntN(60), r.IntN(3)*r.IntN(1e6)%1e6*1000, time.UTC)
		us := new(big.Int).Add(new(big.Int).Mul(big.NewInt(at.Unix()), big.NewInt(1e6)), big.NewInt(int64(at.Nanosecond()/1000)))
		return df244Val{num: us, json: at.Format(`"2006-01-02T15:04:05.999999Z"`)}
	}
	var p, q int
	if _, err := fmt.Sscanf(kind, "decimal(%d,%d)", &p, &q); err != nil {
		panic(kind)
	}
	n := new(big.Int)
	for range r.IntN(p + 1) {
		n.Add(n.Mul(n, big.NewInt(10)), big.NewInt(int64(r.IntN(10))))
	}
	if r.IntN(2) == 0 {
		n.Neg(n)
	}
	s := new(big.Int).Abs(n).String()
	if q > 0 {
		s = strings.Repeat("0", max(0, q+1-len(s))) + s
		s = s[:len(s)-q] + "." + s[len(s)-q:]
	}
	if n.Sign() < 0 {
		s = "-" + s
	}
	return df244Val{num: n, json: `"` + s + `"`}
}

var df244Kinds = []string{"int32", "int64", "uint32", "uint64", "bool", "float32", "float64", "text", "binary", "timestamp", "decimal(5,2)", "decimal(38,0)", "decimal(38,38)", "decimal(18,4)"}

func df244Type(t *testing.T, kind string) (x TypedType) {
	t.Helper()
	mustOK(t, x.UnmarshalText([]byte(kind)))
	return x
}

// The code of a key orders as its values do, for every type and for tuples of several; it reads back exactly; integers of
// different widths and signs share one order; a prefix bounds just the rows that have it.
func TestDF244Order(t *testing.T) {
	r := rand.New(rand.NewPCG(244, 1))
	for _, kind := range df244Kinds {
		typ := df244Type(t, kind)
		var vals []df244Val
		var codes [][]byte
		for range 300 {
			v := df244Gen(r, kind)
			x, err := typ.parse(json.RawMessage(v.json))
			mustOK(t, err)
			c := TypedAppendOrder(nil, typ, &x)
			y, rest, ok := typedReadOrder(c, typ)
			if !ok || len(rest) != 0 || !typ.equal(&x, &y) || string(typ.appendJSON(nil, &y)) != v.json {
				t.Fatalf("%s: %s reads back as %s", kind, v.json, typ.appendJSON(nil, &y))
			}
			vals, codes = append(vals, v), append(codes, c)
		}
		for i := range vals {
			for j := range vals {
				if want, got := df244Cmp(kind, vals[i], vals[j]), bytes.Compare(codes[i], codes[j]); want != got {
					t.Fatalf("%s: %s and %s compare %d, their codes %d", kind, vals[i].json, vals[j].json, want, got)
				}
			}
			if bytes.Compare(codes[i], []byte{2}) <= 0 || codes[i][0] == 0xff {
				t.Fatalf("%s: a value does not order after null and before ff", kind)
			}
		}
	}
	i32, u64 := df244Type(t, "int32"), df244Type(t, "uint64")
	a, b, c := TypedInt(-1), TypedInt(70000), TypedUint(70001)
	if x, y, z := TypedAppendOrder(nil, i32, &a), TypedAppendOrder(nil, i32, &b), TypedAppendOrder(nil, u64, &c); bytes.Compare(x, y) >= 0 || bytes.Compare(y, z) >= 0 {
		t.Fatal("integers of two types do not share an order")
	}
	// Tuples: (text, int64, binary) against the model, and every prefix as a range.
	s := newTestStore(t)
	x := df244Schema(t, `{"fields":[{"name":"a","type":"text"},{"name":"b","type":"int64"},{"name":"c","type":"binary"}],"key":["a","c","b"]}`)
	id := must2(s.TypedCreate(x, "")).ID
	var b0 TypedBatch
	type key struct{ a, c, b df244Val }
	keys := map[string]key{}
	for range 400 {
		k := key{df244Val{s: []string{"", "a", "a\x00", "a\x00b", "ab", "\x01"}[r.IntN(6)]}, df244Val{s: []string{"", "\x00", "\x00\xff", "\xff", "q"}[r.IntN(5)]}, df244Gen(r, "int64")}
		if n := fmt.Sprintf("%q %q %s", k.a.s, k.c.s, k.b.json); keys[n].b.num == nil {
			keys[n] = k
			b0.Ops = append(b0.Ops, TypedOp{Op: "insert", Key: []TypedValue{TypedBytes(k.a.s), TypedBytes(k.c.s), TypedInt(k.b.num.Int64())}})
		}
	}
	must2(s.TypedCommit(id, &b0))
	sorted := slices.SortedFunc(maps.Values(keys), func(x, y key) int {
		return cmp.Or(strings.Compare(x.a.s, y.a.s), strings.Compare(x.c.s, y.c.s), x.b.num.Cmp(y.b.num))
	})
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	scan := func(q TypedScan) (out []string) {
		t.Helper()
		must2(rd.Scan(q, func(r *TypedRow) error {
			out = append(out, fmt.Sprintf("%q %q %d", r.Values[0].B, r.Values[2].B, r.Values[1].Int()))
			return nil
		}))
		return out
	}
	want := func(keep func(key) bool) (out []string) {
		for _, k := range sorted {
			if keep(k) {
				out = append(out, fmt.Sprintf("%q %q %s", k.a.s, k.c.s, k.b.json))
			}
		}
		return out
	}
	if !slices.Equal(scan(TypedScan{}), want(func(key) bool { return true })) {
		t.Fatal("tuples are not in the order of the model")
	}
	for _, a := range []string{"", "a", "a\x00", "ab", "zz"} {
		if got := scan(TypedScan{Prefix: []TypedValue{TypedBytes(a)}}); !slices.Equal(got, want(func(k key) bool { return k.a.s == a })) {
			t.Fatalf("prefix %q: %q", a, got)
		}
		if got := scan(TypedScan{From: []TypedValue{TypedBytes(a)}, To: []TypedValue{TypedBytes("ab"), TypedBytes("\x00")}}); !slices.Equal(got,
			want(func(k key) bool { return k.a.s >= a && (k.a.s < "ab" || k.a.s == "ab" && k.c.s < "\x00") })) {
			t.Fatalf("range from %q: %q", a, got)
		}
		for _, c := range []string{"", "\x00", "\xff"} {
			if got := scan(TypedScan{Prefix: []TypedValue{TypedBytes(a), TypedBytes(c)}}); !slices.Equal(got, want(func(k key) bool { return k.a.s == a && k.c.s == c })) {
				t.Fatalf("prefix %q %q: %q", a, c, got)
			}
		}
	}
}

func df244Schema(t testing.TB, s string) *TypedSchema {
	t.Helper()
	x := &TypedSchema{}
	if err := x.UnmarshalJSON([]byte(s)); err != nil {
		t.Fatal(err)
	}
	return x
}

// df244Model is an independent typed collection: fields by name as the last schema has them, rows by their key's JSON.
type df244Field struct {
	name, kind string
	null, opt  bool
	def        string // JSON; "": none
}

type df244Row struct {
	key  []df244Val
	vals map[string]string // field name: JSON; absent: missing
}

type df244Model struct {
	keys   []df244Field
	fields []df244Field
	rows   map[string]df244Row
}

func (m *df244Model) clone() *df244Model {
	c := &df244Model{slices.Clone(m.keys), slices.Clone(m.fields), map[string]df244Row{}}
	for k, r := range m.rows {
		c.rows[k] = df244Row{r.key, maps.Clone(r.vals)}
	}
	return c
}

func (m *df244Model) sorted() []df244Row {
	return slices.SortedFunc(maps.Values(m.rows), func(a, b df244Row) int {
		for i := range a.key {
			if c := df244Cmp(m.keys[i].kind, a.key[i], b.key[i]); c != 0 {
				return c
			}
		}
		return 0
	})
}

// json is a row as a read must give it: fields in the order of names.
func (m *df244Model) json(r df244Row, names []string) string {
	var out []string
	for _, n := range names {
		v, ok := r.vals[n]
		if i := slices.IndexFunc(m.keys, func(f df244Field) bool { return f.name == n }); i >= 0 {
			v, ok = r.key[i].json, true
		}
		if ok {
			q, _ := json.Marshal(n)
			out = append(out, string(q)+":"+v)
		}
	}
	return "{" + strings.Join(out, ",") + "}"
}

func (m *df244Model) names(s *TypedSchema) (out []string) {
	for _, f := range s.Fields {
		out = append(out, f.Name)
	}
	return out
}

// df244Check compares a generation with its model: both directions, pages, projections, point reads, and the collection's own check.
func df244Check(t *testing.T, s *Store, id string, gen uint64, m *df244Model, r *rand.Rand) {
	t.Helper()
	rd, err := s.TypedOpen(id, gen)
	mustOK(t, err)
	defer rd.Close()
	sorted := m.sorted()
	all := m.names(rd.Schema())
	if len(all) != len(m.keys)+len(m.fields) || rd.Root().Rows != int64(len(sorted)) {
		t.Fatalf("generation %d: %d fields, %d rows; the model %d and %d", gen, len(all), rd.Root().Rows, len(m.keys)+len(m.fields), len(sorted))
	}
	for pass := range 4 {
		q := TypedScan{Reverse: pass%2 == 1}
		names := all
		if pass > 1 {
			names = slices.Clone(all)
			r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
			names = names[:1+r.IntN(len(names))]
			q.Fields, q.Limit = names, 1+r.IntN(40)
		}
		sel := must2(rd.pick(q.Fields, false))
		var got []string
		for page := 0; ; page++ {
			st, err := rd.Scan(q, func(x *TypedRow) error { got = append(got, string(sel.rowJSON(nil, x))); return nil })
			mustOK(t, err)
			if q.After = st.Next; q.After == "" {
				break
			}
		}
		if len(got) != len(sorted) {
			t.Fatalf("generation %d, pass %d: %d rows, the model %d", gen, pass, len(got), len(sorted))
		}
		for i := range got {
			w := sorted[i]
			if q.Reverse {
				w = sorted[len(sorted)-1-i]
			}
			if want := m.json(w, names); got[i] != want {
				t.Fatalf("generation %d, pass %d, row %d:\n%.400s\nthe model:\n%.400s", gen, pass, i, got[i], want)
			}
		}
	}
	sel := must2(rd.pick(nil, false))
	for i, w := range sorted {
		if i%9 != 0 {
			continue
		}
		key := make([]TypedValue, len(w.key))
		for k := range key {
			key[k] = must2(df244Type(t, m.keys[k].kind).parse(json.RawMessage(w.key[k].json)))
		}
		x, ok, err := rd.Get(key, nil, false)
		mustOK(t, err)
		if !ok || string(sel.rowJSON(nil, x)) != m.json(w, all) {
			t.Fatalf("generation %d: get of %s", gen, m.json(w, all))
		}
	}
	st, err := s.TypedCheck(id, gen)
	mustOK(t, err)
	if st.Rows != int64(len(sorted)) {
		t.Fatalf("generation %d: check counts %d rows", gen, st.Rows)
	}
}

// Random batches and schema changes against the model: every generation reads as it was written, whatever came after, here, after a reopen and
// in a store that imported it; put, insert, update, unset, delete; defaults, nulls and missing fields; large values.
func TestDF244Model(t *testing.T) {
	for seed := range uint64(4) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 244))
			dir := t.TempDir()
			s := must2(OpenStore(dir))
			m := &df244Model{rows: map[string]df244Row{}}
			js := typedSchemaJSON{}
			name := func(i int) string {
				return []string{"n", "ключ ", "with \"quotes\" ", "Ω", "a.b "}[i%5] + fmt.Sprint(i)
			}
			n := 0
			add := func(f df244Field) typedFieldJSON {
				j := typedFieldJSON{Name: f.name, Type: df244Type(t, f.kind), Nullable: f.null, Optional: f.opt}
				if f.def != "" {
					j.Default = json.RawMessage(f.def)
				}
				return j
			}
			for range 1 + r.IntN(3) {
				k := df244Field{name: name(n), kind: df244Kinds[r.IntN(len(df244Kinds))]}
				m.keys = append(m.keys, k)
				js.Fields, js.Key, n = append(js.Fields, add(k)), append(js.Key, k.name), n+1
			}
			field := func() df244Field {
				f := df244Field{name: name(n), kind: df244Kinds[r.IntN(len(df244Kinds))], null: r.IntN(2) == 0, opt: r.IntN(2) == 0}
				if r.IntN(3) == 0 {
					for f.def == "" || len(f.def) > 900 {
						f.def = df244Gen(r, f.kind).json
					}
				} else if f.null && r.IntN(4) == 0 {
					f.def = "null"
				}
				n++
				return f
			}
			for range 1 + r.IntN(12) {
				f := field()
				m.fields = append(m.fields, f)
				js.Fields = append(js.Fields, add(f))
			}
			root, err := s.TypedCreate(df244Schema(t, string(must2(json.Marshal(js)))), "")
			mustOK(t, err)
			id := root.ID
			models := map[uint64]*df244Model{1: m.clone()}
			value := func(f df244Field) (string, bool) {
				switch x := r.IntN(8); {
				case x == 0 && f.null:
					return "null", true
				case x == 1 && f.opt:
					return "", false
				}
				return df244Gen(r, f.kind).json, true
			}
			for step := range 14 {
				var b TypedBatch
				if step%3 == 2 {
					for range 1 + r.IntN(3) {
						switch x := r.IntN(5); {
						case x == 0 && len(m.fields) > 1: // drop
							i := r.IntN(len(m.fields))
							b.Evolve = append(b.Evolve, TypedChange{Op: "drop", Name: m.fields[i].name})
							for _, w := range m.rows {
								delete(w.vals, m.fields[i].name)
							}
							m.fields = slices.Delete(m.fields, i, i+1)
						case x == 1: // rename
							f := &m.fields[r.IntN(len(m.fields))]
							to := "r" + name(n)
							n++
							b.Evolve = append(b.Evolve, TypedChange{Op: "rename", Name: f.name, To: to})
							for _, w := range m.rows {
								if v, ok := w.vals[f.name]; ok {
									w.vals[to] = v
									delete(w.vals, f.name)
								}
							}
							f.name = to
						case x == 2: // widen, loosen, another default
							f := &m.fields[r.IntN(len(m.fields))]
							c := TypedChange{Op: "alter", Name: f.name, Nullable: r.IntN(2) == 0, Optional: r.IntN(2) == 0}
							if w, ok := map[string]string{"int32": "int64", "uint32": "uint64", "decimal(5,2)": "decimal(18,2)"}[f.kind]; ok {
								typ := df244Type(t, w)
								c.Type, f.kind = &typ, w
							}
							f.null, f.opt = f.null || c.Nullable, f.opt || c.Optional
							if d := df244Gen(r, f.kind).json; r.IntN(2) == 0 && len(d) < 900 {
								c.Default, f.def = json.RawMessage(d), d
							}
							b.Evolve = append(b.Evolve, c)
						default: // add: old rows get the default, or null, or lack it
							f := field()
							if !f.null && !f.opt && f.def == "" {
								f.opt = true
							}
							j := add(f)
							b.Evolve = append(b.Evolve, TypedChange{Op: "add", Field: &j})
							old := f.def
							if old == "" && !f.opt {
								old = "null"
							}
							if old != "" {
								for _, w := range m.rows {
									w.vals[f.name] = old
								}
							}
							m.fields = append(m.fields, f)
						}
					}
				}
				seen := map[string]bool{}
				for range r.IntN([]int{300, 12, 12}[min(step, 2)]) {
					w := df244Row{vals: map[string]string{}}
					present := len(m.rows) > 0 && r.IntN(3) > 0
					if present {
						keys := slices.Sorted(maps.Keys(m.rows))
						w.key = m.rows[keys[r.IntN(len(keys))]].key
					} else {
						for _, k := range m.keys {
							v := df244Gen(r, k.kind)
							for len(v.s) > 400 { // a key is bounded
								v = df244Gen(r, k.kind)
							}
							w.key = append(w.key, v)
						}
					}
					kj := make([]string, len(w.key))
					for i := range kj {
						kj[i] = w.key[i].json
					}
					k := strings.Join(kj, ",")
					old, had := m.rows[k]
					if seen[k] {
						continue
					}
					seen[k] = true
					obj := map[string]json.RawMessage{}
					for i, f := range m.keys {
						obj[f.name] = json.RawMessage(kj[i])
					}
					op := map[string]any{"row": obj}
					switch x := r.IntN(6); {
					case had && x == 0:
						delete(m.rows, k)
						b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"delete","key":[%s],"if":"present"}`, k)))
						continue
					case had && x < 4: // update, with a condition on what it had
						op["op"] = "update"
						w.vals = maps.Clone(old.vals)
						var unset []string
						where := map[string]json.RawMessage{}
						for _, f := range m.fields {
							if v, ok := old.vals[f.name]; ok && r.IntN(4) == 0 {
								where[f.name] = json.RawMessage(v)
							}
							if r.IntN(3) > 0 {
								continue
							}
							if v, ok := value(f); ok {
								w.vals[f.name], obj[f.name] = v, json.RawMessage(v)
							} else {
								delete(w.vals, f.name)
								unset = append(unset, f.name)
							}
						}
						op["unset"], op["where"] = unset, where
						if unset == nil {
							delete(op, "unset")
						}
					default:
						if op["op"] = "put"; !had {
							op["op"] = "insert"
						}
						for _, f := range m.fields {
							if v, ok := value(f); ok {
								w.vals[f.name], obj[f.name] = v, json.RawMessage(v)
							} else if f.def != "" { // left out: the default
								w.vals[f.name] = f.def
							}
						}
					}
					m.rows[k] = w
					b.Raw = append(b.Raw, must2(json.Marshal(op)))
				}
				if len(b.Raw) == 0 && len(b.Evolve) == 0 {
					continue
				}
				if len(b.Evolve) > 0 { // names and types as the batch leaves them
					x := must2(s.TypedOpen(id, 0))
					b.Schema = hex.EncodeToString(x.Schema().hash[:])
					x.Close()
				}
				res, err := s.TypedCommit(id, &b)
				if err != nil {
					t.Fatalf("step %d: %v", step, err)
				}
				models[res.Root.Gen] = m.clone()
			}
			for g, m := range models {
				df244Check(t, s, id, g, m, r)
			}
			mustOK(t, s.Close())
			s = must2(OpenStore(dir))
			defer s.Close()
			var b bytes.Buffer
			must2(s.RecordsExport(&b, id, 0, 0))
			d := newTestStore(t)
			must2(d.RecordsImport(bytes.NewReader(b.Bytes()), false))
			for g, m := range models {
				df244Check(t, d, id, g, m, r)
				if x, y := must2(s.RecordsRootAt(id, g)), must2(d.RecordsRootAt(id, g)); x.Commitment() != y.Commitment() {
					t.Fatalf("generation %d: another commitment", g)
				}
			}
			if v := must2(s.Verify(true)); !v.OK() {
				t.Fatalf("verify: %+v", v.Issues)
			}
			df244Diffs(t, s, id, models)
			if df244Model1 != nil {
				df244Model1(t, s, id, b.Bytes(), slices.Sorted(maps.Keys(models)))
			}
		})
	}
}

// df244Diffs: a diff of two generations lists just the rows whose values differ, where their schema is the same.
func df244Diffs(t *testing.T, s *Store, id string, models map[uint64]*df244Model) {
	t.Helper()
	gens := slices.Sorted(maps.Keys(models))
	for i := 1; i < len(gens); i++ {
		a, b := must2(s.RecordsRootAt(id, gens[i-1])), must2(s.RecordsRootAt(id, gens[i]))
		if a.Schema != b.Schema {
			continue
		}
		ma, mb := models[gens[i-1]], models[gens[i]]
		names := slices.Collect(func(yield func(string) bool) {
			for _, f := range mb.fields {
				if !yield(f.name) {
					return
				}
			}
		})
		want := 0
		for k, r := range mb.rows {
			if old, ok := ma.rows[k]; !ok || ma.json(old, names) != mb.json(r, names) {
				want++
			}
		}
		for k := range ma.rows {
			if _, ok := mb.rows[k]; !ok {
				want++
			}
		}
		got := 0
		must3 := func(_, _ *RecordsRoot, err error) { mustOK(t, err) }
		must3(s.TypedDiff(id, a.Gen, "", b.Gen, nil, false, func(c *TypedRowChange) error { got++; return nil }))
		if got != want {
			t.Fatalf("diff %d..%d: %d rows, the model %d", a.Gen, b.Gen, got, want)
		}
	}
}

// df244Model1, when the lab sets it, gets each collection of TestDF244Model with its export.
var df244Model1 func(t *testing.T, s *Store, id string, export []byte, gens []uint64)

const df244Orders = `{"fields":[{"name":"id","type":"int64"},{"name":"who","type":"text"},{"name":"total","type":"decimal(12,2)","nullable":true},
 {"name":"n","type":"int32","default":1},{"name":"rate","type":"float64","optional":true},{"name":"at","type":"timestamp","optional":true,"nullable":true},{"name":"body","type":"text","optional":true},
 {"name":"img","type":"binary","optional":true}],"key":["id"]}`

func df244Put(t *testing.T, s *Store, id string, ops ...string) *TypedBatchResult {
	t.Helper()
	b := TypedBatch{}
	for _, o := range ops {
		b.Raw = append(b.Raw, json.RawMessage(o))
	}
	return must2(s.TypedCommit(id, &b))
}

func df244Get(t *testing.T, s *Store, id string, gen uint64, key int64) string {
	t.Helper()
	rd := must2(s.TypedOpen(id, gen))
	defer rd.Close()
	r, ok, err := rd.Get([]TypedValue{TypedInt(key)}, nil, false)
	mustOK(t, err)
	if !ok {
		return ""
	}
	return string(must2(rd.pick(nil, false)).rowJSON(nil, r))
}

// What is not a value of the schema is refused with nothing written, and nothing is changed silently to fit: overflow, digits a type cannot
// hold, text that is not UTF-8, unknown and repeated names, keys without a value, conditions that do not hold.
func TestDF244Refusals(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	df244Put(t, s, id, `{"op":"insert","row":{"id":1,"who":"a","total":"1.50","at":null}}`, `{"op":"insert","row":{"id":2,"who":"b","total":null,"rate":-0.0}}`)
	if got := df244Get(t, s, id, 0, 1); got != `{"id":1,"who":"a","total":"1.50","n":1,"at":null}` {
		t.Fatal(got)
	}
	head := must2(s.RecordsRootAt(id, 0))
	row := func(x string) string { return `{"op":"put","row":{"id":9,"who":"x","total":null` + x + `}}` }
	for _, c := range []struct {
		op  string
		err error
	}{
		{row(`,"n":2147483648`), errRecords}, {row(`,"n":1.0`), errRecords}, {row(`,"n":1e3`), errRecords}, {row(`,"n":"+5"`), errRecords}, {row(`,"n":true`), errRecords}, {row(`,"n":null`), errRecords},
		{row(`,"rate":1e999`), errRecords}, {row(`,"rate":"inf"`), errRecords}, {row(`,"rate":"0x1p3"`), errRecords}, {row(`,"rate":null`), errRecords},
		{row(`,"at":"2024-02-30T00:00:00Z"`), errRecords}, {row(`,"at":"2024-01-01T00:00:00.0000001Z"`), errRecords}, {row(`,"at":"2024-01-01T00:00:00"`), errRecords}, {row(`,"at":17`), errRecords},
		{row(`,"at":"2024-01-01T00:00:00.1234560001Z"`), errRecords}, {row(`,"body":"\ud800"`), errRecords}, {row(`,"body":"\udc00\ud800"`), errRecords}, {row(`,"body":"x\udc00"`), errRecords}, {row(`,"id":10`), errRecords}, {row(`,"body":"\\\ud800"`), errRecords}, {row(",\"body\":\"\xff\""), errRecords}, {row(`,"body":5`), errRecords},
		{row(`,"img":"AAE"`), errRecords}, {row(`,"img":"AAF="`), errRecords}, {row(`,"nope":1`), errRecords}, {row(`,"who":"y"`), errRecords},
		{`{"op":"put","row":{"id":9,"who":"x","total":"1.505"}}`, errRecords}, {`{"op":"put","row":{"id":9,"who":"x","total":"10000000000"}}`, errRecords}, {`{"op":"put","row":{"id":9,"who":"x","total":1e2}}`, errRecords},
		{`{"op":"put","row":{"id":9,"who":"x"}}`, errRecords}, {`{"op":"put","row":{"who":"x","total":null}}`, errRecords}, {`{"op":"put","row":{"id":null,"who":"x","total":null}}`, errRecords},
		{`{"op":"put","row":{"id":9223372036854775808,"who":"x","total":null}}`, errRecords}, {`{"op":"put","row":[9]}`, errRecords}, {`{"op":"put"}`, errRecords}, {`{"op":"merge","row":{"id":9}}`, errRecords}, {`{"op":"delete","key":[1],"key":[2]}`, errRecords}, {`{"op":"delete","key":[1],"note":"x"}`, errRecords}, {`[1]`, errRecords},
		{`{"op":"delete","key":[1,2]}`, errRecords}, {`{"op":"delete","key":["1x"]}`, errRecords}, {`{"op":"check","key":[1]}`, errRecords}, {`{"op":"update","row":{"id":1},"unset":["who"]}`, errRecords},
		{`{"op":"update","row":{"id":1,"n":2},"unset":["n"]}`, errRecords}, {`{"op":"delete","key":[1],"row":{"id":1}}`, errRecords},
		{`{"op":"insert","row":{"id":1,"who":"x","total":null}}`, errRecordsCheck}, {`{"op":"update","row":{"id":9,"n":2}}`, errRecordsCheck}, {`{"op":"check","key":[1],"where":{"total":"1.51"}}`, errRecordsCheck},
		{`{"op":"check","key":[1],"if":"absent"}`, errRecordsCheck}, {`{"op":"delete","key":[9],"where":{"who":"a"}}`, errRecordsCheck}, {`{"op":"check","key":[2],"where":{"rate":0.0}}`, errRecordsCheck},
	} {
		b := TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"id":77,"who":"other","total":"1"}}`), json.RawMessage(c.op)}}
		if _, err := s.TypedCommit(id, &b); !errors.Is(err, c.err) {
			t.Errorf("%s: %v", c.op, err)
		}
		if h := must2(s.RecordsRootAt(id, 0)); h.Commitment() != head.Commitment() {
			t.Fatalf("%s: a refused batch wrote a generation", c.op)
		}
	}
	// What holds: -0 as it is, conditions on null, missing and values; an equal row writes nothing, whatever its text looks like.
	res := df244Put(t, s, id, `{"op":"check","key":[1],"where":{"total":1.5,"at":null,"n":1}}`, `{"op":"check","key":[2],"where":{"rate":-0.0,"total":null}}`, `{"op":"check","key":[3],"if":"absent"}`)
	if res.Committed {
		t.Fatalf("checks alone made a generation: %+v", res)
	}
	res = df244Put(t, s, id, `{"op":"put","row":{"total":1.500,"n":1,"who":"\u0061","id":"1","at":null}}`, `{"op":"delete","key":[5]}`)
	if res.Committed || res.Unchanged != 1 || res.Absent != 1 {
		t.Fatalf("an equal row: %+v", res)
	}
	var failed *RecordsFailed
	_, err := s.TypedCommit(id, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"insert","row":{"id":1,"who":"x","total":null}}`)}})
	if !errors.As(err, &failed) || failed.Key != "[1]" {
		t.Fatalf("failed insert: %v", err)
	}
	for _, b := range []TypedBatch{{Expect: 1}, {Schema: strings.Repeat("0", 64)}} {
		b.Raw = []json.RawMessage{json.RawMessage(row(""))}
		if _, err := s.TypedCommit(id, &b); !errors.Is(err, errRecordsConflict) {
			t.Fatalf("another head or schema: %v", err)
		}
	}
	// A typed collection takes no untyped batch; an opaque one is never typed, even with a typed one's very records in it.
	if _, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "\x10x", Value: nil}}}); !errors.Is(err, errRecordsTyped) {
		t.Fatalf("an untyped batch: %v", err)
	}
	plain := must2(s.RecordsCreate("")).ID
	var b RecordBatch
	rd := must2(s.RecordsOpen(id, 0))
	must2(rd.Scan(RecordsScan{Values: true}, func(x Record) error {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: x.Key, Value: x.Value})
		return nil
	}))
	rd.Close()
	pr := must2(s.RecordsCommit(plain, &b)).Root
	if pr.Schema != 0 || pr.Contents() != must2(s.RecordsRootAt(id, 0)).Contents() || binary.LittleEndian.Uint16(pr.raw[8:]) != 1 {
		t.Fatalf("the opaque copy: %+v", pr)
	}
	if _, err := s.TypedOpen(plain, 0); !errors.Is(err, errRecords) {
		t.Fatalf("an opaque collection opened as typed: %v", err)
	}
	if _, err := s.TypedCommit(plain, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(row(""))}}); !errors.Is(err, errRecords) {
		t.Fatalf("a typed batch on an opaque collection: %v", err)
	}
}

// A schema changes only in ways that keep what rows mean; every old generation keeps its schema and its bytes.
func TestDF244Evolution(t *testing.T) {
	s := newTestStore(t)
	for _, bad := range []string{`{"fields":[],"key":[]}`, `{"fields":[{"name":"a","type":"int64"}],"key":[]}`, `{"fields":[{"name":"a","type":"int64"}],"key":["b"]}`,
		`{"fields":[{"name":"a","type":"int64"},{"name":"a","type":"text"}],"key":["a"]}`, `{"fields":[{"name":"a","type":"int64","nullable":true}],"key":["a"]}`,
		`{"fields":[{"name":"a","type":"int64"},{"name":"b","type":"decimal(39,0)"}],"key":["a"]}`, `{"fields":[{"name":"a","type":"int64"},{"name":"b","type":"int32","default":1.5}],"key":["a"]}`,
		`{"fields":[{"name":"a","type":"int64"},{"name":"b","type":"int32","default":null}],"key":["a"]}`, `{"fields":[{"name":"a","type":"int64"},{"name":"b"}],"key":["a"]}`,
		`{"fields":[{"name":"a\n","type":"int64"}],"key":["a\n"]}`, `{"fields":[{"name":"a","type":"int64"}],"key":["a","a"]}`, `{"number":2,"fields":[{"name":"a","type":"int64"}],"key":["a"]}`} {
		x := &TypedSchema{}
		err := x.UnmarshalJSON([]byte(bad))
		if err == nil {
			_, err = s.TypedCreate(x, "")
		}
		if !errors.Is(err, errRecords) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	big := strings.Repeat("large value ", 500)
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"who":"a","total":"1.50","rate":0.1,"body":"`+big+`"}}`, `{"op":"put","row":{"id":2,"who":"b","total":null}}`)
	g2 := must2(s.RecordsRootAt(id, 0))
	before := df244Get(t, s, id, 2, 1)
	evolve := func(c string) (*TypedBatchResult, error) {
		b := TypedBatch{}
		mustOK(t, json.Unmarshal([]byte(c), &b.Evolve))
		return s.TypedCommit(id, &b)
	}
	for _, bad := range []string{`[{"op":"alter","name":"n","type":"uint32"}]`, `[{"op":"alter","name":"n","type":"text"}]`, `[{"op":"alter","name":"total","type":"decimal(14,3)"}]`, `[{"op":"alter","name":"total","type":"decimal(10,2)"}]`,
		`[{"op":"drop","name":"id"}]`, `[{"op":"drop","name":"nope"}]`, `[{"op":"rename","name":"n","to":"who"}]`, `[{"op":"add","field":{"name":"x","type":"int32"}}]`, `[{"op":"add","field":{"name":"n","type":"int32","optional":true}}]`,
		`[{"op":"add","field":{"id":3,"name":"x","type":"int32","optional":true}}]`, `[{"op":"alter","name":"id","nullable":true}]`, `[{"op":"alter","name":"n","default":"x"}]`, `[{"op":"alter","name":"rate","type":"float32"}]`, `[{"op":"swap"}]`} {
		if _, err := evolve(bad); !errors.Is(err, errRecords) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if h := must2(s.RecordsRootAt(id, 0)); h.Gen != 2 {
		t.Fatal("a refused change wrote a generation")
	}
	// Names swap by way of a third; a dropped name comes back as another field, and no old row has a value for it.
	res, err := evolve(`[{"op":"rename","name":"who","to":"t"},{"op":"drop","name":"rate"},{"op":"add","field":{"name":"rate","type":"text","optional":true}},{"op":"rename","name":"n","to":"who"},{"op":"rename","name":"t","to":"n"},
	 {"op":"alter","name":"who","type":"int64","default":5},{"op":"add","field":{"name":"tag","type":"text","default":"none"}},{"op":"add","field":{"name":"z","type":"float64","nullable":true}}]`)
	mustOK(t, err)
	if r := res.Root; r.Schema != 2 || r.Rows != 2 || res.Updated != 0 {
		t.Fatalf("evolved: %+v", r)
	}
	if got := df244Get(t, s, id, 0, 2); got != `{"id":2,"n":"b","total":null,"who":1,"tag":"none","z":null}` {
		t.Fatal(got)
	}
	// The default changes; rows from before the field still have its first one. An update writes the row as the new schema has it.
	must2(evolve(`[{"op":"alter","name":"tag","default":"later"},{"op":"add","field":{"name":"gone","type":"bool","optional":true}},{"op":"drop","name":"gone"}]`))
	df244Put(t, s, id, `{"op":"put","row":{"id":3,"n":"c","total":"2","z":null}}`, `{"op":"update","row":{"id":1,"who":8589934592}}`)
	for key, want := range map[int64]string{1: `{"id":1,"n":"a","total":"1.50","who":8589934592,"body":"` + big + `","tag":"none","z":null}`, 2: `{"id":2,"n":"b","total":null,"who":1,"tag":"none","z":null}`} {
		if got := df244Get(t, s, id, 0, key); got != want {
			t.Fatalf("row %d: %s", key, got)
		}
	}
	if _, err := s.TypedCommit(id, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"id":4,"n":"c","total":"2","z":null}}`)}}); err != nil {
		t.Fatal(err)
	}
	if got := df244Get(t, s, id, 0, 3); !strings.Contains(got, `"tag":"later"`) {
		t.Fatal(got)
	}
	if df244Get(t, s, id, 2, 1) != before || must2(s.RecordsRootAt(id, 2)).Commitment() != g2.Commitment() {
		t.Fatal("an old generation reads differently")
	}
	x := must2(s.TypedOpen(id, 0))
	defer x.Close()
	again := &TypedSchema{}
	mustOK(t, again.UnmarshalJSON(must2(json.Marshal(x.Schema()))))
	if !bytes.Equal(again.raw, x.Schema().raw) { // the IDs of dropped fields too
		t.Fatal("a schema is another one after JSON")
	}
	must2(s.TypedCheck(id, 0))
}

// Large values: rows stay small, a projection does not read them, an update that keeps one does not write it, equal bytes are
// stored once, and a part is read from the chunks that hold it.
func TestDF244Large(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	rng := rand.New(rand.NewPCG(244, 9))
	img := make([]byte, 600<<10)
	for i := range img {
		img[i] = byte(rng.Uint32())
	}
	b64 := base64.StdEncoding.EncodeToString(img)
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"who":"a","total":"1.50","img":"`+b64+`","body":"`+strings.Repeat("b", 2000)+`"}}`, `{"op":"put","row":{"id":2,"who":"b","total":null,"body":"`+strings.Repeat("c", 900)+`"}}`)
	res := df244Put(t, s, id, `{"op":"put","row":{"id":3,"who":"c","total":null,"img":"`+b64+`"}}`)
	if res.ChunksNew != 0 {
		t.Fatalf("equal bytes stored again: %d chunks", res.ChunksNew)
	}
	res = df244Put(t, s, id, `{"op":"update","row":{"id":1,"n":7}}`)
	if res.ChunksNew != 0 || res.NodeBytes > 4<<10 {
		t.Fatalf("an update beside a large value: %d chunks, %d node bytes", res.ChunksNew, res.NodeBytes)
	}
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	st := must2(rd.Scan(TypedScan{Fields: []string{"id", "n", "total"}}, func(*TypedRow) error { return nil }))
	if st.Rows != 3 || st.Large != 0 || st.RowBytes > 1400 {
		t.Fatalf("a projection read %+v", st)
	}
	st = must2(rd.Scan(TypedScan{Sizes: true}, func(r *TypedRow) error {
		if v := r.Values[7]; v.State == TypedUnread && (v.Size != int64(len(img)) || *v.SHA256 != sha256.Sum256(img)) {
			return errors.New("size and digest")
		}
		return nil
	}))
	if st.Large != 0 {
		t.Fatalf("sizes read %+v", st)
	}
	key := []TypedValue{TypedInt(1)}
	for _, c := range [][2]int64{{0, 0}, {0, 1}, {100 << 10, 70 << 10}, {int64(len(img)) - 1, 0}, {int64(len(img)), 0}, {16 << 10, 1}, {5, 1 << 30}} {
		b, size, _, err := rd.Part(key, "img", c[0], c[1])
		mustOK(t, err)
		want := img[c[0]:]
		if c[1] > 0 {
			want = want[:min(int64(len(want)), c[1])]
		}
		if !bytes.Equal(b, want) || size != int64(len(img)) {
			t.Fatalf("part %v: %d bytes", c, len(b))
		}
	}
	if b, size, _, err := rd.Part([]TypedValue{TypedInt(2)}, "body", 890, 20); err != nil || string(b) != strings.Repeat("c", 10) || size != 900 {
		t.Fatalf("part of an inline value: %q %d %v", b, size, err)
	}
	if _, _, _, err := rd.Part(key, "img", int64(len(img))+1, 0); !errors.Is(err, errRecords) {
		t.Fatalf("a part past the end: %v", err)
	}
	if _, _, _, err := rd.Part([]TypedValue{TypedInt(2)}, "img", 0, 0); !errors.Is(err, errNoSuchRecord) {
		t.Fatalf("a part of a missing field: %v", err)
	}
	// Records as the collection's own scan gives them, decoded: rows alone, with the same fields.
	dec := must2(rd.Decoder([]string{"who", "n"}, true))
	var got []string
	must2(rd.rd.Scan(RecordsScan{Values: true}, func(x Record) error {
		if r, ok, err := dec(x.Key, x.Value); err != nil || ok {
			got = append(got, fmt.Sprintf("%s%d", r.Values[0].B, r.Values[1].Int()))
			return err
		}
		return nil
	}))
	if !slices.Equal(got, []string{"a7", "b1", "c1"}) {
		t.Fatalf("decoded records: %q", got)
	}
	// Another value of the same size is another value, in place and to a diff.
	old := rd.Root().Gen
	res = df244Put(t, s, id, `{"op":"update","row":{"id":1,"body":"`+strings.Repeat("B", 2000)+`"}}`)
	if res.Updated != 1 || !strings.Contains(df244Get(t, s, id, 0, 1), `"body":"BBBB`) || !strings.Contains(df244Get(t, s, id, old, 1), `"body":"bbbb`) {
		t.Fatalf("a large value changed for one of its size: %+v", res)
	}
	n := 0
	_, _, err := s.TypedDiff(id, old, "", 0, []string{"body"}, false, func(c *TypedRowChange) error {
		if n++; c.From.Values[0].B[0] != 'b' || c.To.Values[0].B[0] != 'B' || c.From.Identity() == c.To.Identity() {
			return errors.New("not the two values")
		}
		return nil
	})
	if err != nil || n != 1 {
		t.Fatalf("diff: %d rows, %v", n, err)
	}
	// A value that is no longer large, one that goes, a row that goes: no record is left that no row names.
	df244Put(t, s, id, `{"op":"update","row":{"id":1,"body":"short"},"unset":["img"]}`, `{"op":"delete","key":[3]}`)
	c := must2(s.TypedCheck(id, 0))
	if c.Large != 0 || c.Root.Records != 1+2 {
		t.Fatalf("after the large values went: %+v, %d records", c, c.Root.Records)
	}
	// At the edges of the bounds: a row of just typedRowInline bytes, one more, a field of just typedLargeMin.
	for _, n := range []int{typedLargeMin, typedLargeMin + 1, 1000, 1001, 1002, 1003, 1004, 1005, 1006, 1007, 1008, 1009, 1010, 1011, 1012, 1013, 1014, 1015, 1016, 1017, 1018, 1019, 1020, 1024, 1025} {
		v := strings.Repeat("e", n)
		df244Put(t, s, id, `{"op":"put","row":{"id":10,"who":"`+strings.Repeat("w", 100)+`","total":null,"body":"`+v+`"}}`, `{"op":"put","row":{"id":11,"who":"","total":null,"body":"`+v+`"}}`)
		must2(s.TypedCheck(id, 0))
		if got := df244Get(t, s, id, 0, 11); !strings.Contains(got, `"body":"`+v+`"`) {
			t.Fatalf("a body of %d bytes", n)
		}
	}
}

// A root that did not come from this code's writer gets no name unless everything about it holds: each way in which a typed map can be wrong is
// refused by an import, alone and after a good generation, and by check.
func TestDF244Admission(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	body := strings.Repeat("large ", 400)
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"who":"a","total":"1.50","body":"`+body+`"}}`, `{"op":"put","row":{"id":2,"who":"b","total":null}}`)
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	schema, root := rd.Schema(), rd.Root()
	tuple := func(n int64) string { return string(must2(schema.Tuple([]TypedValue{TypedInt(n)}))) }
	read := func(k string) []byte { b, _, _ := rd.record(k); return bytes.Clone(b) }
	r1, r2 := read("\x10"+tuple(1)), read("\x10"+tuple(2))
	two := *schema
	two.Number = 2
	two.Fields = slices.Clone(two.Fields)
	two.Fields[3].Type.Kind = TypedInt64
	mustOK(t, two.seal())
	shrunk := *schema
	shrunk.Number = 2
	shrunk.Fields = slices.Clone(shrunk.Fields)
	shrunk.Fields[1].Type.Kind = TypedBinary
	mustOK(t, shrunk.seal())
	dropped := *schema // without n, whose ID the third schema uses for another field
	dropped.Number = 2
	dropped.Fields = slices.Delete(slices.Clone(dropped.Fields), 3, 4)
	mustOK(t, dropped.seal())
	reused := *schema
	reused.Number = 3
	reused.Fields = slices.Clone(reused.Fields)
	reused.Fields[3] = TypedField{ID: 4, Name: "again", Type: TypedType{Kind: TypedText}, Optional: true, Since: 3}
	mustOK(t, reused.seal())
	// A row whose text of 900 bytes is large though it has room for it, and one of a float that says itself in more bytes than it needs.
	vals := []TypedValue{TypedBytes("x"), {State: TypedNull}, TypedInt(1), TypedFloat(0.5), {}, TypedBytes(strings.Repeat("r", 900)), {}}
	typedRowInline = 256
	roomy, _, err := schema.encodeRow(slices.Clone(vals), nil)
	typedRowInline = 1 << 10
	mustOK(t, err)
	vals[5] = TypedValue{}
	float, _, err := schema.encodeRow(vals, nil)
	mustOK(t, err)
	if !bytes.HasSuffix(float, []byte{1, 10}) {
		t.Fatalf("0.5 is 5 / 10^1: %x", float)
	}
	float = binary.LittleEndian.AppendUint64(append(float[:len(float)-2], 0xff), math.Float64bits(0.5))
	put := func(k string, v []byte) RecordOp { return RecordOp{Op: "put", Key: k, Value: v} }
	same := recTyped{1, schema.hash, 2, false, false}
	rows := func(n int64) recTyped { m := same; m.rows = n; return m }
	largeKey := typedLargeKey(7, tuple(1))
	cases := []struct {
		name string
		ops  []RecordOp
		mark recTyped
	}{
		{"rows miscounted", []RecordOp{put("\x10"+tuple(3), r2)}, same},
		{"another schema's digest", []RecordOp{put("\x10"+tuple(3), r2)}, recTyped{1, two.hash, 3, false, false}},
		{"a schema that is not there", []RecordOp{put("\x10"+tuple(3), r2)}, recTyped{2, two.hash, 3, false, false}},
		{"a schema that may not follow", []RecordOp{put(typedSchemaKey(2), shrunk.raw)}, recTyped{2, shrunk.hash, 2, false, false}},
		{"a schema beyond the root's", []RecordOp{put(typedSchemaKey(2), two.raw)}, same},
		{"the first schema changed", []RecordOp{put(typedSchemaKey(1), two.raw)}, recTyped{1, two.hash, 2, false, false}},
		{"a row of a schema that is not there", []RecordOp{put("\x10"+tuple(2), append([]byte{2}, r2[1:]...))}, same},
		{"a row cut short", []RecordOp{put("\x10"+tuple(2), r2[:len(r2)-1])}, same},
		{"a row with more", []RecordOp{put("\x10"+tuple(2), append(bytes.Clone(r2), 0))}, same},
		{"state bits beyond the fields", []RecordOp{put("\x10"+tuple(2), append([]byte{1, r2[1] | 0x80}, r2[2:]...))}, same},
		{"a key that is no tuple", []RecordOp{put("\x10zz", r2)}, rows(3)},
		{"a key with more", []RecordOp{put("\x10"+tuple(2)+"\x20", r2)}, rows(3)},
		{"a key not in its shortest form", []RecordOp{put("\x10\x22\x00\x07", r2)}, rows(3)},
		{"another kind of record", []RecordOp{put("\x30x", nil)}, same},
		{"a large value gone", []RecordOp{{Op: "delete", Key: largeKey}}, same},
		{"a large value changed", []RecordOp{put(largeKey, []byte(strings.Repeat("largE ", 400)))}, same},
		{"a large value cut", []RecordOp{put(largeKey, []byte(body[1:]))}, same},
		{"a large value left behind", []RecordOp{{Op: "delete", Key: "\x10" + tuple(1)}}, rows(1)},
		{"a large value the new row does not name", []RecordOp{put("\x10"+tuple(1), r2)}, same},
		{"a large value without a row", []RecordOp{put(typedLargeKey(7, tuple(5)), []byte(body))}, same},
		{"a large value of another field", []RecordOp{put(typedLargeKey(8, tuple(1)), []byte(body))}, same},
		{"a field's ID used again", []RecordOp{put(typedSchemaKey(2), dropped.raw), put(typedSchemaKey(3), reused.raw)}, recTyped{3, reused.hash, 2, false, false}},
		{"a large value that had room in its row", []RecordOp{put("\x10"+tuple(5), roomy), put(typedLargeKey(7, tuple(5)), bytes.Repeat([]byte("r"), 900))}, rows(3)},
		{"a float not in its shortest form", []RecordOp{put("\x10"+tuple(5), float)}, rows(3)},
		{"a row that names a value not there", []RecordOp{put("\x10"+tuple(5), r1)}, rows(3)},
	}
	export := func(s *Store, id string, base uint64) []byte {
		var b bytes.Buffer
		must2(s.RecordsExport(&b, id, base, 0))
		return b.Bytes()
	}
	good := export(s, id, 0)
	for i, c := range cases {
		f := must2(s.RecordsImport(bytes.NewReader(good), true)) // a collection of its own, the same generations
		x := must2(s.RecordsOpen(f.ID, 0))
		if x.root.Contents() != root.Contents() || x.root.Rows != 2 || x.root.SchemaHash != root.SchemaHash {
			t.Fatalf("imported as new: %+v", x.root)
		}
		unlock := s.recLock(f.ID)
		_, err := s.recApply(x, &RecordBatch{Ops: c.ops}, &c.mark) // what the typed writer would not write
		unlock()
		x.Close()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if _, err := s.TypedCheck(f.ID, 0); err == nil {
			t.Errorf("%s: check finds nothing", c.name)
		}
		d := newTestStore(t)
		if _, err := d.RecordsImport(bytes.NewReader(export(s, f.ID, 0)), i%2 == 0); err == nil {
			t.Errorf("%s: imported after a good generation", c.name)
		}
		if gens, _ := d.RecordsGenerations(f.ID); len(gens) > 2 {
			t.Errorf("%s: the bad generation has a name", c.name)
		}
		must2(s.RecordsRetain(f.ID, 1))
		if _, err := d.RecordsImport(bytes.NewReader(export(s, f.ID, 0)), true); err == nil {
			t.Errorf("%s: imported alone", c.name)
		}
		if v := must2(d.Verify(true)); !v.OK() {
			t.Errorf("%s: verify after the refusals: %+v", c.name, v.Issues)
		}
	}
	// A damaged record under a good digest's name cannot be: the root's own fields are fenced too.
	for _, off := range []int{8, len(root.raw) - 10, len(root.raw) - 4 - 2 - recTypedFixed} {
		b := bytes.Clone(root.raw)
		b[off] ^= 1
		if _, err := parseRecordsRoot(b); !errors.Is(err, errRecordsRoot) {
			t.Fatalf("a root changed at %d: %v", off, err)
		}
	}
	if !slices.Contains(s.formatSnapshot().Features, recTypedFeature) {
		t.Fatal("the store does not say that it holds typed collections")
	}
	plain := newTestStore(t)
	must2(plain.RecordsCreate(""))
	if slices.Contains(plain.formatSnapshot().Features, recTypedFeature) {
		t.Fatal("a store of opaque collections says that it holds typed ones")
	}
}

// A scan goes on after its last row on its own generation, whatever was committed since, and only there and for the same question.
func TestDF244Continuation(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	var ops []string
	for i := range 50 {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"who":"w%d","total":null}}`, i-10, i))
	}
	df244Put(t, s, id, ops...)
	call := func(gen uint64, q string) (r TypedReply, err error) {
		v := url.Values{"id": {id}, "q": {q}}
		if gen > 0 {
			v.Set("gen", fmt.Sprint(gen))
		}
		x, err := s.recordsOp(t.Context(), "GET typed/scan", v.Encode(), nil)
		if err != nil {
			return r, err
		}
		return *x.(*TypedReply), nil
	}
	first := must2(call(0, `{"fields":["id"],"from":[-3],"limit":7}`))
	if len(first.Rows) != 7 || first.Next == "" || first.Generation != 2 {
		t.Fatalf("first page: %+v", first)
	}
	df244Put(t, s, id, `{"op":"delete","key":[5]}`, `{"op":"put","row":{"id":1000,"who":"new","total":null}}`)
	next := fmt.Sprintf(`{"fields":["id"],"from":[-3],"limit":100,"after":%q}`, first.Next)
	rest := must2(call(0, next))
	if len(rest.Rows) != 36 || rest.Generation != 2 || string(rest.Rows[0]) != `{"id":4}` || string(rest.Rows[35]) != `{"id":39}` || rest.Next != "" {
		t.Fatalf("the rest: generation %d, %s", rest.Generation, rest.Rows)
	}
	for _, q := range []string{strings.Replace(next, "[-3]", "[-4]", 1), strings.Replace(next, `["id"]`, `["who"]`, 1), strings.Replace(next, `"limit":100`, `"reverse":true`, 1), `{"after":"AAAA"}`, `{"after":"!"}`} {
		if _, err := call(0, q); !errors.Is(err, errRecords) {
			t.Errorf("%s: %v", q, err)
		}
	}
	if _, err := call(3, next); !errors.Is(err, errRecords) {
		t.Errorf("the scan of generation 2 went on at 3: %v", err)
	}
	must2(s.RecordsRetain(id, 1))
	if _, err := call(0, next); !errors.Is(err, errNoSuchRecords) || !strings.Contains(fmt.Sprint(err), "generation 2") {
		t.Errorf("after the generation went: %v", err)
	}
	// Batches of far rows find each.
	ops = ops[:0]
	for i := range 3000 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"who":"f","total":null}}`, 5000+i))
	}
	df244Put(t, s, id, ops...)
	if res := df244Put(t, s, id, `{"op":"update","row":{"id":5003,"n":9}}`, `{"op":"delete","key":[6500]}`, `{"op":"update","row":{"id":7998,"n":9},"where":{"who":"f"}}`); res.Updated != 2 || res.Deleted != 1 {
		t.Fatalf("far rows: %+v", res)
	}
	must2(s.TypedCheck(id, 0))
	// Bytes bound a page too, which always has a row.
	a := must2(call(0, `{"max_bytes":1}`))
	if len(a.Rows) != 1 || a.Next == "" {
		t.Fatalf("a page of one byte: %d rows", len(a.Rows))
	}
}

// A typed batch that is cut off before its root has its name changes neither schema nor rows, across a reopen.
func TestDF244Crash(t *testing.T) {
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "")).ID
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"who":"a","total":"1.50"}}`)
	want := df244Get(t, s, id, 0, 1)
	batch := TypedBatch{Evolve: []TypedChange{{Op: "drop", Name: "total"}}, Raw: []json.RawMessage{json.RawMessage(`{"op":"update","row":{"id":1,"who":"z","body":"` + strings.Repeat("q", 40000) + `"}}`)}}
	cut := errors.New("cut off")
	func() {
		defer func() {
			if x := recover(); x != cut {
				t.Fatalf("recovered %v", x)
			}
		}()
		withTestHook(t, func(p string) {
			if p == hookVolumeRootStaged {
				panic(cut)
			}
		})
		s.TypedCommit(id, &batch)
	}()
	testHook = nil
	s.Close()
	must2(gcCollect(dir, true))
	s = must2(OpenStore(dir))
	defer s.Close()
	if c := must2(s.TypedCheck(id, 0)); c.Root.Gen != 2 || c.Schemas != 1 || df244Get(t, s, id, 0, 1) != want {
		t.Fatalf("after the cut: %+v", c)
	}
	if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
		t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
	}
	res := must2(s.TypedCommit(id, &batch))
	if got := df244Get(t, s, id, 0, 1); res.Root.Schema != 2 || !strings.HasPrefix(got, `{"id":1,"who":"z","n":1,"body":"qq`) {
		t.Fatalf("the batch again: %.80s", got)
	}
}

// Writers, schema changes, readers of pinned generations, retention and online collection at once: every reader sees one generation whole.
func TestDF244Online(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	id := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int64"},{"name":"v","type":"int64"},{"name":"body","type":"text","optional":true}],"key":["k"]}`), "")).ID
	const keys = 200
	var ops []string
	for i := range keys {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"k":%d,"v":0}}`, i))
	}
	df244Put(t, s, id, ops...)
	stop := make(chan struct{})
	fail := make(chan error, 16)
	var ws, bg sync.WaitGroup
	for w := range 2 { // each batch moves an amount between two rows: the sum stays 0
		ws.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 244))
			for step := range 40 {
				rd, err := s.TypedOpen(id, 0)
				if err != nil {
					fail <- err
					return
				}
				a, b := int64(r.IntN(keys)), int64(r.IntN(keys-1))
				if b >= a {
					b++
				}
				x, _, err1 := rd.Get([]TypedValue{TypedInt(a)}, []string{"v"}, false)
				y, _, err2 := rd.Get([]TypedValue{TypedInt(b)}, []string{"v"}, false)
				head := rd.Root().Gen
				rd.Close()
				if err := errors.Join(err1, err2); err != nil {
					fail <- err
					return
				}
				batch := TypedBatch{Expect: head, Raw: []json.RawMessage{
					json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"k":%d,"v":%d,"body":%q}}`, a, x.Values[0].Int()-5, strings.Repeat(fmt.Sprint(step), 1500))),
					json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"k":%d,"v":%d}}`, b, y.Values[0].Int()+5))}}
				if w == 0 && step%10 == 9 {
					batch.Evolve = []TypedChange{{Op: "add", Field: &typedFieldJSON{Name: fmt.Sprintf("x%d", step), Type: TypedType{Kind: TypedInt64}, Default: json.RawMessage("0")}}}
				}
				if _, err := s.TypedCommit(id, &batch); err != nil && !errors.Is(err, errRecordsConflict) {
					fail <- err
					return
				}
				if step%8 == 7 {
					if _, err := s.RecordsRetain(id, 3); err != nil {
						fail <- err
						return
					}
				}
			}
		})
	}
	for range 2 {
		bg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				rd, err := s.TypedOpen(id, 0)
				if err != nil {
					fail <- err
					return
				}
				sum, n := int64(0), 0
				_, err = rd.Scan(TypedScan{Fields: []string{"v", "body"}}, func(r *TypedRow) error { sum, n = sum+r.Values[0].Int(), n+1; return nil })
				rd.Close()
				if err != nil || sum != 0 || n != keys {
					fail <- fmt.Errorf("a reader saw %d rows with the sum %d: %v", n, sum, err)
					return
				}
			}
		})
	}
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if rep, err := s.maintainOnline(t.Context(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
				fail <- fmt.Errorf("%w %+v", err, rep.Issues)
				return
			}
			s.purgeReadCaches()
		}
	})
	ws.Wait()
	close(stop)
	bg.Wait()
	close(fail)
	for err := range fail {
		t.Fatal(err)
	}
	must2(s.TypedCheck(id, 0))
	if v := must2(s.Verify(true)); !v.OK() {
		t.Fatalf("verify: %+v", v.Issues)
	}
}

// Typed generations leave the store and come back as any: a fork, an archive, a server and an owner's prefix.
func TestDF244Elsewhere(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df244Orders), "typed")).ID
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"who":"a","total":"1.50","body":"`+strings.Repeat("x", 3000)+`"}}`)
	must2(s.TypedCommit(id, &TypedBatch{Evolve: []TypedChange{{Op: "rename", Name: "who", To: "name"}}}))
	head := must2(s.RecordsRootAt(id, 0))
	fork := must2(s.RecordsFork(id, 2, ""))
	if df244Get(t, s, fork.ID, 0, 1) != df244Get(t, s, id, 2, 1) {
		t.Fatal("the fork reads differently")
	}
	df244Put(t, s, fork.ID, `{"op":"update","row":{"id":1,"who":"forked"}}`)
	must2(s.TypedCheck(fork.ID, 0))
	// An archive, imported whole.
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	x := must2(OpenStore(d))
	defer x.Close()
	for _, c := range []string{id, fork.ID} {
		a, b := must2(s.RecordsRootAt(c, 0)), must2(x.RecordsRootAt(c, 0))
		if a.Commitment() != b.Commitment() || df244Get(t, s, c, 0, 1) != df244Get(t, x, c, 0, 1) {
			t.Fatal("an archived generation reads differently")
		}
	}
	if !slices.Contains(x.formatSnapshot().Features, recTypedFeature) {
		t.Fatal("the archive's import left out the feature")
	}
	// The server, for one owner; another does not see the collection.
	cfg := df145Serve(t, s)
	one, two := df231Owner(t, s, "one"), df231Owner(t, s, "two")
	_, _ = one, two
	call := func(c syncClientConfig, method, op string, q url.Values, body string, want int) []byte {
		t.Helper()
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, op, resp.StatusCode, data)
		}
		return data
	}
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(a, "POST", "typed/create", nil, df244Orders, 200), &root))
	on := func(q string) url.Values { return url.Values{"id": {root.ID}, "q": {q}} }
	only := url.Values{"id": {root.ID}}
	batch := `{"ops":[{"op":"insert","row":{"id":1,"who":"n","total":"3","body":"` + strings.Repeat("0123456789", 300) + `"}},{"op":"insert","row":{"id":2,"who":"m","total":null}}]}`
	call(a, "POST", "typed/batch", only, batch, 200)
	call(a, "POST", "typed/batch", only, batch, 412)
	call(a, "POST", "typed/batch", only, `{"expect":1,"ops":[{"op":"delete","key":[1]}]}`, 409)
	call(a, "POST", "typed/batch", only, `{"ops":[{"op":"delete","key":["x"]}]}`, 400)
	call(a, "POST", "batch", only, `{"ops":[{"op":"put","key":"a","value":"2"}]}`, 409)
	if got := call(a, "GET", "typed/get", on(`{"keys":[[2],[7]],"fields":["total","who"]}`), "", 200); !bytes.Contains(got, []byte(`"rows":[{"total":null,"who":"m"},null]`)) {
		t.Fatalf("get: %s", got)
	}
	if got := call(a, "GET", "typed/field", on(`{"key":[1],"field":"body","offset":2995}`), "", 200); string(got) != "56789" {
		t.Fatalf("field: %q", got)
	}
	if got := call(a, "GET", "typed/scan", on(`{"fields":["id"],"reverse":true}`), "", 200); !bytes.Contains(got, []byte(`"rows":[{"id":2},{"id":1}]`)) {
		t.Fatalf("scan: %s", got)
	}
	if got := call(a, "GET", "typed/diff", url.Values{"id": {root.ID}, "gen": {"1"}, "q": {`{"fields":["who"]}`}}, "", 200); !bytes.Contains(got, []byte(`"changes":[{"op":"insert","key":[1],"to":{"who":"n"}},{"op":"insert","key":[2],"to":{"who":"m"}}]`)) {
		t.Fatalf("diff: %s", got)
	}
	call(a, "GET", "typed/check", only, "", 200)
	call(a, "GET", "typed/schema", url.Values{"id": {root.ID}, "number": {"2"}}, "", 404)
	call(a, "GET", "typed/get", on(`{"keys":[[1]],"fields":["nope"]}`), "", 400)
	for _, op := range []string{"GET typed/scan", "GET typed/get", "GET typed/schema", "GET typed/check", "GET typed/field", "GET typed/diff", "POST typed/batch"} {
		m, p, _ := strings.Cut(op, " ")
		call(b, m, p, only, `{"ops":[{"op":"delete","key":[1]}]}`, 404)
	}
	if head.Commitment() != must2(s.RecordsRootAt(id, 0)).Commitment() {
		t.Fatal("the source moved")
	}
}

// The command: a CSV file with quoted line ends and empty cells, JSON lines, projections, continuation, evolution, offline.
func TestDF244CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	dir := t.TempDir()
	store := filepath.Join(dir, "S")
	run := func(ok bool, args ...string) string {
		t.Helper()
		c := exec.Command(bin, append([]string{args[0], args[1], "-store", store}, args[2:]...)...)
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		if err := c.Run(); (err == nil) != ok {
			t.Fatalf("%q: %v %s", args, err, errs.String())
		}
		if !ok {
			return errs.String()
		}
		return out.String()
	}
	file := func(name, data string) string {
		p := filepath.Join(dir, name)
		mustOK(t, os.WriteFile(p, []byte(data), 0o644))
		return p
	}
	var root RecordsRoot
	mustOK(t, json.Unmarshal([]byte(run(true, "typed", "create", file("s.json", df244Orders))), &root))
	id := root.ID
	run(true, "typed", "load", id, file("r.csv", "id,who,total,at,body\r\n1,\"a \"\"q\"\"\r\nline\",1.5,2024-01-01 00:57:55,\r\n\r\n2,b,,,x\r\n-3,c,7,2024-01-01T01:00:00+01:00,\"\"\n"), "-utc")
	want := `{"id":-3,"who":"c","total":"7.00","n":1,"at":"2024-01-01T00:00:00Z","body":""}
{"id":1,"who":"a \"q\"\r\nline","total":"1.50","n":1,"at":"2024-01-01T00:57:55Z"}
{"id":2,"who":"b","total":null,"n":1,"at":null,"body":"x"}
`
	if got := run(true, "typed", "scan", id); got != want {
		t.Fatalf("scan:\n%s", got)
	}
	if msg := run(false, "typed", "load", id, file("bad.csv", "id,who,total\n9,z,1\n10,z,1.234\n")); !strings.Contains(msg, "total") || run(true, "typed", "scan", id) != want {
		t.Fatalf("a bad cell: %s", msg)
	}
	run(false, "typed", "load", id, file("short.csv", "id,who,total\n9,z\n"))
	run(true, "typed", "load", id, file("r.jsonl", `{"id":4,"who":"d","total":"0.01"}`+"\n"), "-batch", "1")
	run(true, "typed", "evolve", id, file("e.json", `[{"op":"rename","name":"who","to":"name"}]`), "-expect", "3")
	if got := run(true, "typed", "scan", id, "-fields", "name", "-from", "[2]", "-to", "[4]"); got != `{"name":"b"}`+"\n" {
		t.Fatal(got)
	}
	if got := run(true, "typed", "get", id, "[4]", "-fields", "name,total"); got != `{"name":"d","total":"0.01"}`+"\n" {
		t.Fatal(got)
	}
	run(false, "typed", "get", id, "[5]")
	if got := run(true, "typed", "field", id, "[1]", "name", "-offset", "2", "-length", "3"); got != `"q"` {
		t.Fatal(got)
	}
	run(true, "typed", "batch", id, file("b.jsonl", `{"op":"delete","key":[4]}`))
	if got := run(true, "typed", "diff", id, "-gen", "4", "-fields", "name"); got != `{"op":"delete","key":[4],"from":{"name":"d"}}`+"\n" {
		t.Fatal(got)
	}
	run(true, "typed", "check", id)
	run(true, "typed", "evolve", id, file("drop.json", `[{"op":"drop","name":"img"}]`))
	run(true, "typed", "load", id, file("r2.jsonl", `{"id":1,"name":"again","total":null}`+"\n"))
	run(false, "records", "put", id, "k", "v")
	if got := run(true, "records", "show", id); !strings.Contains(got, `"schema": 3`) || !strings.Contains(got, `"rows": 3`) {
		t.Fatal(got)
	}
}

// Decoders refuse what they cannot take and never panic; what they take is the canonical form of what it says.
func FuzzDF244Decode(f *testing.F) {
	x := df244Schema(f, df244Orders)
	types := []TypedType{}
	for _, k := range df244Kinds {
		var typ TypedType
		if err := typ.UnmarshalText([]byte(k)); err != nil {
			f.Fatal(err)
		}
		types = append(types, typ)
		r := rand.New(rand.NewPCG(1, 2))
		for range 3 {
			v, err := typ.parse(json.RawMessage(df244Gen(r, k).json))
			if err != nil {
				f.Fatal(err)
			}
			f.Add(TypedAppendOrder(nil, typ, &v))
			f.Add(typ.appendValue(nil, &v))
		}
	}
	f.Add(x.raw)
	vals := []TypedValue{TypedBytes("who"), TypedInt(150), TypedInt(7), TypedFloat(0.1), {State: TypedNull}, TypedBytes(strings.Repeat("b", 1200)), {}}
	row, _, err := x.encodeRow(vals, nil)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(row)
	f.Add([]byte(`{"a":"\ud83d\ude00","b":[1,{"c":null}]}`))
	all := x.plan(x, x.vals)
	f.Fuzz(func(t *testing.T, data []byte) {
		if y, err := parseTypedSchema(data); err == nil && !bytes.Equal(y.raw, data) {
			t.Fatal("a schema taken is not its canonical form")
		}
		for _, typ := range types {
			if v, rest, ok := typedReadOrder(data, typ); ok && !bytes.Equal(TypedAppendOrder(nil, typ, &v), data[:len(data)-len(rest)]) {
				t.Fatalf("%s: a key's value taken is not its canonical form", typ)
			}
			r := typedBuf{b: data}
			var v TypedValue
			if r.value(typ, &v, false); !r.bad && typ.holds(&v) == nil {
				if again := typ.appendValue(nil, &v); !bytes.Equal(again, data[:len(data)-len(r.b)]) && !(typ.Kind == TypedFloat64 && data[0] == 0xff) {
					t.Fatalf("%s: a value taken is not its canonical form: %x", typ, again)
				}
			}
			typ.parse(data)
		}
		if len(data) > 0 {
			out := make([]TypedValue, len(x.vals))
			if all.decode(data[1:], out) == nil { // coded again it says the same
				again, _, err := x.encodeRow(out, func(uint32, *TypedValue) error { return errors.New("large") })
				y := make([]TypedValue, len(x.vals))
				if err == nil {
					err = all.decode(again[1:], y)
				}
				for j, i := range x.vals {
					if err == nil && !x.Fields[i].Type.equal(&out[j], &y[j]) {
						t.Fatalf("field %d of a row taken codes as another value", i)
					}
				}
			}
		}
		if json.Valid(data) { // the members of an object are those a decoder finds, where no name is there twice
			want, got, n := map[string]json.RawMessage{}, map[string]json.RawMessage{}, 0
			err := typedObject(data, func(name []byte, val json.RawMessage) error { got[string(name)] = val; n++; return nil })
			if (err == nil) != (json.Unmarshal(data, &want) == nil && string(bytes.TrimSpace(data)) != "null") || err == nil && n == len(got) && utf8.Valid(data) && !maps.EqualFunc(got, want, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
				t.Fatalf("%q: %v %q, a decoder %q", data, err, got, want)
			}
		}
		if typedJSONText(data) == nil && json.Valid(data) { // what the check lets through, the decoder does not repair
			var s string
			if json.Unmarshal(data, &s) == nil && strings.Contains(s, "\ufffd") && !bytes.Contains(data, []byte("\ufffd")) && !bytes.Contains(bytes.ToLower(data), []byte(`\ufffd`)) {
				t.Fatalf("%q was repaired to %q", data, s)
			}
		}
	})
}
