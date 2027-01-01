package main

// DF253: compact vector indexes (section 16zz15). The model is a map of rows and the distance as section 16zz10's text defines it (df248Dist), which shares nothing with codes.

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

type df253Model map[int64][]float64 // nil: null

func df253Type(elem string, dim int) TypedType {
	t, ok := vecTypeOf(fmt.Sprintf("vector(%s,%d)", elem, dim))
	if !ok {
		panic(elem)
	}
	return t
}

func df253Bytes(t TypedType, v []float64) []byte {
	return must2(VectorValue(t, v)).B
}

func df253Create(t testing.TB, s *Store, typ TypedType) string {
	return must2(s.TypedCreate(df244Schema(t, fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"tag","type":"text"},{"name":"v","type":"%s","nullable":true}],"key":["id"]}`, typ)), "")).ID
}

func df253Put(t testing.TB, s *Store, id string, typ TypedType, tag string, rows df253Model, del ...int64) *RecordsRoot {
	t.Helper()
	b := &TypedBatch{}
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		x := TypedValue{State: TypedNull}
		if rows[k] != nil {
			x = TypedBytes(df253Bytes(typ, rows[k]))
		}
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(k)}, Set: []TypedCell{{2, TypedBytes(tag)}, {3, x}}})
	}
	for _, k := range del {
		b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
	}
	return must2(s.TypedCommit(id, b)).Root
}

func (m df253Model) near(metric string, q []float64, keep func(int64) bool) (out []VectorCandidate) {
	for k, v := range m {
		if v == nil || keep != nil && !keep(k) {
			continue
		}
		if d, ok := df248Dist(metric, q, v); ok {
			out = append(out, VectorCandidate{df249Key(k), d})
		}
	}
	slices.SortFunc(out, VectorCandidate.cmp)
	return
}

// df253Vec makes vectors that codes may find hard: near a few points, far from zero, of one element, all alike, tiny, integers.
func df253Vec(r *rand.Rand, typ TypedType, kind int) []float64 {
	v := make([]float64, typ.Dim)
	scale := []float64{1, 1, 1e-3, 100}[kind%4]
	for i := range v {
		v[i] = r.NormFloat64() * scale
	}
	switch kind % 7 {
	case 1:
		for i := range v {
			v[i] = v[i]*.01 + float64(kind%3)*5
		}
	case 2:
		one := r.IntN(len(v))
		for i := range v {
			v[i] = float64(b2i(i == one)) * 3
		}
	case 3:
		for i := range v {
			v[i] = float64(r.IntN(3))
		}
	case 4:
		for i := range v {
			v[i] = float64(kind % 5)
		}
	case 5:
		for i := range v {
			v[i] = v[i] + 1e4
		}
	}
	for i := range v {
		if typ.Elem == TypedFloat32 {
			v[i] = float64(float32(v[i]))
		}
	}
	return v
}

func df253Small(t testing.TB) {
	df248Blocks(t)
	df249Set(t, &quantPartRows, 16)
	df249Set(t, &quantCount, func(rows int64) int { return max(1, int(rows/24)) })
}

// df253Check proves the form of an index, and its answers for a generation of the source against the model.
func df253Check(t *testing.T, s *Store, ix, id string, gen uint64, typ TypedType, metric string, m df253Model, r *rand.Rand) {
	t.Helper()
	src := must2(s.TypedOpen(id, gen))
	defer src.Close()
	x := must2(s.QuantFor(ix, src.rd.root))
	defer x.Close()
	if c := must2(s.QuantVerify(t.Context(), ix, x.Root().Gen)); len(c.Problems) > 0 {
		t.Fatal(c.Problems)
	}
	for n := range 6 {
		q := df253Vec(r, typ, r.IntN(28))
		if n%3 == 0 { // a row
			for _, v := range m {
				if v != nil {
					q = slices.Clone(v)
					break
				}
			}
		}
		if size, _ := df248Dist("ip", q, q); size == 0 {
			q[0] = 1
		}
		var match func(string) bool
		var keep func(int64) bool
		if n%2 == 1 {
			mod := int64(2 + r.IntN(30))
			keep = func(k int64) bool { return k%mod == 1 }
			in := map[string]bool{}
			for k := range m {
				in[df249Key(k)] = keep(k)
			}
			match = func(k string) bool { return in[k] }
		}
		want := m.near(metric, q, keep)
		k := 1 + r.IntN(12)
		a := must2(x.Search(t.Context(), src, QuantQuery{Value: df253Bytes(typ, q), K: k, Complete: true, Match: match}))
		if !a.Complete || !slices.Equal(a.Hits, want[:min(k, len(want))]) {
			t.Fatalf("%s, %d bits, k %d: %v\nnot %v\n%+v", metric, x.Def().Bits, k, a.Hits, want[:min(k, len(want))], a)
		}
		a = must2(x.Search(t.Context(), src, QuantQuery{Value: df253Bytes(typ, q), K: k, Cells: 1 + r.IntN(4), Match: match}))
		at := map[string]float64{}
		for _, h := range want {
			at[h.Tuple] = h.Distance
		}
		if a.Complete != (x.State().Rows == 0) || !slices.IsSortedFunc(a.Hits, VectorCandidate.cmp) || len(a.Hits) == 0 && len(want) > 0 {
			t.Fatalf("approximate: %+v of %d", a, len(want))
		}
		for _, h := range a.Hits {
			if d, ok := at[h.Tuple]; !ok || d != h.Distance {
				t.Fatalf("row %x at %v, truly %v %v", h.Tuple, h.Distance, d, ok)
			}
		}
		// Every row is in one cell, between its bounds.
		f := must2(x.Bounds(df253Bytes(typ, q), true))
		all := map[string]float64{}
		for _, h := range m.near(metric, q, nil) {
			all[h.Tuple] = h.Distance
		}
		for c := range x.Cells() {
			mustOK(t, f(c, func(tuple string, least, most float64) {
				if d, ok := all[tuple]; !ok || d < least || d > most {
					t.Fatalf("%s, %d bits: row %x is at %v %v, its code says %v to %v", metric, x.Def().Bits, tuple, d, ok, least, most)
				}
				delete(all, tuple)
			}))
		}
		if len(all) > 0 {
			t.Fatalf("%d rows are in no cell", len(all))
		}
	}
}

// A collection that changes, and indexes of it that follow: by what differs, from the rows alone, as a stage, within a transaction; each answers as the model does.
func TestDF253Model(t *testing.T) {
	df253Small(t)
	for seed, c := range []struct {
		typ    TypedType
		metric string
		bits   int
	}{{df253Type("float32", 5), "l2sq", 4}, {df253Type("float32", 130), "cosine", 1}, {df253Type("float64", 70), "ip", 3}, {df253Type("float64", 64), "l2sq", 8}, {df253Type("float32", 33), "ip", 1}, {df253Type("float32", 200), "cosine", 7}} {
		t.Run(fmt.Sprintf("%s %s %d", c.typ, c.metric, c.bits), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(uint64(seed), 53))
			s := newTestStore(t)
			id := df253Create(t, s, c.typ)
			m := df253Model{}
			ix := must2(s.QuantCreate(t.Context(), QuantIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: c.metric, Bits: c.bits, Seed: uint64(seed)}, AnnRefreshOptions{})).ID // of nothing
			hows := map[string]int{}
			type old struct {
				gen uint64
				m   df253Model
			}
			var olds []old
			for step := range 14 {
				some, del := df253Model{}, []int64{}
				n := []int{150, 1, 20, 0, 3, 200}[step%6]
				for range n {
					k := r.Int64N(700)
					some[k] = df253Vec(r, c.typ, r.IntN(28))
					if r.IntN(15) == 0 {
						some[k] = nil
					}
				}
				for k := range m {
					if _, ok := some[k]; !ok && r.IntN(20) == 0 {
						del = append(del, k)
					}
				}
				slices.Sort(del)
				if step == 10 { // the distribution is another
					for k := range m {
						some[k] = df253Vec(r, c.typ, 7) // far apart
						for i := range some[k] {
							some[k][i] *= 64
						}
					}
					del = nil
				}
				if n == 0 { // other fields only
					for k, v := range m {
						if !slices.Contains(del, k) {
							some[k] = v
						}
					}
					del = nil
				}
				root := df253Put(t, s, id, c.typ, fmt.Sprint(step), some, del...)
				was := maps.Clone(m)
				maps.Copy(m, some)
				for _, k := range del {
					delete(m, k)
				}
				if step%4 == 3 {
					must2(s.RecordsRetain(id, 1)) // what the index was made from is gone
					olds = nil
				}
				y := must2(s.QuantRefresh(t.Context(), ix, AnnRefreshOptions{}))
				hows[y.How+" "+y.Compared]++
				if n == 0 && step%4 != 3 && (y.How != "refreshed" || y.Written != 0) {
					t.Fatalf("other fields changed: %+v", y)
				}
				df253Check(t, s, ix, id, 0, c.typ, c.metric, m, r)
				if len(olds) > 0 && step%4 != 3 {
					df253Check(t, s, ix, id, olds[0].gen, c.typ, c.metric, olds[0].m, r)
				}
				_ = was
				olds = append([]old{{root.Gen, maps.Clone(m)}}, olds...)
				if y := must2(s.QuantRefresh(t.Context(), ix, AnnRefreshOptions{})); y.How != "current" {
					t.Fatalf("again: %+v", y)
				}
			}
			if hows["refreshed difference"] < 4 || hows["refreshed rows"] == 0 || hows["rebuilt rows"] < 1+b2i(c.metric != "cosine") { // directions are never farther apart than these
				t.Fatal(hows)
			}
			// All rows go, and some come.
			df253Put(t, s, id, c.typ, "", nil, slices.Sorted(maps.Keys(m))...)
			if y := must2(s.QuantRefresh(t.Context(), ix, AnnRefreshOptions{})); y.State.Rows != 0 || y.State.Cells != 0 {
				t.Fatalf("no rows: %+v", y.State)
			}
			m = df253Model{1: df253Vec(r, c.typ, 0)}
			df253Put(t, s, id, c.typ, "", m)
			must2(s.QuantRefresh(t.Context(), ix, AnnRefreshOptions{}))
			df253Check(t, s, ix, id, 0, c.typ, c.metric, m, r)
		})
	}
}

// What is sure is so for rows that are made to be coded badly, and what is likely is not sure.
func TestDF253Bounds(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 53))
	broken, rows := 0, 0
	for _, dim := range []int{1, 2, 64, 100, 192, 1000} {
		for _, metric := range []string{"l2sq", "cosine", "ip"} {
			for _, b := range []int{1, 2, 4, 8} {
				typ := df253Type("float64", dim)
				p := must2(QuantIndexDef{Source: newUUIDv7(), Field: IndexField{Path: "v", ID: 3, Type: typ.String()}, Metric: metric, Bits: b}.plan())
				turned := func(v []float64) ([]float32, float64) {
					x, size, ok, err := p.turn(v, "")
					if mustOK(t, err); !ok {
						t.Fatal("no direction")
					}
					if n, _ := df248Dist("ip", v, v); metric != "cosine" && math.Abs(size-math.Sqrt(-n)) > 1e-9*size {
						t.Fatalf("turned, a length of %v is %v", math.Sqrt(-n), size)
					}
					return x, size
				}
				for try := range 40 {
					scale := []float64{1, 1e-12, 1e12, 1}[try%4]
					c, v, q := make([]float64, dim), make([]float64, dim), make([]float64, dim)
					for i := range c {
						c[i] = (r.NormFloat64() + 3*float64(try%3)) * scale
						v[i] = c[i] + r.NormFloat64()*scale*[]float64{1, 1e-4, 0}[try/4%3]
						q[i] = c[i] + r.NormFloat64()*scale*[]float64{1, 1e-5}[try/2%2]
					}
					cx, cs := turned(c)
					x, size := turned(v)
					qx, qs := turned(q)
					if try%5 == 4 { // a question along the error of the signs of this very row: nothing is likely of it
						row := quantRow{tuple: "x"}
						p.code(&row, x, cx, size)
						to := slices.Clone(cx)
						for i := range to {
							sign := float32(1)
							if row.planes[i>>6]>>(i&63)&1 == 0 {
								sign = -1
							}
							to[i] += x[i] - cx[i] - row.f*sign
						}
						if metric != "l2sq" {
							continue
						}
						qx = to
					}
					row := quantRow{tuple: "x"}
					p.code(&row, x, cx, size)
					book := [8]byte{1}
					route, fine := p.encode(book, 7, []quantRow{row})
					page := must2(p.decode(route, book, 7, 1))
					var f *quantFine
					if b > 1 {
						f = must2(p.decodeFine(fine, page, 7))
					}
					back := p.row(page, f, 0)
					if again, more := p.encode(book, 7, []quantRow{back}); !bytes.Equal(again, route) || !bytes.Equal(more, fine) {
						t.Fatal("a row does not come back")
					}
					d, ok := df248Dist(metric, q, v)
					if try%5 == 4 { // in the space of the codes
						d = 0
						for i := range qx {
							e := float64(qx[i]) - float64(x[i])
							d += e * e
						}
					}
					if !ok {
						continue
					}
					if try%5 == 4 {
						qs = 0
						for _, e := range qx {
							qs += float64(e) * float64(e)
						}
						qs = math.Sqrt(qs)
					}
					a := p.ask(qx, qs)
					a.at(cx, cs)
					for _, sure := range []bool{true, false} {
						a.scan(page, sure)
						e, by := a.d[0], a.by[0]
						e2, by2 := e, by
						if f != nil {
							e2, by2 = a.refine(page, f, 0, sure)
						}
						if sure && (math.Abs(d-e) > by || math.Abs(d-e2) > by2) {
							t.Fatalf("%s, dim %d, %d bits, try %d: %v is not %v +- %v or not %v +- %v", metric, dim, b, try, d, e, by, e2, by2)
						}
						if !sure && dim >= 64 {
							rows++
							broken += b2i(math.Abs(d-e) > by)
						}
						if least := quantLeast(metric, math.Sqrt(quantSquare(qx, cx)), cs, qs, float64(row.r)); least > d {
							t.Fatalf("%s: a cell with a row at %v says %v", metric, d, least)
						}
					}
				}
			}
		}
	}
	// Rows that a code has exactly, where all that is wrong is what rounding took from the question; and questions along the error of all bits.
	for _, b := range []int{1, 2, 4, 8} {
		p := must2(QuantIndexDef{Source: newUUIDv7(), Field: IndexField{Path: "v", ID: 3, Type: "vector(float32,128)"}, Bits: b}.plan())
		for try := range 60 {
			c, x, q := make([]float32, p.d), make([]float32, p.d), make([]float32, p.d)
			for i := range x {
				if x[i] = float32(2*r.IntN(1<<b)+1-1<<b) / float32(int(1)<<b-1); try%2 == 1 {
					x[i] = float32(r.NormFloat64())
				}
				q[i] = float32(r.NormFloat64())
			}
			x[0] = float32(max(1, math.Abs(float64(x[0])))) // the greatest level is there
			size := func(v []float32) float64 { return math.Sqrt(quantSquare(v, c)) }
			row := quantRow{tuple: "x"}
			p.code(&row, x, c, size(x))
			if try%2 == 1 {
				if b == 1 {
					continue
				}
				for i := range q {
					v := 0
					for j := range b {
						v = 2*v + int(row.planes[j*p.w+i>>6]>>(i&63)&1)
					}
					q[i] = x[i] - row.fine*float32(2*v+1-1<<b)
				}
			} else if b > 1 && float64(row.e) > 1e-3*size(x) {
				t.Fatalf("%d bits: a row that is a code is %v off it", b, row.e)
			}
			route, fine := p.encode([8]byte{}, 0, []quantRow{row})
			page := must2(p.decode(route, [8]byte{}, 0, 1))
			a := p.ask(q, size(q))
			a.at(c, 0)
			a.scan(page, true)
			d, by := a.d[0], a.by[0]
			if b > 1 {
				d, by = a.refine(page, must2(p.decodeFine(fine, page, 0)), 0, true)
			}
			if want := quantSquare(x, q); math.Abs(want-d) > by || try%2 == 0 && by > .4*want {
				t.Fatalf("%d bits, try %d: %v is not %v +- %v", b, try, want, d, by)
			}
		}
	}
	// No direction of the field is one of the codes' space: one element, or all alike, become many.
	p := must2(QuantIndexDef{Source: newUUIDv7(), Field: IndexField{Path: "v", ID: 3, Type: "vector(float32,256)"}}.plan())
	for _, all := range []bool{true, false} {
		v := make([]float64, 256)
		for i := range v {
			v[i] = float64(b2i(all || i == 77))
		}
		x, size, _, err := p.turn(v, "")
		mustOK(t, err)
		for _, e := range x {
			if math.Abs(float64(e)) > size/2 {
				t.Fatalf("all alike %v: one element has %v of %v", all, e, size)
			}
		}
	}
	if broken == 0 || broken > rows/5 {
		t.Fatalf("%d of %d likely bounds are broken", broken, rows)
	}
}

// The same rows and definition give the same index, whatever the cores, the history and where a build was interrupted.
func TestDF253Deterministic(t *testing.T) {
	df253Small(t)
	typ := df253Type("float32", 40)
	r := rand.New(rand.NewPCG(3, 53))
	s := b4OpenMaint(t, t.TempDir())
	id := df253Create(t, s, typ)
	m := df253Model{}
	for i := range 2500 {
		m[int64(i)] = df253Vec(r, typ, r.IntN(28))
	}
	df253Put(t, s, id, typ, "", m)
	def := QuantIndexDef{Source: id, Field: IndexField{Path: "v"}, Cells: 90}
	contents := func(ix string) [32]byte {
		rd := must2(s.RecordsOpen(ix, 0))
		defer rd.Close()
		return rd.root.Contents()
	}
	a := must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{}))
	old := runtime.GOMAXPROCS(1)
	b := must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{}))
	runtime.GOMAXPROCS(old)
	if a.State.Cells < 64 || contents(a.ID) != contents(b.ID) {
		t.Fatalf("%d cells; on one core the index is another", a.State.Cells)
	}
	def.Seed = 1
	if c := must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{})); contents(c.ID) == contents(a.ID) {
		t.Fatal("the seed changes nothing")
	}
	// Away and back, by refreshes: to the byte as it was, but for what the state says of the generation.
	pages := func(ix string) (out []string) {
		rd := must2(s.RecordsOpen(ix, 0))
		defer rd.Close()
		must2(rd.Scan(RecordsScan{Limit: recScanMax, Values: true}, func(x Record) error {
			if x.Key != annKeyState {
				out = append(out, x.Key+string(x.Value))
			}
			return nil
		}))
		return
	}
	was := pages(a.ID)
	some := df253Model{}
	for i := range 60 {
		some[int64(i*40)] = df253Vec(r, typ, 0)
		some[int64(5000+i)] = df253Vec(r, typ, 0)
	}
	df253Put(t, s, id, typ, "", some, 7)
	if y := must2(s.QuantRefresh(t.Context(), a.ID, AnnRefreshOptions{})); y.How != "refreshed" || y.Changes != 121 {
		t.Fatalf("%+v", y)
	}
	back, gone := df253Model{7: m[7]}, []int64{}
	for k := range some {
		if m[k] != nil {
			back[k] = m[k]
		} else {
			gone = append(gone, k)
		}
	}
	slices.Sort(gone)
	df253Put(t, s, id, typ, "", back, gone...)
	if y := must2(s.QuantRefresh(t.Context(), a.ID, AnnRefreshOptions{})); y.How != "refreshed" || !slices.Equal(was, pages(a.ID)) {
		t.Fatalf("the same rows, another index: %+v", y)
	}
	// Interrupted after each step.
	df249Set(t, &annStepBytes, 40<<10)
	defer func() { testHook = nil }()
	for stop := 1; ; stop++ {
		n := 0
		testHook = func(p string) {
			if p == hookIndexStep {
				if n++; n == stop {
					panic("stop")
				}
			}
		}
		done := func() (done bool) {
			defer func() { done = recover() == nil }()
			must2(s.QuantRefresh(t.Context(), b.ID, AnnRefreshOptions{Rebuild: true}))
			return
		}()
		testHook = nil
		if done {
			if stop < 4 {
				t.Fatalf("a build of %d steps", stop)
			}
			break
		}
		if _, err := s.QuantOpen(b.ID, 0); err != nil && !errors.Is(err, errAnnStale) {
			t.Fatal(err)
		}
		if y := must2(s.QuantRefresh(t.Context(), b.ID, AnnRefreshOptions{})); !y.State.Complete || !slices.Equal(was, pages(b.ID)) {
			t.Fatalf("after step %d: %+v", stop, y)
		}
	}
}

// Pages that are damaged, of another index, cell or codebook, and requests that make no sense, are refused.
func TestDF253Refusals(t *testing.T) {
	df253Small(t)
	typ := df253Type("float32", 20)
	r := rand.New(rand.NewPCG(4, 53))
	s := newTestStore(t)
	id := df253Create(t, s, typ)
	m := df253Model{}
	for i := range 600 {
		m[int64(i)] = df253Vec(r, typ, 0)
	}
	df253Put(t, s, id, typ, "", m)
	def := QuantIndexDef{Source: id, Field: IndexField{Path: "v"}, Cells: 12}
	x := must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{}))
	def.Seed = 9
	o := must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{}))
	src := must2(s.TypedOpen(id, 0))
	defer src.Close()
	get := func(ix, k string) []byte {
		rd := must2(s.RecordsOpen(ix, 0))
		defer rd.Close()
		b, ok, err := rd.Get(k)
		if err != nil || !ok {
			t.Fatalf("%x: %v %v", k, ok, err)
		}
		return bytes.Clone(b)
	}
	route, fine, book, dir := quantKey(quantRouteKey, 3, 0), quantKey(quantFineKey, 3, 0), annPageKey(quantBookKey, 0), annPageKey(quantDirKey, 0)
	rows := int(binary.LittleEndian.Uint32(get(x.ID, route)[16:]))
	with := func(k string, fn func(b []byte) []byte) []RecordOp {
		ops := []RecordOp{{Op: "put", Key: k, Value: fn(get(x.ID, k))}}
		if k == route { // so that its codes still are its codes, and it is for itself to refuse
			b := get(x.ID, fine)
			sum := quantSum(ops[0].Value)
			copy(b[4:], sum[:])
			ops = append(ops, RecordOp{Op: "put", Key: fine, Value: b})
		}
		return ops
	}
	twice := func() []RecordOp { // cell 4 in the place of cell 3 too, and everything else says so
		rd := must2(s.QuantOpen(x.ID, 0))
		defer rd.Close()
		w := &quantWriter{s: s, p: rd.g.p, st: rd.g.st, at: 1, res: &QuantResult{}}
		l := slices.Clone(rd.g.dir)
		l[3] = l[4]
		mustOK(t, w.directory(rd.g.dir, l))
		for part := range rd.g.parts(3) {
			if part >= annPages(l[3].rows, rd.g.p.part()) {
				w.ops = append(w.ops, RecordOp{Op: "delete", Key: quantKey(quantRouteKey, 3, part)}, RecordOp{Op: "delete", Key: quantKey(quantFineKey, 3, part)})
			}
		}
		for part := range rd.g.parts(4) {
			w.ops = append(w.ops, RecordOp{Op: "put", Key: quantKey(quantRouteKey, 3, part), Value: get(x.ID, quantKey(quantRouteKey, 4, part))},
				RecordOp{Op: "put", Key: quantKey(quantFineKey, 3, part), Value: get(x.ID, quantKey(quantFineKey, 4, part))})
		}
		w.st.Complete = true
		return append(w.ops, RecordOp{Op: "put", Key: annKeyState, Value: must2(json.Marshal(&w.st))})
	}
	floats := len(get(x.ID, route)) - rows*(8+8) // where |r| begins: one word of signs, two factors
	set := func(at int, f float32) func([]byte) []byte {
		return func(b []byte) []byte { binary.LittleEndian.PutUint32(b[at:], math.Float32bits(f)); return b }
	}
	state := func(fn func(*QuantState)) []RecordOp {
		return with(annKeyState, func(b []byte) []byte {
			var st QuantState
			mustOK(t, json.Unmarshal(b, &st))
			fn(&st)
			return must2(json.Marshal(&st))
		})
	}
	cut := func(n int) func([]byte) []byte { return func(b []byte) []byte { return b[:len(b)-n] } }
	more := func(b []byte) []byte { return append(b, 0) }
	nan := float32(math.NaN())
	for name, ops := range map[string][]RecordOp{
		"a cell twice":                  twice(),
		"routes that name a codebook":   with(route, func(b []byte) []byte { b[5] ^= 1; return b }),
		"routes that name a cell":       with(route, func(b []byte) []byte { b[12] ^= 1; return b }),
		"codes that name routes":        with(fine, func(b []byte) []byte { b[5] ^= 1; return b }),
		"routes cut":                    with(route, cut(1)),
		"routes and more":               with(route, more),
		"routes of nothing":             with(route, func([]byte) []byte { return nil }),
		"routes of another codebook":    with(route, func([]byte) []byte { return get(o.ID, route) }),
		"routes of another cell":        with(route, func([]byte) []byte { return get(x.ID, quantKey(quantRouteKey, 4, 0)) }),
		"a length that is no number":    with(route, set(floats, nan)),
		"a length that is infinite":     with(route, set(floats, float32(math.Inf(1)))),
		"a length below zero":           with(route, set(floats, -1)),
		"a factor that no code has":     with(route, set(floats+4*rows, 1e9)),
		"a factor too small":            with(route, set(floats+4*rows, 1e-9)),
		"more rows than there are":      with(route, func(b []byte) []byte { binary.LittleEndian.PutUint32(b[16:], math.MaxUint32); return b }),
		"tuples in disorder":            with(route, func(b []byte) []byte { b[21] = 200; return b }),
		"codes cut":                     with(fine, cut(8)),
		"codes and more":                with(fine, more),
		"codes of other routes":         with(fine, func([]byte) []byte { return get(x.ID, quantKey(quantFineKey, 4, 0)) }),
		"codes of another codebook":     with(fine, func([]byte) []byte { return get(o.ID, fine) }),
		"an error that is no number":    with(fine, set(12+4*rows, nan)),
		"codes not there":               {{Op: "delete", Key: fine}},
		"routes not there":              {{Op: "delete", Key: route}},
		"another codebook":              with(book, func([]byte) []byte { return get(o.ID, book) }),
		"codebook cut":                  with(book, cut(4)),
		"codebook and more":             with(book, more),
		"a centre that is no number":    with(book, set(8, nan)),
		"no codebook":                   {{Op: "delete", Key: book}},
		"directory cut":                 with(dir, cut(1)),
		"directory and more":            with(dir, more),
		"directory of another":          with(dir, func([]byte) []byte { return get(o.ID, dir) }),
		"no directory":                  {{Op: "delete", Key: dir}},
		"state of other rows":           state(func(st *QuantState) { st.Rows++ }),
		"state of other cells":          state(func(st *QuantState) { st.Cells-- }),
		"state of another codebook":     state(func(st *QuantState) { st.Codebook = strings.Repeat("0", 16) }),
		"state below zero":              state(func(st *QuantState) { st.Spread = -1 }),
		"state of another largest cell": state(func(st *QuantState) { st.Largest = 1 }),
		"state is none":                 with(annKeyState, func([]byte) []byte { return []byte("{}") }),
		"definition of another version": with(annKeyDef, func(b []byte) []byte { return bytes.Replace(b, []byte(`"version":1`), []byte(`"version":2`), 1) }),
		"definition of 9 bits":          with(annKeyDef, func(b []byte) []byte { return bytes.Replace(b, []byte(`"bits":4`), []byte(`"bits":9`), 1) }),
		"definition of 3 bits":          with(annKeyDef, func(b []byte) []byte { return bytes.Replace(b, []byte(`"bits":4`), []byte(`"bits":3`), 1) }),
	} {
		whole := must2(s.QuantOpen(x.ID, 0)) // what is good is in memory
		must2(whole.Search(t.Context(), src, QuantQuery{Value: df253Bytes(typ, m[0]), K: 300, Complete: true}))
		whole.Close()
		f := must2(s.RecordsFork(x.ID, 0, ""))
		must2(s.RecordsCommit(f.ID, &RecordBatch{Ops: ops, Note: f.Note, index: true}))
		rd, err := s.QuantFor(f.ID, src.rd.root)
		if err == nil {
			for _, c := range []bool{true, false} {
				if _, err = rd.Search(t.Context(), src, QuantQuery{Value: df253Bytes(typ, m[0]), K: 300, Cells: 99, Complete: c}); err == nil {
					t.Errorf("%s: an answer, complete %v", name, c)
				}
			}
			if c, err := s.QuantVerify(t.Context(), f.ID, 0); err == nil && len(c.Problems) == 0 {
				t.Errorf("%s: the check finds nothing", name)
			}
			rd.Close()
		}
		if err != nil && !errors.Is(err, errAnnCorrupt) && !errors.Is(err, errAnn) {
			t.Errorf("%s: %v", name, err)
		}
		mustOK(t, s.RecordsDelete(f.ID))
	}
	// What only a check can see: everything hangs together, and is not what the rows give.
	for name, ops := range map[string][]RecordOp{
		"a part of no cell": {{Op: "put", Key: quantKey(quantRouteKey, 500, 0), Value: get(x.ID, route)}},
		"a bit of a code":   with(fine, func(b []byte) []byte { b[len(b)-1] ^= 1; return b }),
	} {
		f := must2(s.RecordsFork(x.ID, 0, ""))
		must2(s.RecordsCommit(f.ID, &RecordBatch{Ops: ops, Note: f.Note, index: true}))
		if c := must2(s.QuantVerify(t.Context(), f.ID, 0)); len(c.Problems) == 0 {
			t.Errorf("%s: the check finds nothing", name)
		}
	}
	rd := must2(s.QuantOpen(x.ID, 0))
	defer rd.Close()
	ok := df253Bytes(typ, m[0])
	for name, q := range map[string]QuantQuery{"of no row": {Value: ok}, "of too many": {Value: ok, K: recScanMax + 1}, "another dimension": {Value: ok[4:], K: 1}, "no number": {Value: append(binary.LittleEndian.AppendUint32(nil, math.Float32bits(nan)), ok[4:]...), K: 1}, "no cells": {Value: ok, K: 1, Cells: -1}} {
		if a, err := rd.Search(t.Context(), src, q); err == nil {
			t.Errorf("a question %s: %+v", name, a)
		}
	}
	gone, stop := context.WithCancel(t.Context())
	stop()
	if _, err := rd.Search(gone, src, QuantQuery{Value: ok, K: 1}); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	for name, d := range map[string]QuantIndexDef{"a key": {Field: IndexField{Path: "id"}}, "no field": {Field: IndexField{Path: "w"}}, "metric": {Field: IndexField{Path: "v"}, Metric: "l1"}, "bits": {Field: IndexField{Path: "v"}, Bits: 9}, "cells": {Field: IndexField{Path: "v"}, Cells: -1},
		"another type": {Field: IndexField{Path: "v", ID: 3, Type: "vector(float32,21)"}}, "of an index": {Source: x.ID, Field: IndexField{Path: "v"}}} {
		d.Source = cmp2(d.Source, id)
		if _, err := s.QuantCreate(t.Context(), d, AnnRefreshOptions{}); err == nil {
			t.Errorf("made of %s", name)
		}
	}
	if _, err := s.RecordsCommit(x.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("b")}}}); err == nil {
		t.Error("an ordinary batch changed an index")
	}
	if _, err := s.AnnOpen(x.ID, 0); !errors.Is(err, errNoAnn) {
		t.Error("cells are no graph", err)
	}
	if _, err := s.QuantOpen(id, 0); !errors.Is(err, errNoAnn) {
		t.Error("rows are no index", err)
	}
	// A vector too long for float32: the index names the row, and stays what it was.
	wide := df253Type("float64", 3)
	id2 := df253Create(t, s, wide)
	df253Put(t, s, id2, wide, "", df253Model{1: {1, 2, 3}, 2: {4, 5, 6}})
	y := must2(s.QuantCreate(t.Context(), QuantIndexDef{Source: id2, Field: IndexField{Path: "v"}}, AnnRefreshOptions{}))
	df253Put(t, s, id2, wide, "", df253Model{2: {1e30, 0, 0}})
	if _, err := s.QuantRefresh(t.Context(), y.ID, AnnRefreshOptions{}); !errors.Is(err, errAnnVector) || !strings.Contains(err.Error(), fmt.Sprintf("%x", df249Key(2))) {
		t.Error(err)
	}
	late := must2(s.TypedOpen(id2, 0))
	defer late.Close()
	if _, err := s.QuantFor(y.ID, late.rd.root); !errors.Is(err, errAnnStale) {
		t.Error("an index that lags answers", err)
	}
	lags := must2(s.QuantOpen(y.ID, 0))
	defer lags.Close()
	if _, err := lags.Search(t.Context(), late, QuantQuery{Value: df253Bytes(wide, []float64{1, 2, 3}), K: 1}); !errors.Is(err, errAnnStale) {
		t.Error("an index that lags answers", err)
	}
}

func cmp2(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// An index through what collections go through: stages, transactions, files, gc, and questions while it changes.
func TestDF253Lifecycle(t *testing.T) {
	df253Small(t)
	df249Set(t, &quantCacheBytes, 64<<10)
	typ := df253Type("float32", 48)
	r := rand.New(rand.NewPCG(5, 53))
	s := b4OpenMaint(t, t.TempDir())
	id := df253Create(t, s, typ)
	m := df253Model{}
	for i := range 1500 {
		m[int64(i)] = df253Vec(r, typ, r.IntN(28))
	}
	df253Put(t, s, id, typ, "", m)
	x := must2(s.QuantCreate(t.Context(), QuantIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: "cosine"}, AnnRefreshOptions{}))
	must2(s.AnnSetReport(x.ID, []byte("measured")))
	df253Check(t, s, x.ID, id, 0, typ, "cosine", m, r)
	// A transaction takes both.
	one := df253Vec(r, typ, 0)
	head := must2(s.RecordsRootAt(id, 0))
	op := fmt.Sprintf(`{"version":1,"roots":[{"records":%q,"expect":%d,"indexes":[%q],"typed":{"ops":[{"op":"put","row":{"id":77777,"tag":"t","v":%s}}]}}]}`, id, head.Gen, x.ID, must2(json.Marshal(one)))
	var tr TransactionRequest
	mustOK(t, json.Unmarshal([]byte(op), &tr))
	must2(s.Transact(t.Context(), tr))
	m[77777] = one
	df253Check(t, s, x.ID, id, 0, typ, "cosine", m, r)
	// A stage, then the source with the same rows.
	stage := must2(s.RecordsFork(id, 0, ""))
	more := df253Model{}
	for i := range 90 {
		more[int64(3000+i)] = df253Vec(r, typ, 0)
	}
	df253Put(t, s, stage.ID, typ, "", more)
	if y := must2(s.QuantRefresh(t.Context(), x.ID, AnnRefreshOptions{Source: stage.ID})); y.State.Source != stage.ID || y.Changes != 90 {
		t.Fatalf("%+v", y)
	}
	df253Put(t, s, id, typ, "", more)
	maps.Copy(m, more)
	df253Check(t, s, x.ID, id, 0, typ, "cosine", m, r)
	if l := must2(s.VectorIndexes(id)); len(l) != 1 || !l[0].Head || l[0].Kind != "quant" {
		t.Fatalf("its source is the definition's: %+v", l)
	}
	if y := must2(s.QuantRefresh(t.Context(), x.ID, AnnRefreshOptions{})); y.Changes != 0 || y.Written != 0 || y.State.Source != id {
		t.Fatalf("the same rows under another name: %+v", y)
	}
	// In files to another store, and after gc.
	must2(s.AnnPrune(x.ID))
	o := newTestStore(t)
	for _, c := range []string{id, x.ID} {
		var f bytes.Buffer
		must2(s.RecordsExport(&f, c, 0, 0))
		must2(o.RecordsImport(&f, false))
	}
	df253Check(t, o, x.ID, id, 0, typ, "cosine", m, r)
	mustOK(t, s.RecordsDelete(stage.ID))
	df249GC(t, s)
	s.vols.quant = quantCache{}
	df253Check(t, s, x.ID, id, 0, typ, "cosine", m, r)
	rd := must2(s.RecordsOpen(x.ID, 0))
	if b, _, err := rd.Get(annKeyReport); err != nil || string(b) != "measured" {
		t.Fatalf("%q %v", b, err)
	}
	rd.Close()
	if y := must2(s.QuantRefresh(t.Context(), x.ID, AnnRefreshOptions{Rebuild: true})); y.How != "rebuilt" {
		t.Fatalf("%+v", y)
	}
	rd = must2(s.RecordsOpen(x.ID, 0))
	if b, _, err := rd.Get(annKeyReport); err != nil || string(b) != "measured" {
		t.Fatalf("made again: %q %v", b, err)
	}
	rd.Close()
	// Questions on old and new generations while others are made.
	type state struct {
		src *TypedReader
		m   df253Model
	}
	states := make(chan state, 32)
	var wg sync.WaitGroup
	for n := range 3 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(n), 54))
			for st := range states {
				for range 8 {
					q := df253Vec(r, typ, 0)
					x, err := s.QuantFor(x.ID, st.src.rd.root)
					if err != nil {
						t.Error(err)
						return
					}
					a, err := x.Search(context.Background(), st.src, QuantQuery{Value: df253Bytes(typ, q), K: 5, Complete: true})
					if want := st.m.near("cosine", q, nil)[:5]; err != nil || !slices.Equal(a.Hits, want) {
						t.Errorf("%v %+v, not %v", err, a, want)
					}
					x.Close()
				}
				st.src.Close()
			}
		})
	}
	for range 8 {
		some := df253Model{}
		for range 30 {
			some[r.Int64N(2000)] = df253Vec(r, typ, 0)
		}
		maps.Copy(m, some)
		df253Put(t, s, id, typ, "", some)
		must2(s.QuantRefresh(t.Context(), x.ID, AnnRefreshOptions{}))
		states <- state{must2(s.TypedOpen(id, 0)), maps.Clone(m)}
	}
	close(states)
	wg.Wait()
}

// Through `zeros3 vectors`: made, measured, asked with and without an expression, refreshed by a load, checked, dropped.
func TestDF253Query(t *testing.T) {
	df249Set(t, &vtOnly, "cells") // of so few rows mode auto would compare all (DF255)
	df249Set(t, &quantCount, func(rows int64) int { return 40 })
	r := rand.New(rand.NewPCG(6, 53))
	s := newTestStore(t)
	typ := df253Type("float32", 24)
	id := df253Create(t, s, typ)
	m := df253Model{}
	centers := [][]float64{}
	for range 30 {
		centers = append(centers, df253Vec(r, typ, 0))
	}
	turn := 0 // the centre of row i is i%30
	vec := func() []float64 {
		v := df253Vec(r, typ, 0)
		turn++
		for i, c := range centers[(turn-1)%len(centers)] {
			v[i] = float64(float32(3*c + v[i]))
		}
		return v
	}
	for i := range 6000 {
		m[int64(i)] = vec()
	}
	df253Put(t, s, id, typ, "a", m)
	ix := must2(s.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "v", Kind: "quant", Tune: VectorTune{Sample: 80}}))
	if ix.Kind != "quant" || !ix.Ready || !ix.Measured || !ix.Head || ix.Rows != 6000 || ix.Quant == nil || ix.Def.Version != 0 || ix.Recall[len(ix.Recall)-1].Recall != 1 || ix.Recall[0].Effort != 4 {
		t.Fatalf("%+v", ix)
	}
	ask := func(mode string, where string, asks ...[]float64) *VectorAnswers {
		t.Helper()
		q := &VectorQuery{Version: 1, From: RecordsAt{ID: id}, Field: "v", K: 10, Mode: mode}
		for _, v := range asks {
			q.Vectors = append(q.Vectors, must2(json.Marshal(v)))
		}
		if where != "" {
			mustOK(t, json.Unmarshal([]byte(where), &q.Where))
		}
		return must2(s.VectorsQuery(t.Context(), q))
	}
	check := func(a *VectorAnswers, asks [][]float64, keep func(int64) bool, least float64) {
		t.Helper()
		found := 0
		for i, q := range asks {
			want := m.near("l2sq", q, keep)[:10]
			for j, h := range a.Hits[i] {
				var key []int64
				mustOK(t, json.Unmarshal(h.Key, &key))
				if d, _ := df248Dist("l2sq", q, m[key[0]]); d != h.Distance || keep != nil && !keep(key[0]) || j > 0 && d < a.Hits[i][j-1].Distance {
					t.Fatalf("row %v at %v, truly %v", key, h.Distance, d)
				}
				found += b2i(h.Distance <= want[9].Distance)
			}
		}
		if share := float64(found) / float64(10*len(asks)); share < least || a.Stats.Complete && share != 1 {
			t.Fatalf("found %v: %+v", share, a.Stats)
		}
	}
	var asks [][]float64
	for range 40 {
		asks = append(asks, vec())
	}
	for _, mode := range []string{"approx", ""} {
		a := ask(mode, "", asks...)
		if a.Stats.Mode != "approx" || !strings.HasPrefix(a.Stats.Index, ix.ID) || a.Stats.Recall < .95 {
			t.Fatalf("%+v", a.Stats)
		}
		check(a, asks, nil, .93)
	}
	// Few selected rows, many, and many that lie elsewhere than the question.
	a := ask("", `{"field":"id","op":"lt","value":500}`, asks...)
	if a.Stats.Mode != "exact" || !a.Stats.Complete {
		t.Fatalf("few rows: %+v", a.Stats)
	}
	check(a, asks, func(k int64) bool { return k < 500 }, 1)
	a = ask("", `{"field":"id","op":"ge","value":3000}`, asks...)
	if a.Stats.Mode != "approx" || a.Stats.Complete {
		t.Fatalf("half of the rows: %+v", a.Stats)
	}
	check(a, asks, func(k int64) bool { return k >= 3000 }, .93)
	// Rows that lie elsewhere than the question, few in each cell: cells are looked into until enough have some. And more rows wanted than those cells have.
	src := must2(s.TypedOpen(id, 0))
	x := must2(s.QuantOpen(ix.ID, 0))
	for c := range int64(30) {
		keep := func(k int64) bool { return k%30 == c }
		in := map[string]bool{}
		for k := range m {
			in[df249Key(k)] = keep(k)
		}
		a := must2(x.Search(t.Context(), src, QuantQuery{Value: df253Bytes(typ, asks[0]), K: 10, Cells: 1, Match: func(k string) bool { return in[k] }}))
		if len(a.Hits) != 10 || a.Complete {
			t.Fatalf("rows of group %d: %+v", c, a)
		}
	}
	x.Close()
	src.Close()
	q := &VectorQuery{Version: 1, From: RecordsAt{ID: id}, Field: "v", K: 700, Mode: "approx", Effort: 2, Vectors: []json.RawMessage{must2(json.Marshal(asks[0]))}}
	mustOK(t, json.Unmarshal([]byte(`{"field":"id","op":"ge","value":3000}`), &q.Where))
	if a := must2(s.VectorsQuery(t.Context(), q)); len(a.Hits[0]) != 700 || !a.Stats.Complete {
		t.Fatalf("%d rows of 700: %+v", len(a.Hits[0]), a.Stats)
	}
	// A load takes the index along.
	n := df253Model{}
	for i := range 300 {
		n[int64(9000+i)] = vec()
	}
	df253Put(t, s, id, typ, "b", n)
	maps.Copy(m, n)
	if a := ask("", "", asks[0]); a.Stats.Mode != "exact" || len(a.Stats.Why) != 1 || !strings.Contains(a.Stats.Why[0], "no generation of it answers") {
		t.Fatalf("an index that lags: %+v", a.Stats)
	}
	if y := must2(s.VectorIndexRefresh(t.Context(), ix.ID, 0, false)); !y.Head || !y.Measured || y.Rows != 6300 {
		t.Fatalf("%+v", y)
	}
	check(ask("approx", "", asks...), asks, nil, .93)
	if y := must2(s.VectorIndexRefresh(t.Context(), ix.ID, 0, true)); !y.Measured || y.Quant.State.Built != 6300 {
		t.Fatalf("made anew it is measured anew: %+v", y)
	}
	for name, q := range map[string]*VectorIndexBuild{"kind": {Field: "v", Kind: "tree"}, "degree of cells": {Field: "v", Kind: "quant", Degree: 8}, "cells of a graph": {Field: "v", Cells: 8}} {
		if _, err := s.VectorIndexCreate(t.Context(), id, q); err == nil {
			t.Errorf("made with %s", name)
		}
	}
	mustOK(t, s.VectorIndexDrop(ix.ID))
	if l := must2(s.VectorIndexes(id)); len(l) != 0 {
		t.Fatal(l)
	}
}

func TestDF253CLI(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	run := func(args ...string) string {
		t.Helper()
		c := exec.Command(bin, append([]string{args[0], args[1], "-store", filepath.Join(dir, "S")}, args[2:]...)...)
		var errs bytes.Buffer
		c.Stderr = &errs
		out, err := c.Output()
		if err != nil {
			t.Fatalf("%q: %v %s", args, err, errs.String())
		}
		return string(out) + errs.String()
	}
	r := rand.New(rand.NewPCG(7, 53))
	b, csv := arrayNpyHeader(arrayDType{kind: 'f', size: 4}, []int64{3000, 8}), "id\n"
	for i := range 3000 {
		csv += fmt.Sprintln(i)
		for range 8 {
			b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(r.NormFloat64())))
		}
	}
	for name, data := range map[string][]byte{"s.json": []byte(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,8)"}]}`), "r.csv": []byte(csv), "v.npy": b} {
		mustOK(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	var root RecordsRoot
	mustOK(t, json.Unmarshal([]byte(run("typed", "create", filepath.Join(dir, "s.json"))), &root))
	run("vectors", "load", root.ID, filepath.Join(dir, "r.csv"), "-vectors", filepath.Join(dir, "v.npy"), "-field", "v")
	var ix VectorIndexStatus
	mustOK(t, json.Unmarshal([]byte(run("vectors", "index-build", root.ID, "-field", "v", "-kind", "quant", "-bits", "3", "-cells", "20", "-sample", "50")), &ix))
	if ix.Quant == nil || ix.Quant.Def.Bits != 3 || ix.Quant.State.Cells != 20 || !ix.Measured {
		t.Fatalf("%+v", ix)
	}
	exact := strings.Split(run("vectors", "query", root.ID, "-field", "v", "-like", "[17]", "-mode", "exact"), "\n")
	got := strings.Split(run("vectors", "query", root.ID, "-field", "v", "-like", "[17]", "-mode", "approx", "-effort", "20"), "\n")
	if len(got) < 11 || !slices.Equal(got[:10], exact[:10]) || !strings.Contains(strings.Join(got, ""), ix.ID) {
		t.Fatalf("%s\n%s", got, exact)
	}
	if out := run("vectors", "index-check", ix.ID); !strings.Contains(out, `"rows_compared": 3000`) || strings.Contains(out, "problems") {
		t.Fatal(out)
	}
	run("vectors", "index-drop", ix.ID)
}

// Values of any bytes are read or refused, and what is read is written the same.
func FuzzDF253Decode(f *testing.F) {
	plans := []*quantPlan{}
	for _, c := range []struct {
		metric string
		bits   int
	}{{"l2sq", 1}, {"cosine", 4}, {"ip", 2}} {
		typ := df253Type("float32", 70)
		p := must2(QuantIndexDef{Source: "0190a0a0-0000-7000-8000-000000000000", Field: IndexField{Path: "v", ID: 3, Type: typ.String()}, Metric: c.metric, Bits: c.bits}.plan())
		plans = append(plans, p)
		r := rand.New(rand.NewPCG(8, 53))
		var rows []quantRow
		at, _, _, _ := p.turn(df253Vec(r, typ, 0), "")
		for i := range 3 {
			x, size, _, err := p.turn(df253Vec(r, typ, 0), "")
			if err != nil {
				f.Fatal(err)
			}
			row := quantRow{tuple: fmt.Sprint("row", i)}
			p.code(&row, x, at, size)
			rows = append(rows, row)
		}
		route, fine := p.encode([8]byte{}, 0, rows)
		f.Add(byte(len(plans)-1), route, fine)
	}
	f.Fuzz(func(t *testing.T, which byte, route, fine []byte) {
		p := plans[int(which)%len(plans)]
		c, err := p.decode(route, [8]byte{}, 0, 3)
		if err != nil {
			return
		}
		var x *quantFine
		if p.def.Bits > 1 {
			if x, err = p.decodeFine(fine, c, 0); err != nil {
				return
			}
		}
		var rows []quantRow
		for i := range c.n {
			rows = append(rows, p.row(c, x, i))
		}
		if a, b := p.encode([8]byte{}, 0, rows); !bytes.Equal(a, route) || x != nil && !bytes.Equal(b, fine) {
			t.Fatalf("read %x %x, written %x %x", route, fine, a, b)
		}
	})
}
