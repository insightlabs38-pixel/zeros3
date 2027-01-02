package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const df248Schema = `{"fields":[{"name":"id","type":"int64"},{"name":"tag","type":"text"},{"name":"e","type":"vector(float32,5)","nullable":true},
	{"name":"d","type":"vector(float64,3)","optional":true,"nullable":true},{"name":"s","type":"sparse(float32,40)","optional":true}],"key":["id"]}`

// df248Blocks makes blocks of a few rows, so that small collections have many.
func df248Blocks(t testing.TB) {
	a, b, c := vecBlockMin, vecBlockTarget, vecBlockMax
	vecBlockMin, vecBlockTarget, vecBlockMax = 64, 240, 600
	t.Cleanup(func() { vecBlockMin, vecBlockTarget, vecBlockMax = a, b, c })
}

// df248Dist is the distance as the format's text defines it, over all elements of both vectors, without the code under test.
func df248Dist(metric string, x, y []float64) (float64, bool) {
	sum := func(term func(i int) float64) float64 {
		var s [8]float64
		for i := range x {
			p := term(i)
			s[i%8] = s[i%8] + p
		}
		a, b, c, d := s[0]+s[4], s[2]+s[6], s[1]+s[5], s[3]+s[7]
		e, f := a+b, c+d
		return e + f
	}
	dot := func(a, b []float64) float64 { return sum(func(i int) float64 { return float64(a[i] * b[i]) }) }
	switch metric {
	case "l2sq":
		return sum(func(i int) float64 { e := x[i] - y[i]; return float64(e * e) }), true
	case "ip":
		if d := dot(x, y); d != 0 {
			return -d, true
		}
		return 0, true
	}
	a, b := math.Sqrt(dot(x, x)), math.Sqrt(dot(y, y))
	if a == 0 || b == 0 {
		return 0, false
	}
	n := float64(a * b)
	return 1 - math.Min(1, math.Max(-1, dot(x, y)/n)), true
}

// df248Row is a row of the model: a vector is all of its elements, nil for none.
type df248Row struct {
	tag string
	v   map[string][]float64
}

var df248Fields = map[string]struct {
	dim  int
	wide bool
}{"e": {5, false}, "d": {3, true}, "s": {40, false}}

func df248Vec(r *rand.Rand, field string) []float64 {
	f := df248Fields[field]
	out := make([]float64, f.dim)
	kind := r.IntN(6)
	if field != "s" && r.IntN(8) == 0 { // whole numbers, and a zero that is not the one of a byte
		out[0], out[1] = 7, math.Copysign(0, -1)
		return out
	}
	for i := range out {
		x := float64(r.IntN(4)) // ties and duplicates
		switch {
		case field == "s" && r.IntN(5) > 0, kind == 0:
			x = 0
		case kind == 1:
			x = r.NormFloat64()
		case kind == 2:
			x = r.NormFloat64() * math.Pow(2, float64(r.IntN(60)-30))
		case kind == 3:
			x = float64(r.IntN(256))
		}
		if !f.wide || kind != 2 {
			x = float64(float32(x))
		}
		out[i] = x
	}
	return out
}

func df248JSON(field string, v []float64) string {
	if v == nil {
		return "null"
	}
	if field == "s" {
		m := map[string]float64{}
		for i, x := range v {
			if x != 0 {
				m[fmt.Sprint(i)] = x
			}
		}
		return string(must2(json.Marshal(m)))
	}
	return string(must2(json.Marshal(v)))
}

func df248Typ(field string) TypedType {
	return map[string]TypedType{"e": {Kind: TypedVector, Elem: TypedFloat32, Dim: 5}, "d": {Kind: TypedVector, Elem: TypedFloat64, Dim: 3}, "s": {Kind: TypedSparse, Elem: TypedFloat32, Dim: 40}}[field]
}

type df248Model map[int64]df248Row

func (row df248Row) op(op string, id int64) string {
	b := fmt.Sprintf(`{"op":%q,"row":{"id":%d,"tag":%q`, op, id, row.tag)
	for _, f := range []string{"e", "d", "s"} {
		if v, ok := row.v[f]; ok {
			b += fmt.Sprintf(`,%q:%s`, f, df248JSON(f, v))
		}
	}
	return b + "}}"
}

func df248Put(t testing.TB, s *Store, id string, ops ...string) *TypedBatchResult {
	t.Helper()
	b := &TypedBatch{}
	for _, o := range ops {
		b.Raw = append(b.Raw, json.RawMessage(o))
	}
	res, err := s.TypedCommit(id, b)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func df248Check(t *testing.T, s *Store, id string, gen uint64, m df248Model, r *rand.Rand) {
	t.Helper()
	rd := must2(s.TypedOpen(id, gen))
	defer rd.Close()
	ids := slices.Sorted(maps.Keys(m))
	n := 0
	must2(rd.Scan(TypedScan{Fields: []string{"id", "tag", "e", "d", "s"}}, func(row *TypedRow) error {
		if n >= len(ids) || row.Values[0].Int() != ids[n] || string(row.Values[1].B) != m[ids[n]].tag {
			t.Fatalf("generation %d, row %d: %v %s", gen, n, row.Values[0].Int(), row.Values[1].B)
		}
		for i, f := range []string{"e", "d", "s"} {
			v, want, there := row.Values[2+i], m[ids[n]].v[f], false
			if _, there = m[ids[n]].v[f]; want == nil {
				if v.State != map[bool]TypedState{true: TypedNull, false: TypedMissing}[there || f == "e"] {
					t.Fatalf("generation %d, %d.%s: state %d", gen, ids[n], f, v.State)
				}
				continue
			}
			if x := must2(VectorValue(df248Typ(f), want)); v.State != TypedPresent || !bytes.Equal(v.B, x.B) {
				t.Fatalf("generation %d, %d.%s: %x, want %x", gen, ids[n], f, v.B, x.B)
			}
		}
		n++
		return nil
	}))
	if n != len(ids) {
		t.Fatalf("generation %d: %d rows, want %d", gen, n, len(ids))
	}
	for range 4 {
		f := []string{"e", "d", "s"}[r.IntN(3)]
		metric := []string{"l2sq", "ip", "cosine"}[r.IntN(3)]
		k := 1 + r.IntN(12)
		var qs [][]float64
		req := &VectorRequest{Version: 1, From: RecordsAt{ID: id, Generation: gen}, Field: f, Metric: VectorMetric(metric), K: k, Fields: []string{"tag"}}
		for len(qs) < 1+r.IntN(3) {
			q := df248Vec(r, f)
			if len(ids) > 0 && r.IntN(3) == 0 {
				if v := m[ids[r.IntN(len(ids))]].v[f]; v != nil {
					q = v
				}
			}
			if _, ok := df248Dist("cosine", q, q); ok || metric != "cosine" {
				qs = append(qs, q)
				req.Vectors = append(req.Vectors, json.RawMessage(df248JSON(f, q)))
			}
		}
		tag, within := "", math.Inf(1)
		if r.IntN(2) == 0 {
			tag = fmt.Sprintf("t%d", r.IntN(5))
			req.Where = &QueryExpr{Field: "tag", Op: "eq", Value: json.RawMessage(`"` + tag + `"`)}
		}
		if r.IntN(3) == 0 {
			within = float64(r.IntN(20)) - 2
			req.Within = &within
		}
		got := must2(s.VectorNearest(t.Context(), req))
		if !got.Complete || got.Kind != "exact" || len(got.Answers) != len(qs) {
			t.Fatalf("%+v", got)
		}
		for qi, q := range qs {
			type hit struct {
				id int64
				d  float64
			}
			var want []hit
			seen, flat := int64(0), int64(0)
			for _, i := range ids {
				if v := m[i].v[f]; v != nil && (tag == "" || m[i].tag == tag) {
					d, ok := df248Dist(metric, q, v)
					if !ok {
						flat++
						continue
					}
					if seen++; d <= within {
						want = append(want, hit{i, d})
					}
				}
			}
			slices.SortStableFunc(want, func(a, b hit) int { return cmp.Compare(a.d, b.d) })
			want = want[:min(k, len(want))]
			ok := len(want) == len(got.Answers[qi]) && got.Stats.Vectors == seen && got.Stats.NoDirection == flat
			for i := 0; ok && i < len(want); i++ {
				h := got.Answers[qi][i]
				ok = string(h.Key) == fmt.Sprintf("[%d]", want[i].id) && math.Float64bits(h.Distance) == math.Float64bits(want[i].d) &&
					string(h.Row) == fmt.Sprintf(`{"tag":%q}`, m[want[i].id].tag)
			}
			if !ok {
				t.Fatalf("generation %d, %s %s k %d tag %q within %v, query %v:\ngot  %s\nwant %v (%d looked at, %+v)", gen, f, metric, k, tag, within, q, must2(json.Marshal(got.Answers[qi])), want, seen, got.Stats)
			}
		}
	}
}

// Random batches against a model that has all elements of every vector and computes distances by itself: every generation, after all of
// them, after a reopen, an export and an import; and blocks are a function of the rows alone.
func TestDF248Model(t *testing.T) {
	df248Blocks(t)
	for seed := range 3 {
		r := rand.New(rand.NewPCG(uint64(seed), 248))
		dir := t.TempDir()
		s := must2(OpenStore(dir))
		id := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
		gens := map[uint64]df248Model{1: {}}
		m := df248Model{}
		for step := range 26 {
			n := maps.Clone(m)
			var ops []string
			used := map[int64]bool{}
			for range 1 + r.IntN([]int{4, 40, 200}[r.IntN(3)]) {
				k := int64(r.IntN(300)) - 20
				if step > 18 {
					k += int64(200 * (step - 18)) // appends
				}
				if used[k] {
					continue
				}
				used[k] = true
				old, had := n[k]
				switch {
				case had && r.IntN(3) == 0 || step == 13:
					delete(n, k)
					ops = append(ops, fmt.Sprintf(`{"op":"delete","key":[%d]}`, k))
				case had && r.IntN(2) == 0: // one field; the other vectors stay where they are
					row := df248Row{old.tag, maps.Clone(old.v)}
					f := []string{"e", "d", "s"}[r.IntN(3)]
					if f == "s" && r.IntN(3) == 0 {
						delete(row.v, f)
						ops = append(ops, fmt.Sprintf(`{"op":"update","row":{"id":%d},"unset":["s"]}`, k))
					} else {
						if row.v[f] = df248Vec(r, f); f == "d" && r.IntN(3) == 0 {
							row.v[f] = nil
						}
						ops = append(ops, fmt.Sprintf(`{"op":"update","row":{"id":%d,%q:%s}}`, k, f, df248JSON(f, row.v[f])))
					}
					n[k] = row
				default:
					row := df248Row{fmt.Sprintf("t%d", r.IntN(5)), map[string][]float64{}}
					for _, f := range []string{"e", "d", "s"} {
						if r.IntN(5) > 0 {
							row.v[f] = df248Vec(r, f)
						}
					}
					if row.v["e"] == nil {
						row.v["e"] = nil
					}
					n[k] = row
					ops = append(ops, row.op("put", k))
				}
			}
			res := df248Put(t, s, id, ops...)
			m = n
			gens[res.Root.Gen] = m
			if step%5 == 0 || step > 20 {
				df248Check(t, s, id, res.Root.Gen, m, r)
				must2(s.TypedCheck(id, 0))
				ops = ops[:0] // the same rows at once
				for _, k := range slices.Sorted(maps.Keys(m)) {
					ops = append(ops, m[k].op("put", k))
				}
				if r.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] }); len(ops) > 0 {
					again := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
					if x := df248Put(t, s, again, ops...).Root; x.Contents() != res.Root.Contents() || !x.Vectors {
						t.Fatalf("seed %d, step %d: the same rows have other contents by another history", seed, step)
					}
					mustOK(t, s.RecordsDelete(again))
				}
			}
		}
		// The schema changes: a field goes, whose vectors stay below rows that nobody wrote since, and another comes.
		res := must2(s.TypedCommit(id, df247Evolve(`{"op":"drop","name":"d"}`)))
		must2(s.TypedCommit(id, df247Evolve(`{"op":"add","field":{"name":"d","type":"vector(float64,3)","nullable":true,"optional":true}}`)))
		k := slices.Sorted(maps.Keys(m))[3]
		df248Put(t, s, id, fmt.Sprintf(`{"op":"update","row":{"id":%d,"tag":"t9"}}`, k), `{"op":"put","row":{"id":9999,"tag":"new","e":null,"d":[1,2,3]}}`)
		if c := must2(s.TypedCheck(id, 0)); !c.Root.Vectors || c.Root.Gen != res.Root.Gen+2 {
			t.Fatalf("after changes of the schema: %+v", c)
		}
		s.Close()
		s = must2(OpenStore(dir))
		for g, m := range gens {
			df248Check(t, s, id, g, m, r)
		}
		var b bytes.Buffer
		must2(s.RecordsExport(&b, id, 0, 0))
		d := newTestStore(t)
		must2(d.RecordsImport(&b, false))
		for g, m := range gens {
			df248Check(t, d, id, g, m, r)
		}
		if !slices.Contains(d.formatSnapshot().Features, recVectorFeature) {
			t.Fatal("the import left out the feature")
		}
		for _, x := range []*Store{s, d} {
			if v := must2(x.Verify(true)); !v.OK() {
				t.Fatalf("verify: %+v", v.Issues)
			}
		}
		s.Close()
	}
}

// Every kernel gives the bits of the definition, for lengths around its turns, every coding and metric, and for a sparse vector those of the
// dense one; a distance that stops early is above the bound and was.
func TestDF248Kernels(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 248))
	for _, dim := range []int{1, 2, 7, 8, 9, 15, 16, 31, 32, 33, 39, 40, 41, 63, 64, 65, 96, 100, 127, 128, 129, 255, 784} {
		for kind := range 6 {
			gen := func(ints bool) []float64 {
				out := make([]float64, dim)
				for i := range out {
					switch {
					case r.IntN(4) == 0:
					case ints || kind == 0:
						out[i] = float64(r.IntN(256))
					case kind <= 2:
						out[i] = float64(float32(r.NormFloat64() * math.Pow(2, float64(r.IntN(40)-20))))
					case kind == 3:
						out[i] = r.NormFloat64() * math.Pow(2, float64(r.IntN(400)-200))
					case kind == 4:
						out[i] = r.NormFloat64() * 0x1p470
					default:
						out[i] = float64(float32(r.NormFloat64())) * 0x1p-140
						out[i] = float64(float32(out[i]))
					}
				}
				return out
			}
			elem := TypedFloat32
			if kind == 2 || kind == 3 || kind == 4 {
				elem = TypedFloat64
			}
			dense, sparse := TypedType{Kind: TypedVector, Elem: elem, Dim: uint32(dim)}, TypedType{Kind: TypedSparse, Elem: elem, Dim: uint32(dim)}
			q := gen(r.IntN(2) == 0)
			rows := [][]float64{gen(kind == 0), gen(kind == 0), q, make([]float64, dim)}
			if kind == 0 {
				rows[2] = gen(true)
			}
			for _, typ := range []TypedType{dense, sparse} {
				qb := must2(VectorValue(typ, q)).B
				var keys []string
				var vals [][]byte
				for i, x := range rows {
					keys, vals = append(keys, fmt.Sprint("k", i)), append(vals, must2(VectorValue(typ, x)).B)
				}
				b := must2(typ.vecParseBlock(typ.vecEncode(keys, vals)))
				if want := map[bool]byte{true: vecU8, false: vecF32}[kind == 0]; kind <= 2 && dim > 30 && b.code != want {
					t.Fatalf("kind %d: coding %d", kind, b.code)
				}
				for _, m := range []VectorMetric{VectorL2, VectorIP, VectorCosine} {
					p, err := NewVectorProbe(typ, m, qb)
					if _, ok := df248Dist("cosine", q, q); m == VectorCosine && !ok {
						if !errors.Is(err, errRecords) {
							t.Fatalf("a query of length 0: %v", err)
						}
						continue
					}
					mustOK(t, err)
					for round := range 2 {
						if round == 1 && typ.Kind == TypedSparse {
							p.widen()
						}
						for i, x := range rows {
							want, wantOK := df248Dist(string(m), q, x)
							same := func(what string, d float64, ok bool) {
								t.Helper()
								if ok != wantOK || ok && math.Float64bits(d) != math.Float64bits(want) {
									t.Fatalf("%s: %s %s kind %d row %d: %v %t, want %v %t", what, typ, m, kind, i, d, ok, want, wantOK)
								}
							}
							var scratch vecScratch
							d, ok := VectorDistance(typ, m, qb, vals[i])
							same("definition", d, ok)
							d, ok = b.distance(p, i, math.Inf(1), &scratch)
							same("kernel", d, ok)
							d, ok = b.distance(p, i, want, &scratch)
							same("at the bound", d, ok)
							if most := math.Nextafter(want, math.Inf(-1)); m == VectorL2 && want > 0 {
								if d, _ := b.distance(p, i, most, &scratch); !(d > most) {
									t.Fatalf("%s kind %d: %v is not above %v", typ, kind, d, most)
								}
								if d, _ := b.distance(p, i, want/3, &scratch); !(d > want/3) {
									t.Fatalf("%s kind %d: %v is not above %v", typ, kind, d, want/3)
								}
							}
						}
					}
				}
			}
		}
	}
}

// What is no vector is refused, and what is comes back.
func TestDF248Values(t *testing.T) {
	e, d, s := df248Typ("e"), df248Typ("d"), df248Typ("s")
	b64 := func(b []byte) string { return `"` + base64.StdEncoding.EncodeToString(b) + `"` }
	f32 := func(x ...float32) (b []byte) {
		for _, x := range x {
			b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
		}
		return b
	}
	sp := func(i ...uint32) (b []byte) {
		for _, i := range i {
			b = binary.LittleEndian.AppendUint32(b, i)
		}
		return b
	}
	for _, c := range []struct {
		t        TypedType
		in, want string
	}{
		{e, `[1,-0,2.5,1e-3, 3 ]`, `[1,-0,2.5,0.001,3]`}, {e, `"[1,2,3,4,5]"`, `[1,2,3,4,5]`}, {e, `[0.1,1e38,-1e-45,0,0]`, `[0.1,100000000000000000000000000000000000000,-1e-45,0,0]`},
		{e, b64(f32(1, 2, 3, 4, 0.1)), `[1,2,3,4,0.1]`}, {d, `[0.1,2e144,-1]`, `[0.1,2e+144,-1]`},
		{s, `{"39":1,"0":2.5}`, `{"0":2.5,"39":1}`}, {s, `{}`, `{}`}, {s, b64(append(sp(3, 9), f32(1, 2)...)), `{"3":1,"9":2}`}, {s, `"{\"7\":1}"`, `{"7":1}`}, {e, `null`, `null`},
	} {
		v, err := c.t.parse(json.RawMessage(c.in))
		if got := string(c.t.appendJSON(nil, &v)); err != nil || got != strings.Replace(c.want, "100000000000000000000000000000000000000", "1e+38", 1) {
			t.Errorf("%s: %s %v, want %s", c.in, got, err, c.want)
		}
	}
	nan := float32(math.NaN())
	for _, c := range []struct {
		t  TypedType
		in string
	}{
		{e, `[1,2,3,4]`}, {e, `[1,2,3,4,5,6]`}, {e, `[]`}, {e, `[1,2,3,4,null]`}, {e, `[1,2,3,4,"5"]`}, {e, `[[1,2,3,4,5]]`}, {e, `[1,2,3,4,1e39]`}, {e, `{"0":1}`}, {e, `7`}, {e, `true`},
		{e, `"[1,2,3,4,NaN]"`}, {e, `"[1,2,3,4,0x1]"`}, {e, `"[1,2,3,4,]"`}, {e, `""`}, {e, `"AAAA"`}, {e, `"!"`}, {e, b64(f32(1, 2, 3, 4, nan))}, {e, b64(f32(1, 2, 3, 4, float32(math.Inf(1))))},
		{d, `[1,2,4e144]`}, {d, `[1,2,1e400]`}, {s, `[1]`}, {s, `{"40":1}`}, {s, `{"-1":1}`}, {s, `{"01":1}`}, {s, `{"1":0}`}, {s, `{"1":1,"1":2}`}, {s, `{"a":1}`}, {s, `{"1":"2"}`},
		{s, b64(append(sp(9, 3), f32(1, 2)...))}, {s, b64(append(sp(3, 3), f32(1, 2)...))}, {s, b64(append(sp(3), f32(0)...))}, {s, b64(sp(3))},
	} {
		if v, err := c.t.parse(json.RawMessage(c.in)); !errors.Is(err, errRecords) {
			t.Errorf("%s: %s is taken: %+v %v", c.t, c.in, v, err)
		}
	}
	for _, x := range []string{"vector", "sparse", "vector()", "vector(float32)", "vector(float32,0)", "vector(float32,65537)", "vector(int32,4)", "vector(text,4)", "vector(,4)", "vector(float32,-1)", "sparse(float32,2147483648)", "vector(float32,4", "vector(vector,4)"} {
		if (new(TypedType)).UnmarshalText([]byte(x)) == nil {
			t.Errorf("type %q is taken", x)
		}
	}
	for _, x := range []string{"vector(float32,65536)", "sparse(float64,2147483647)"} {
		var typ TypedType
		if mustOK(t, typ.UnmarshalText([]byte(x))); typ.String() != x {
			t.Errorf("%s: %s", x, typ)
		}
	}
	for _, x := range []string{`{"fields":[{"name":"v","type":"vector(float32,2)"}],"key":["v"]}`,
		`{"fields":[{"name":"k","type":"int32"},{"name":"v","type":"vector(float32,2)","default":[1,2]}],"key":["k"]}`} {
		if (new(TypedSchema)).UnmarshalJSON([]byte(x)) == nil {
			t.Errorf("schema %s is taken", x)
		}
	}
	// A schema's bytes say the type, and a field's type of vector is for good.
	x := df244Schema(t, df248Schema)
	if y := must2(parseTypedSchema(x.raw)); y.hash != x.hash || y.Fields[2].Type != e || y.Fields[4].Type != s {
		t.Fatalf("%+v", y.Fields)
	}
	var wide TypedType
	mustOK(t, wide.UnmarshalText([]byte("vector(float64,5)")))
	if _, err := x.evolve([]TypedChange{{Op: "alter", Name: "e", Type: &wide}}); err == nil {
		t.Error("a field of vectors changed its type")
	}
}

// A collection of blocks that no writer would make is refused by check and import, alone and after a good generation.
func TestDF248Admission(t *testing.T) {
	df248Blocks(t)
	s := newTestStore(t)
	schema := df244Schema(t, `{"fields":[{"name":"id","type":"int32"},{"name":"v","type":"vector(float32,4)","optional":true},{"name":"w","type":"sparse(float32,9)","optional":true}],"key":["id"]}`)
	id := must2(s.TypedCreate(schema, "")).ID
	var ops []string
	for i := range 120 {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"v":[%d,0.5,2,3],"w":{"%d":1}}}`, i, i, i%9))
	}
	df248Put(t, s, id, append(ops, `{"op":"put","row":{"id":500}}`)...)
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	root := rd.Root()
	typ := schema.Fields[1].Type
	var blocks []*vecBlock
	for it := rd.vecIter(2, typ, ""); ; {
		b := must2(it.next())
		if b == nil {
			break
		}
		blocks = append(blocks, b)
	}
	if len(blocks) < 8 {
		t.Fatalf("%d blocks", len(blocks))
	}
	rows := func(l ...*vecBlock) (k []string, v [][]byte) {
		for _, b := range l {
			for i := range b.keys {
				k, v = append(k, b.keys[i]), append(v, b.bytes(i))
			}
		}
		return k, v
	}
	put := func(k string, v []byte) RecordOp { return RecordOp{Op: "put", Key: k, Value: v} }
	block := func(k []string, v [][]byte) RecordOp { return put(vecKey(2, k[len(k)-1]), typ.vecEncode(k, v)) }
	gone := func(b *vecBlock) RecordOp { return RecordOp{Op: "delete", Key: vecKey(2, b.last())} }
	tuple := func(n int64) string { return string(must2(schema.Tuple([]TypedValue{TypedInt(n)}))) }
	k3, v3 := rows(blocks[3])
	k34, v34 := rows(blocks[3], blocks[4])
	changed := slices.Clone(v3)
	changed[0] = must2(VectorValue(typ, []float32{9, 9, 9, 9})).B
	infinite := slices.Clone(v3)
	infinite[0] = binary.LittleEndian.AppendUint32(bytes.Clone(v3[0][:12]), math.Float32bits(float32(math.Inf(1))))
	last := blocks[len(blocks)-1]
	kl, vl := rows(last)
	raw, _, err := rd.record(vecKey(2, blocks[3].last()))
	mustOK(t, err)
	wide := bytes.Clone(raw)
	wide[4] = vecF64
	row, _, err := rd.record(typedPartRow + tuple(500))
	mustOK(t, err)
	mark := recTyped{1, schema.hash, 121, true, false}
	with := func(f func(*recTyped)) recTyped { m := mark; f(&m); return m }
	cases := []struct {
		name string
		ops  []RecordOp
		mark recTyped
	}{
		{"a block gone", []RecordOp{gone(blocks[3])}, mark},
		{"a block under another key", []RecordOp{gone(blocks[3]), put(vecKey(2, blocks[3].last()+"\x00"), raw)}, mark},
		{"a vector changed", []RecordOp{block(k3, changed)}, mark},
		{"an element that is not finite", []RecordOp{block(k3, infinite)}, mark},
		{"a vector left out", []RecordOp{block(k3[1:], v3[1:])}, mark},
		{"two blocks as one", []RecordOp{gone(blocks[3]), block(k34, v34)}, mark},
		{"a block that ends too early", []RecordOp{block(k3[:1], v3[:1]), block(k3[1:], v3[1:])}, mark},
		{"a vector of a row that names none", []RecordOp{gone(last), block(append(slices.Clone(kl), tuple(500)), append(slices.Clone(vl), vl[0]))}, mark},
		{"a vector without a row", []RecordOp{gone(last), block(append(slices.Clone(kl), tuple(700)), append(slices.Clone(vl), vl[0]))}, mark},
		{"vectors of a field that has none", []RecordOp{put(vecKey(1, blocks[0].last()), raw)}, mark},
		{"a row twice", []RecordOp{put(vecKey(2, tuple(600)), typ.vecEncode([]string{tuple(3), tuple(600)}, [][]byte{v3[0], v3[0]}))}, mark},
		{"another coding than the least", []RecordOp{put(vecKey(2, blocks[3].last()), append(wide, make([]byte, 16*len(k3))...))}, mark},
		{"bytes after the block", []RecordOp{put(vecKey(2, blocks[3].last()), append(bytes.Clone(raw), 0))}, mark},
		{"a row deleted, its vector not", []RecordOp{{Op: "delete", Key: typedPartRow + tuple(3)}}, with(func(m *recTyped) { m.rows-- })},
		{"a row that names a vector no more", []RecordOp{put(typedPartRow+tuple(3), row)}, mark},
		{"a root that denies its vectors", []RecordOp{put(typedPartRow+tuple(900), row)}, with(func(m *recTyped) { m.rows++; m.vectors = false })},
		{"a key cut short", []RecordOp{put("\x30\x00\x00", raw)}, mark},
	}
	for _, b := range blocks[1:] { // a row that an earlier block has, too, where the block may still end
		k, v := rows(b)
		k, v = append([]string{tuple(0)}, k...), append([][]byte{blocks[0].bytes(0)}, v...)
		size, early := 0, false
		for i := range k {
			w := vecWeight(k[i], len(v[i]))
			size += w
			early = early || i < len(k)-1 && vecEnds(k[i], w, size)
		}
		if !early {
			cases = append(cases, struct {
				name string
				ops  []RecordOp
				mark recTyped
			}{"blocks that overlap", []RecordOp{block(k, v)}, mark})
			break
		}
	}
	if cases[len(cases)-1].name != "blocks that overlap" {
		t.Fatal("no block can take a row more")
	}
	// A coding wider than needed: whole numbers as float32.
	{
		k, v := rows(blocks[3])
		for i := range v {
			v[i] = must2(VectorValue(typ, []float32{1, 2, 3, float32(i)})).B
		}
		b := typ.vecEncode(k, v)
		if b[4] != vecU8 {
			t.Fatal("whole numbers are not coded in bytes")
		}
		head := bytes.Clone(b[:len(b)-4*len(k)])
		head[4] = vecF32
		for i := range v {
			head = append(head, v[i]...)
		}
		ops := []RecordOp{put(vecKey(2, k[len(k)-1]), head)}
		for i := range k {
			sum := sha256.Sum256(v[i])
			r, _, _ := rd.record(typedPartRow + k[i])
			vals, w, err := rd.written(r)
			mustOK(t, err)
			vals[0].SHA256 = &sum
			enc, _, err := w.encodeRow(vals, nil)
			mustOK(t, err)
			ops = append(ops, put(typedPartRow+k[i], enc))
		}
		cases = append(cases, struct {
			name string
			ops  []RecordOp
			mark recTyped
		}{"whole numbers as float32", ops, mark})
		good := slices.Clone(ops)
		good[0].Value = b
		f := must2(s.RecordsFork(id, 0, ""))
		x := must2(s.RecordsOpen(f.ID, 0))
		must2(s.recApply(x, &RecordBatch{Ops: good}, &mark))
		x.Close()
		must2(s.TypedCheck(f.ID, 0)) // the same with the right coding is in order
	}
	export := func(s *Store, id string) []byte {
		var b bytes.Buffer
		must2(s.RecordsExport(&b, id, 0, 0))
		return b.Bytes()
	}
	good := export(s, id)
	for i, c := range cases {
		f := must2(s.RecordsImport(bytes.NewReader(good), true))
		x := must2(s.RecordsOpen(f.ID, 0))
		if x.root.Contents() != root.Contents() || !x.root.Vectors {
			t.Fatalf("imported as new: %+v", x.root)
		}
		unlock := s.recLock(f.ID)
		_, err := s.recApply(x, &RecordBatch{Ops: c.ops}, &c.mark)
		unlock()
		x.Close()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if _, err := s.TypedCheck(f.ID, 0); err == nil {
			t.Errorf("%s: check finds nothing", c.name)
		}
		d := newTestStore(t)
		if _, err := d.RecordsImport(bytes.NewReader(export(s, f.ID)), i%2 == 0); err == nil {
			t.Errorf("%s: imported after a good generation", c.name)
		}
		must2(s.RecordsRetain(f.ID, 1))
		if _, err := d.RecordsImport(bytes.NewReader(export(s, f.ID)), true); err == nil {
			t.Errorf("%s: imported alone", c.name)
		}
	}
}

// Merges make blocks anew from the rows of both sides: what comes out is what a writer makes of the merged rows.
func TestDF248Merge(t *testing.T) {
	df248Blocks(t)
	s := newTestStore(t)
	for seed := range 5 {
		r := rand.New(rand.NewPCG(uint64(seed), 2480))
		row := func() df248Row {
			x := df248Row{fmt.Sprintf("t%d", r.IntN(5)), map[string][]float64{"e": df248Vec(r, "e")}}
			if r.IntN(2) == 0 {
				x.v["s"] = df248Vec(r, "s")
			}
			return x
		}
		base := df248Model{}
		for i := range 200 {
			base[int64(2*i)] = row()
		}
		write := func(id string, was, now df248Model) {
			var ops []string
			for k := range was {
				if _, ok := now[k]; !ok {
					ops = append(ops, fmt.Sprintf(`{"op":"delete","key":[%d]}`, k))
				}
			}
			for k, v := range now {
				if o, ok := was[k]; !ok || o.op("put", k) != v.op("put", k) {
					ops = append(ops, v.op("put", k))
				}
			}
			df248Put(t, s, id, ops...)
		}
		a := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
		write(a, nil, base)
		f := must2(s.RecordsFork(a, 0, "")).ID
		ours, theirs, want := maps.Clone(base), maps.Clone(base), maps.Clone(base)
		for k := range int64(460) { // rows of one side, of the other, or of neither; neighbours share blocks
			side := ours
			switch r.IntN(8) {
			case 0:
			case 1:
				side = theirs
			default:
				continue
			}
			if _, had := side[k]; had && r.IntN(3) == 0 {
				delete(side, k)
				delete(want, k)
			} else {
				side[k] = row()
				want[k] = side[k]
			}
		}
		ours[10], theirs[10] = row(), row()
		ours[11], theirs[11] = row(), row()
		want[10] = theirs[10]
		want[11] = row()
		write(a, base, ours)
		write(f, base, theirs)
		q := &RecordsMergeRequest{From: RecordsAt{ID: f}}
		if got := must2(s.RecordsMerge(a, q)); got.Status != "conflict" || got.ConflictCount != 2 {
			t.Fatalf("seed %d: %+v", seed, got)
		}
		given := strings.TrimSuffix(strings.TrimPrefix(want[11].op("put", 11), `{"op":"put","row":`), "}")
		q.Resolve = []RecordsResolve{{Tuple: json.RawMessage(`[10]`), Take: "theirs"}, {Tuple: json.RawMessage(`[11]`), Take: "row", Row: json.RawMessage(given)}}
		got := must2(s.RecordsMerge(a, q))
		if got.Status != "merged" {
			t.Fatalf("seed %d: %+v", seed, got)
		}
		must2(s.TypedCheck(a, 0))
		df248Check(t, s, a, 0, want, r)
		b := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
		write(b, nil, want)
		if x := must2(s.RecordsRootAt(b, 0)); x.Contents() != got.Root.Contents() || !got.Root.Vectors {
			t.Fatalf("seed %d: the merge has other contents than its rows", seed)
		}
	}
}

// Transactions, expressions, archives, a server and its owners; searches while batches go on.
func TestDF248Together(t *testing.T) {
	df248Blocks(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	mustOK(t, s.CreateBucket("app"))
	r := rand.New(rand.NewPCG(3, 248))
	id := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
	m := df248Model{}
	var ops []string
	for i := range int64(400) {
		m[i] = df248Row{fmt.Sprintf("t%d", i%5), map[string][]float64{"e": df248Vec(r, "e")}}
		if i%7 == 0 {
			m[i].v["e"] = nil
		}
		ops = append(ops, m[i].op("put", i))
	}
	df248Put(t, s, id, ops...)
	byTag := df247Index(t, s, id, false, IndexField{Path: "tag"}).ID
	// One decision for an object, rows with vectors and their index; the search then finds rows by the index.
	text := "v2"
	m2 := maps.Clone(m)
	m2[5] = df248Row{"rare", map[string][]float64{"e": {1, 2, 3, 4, 5}}}
	must2(s.Transact(t.Context(), TransactionRequest{Version: 3, Do: []TransactionChange{{Put: "s3://app/model", Text: &text}}, Roots: []TransactionRoot{
		{Records: id, Typed: &TypedBatch{Raw: []json.RawMessage{json.RawMessage(m2[5].op("put", 5))}}, Indexes: []string{byTag}}}}))
	df248Check(t, s, id, 3, m2, r)
	df248Check(t, s, id, 2, m, r)
	// An index gives rows in its order, which is not that of the keys.
	f := must2(s.RecordsFork(id, 3, "")).ID
	df248Put(t, s, f, `{"op":"update","row":{"id":9,"tag":"y3"}}`, `{"op":"update","row":{"id":99,"tag":"y2"}}`, `{"op":"update","row":{"id":299,"tag":"y1"}}`)
	byOrder := df247Index(t, s, f, false, IndexField{Path: "tag"}).ID
	far := must2(s.VectorNearest(t.Context(), &VectorRequest{Version: 1, From: RecordsAt{ID: f}, Field: "e", Metric: VectorL2, K: 9, Index: byOrder, Vectors: []json.RawMessage{json.RawMessage(`[1,2,3,4,5]`)},
		Where: &QueryExpr{Field: "tag", Op: "prefix", Value: json.RawMessage(`"y"`)}}))
	if len(far.Answers[0]) != 3 || far.Filter.Path != "index" {
		t.Fatalf("rows by an index: %+v %+v", far.Answers, far.Filter)
	}
	must2(s.TypedCheck(id, 0))
	ask := func(x string) *VectorRequest {
		q := &VectorRequest{Version: 1, From: RecordsAt{ID: id}, Field: "e", Metric: VectorL2, K: 1, Vectors: []json.RawMessage{json.RawMessage(`[1,2,3,4,5]`)}}
		if x != "" {
			mustOK(t, json.Unmarshal([]byte(x), &q.Where))
		}
		return q
	}
	got := must2(s.VectorNearest(t.Context(), ask(`{"field":"tag","op":"eq","value":"rare"}`)))
	if string(got.Answers[0][0].Key) != "[5]" || got.Answers[0][0].Distance != 0 || got.Filter.Path != "index" || *got.Selected != 1 {
		t.Fatalf("by an index: %+v %+v", got, got.Filter)
	}
	got = must2(s.VectorNearest(t.Context(), ask(`{"field":"id","op":"lt","value":8}`)))
	if got.Stats.Vectors != 6 || got.Stats.NoVector != 2 || got.Stats.Blocks > 3 {
		t.Fatalf("a few rows: %+v", got.Stats)
	}
	if got = must2(s.VectorNearest(t.Context(), ask(`{"field":"id","op":"lt","value":-8}`))); len(got.Answers[0]) != 0 || got.Stats.Blocks != 0 {
		t.Fatalf("no rows: %+v", got)
	}
	rows, _ := df247Rows(t, s, RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Select: []string{"id"}, Where: &QueryExpr{Field: "e", Op: "is", State: "null"}, Limit: 2})
	if fmt.Sprint(rows) != `[{"id":0} {"id":7}]` {
		t.Fatalf("rows without a vector: %s", rows)
	}
	rows, _ = df247Rows(t, s, RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Select: []string{"e"}, Where: &QueryExpr{Field: "id", Op: "eq", Value: json.RawMessage("5")}})
	if fmt.Sprint(rows) != `[{"e":[1,2,3,4,5]}]` {
		t.Fatalf("a vector in a query: %s", rows)
	}
	_, res := df247Rows(t, s, RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Aggregate: []QueryAggregate{{Op: "count", Field: "e"}}})
	if fmt.Sprint(string(res.Aggregates[0])) != "342" {
		t.Fatalf("vectors: %s", res.Aggregates)
	}
	for _, q := range []RecordsQuery{{Where: &QueryExpr{Field: "e", Op: "eq", Value: json.RawMessage(`[1,2,3,4,5]`)}}, {Order: []QueryOrder{{Field: "e"}}}, {Aggregate: []QueryAggregate{{Op: "max", Field: "e"}}}} {
		q.Version, q.From = 1, RecordsAt{ID: id}
		if _, err := s.RecordsQuery(t.Context(), &q, func(*QueryResult, *QueryRow) (bool, error) { return false, nil }); !errors.Is(err, errQuery) {
			t.Errorf("%+v: %v", q, err)
		}
	}
	if _, err := s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: "e"}}}, IndexRefreshOptions{}); err == nil {
		t.Error("an ordered index of vectors")
	}
	bad := func(f func(q *VectorRequest)) {
		t.Helper()
		q := ask("")
		f(q)
		if _, err := s.VectorNearest(t.Context(), q); err == nil {
			t.Errorf("taken: %+v", q)
		}
	}
	bad(func(q *VectorRequest) { q.Version = 2 })
	bad(func(q *VectorRequest) { q.Field = "tag" })
	bad(func(q *VectorRequest) { q.Field = "nope" })
	bad(func(q *VectorRequest) { q.Metric = "l2" })
	bad(func(q *VectorRequest) { q.K = 0 })
	bad(func(q *VectorRequest) { q.K = vecKMax + 1 })
	bad(func(q *VectorRequest) { q.Vectors = nil })
	bad(func(q *VectorRequest) { q.Vectors[0] = json.RawMessage(`[1,2,3,4]`) })
	bad(func(q *VectorRequest) { q.Vectors[0] = json.RawMessage(`null`) })
	bad(func(q *VectorRequest) { q.Metric, q.Vectors[0] = VectorCosine, json.RawMessage(`[0,0,0,0,0]`) })
	bad(func(q *VectorRequest) { q.Fields = []string{"nope"} })
	bad(func(q *VectorRequest) { q.Index = byTag })
	bad(func(q *VectorRequest) { q.From.Commitment = strings.Repeat("0", 64) })
	bad(func(q *VectorRequest) { q.From.Generation = 77 })
	bad(func(q *VectorRequest) {
		q.Where, q.MaxRead = &QueryExpr{Field: "tag", Op: "ne", Value: json.RawMessage(`""`)}, 3
	})
	over, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.VectorNearest(over, ask("")); !errors.Is(err, context.Canceled) {
		t.Errorf("a search that was given up: %v", err)
	}
	// What an index of vectors reads: rows from a place on, and exact distances of some.
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	tuple := func(n int64) string { return string(must2(rd.schema.Tuple([]TypedValue{TypedInt(n)}))) }
	next := int64(101)
	mustOK(t, rd.Vectors(t.Context(), "e", tuple(100), func(v *VectorRows) error {
		for i := range v.Len() {
			if next%7 == 0 {
				next++
			}
			want := m[next].v["e"]
			if v.Tuple(i) != tuple(next) || !slices.Equal(v.Floats(i), want) || !bytes.Equal(v.Bytes(i), must2(VectorValue(df248Typ("e"), want)).B) {
				t.Fatalf("row %d of the stream: %x %v", next, v.Tuple(i), v.Floats(i))
			}
			next++
		}
		return nil
	}))
	if next != 399 { // which has none
		t.Fatalf("the stream ends at %d", next)
	}
	q := []float64{1, 0, 2, 0, 3}
	exact := must2(rd.Exact(t.Context(), "e", VectorIP, must2(VectorValue(df248Typ("e"), q)).B, []string{tuple(1), tuple(7), tuple(300), tuple(5000)}))
	a, _ := df248Dist("ip", q, m[1].v["e"])
	b, _ := df248Dist("ip", q, m[300].v["e"])
	if len(exact) != 2 || exact[0].Distance != min(a, b) || exact[1].Distance != max(a, b) {
		t.Fatalf("exact: %+v, want %v %v", exact, a, b)
	}
	// An archive.
	name := filepath.Join(t.TempDir(), "a.zsa")
	file := must2(os.Create(name))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), file, archiveOptions{codec: archLZMA}))
	mustOK(t, file.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	x := must2(OpenStore(d))
	defer x.Close()
	df248Check(t, x, id, 3, m2, r)
	if p, q := must2(s.RecordsRootAt(id, 0)), must2(x.RecordsRootAt(id, 0)); p.Commitment() != q.Commitment() {
		t.Fatal("an archived generation is another")
	}
	// A server.
	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	call := func(c syncClientConfig, method, op string, q url.Values, body string, want int) []byte {
		t.Helper()
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, op, resp.StatusCode, data)
		}
		return data
	}
	one, two := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(one, "POST", "typed/create", nil, df248Schema, 200), &root))
	call(one, "POST", "typed/batch", url.Values{"id": {root.ID}}, `{"ops":[`+m2[5].op("put", 1)+`,{"op":"put","row":{"id":2,"tag":"z","e":[0,0,0,0,0]}}]}`, 200)
	body := `{"version":1,"from":{"id":"` + root.ID + `"},"field":"e","metric":"cosine","vectors":["AACAPwAAAEAAAEBAAACAQAAAoEA="],"k":3,"fields":["e"]}`
	if data := call(one, "POST", "typed/nearest", nil, body, 200); !bytes.Contains(data, []byte(`"answers":[[{"key":[1],"distance":`)) || !bytes.Contains(data, []byte(`"row":{"e":[1,2,3,4,5]}`)) || !bytes.Contains(data, []byte(`"no_direction":1`)) {
		t.Fatalf("nearest: %s", data)
	}
	call(two, "POST", "typed/nearest", nil, body, 404)
	call(one, "POST", "typed/nearest", nil, strings.Replace(body, `"k":3`, `"k":3,"where":{"field":"tag","op":"eq","value":"z"},"index":"`+byTag+`"`, 1), 404)
	call(one, "POST", "typed/nearest", nil, strings.Replace(body, `"k":3`, `"k":3,"nope":1`, 1), 400)
	call(one, "POST", "typed/nearest", nil, strings.Replace(body, `"cosine"`, `"l1"`, 1), 400)
	// Searches beside batches: each sees one generation. A batch moves every vector of a row by one and the same.
	live := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int64"},{"name":"v","type":"vector(float32,2)"}],"key":["k"]}`), "")).ID
	all := func(n int) (ops []string) {
		for k := range 300 {
			ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"k":%d,"v":[%d,%d]}}`, k, n, k))
		}
		return ops
	}
	df248Put(t, s, live, all(0)...)
	var ws sync.WaitGroup
	done := make(chan struct{})
	fail := make(chan error, 8)
	for range 3 {
		ws.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				r, err := s.VectorNearest(context.Background(), &VectorRequest{Version: 1, From: RecordsAt{ID: live}, Field: "v", Metric: VectorL2, K: 300, Vectors: []json.RawMessage{json.RawMessage(`[0,0]`)}})
				if err != nil {
					fail <- err
					return
				}
				g := float64(r.From.Generation - 2)
				for k, h := range r.Answers[0] {
					if h.Distance != g*g+float64(k*k) || len(r.Answers[0]) != 300 {
						fail <- fmt.Errorf("generation %v: %s at %v", g+2, h.Key, h.Distance)
						return
					}
				}
			}
		})
	}
	for n := range 25 {
		df248Put(t, s, live, all(n+1)...)
	}
	close(done)
	ws.Wait()
	close(fail)
	for err := range fail {
		t.Error(err)
	}
	if n := s.vols.vecs.extra.Load(); n != 0 {
		t.Errorf("%d workers were not given back", n)
	}
}

// Kept blocks: no more than the bound, and a pass over more than fits still finds some.
func TestDF248Cache(t *testing.T) {
	df248Blocks(t)
	old := vecCacheBytes
	vecCacheBytes = 20000
	defer func() { vecCacheBytes = old }()
	s := newTestStore(t)
	make := func() string {
		id := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int64"},{"name":"v","type":"vector(float64,8)"}],"key":["k"]}`), "")).ID
		var ops []string
		r := rand.New(rand.NewPCG(5, uint64(len(id))))
		for k := range 1000 {
			ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"k":%d,"v":[%v,0,0,0,0,0,0,%d]}}`, k, r.Float64(), k))
		}
		df248Put(t, s, id, ops...)
		return id
	}
	read := func(id string) int64 {
		q := &VectorRequest{Version: 1, From: RecordsAt{ID: id}, Field: "v", Metric: VectorL2, K: 1, Vectors: []json.RawMessage{json.RawMessage(`[0,0,0,0,0,0,0,0]`)}}
		r := must2(s.VectorNearest(t.Context(), q))
		if c := &s.vols.vecs; c.bytes > 20000 || len(c.m) != c.lru.Len() {
			t.Fatalf("%d bytes are kept in %d blocks", c.bytes, len(c.m))
		}
		return r.Stats.Read
	}
	a, b := make(), make()
	first := read(a)
	if again := read(a); again > first-5000 || again == 0 {
		t.Fatalf("read %d, then %d", first, again)
	}
	for range 2 * vecCacheAge {
		read(b)
	}
	if again := read(b); again > first-5000 {
		t.Fatalf("another collection never gets in: %d of %d", again, first)
	}
}

// The command: files in and out, with the rows' other fields beside them, and searches.
func TestDF248CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	dir := t.TempDir()
	run := func(ok bool, args ...string) string {
		t.Helper()
		c := exec.Command(bin, append([]string{args[0], args[1], "-store", filepath.Join(dir, "S")}, args[2:]...)...)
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
	file := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		mustOK(t, os.WriteFile(p, data, 0o644))
		return p
	}
	contents := func(out string) string {
		var r struct {
			Root struct{ ID, Contents string }
			ID   string
		}
		mustOK(t, json.Unmarshal([]byte(out), &r))
		return cmp.Or(r.Root.Contents, r.ID)
	}
	schema := file("s.json", []byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,3)","optional":true},{"name":"t","type":"text","optional":true},{"name":"s","type":"sparse(float64,6)","optional":true}],"key":["id"]}`))
	id := contents(run(true, "typed", "create", schema))
	var fv, bv, npy bytes.Buffer
	mustOK(t, npyWrite(&npy, "<f8", "(4, 3)"))
	for i := range 4 {
		binary.Write(&fv, binary.LittleEndian, int32(3))
		binary.Write(&fv, binary.LittleEndian, []float32{float32(i), 0.5, 2})
		binary.Write(&bv, binary.LittleEndian, int32(3))
		bv.Write([]byte{byte(i), 7, 255})
		binary.Write(&npy, binary.LittleEndian, []float64{float64(i), 0.1, 2})
	}
	run(true, "typed", "import-vectors", id, "v", file("a.fvecs", fv.Bytes()), "-batch", "3")
	run(true, "typed", "import-vectors", id, "v", file("b.bvecs", bv.Bytes()), "-first", "10")
	if got := run(true, "typed", "scan", id, "-fields", "id,v", "-from", "[3]", "-to", "[11]"); got != "{\"id\":3,\"v\":[3,0.5,2]}\n{\"id\":10,\"v\":[0,7,255]}\n" {
		t.Fatal(got)
	}
	if msg := run(false, "typed", "import-vectors", id, "v", file("c.npy", npy.Bytes()), "-first", "20"); !strings.Contains(msg, "-round") {
		t.Fatal(msg)
	}
	rows := file("rows.jsonl", []byte("{\"id\":20,\"t\":\"x\"}\n\n{\"id\":21}\n{\"t\":\"y\", \"id\":22 }\n{\"id\":23,\"t\":\"x\"}"))
	run(true, "typed", "import-vectors", id, "v", filepath.Join(dir, "c.npy"), "-rows", rows, "-round")
	run(false, "typed", "import-vectors", id, "v", filepath.Join(dir, "c.npy"), "-rows", file("few.jsonl", []byte("{\"id\":20}\n")), "-round")
	run(false, "typed", "import-vectors", id, "v", filepath.Join(dir, "a.fvecs"), "-rows", file("many.jsonl", []byte("{\"id\":30}\n{\"id\":31}\n{\"id\":32}\n{\"id\":33}\n{\"id\":34}\n")))
	run(false, "typed", "import-vectors", id, "s", filepath.Join(dir, "a.fvecs"))
	run(false, "typed", "import-vectors", id, "t", filepath.Join(dir, "a.fvecs"))
	run(false, "typed", "import-vectors", id, "v", file("cut.fvecs", fv.Bytes()[:40]), "-first", "90")
	want := "{\"complete\":true,\"generation\":%d,\"hits\":[{\"key\":[20],\"distance\":0,\"row\":{\"t\":\"x\"}},{\"key\":[23],\"distance\":9,\"row\":{\"t\":\"x\"}}],\"metric\":\"l2sq\",\"query\":0}\n"
	if got := run(true, "typed", "nearest", id, "v", "-query", "[0,0.1,2]", "-k", "5", "-where", `{"field":"t","op":"eq","value":"x"}`, "-fields", "t"); !strings.Contains(got, strings.SplitN(want, "%d", 2)[1]) {
		t.Fatal(got)
	}
	if got := run(true, "typed", "nearest", id, "v", "-queries", filepath.Join(dir, "a.fvecs"), "-k", "1", "-limit", "3", "-within", "0"); strings.Count(got, `"distance":0`) != 3 || !strings.Contains(got, `"hits":[{"key":[2],"distance":0}],"metric":"l2sq","query":2`) {
		t.Fatal(got)
	}
	run(false, "typed", "nearest", id, "v")
	// Out and in again: equal contents.
	run(true, "typed", "batch", id, file("ops", []byte(`{"op":"update","row":{"id":1,"s":{"0":0.1,"5":-2}}}`+"\n"+`{"op":"update","row":{"id":2,"s":{}}}`+"\n"+`{"op":"delete","key":[22]}`)))
	out := func(n string) string { return filepath.Join(dir, n) }
	run(true, "typed", "export-vectors", id, "v", out("o.npy"), "-rows", out("o.jsonl"))
	run(true, "typed", "export-vectors", id, "v", out("o.fvecs"))
	run(true, "typed", "export-vectors", id, "s", out("o.npz"), "-rows", out("s.jsonl"))
	run(false, "typed", "export-vectors", id, "s", out("o2.npy"))
	if _, err := os.Stat(out("o2.npy")); err == nil {
		t.Fatal("a file of a refused export")
	}
	again := contents(run(true, "typed", "create", schema))
	c := contents(run(true, "typed", "import-vectors", again, "v", out("o.npy"), "-rows", out("o.jsonl")))
	var head struct{ Root struct{ Contents string } }
	mustOK(t, json.Unmarshal([]byte(run(true, "typed", "schema", id)), &head))
	if c != head.Root.Contents {
		t.Fatalf("what came back has other contents:\n%s\n%s", run(true, "typed", "scan", id), run(true, "typed", "scan", again))
	}
	var was struct{ Unchanged, Updated, Inserted int }
	mustOK(t, json.Unmarshal([]byte(run(true, "typed", "import-vectors", again, "s", out("o.npz"), "-rows", out("s.jsonl"))), &was))
	if was.Unchanged != 2 {
		t.Fatalf("a sparse matrix came back changed: %+v", was)
	}
	run(true, "typed", "import-vectors", again, "v", out("o.fvecs"), "-update", "-rows", file("keys.jsonl", []byte("{\"id\":0}\n{\"id\":1}\n{\"id\":2}\n{\"id\":3}\n{\"id\":10}\n{\"id\":11}\n{\"id\":12}\n{\"id\":13}\n{\"id\":20}\n{\"id\":21}\n{\"id\":23}\n")))
	if got := run(true, "typed", "get", again, "[1]"); got != `{"id":1,"v":[1,0.5,2],"s":{"0":0.1,"5":-2}}`+"\n" {
		t.Fatal(got)
	}
	run(true, "typed", "check", again)
}

// Blocks that are damaged are refused and never panic; what is read is coded again to a block that reads the same.
func FuzzDF248Block(f *testing.F) {
	types := []TypedType{df248Typ("e"), df248Typ("d"), df248Typ("s")}
	r := rand.New(rand.NewPCG(1, 1))
	for i, typ := range types {
		for range 4 {
			var k []string
			var v [][]byte
			for j := range 1 + r.IntN(5) {
				k, v = append(k, fmt.Sprintf("key%d", j)), append(v, must2(VectorValue(typ, df248Vec(r, []string{"e", "d", "s"}[i]))).B)
			}
			f.Add(byte(i), typ.vecEncode(k, v))
		}
	}
	f.Fuzz(func(t *testing.T, kind byte, b []byte) {
		typ := types[int(kind)%len(types)]
		x, err := typ.vecParseBlock(b)
		if err != nil {
			if !errors.Is(err, errRecordsNode) {
				t.Fatal(err)
			}
			return
		}
		var vals [][]byte
		for i := range x.keys {
			vals = append(vals, x.bytes(i))
			if typ.Kind == TypedVector && len(vals[i]) != int(typ.Dim)*typ.elemSize() {
				t.Fatalf("row %d has %d bytes", i, len(vals[i]))
			}
			if typ.vecHolds(vals[i]) != nil {
				return // admission refuses it
			}
		}
		y := must2(typ.vecParseBlock(typ.vecEncode(x.keys, vals)))
		if !slices.Equal(x.keys, y.keys) || y.code > x.code {
			t.Fatal("coded again it is another")
		}
		for i := range vals {
			if !bytes.Equal(y.bytes(i), vals[i]) {
				t.Fatalf("row %d: %x, was %x", i, y.bytes(i), vals[i])
			}
		}
	})
}

// Counting from the front finds what a search of the whole list does.
func TestDF248UpTo(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 248))
	for range 3000 {
		var l []string
		for range r.IntN(20) {
			l = append(l, string(rune('a'+r.IntN(26))))
		}
		slices.Sort(l)
		l = slices.Compact(l)
		k := string(rune('a' + r.IntN(26)))
		want := 0
		for _, x := range l {
			want += b2i(x <= k)
		}
		if got := vecUpTo(l, k); got != want {
			t.Fatalf("%q in %q: %d, want %d", k, l, got, want)
		}
	}
}

// The only field of vectors goes: the collection still says that it has some, until nothing of them can be left, which is never.
func TestDF248Dropped(t *testing.T) {
	df248Blocks(t)
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int64"},{"name":"v","type":"vector(float32,2)"}],"key":["k"]}`), "")).ID
	var ops []string
	for i := range 100 {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"k":%d,"v":[%d,1]}}`, i, i))
	}
	df248Put(t, s, id, ops...)
	blocks := func() (n int) {
		rd := must2(s.RecordsOpen(id, 0))
		defer rd.Close()
		must2(rd.Scan(RecordsScan{Prefix: typedPartVector}, func(Record) error { n++; return nil }))
		return n
	}
	before := blocks()
	must2(s.TypedCommit(id, df247Evolve(`{"op":"drop","name":"v"}`)))
	for i, want := range []int{before, 0} {
		c := must2(s.TypedCheck(id, 0))
		if !c.Root.Vectors || blocks() != want || int(c.Vectors) != 100-100*i {
			t.Fatalf("%d blocks, want %d: %+v", blocks(), want, c)
		}
		var b bytes.Buffer
		must2(s.RecordsExport(&b, id, 0, 0))
		must2(newTestStore(t).RecordsImport(&b, false))
		ops = ops[:0]
		for i := range 100 { // rows written anew have no vector any more
			ops = append(ops, fmt.Sprintf(`{"op":"delete","key":[%d]}`, i))
		}
		if i == 0 {
			df248Put(t, s, id, ops...)
		}
	}
}

// More rows than a query sorts at once, found by an index: none of them is left out.
func TestDF248Selected(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int32"},{"name":"n","type":"int32"},{"name":"v","type":"vector(float32,1)"}],"key":["k"]}`), "")).ID
	const rows = tqMaxLimit + 5000
	b := &TypedBatch{}
	for i := range rows {
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{2, TypedInt(int64(rows - i))}, {3, must2(VectorValue(TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: 1}, []float32{float32(i)}))}}})
	}
	must2(s.TypedCommit(id, b))
	index := df247Index(t, s, id, false, IndexField{Path: "n"}).ID
	for _, by := range []string{index, "none"} {
		r := must2(s.VectorNearest(t.Context(), &VectorRequest{Version: 1, From: RecordsAt{ID: id}, Field: "v", Metric: VectorL2, K: 2, Vectors: []json.RawMessage{json.RawMessage(`[1e6]`)},
			Where: &QueryExpr{Field: "n", Op: "gt", Value: json.RawMessage(`1`)}, Index: by}))
		if *r.Selected != rows-1 || r.Stats.Vectors != rows-1 || string(r.Answers[0][0].Key) != fmt.Sprintf("[%d]", rows-2) || (r.Filter.Path == "index") != (by == index) {
			t.Fatalf("by %s: %d selected, %d looked at, %s first, %+v", by, *r.Selected, r.Stats.Vectors, r.Answers[0][0].Key, r.Filter)
		}
	}
}

// A batch that is cut off before its root has its name leaves rows, blocks and answers as they were, across a collection and a reopen.
func TestDF248Crash(t *testing.T) {
	df248Blocks(t)
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	r := rand.New(rand.NewPCG(6, 248))
	id := must2(s.TypedCreate(df244Schema(t, df248Schema), "")).ID
	m, n := df248Model{}, df248Model{}
	var ops, more []string
	for i := range int64(150) {
		m[i] = df248Row{"t1", map[string][]float64{"e": df248Vec(r, "e"), "s": df248Vec(r, "s")}}
		n[i] = df248Row{"t2", map[string][]float64{"e": df248Vec(r, "e")}}
		ops, more = append(ops, m[i].op("put", i)), append(more, n[i].op("put", i))
	}
	df248Put(t, s, id, ops...)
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
		df248Put(t, s, id, more...)
	}()
	testHook = nil
	s.Close()
	must2(gcCollect(dir, true))
	s = must2(OpenStore(dir))
	defer s.Close()
	must2(s.TypedCheck(id, 0))
	df248Check(t, s, id, 0, m, r)
	if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
		t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
	}
	df248Put(t, s, id, more...)
	df248Check(t, s, id, 0, n, r)
}
