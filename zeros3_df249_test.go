package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df249Model is what the collection holds, kept without the engine: a vector, or nil for null; rows by key.
type df249Model map[int64][]float32

const df249Schema = `{"fields":[{"name":"id","type":"int64"},{"name":"tag","type":"text","nullable":true},{"name":"v","type":"binary","nullable":true}],"key":["id"]}`

func df249Bytes(v []float32) []byte {
	b := []byte{}
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
	}
	return b
}

func df249Key(id int64) string {
	return string(TypedAppendOrder(nil, TypedType{Kind: TypedInt64}, new(TypedInt(id))))
}

func df249Op(s *TypedSchema, id int64, tag string, v []float32) TypedOp {
	x := TypedValue{State: TypedNull}
	if v != nil {
		x = TypedBytes(df249Bytes(v))
	}
	name := func(n string) uint32 { f, _ := s.Field(n); return f.ID }
	return TypedOp{Op: "put", Key: []TypedValue{TypedInt(id)}, Set: []TypedCell{{name("tag"), TypedBytes(tag)}, {name("v"), x}}}
}

// df249Exact is a distance in rational arithmetic, rounded once (cosine: by float64 from exact parts).
func df249Exact(metric string, a, b []float32) float64 {
	sum := func(f func(x, y *big.Rat) *big.Rat) float64 {
		t := new(big.Rat)
		for i := range a {
			t.Add(t, f(new(big.Rat).SetFloat64(float64(a[i])), new(big.Rat).SetFloat64(float64(b[i]))))
		}
		f64, _ := t.Float64()
		return f64
	}
	mul := func(x, y *big.Rat) *big.Rat { return new(big.Rat).Mul(x, y) }
	switch metric {
	case "l2sq":
		return sum(func(x, y *big.Rat) *big.Rat { d := new(big.Rat).Sub(x, y); return mul(d, d) })
	case "ip":
		return -sum(mul)
	}
	return 1 - sum(mul)/math.Sqrt(sum(func(x, _ *big.Rat) *big.Rat { return mul(x, x) }))/math.Sqrt(sum(func(_, y *big.Rat) *big.Rat { return mul(y, y) }))
}

func df249Near(x, y float64) bool { return math.Abs(x-y) <= 1e-9*(1+math.Abs(x)) }

// df249Truth is the distances of all rows to a question, ascending; rows without a distance are not there.
func df249Truth(m df249Model, metric string, q []float32, match func(int64) bool) (d []float64, of map[string]float64) {
	of = map[string]float64{}
	for id, v := range m {
		if v == nil || match != nil && !match(id) || metric == "cosine" && !slices.ContainsFunc(v, func(x float32) bool { return x != 0 }) {
			continue
		}
		x := annDistance(metric, q, v)
		d, of[df249Key(id)] = append(d, x), x
	}
	slices.Sort(d)
	return d, of
}

// df249Set sets what the tests need small, for the time of a test.
func df249Set[T any](t testing.TB, p *T, v T) {
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

func df249Create(t testing.TB, s *Store, rows df249Model) string {
	t.Helper()
	id := must2(s.TypedCreate(df244Schema(t, df249Schema), "")).ID
	df249Put(t, s, id, rows, nil)
	return id
}

// df249Put puts rows (a nil vector: null) and deletes others.
func df249Put(t testing.TB, s *Store, id string, rows df249Model, del []int64) {
	t.Helper()
	x := df244Schema(t, df249Schema)
	b := &TypedBatch{}
	flush := func() {
		if len(b.Ops) > 0 {
			mustOKTB(t, func() error { _, err := s.TypedCommit(id, b); return err }())
		}
		b = &TypedBatch{}
	}
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		if b.Ops = append(b.Ops, df249Op(x, k, fmt.Sprint("row ", k), rows[k])); len(b.Ops) == 20000 {
			flush()
		}
	}
	for _, k := range del {
		b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
	}
	flush()
}

// df249Check checks an index against the model of the source generation: its form, exact answers, and what a walk may say. It gives the recall of walks.
func df249Check(t *testing.T, s *Store, ann, id string, gen uint64, m df249Model, r *rand.Rand, metric string, ask func() []float32) float64 {
	t.Helper()
	src := must2(s.RecordsOpen(id, gen))
	defer src.Close()
	x, err := s.AnnFor(ann, src.root)
	mustOK(t, err)
	defer x.Close()
	c := must2(s.AnnVerify(ann, x.Root().Gen))
	if len(c.Problems) > 0 {
		t.Fatalf("generation %d: %v", gen, c.Problems)
	}
	if c.Compared != int64(len(m)) || c.Most > x.Def().Degree*3/2 {
		t.Fatalf("generation %d: compared %d rows of %d, most links %d", gen, c.Compared, len(m), c.Most)
	}
	found, of := 0, 0
	for range 20 {
		q := ask()
		k := 1 + r.IntN(12)
		var match func(int64) bool
		var by annMatch
		if r.IntN(3) == 0 {
			mod := int64(1 + r.IntN(40))
			match = func(id int64) bool { return id%mod == 0 }
			by = func(keys []string, ok []bool) error {
				for i, key := range keys {
					v := IndexValue(key)
					n := binary.BigEndian.Uint64(append(make([]byte, 8-len(v)+1), v[1:]...))
					ok[i] = match(int64(n))
				}
				return nil
			}
		}
		d, at := df249Truth(m, metric, q, match)
		want := min(k, len(d))
		for _, how := range []string{"walk", "codes", "scan"} {
			aq := AnnQuery{Vector: q, K: k, Effort: 60, Match: by, Scan: how == "codes"}
			var a *AnnAnswer
			if how == "scan" {
				a = must2(s.AnnScan(t.Context(), x.Def(), src, aq))
			} else {
				a = must2(x.Search(t.Context(), src, aq))
			}
			if len(a.Hits) != want {
				t.Fatalf("%s: %d hits of %d", how, len(a.Hits), want)
			}
			if !slices.IsSortedFunc(a.Hits, annHitCmp) {
				t.Fatalf("%s: not in order", how)
			}
			seen := map[string]bool{}
			good := 0
			for i, h := range a.Hits {
				if w, ok := at[h.Key]; !ok || w != h.Distance || seen[h.Key] {
					t.Fatalf("%s: hit %d: row %q at %v, truly %v", how, i, h.Key, h.Distance, w)
				}
				if seen[h.Key] = true; h.Distance <= d[want-1] {
					good++
				}
			}
			if (a.Complete || how == "scan") && good != want {
				t.Fatalf("%s says complete and has %d of %d", how, good, want)
			}
			if how == "scan" && !a.Complete {
				t.Fatal("a scan is complete")
			}
			if how != "scan" { // rows that were not read could not have changed the answer
				aq.Read = 60
				c, _, err := x.Candidates(&aq, 60)
				mustOK(t, err)
				var all AnnAnswer
				for _, y := range c {
					k := must2(x.g.key(y.v, &annIO{}))
					all.add(aq.K, AnnHit{k, at[k]})
				}
				if !slices.Equal(all.Hits, a.Hits) || a.Read > len(c) {
					t.Fatalf("%s: read %d of %d, and the others matter", how, a.Read, len(c))
				}
			}
			if how == "walk" {
				found, of = found+good, of+want
			}
		}
	}
	if of == 0 {
		return 1
	}
	return float64(found) / float64(of)
}

func df249Vec(r *rand.Rand, dim int, centers [][]float32, spread float64) []float32 {
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64() * spread)
		if centers != nil {
			v[i] += centers[len(centers)-1][i]
		}
	}
	return v
}

// Batches of every kind on a source, each followed by a refresh, a transaction that takes the index along, or nothing; then every generation
// that was indexed is asked again, also after a reopen, and answers as it did.
func TestDF249AnnModel(t *testing.T) {
	df249Set(t, &annFlat, 60)
	df249Set(t, &annPageLinks, 8)
	df249Set(t, &annPageBytes, 700)
	df249Set(t, &annTail, func(n int) int { return 24 })
	for seed, metric := range []string{"l2sq", "cosine", "ip"} {
		r := rand.New(rand.NewPCG(249, uint64(seed)))
		dir := t.TempDir()
		s := must2(OpenStore(dir))
		const dim = 12
		vec := func() []float32 {
			v := df249Vec(r, dim, nil, 1)
			if r.IntN(4) == 0 { // near one of few places
				c := rand.New(rand.NewPCG(7, r.Uint64N(6)))
				for i := range v {
					v[i] = v[i]*.05 + float32(c.NormFloat64()*3)
				}
			}
			if r.IntN(12) == 0 {
				clear(v)
			}
			return v
		}
		m := df249Model{}
		for i := range 30 {
			m[int64(i)] = vec()
		}
		id := df249Create(t, s, m)
		res := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: dim, Metric: metric, Degree: 8, Effort: 40}, AnnRefreshOptions{}))
		past := map[uint64]df249Model{2: maps.Clone(m)}
		how := map[string]int{}
		recall, rounds := 0.0, 0
		for step := range 45 {
			rows, del := df249Model{}, []int64(nil)
			n := 1 + r.IntN(12)
			if step == 4 || step == 30 {
				n = 150
			}
			if step == 8 || step == 38 { // in a transaction
				n = 50
			}
			for range n {
				k := int64(r.IntN(700))
				switch {
				case r.IntN(4) == 0 && m[k] != nil:
					if _, twice := rows[k]; !twice && !slices.Contains(del, k) {
						del = append(del, k)
					}
				case slices.Contains(del, k):
				case r.IntN(10) == 0:
					rows[k] = nil
				case r.IntN(5) == 0 && len(m) > 0: // the vector of another row, or its own
					for _, o := range slices.Sorted(maps.Keys(m)) {
						if o >= k {
							rows[k] = m[o]
							break
						}
					}
				default:
					rows[k] = vec()
				}
			}
			if step == 20 { // many go at once
				for k := range m {
					if k%3 == 0 && !slices.Contains(del, k) {
						del = append(del, k)
						delete(rows, k)
					}
				}
			}
			for k, v := range rows {
				m[k] = v
			}
			for _, k := range del {
				delete(m, k)
			}
			if len(rows)+len(del) == 0 {
				continue
			}
			head := must2(s.RecordsRootAt(id, 0))
			if step%5 == 3 {
				b := &TypedBatch{}
				x := df244Schema(t, df249Schema)
				for k, v := range rows {
					b.Ops = append(b.Ops, df249Op(x, k, "txn", v))
				}
				for _, k := range del {
					b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
				}
				_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Typed: b, Indexes: []string{res.ID}}}})
				if err != nil && !errors.Is(err, errAnnStale) {
					t.Fatal(err)
				}
				if err != nil { // it has to be built again: nothing was committed
					if got := must2(s.RecordsRootAt(id, 0)); got.Gen != head.Gen {
						t.Fatal("a refused transaction made a generation")
					}
					df249Put(t, s, id, rows, del)
					must2(s.AnnRefresh(res.ID, AnnRefreshOptions{}))
				}
				how["transaction"]++
				if build, link := df249State(s, res.ID).due(1); build || link { // left to a refresh, though the index answers
					was := df249State(s, res.ID)
					x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{}))
					if build, link := x.State.due(1); build || link || x.Steps == 0 || x.State.Gen != was.Gen {
						t.Fatalf("due, and refreshed to %+v", x)
					}
					how["left to a refresh"]++
				} else if x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{})); x.How != "current" || x.Steps != 0 {
					t.Fatalf("nothing due: %+v", x)
				}
			} else {
				df249Put(t, s, id, rows, del)
				src := must2(s.RecordsOpen(id, 0))
				if src.root.Gen != head.Gen { // a stale index does not answer, or exactly and saying why
					if x, err := s.AnnFor(res.ID, src.root); err == nil && x.State().Contents != hex.EncodeToString(src.root.tree.sum[:]) || err != nil && !errors.Is(err, errAnnStale) {
						t.Fatalf("a stale index: %v", err)
					}
					q := AnnQuery{Vector: df249Vec(r, dim, nil, 1), K: 3}
					if x, err := s.AnnFor(res.ID, src.root); err != nil {
						if _, _, err := s.AnnNearest(t.Context(), res.ID, src, q, false); !errors.Is(err, errAnnStale) {
							t.Fatalf("stale: %v", err)
						}
						if a, why, err := s.AnnNearest(t.Context(), res.ID, src, q, true); err != nil || why == "" || !a.Complete || a.How != "scan" {
							t.Fatalf("stale, with a scan: %v %q %+v", err, why, a)
						}
					} else {
						x.Close()
					}
				}
				src.Close()
				if step%7 == 6 {
					continue // the index lags
				}
				o := AnnRefreshOptions{}
				if step%11 == 10 { // what the index was made from is gone
					must2(s.RecordsRetain(id, 1))
					clear(past)
				}
				x := must2(s.AnnRefresh(res.ID, o))
				how[x.How+" by "+x.Compared]++
				if x.Linked > 0 {
					how["linked"]++
				}
			}
			g := must2(s.RecordsRootAt(id, 0)).Gen
			past[g] = maps.Clone(m)
			recall += df249Check(t, s, res.ID, id, g, m, r, metric, func() []float32 { return df249Vec(r, dim, nil, 1) })
			rounds++
		}
		t.Log(metric, how, "recall", recall/float64(rounds))
		if recall/float64(rounds) < .97 {
			t.Errorf("%s: recall %v", metric, recall/float64(rounds))
		}
		for _, k := range []string{"refreshed by difference", "refreshed by rows", "rebuilt by rows", "linked", "transaction", "left to a refresh"} {
			if how[k] == 0 {
				t.Errorf("%s: never %s", metric, k)
			}
		}
		mustOK(t, s.Close())
		s = b4OpenMaint(t, dir)
		delete(past, 2)
		for g, was := range past {
			df249Check(t, s, res.ID, id, g, was, r, metric, func() []float32 { return df249Vec(r, dim, nil, 1) })
		}
		df249GC(t, s)
		df249Check(t, s, res.ID, id, 0, m, r, metric, func() []float32 { return df249Vec(r, dim, nil, 1) })
		mustOK(t, s.Close())
	}
}

// Distances are those of exact arithmetic; dots of codes are integers.
func TestDF249AnnDistances(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		dim := 1 + r.IntN(40)
		a, b := df249Vec(r, dim, nil, 10), df249Vec(r, dim, nil, .1)
		for _, m := range []string{"l2sq", "cosine", "ip"} {
			if x, y := annDistance(m, a, b), df249Exact(m, a, b); !df249Near(x, y) {
				t.Fatalf("%s: %v, exactly %v", m, x, y)
			}
		}
		p := &annPlan{def: VectorIndexDef{Metric: "l2sq"}}
		x, y := p.code(a), p.code(b)
		var n uint64
		for i := range x.c16 {
			n += uint64(x.c16[i]) * uint64(y.c16[i])
		}
		if n != annDot16(x.c16, y.c16) {
			t.Fatal("annDot16")
		}
		decode := func(q annPoint) (v []float32, step float64) {
			for i := range dim {
				c := 0.0
				if q.c8 != nil {
					c = float64(q.c8[i])
				} else {
					c = float64(q.c16[i])
				}
				v = append(v, float32(float64(q.lo)+c*q.sc))
			}
			return v, q.sc
		}
		for _, l := range [][2]annPoint{{x, y}, {x.narrow(), y.narrow()}} {
			u, su := decode(l[0])
			w, sw := decode(l[1])
			for i := range a {
				if math.Abs(float64(u[i])-float64(a[i])) > su*.51+1e-6 || math.Abs(float64(w[i])-float64(b[i])) > sw*.51+1e-6 {
					t.Fatalf("a code is off by more than half a step")
				}
			}
			if got, want := l[0].product(&l[1]), -df249Exact("ip", u, w); math.Abs(got-want) > 1e-4*(1+math.Abs(want)) {
				t.Fatalf("product %v, of the coded vectors %v", got, want)
			}
		}
	}
	// No row is nearer than its code may say, for any row (sure), and for rows as they come.
	for i := range 3000 {
		dim := []int{2, 9, 40, 200, 700}[i%5]
		metric := []string{"l2sq", "cosine", "ip"}[i%3]
		g := &annGraph{p: &annPlan{def: VectorIndexDef{Metric: metric, Dim: dim}}}
		q, v := df249Vec(r, dim, nil, 1), df249Vec(r, dim, nil, .3)
		if i%2 == 0 { // near each other, and far from zero
			for j := range v {
				q[j] += 5
				v[j] = q[j] + v[j]*.01
			}
		}
		if i%7 == 0 {
			q[0], v[dim-1] = 90, -90 // steps that are wide for all the others
		}
		x, y := g.p.code(q), g.p.code(v)
		for _, l := range [][2]annPoint{{x, y}, {x.narrow(), y.narrow()}} {
			d, truly := g.asked(&l[0], &l[1]), annDistance(metric, q, v)
			sure, likely := g.least(&l[0], &l[1], d, true), g.least(&l[0], &l[1], d, false)
			if sure > truly || likely > truly || sure > likely+1e-9*(1+math.Abs(truly)) {
				t.Fatalf("%s %d: at least %v, likely %v, truly %v", metric, dim, sure, likely, truly)
			}
		}
	}
	// Every dimension rounds the same way: what is likely does not hold, and what is sure does.
	g := &annGraph{p: &annPlan{def: VectorIndexDef{Metric: "l2sq", Dim: 2000}}}
	q, v := slices.Repeat([]float32{-5}, 2000), slices.Repeat([]float32{.501}, 2000)
	v[0], v[1] = 0, 255
	x, y := g.p.code(q).narrow(), g.p.code(v).narrow()
	d, truly := g.asked(&x, &y), annDistance("l2sq", q, v)
	if sure, likely := g.least(&x, &y, d, true), g.least(&x, &y, d, false); sure > truly || likely < truly {
		t.Fatalf("at least %v, likely %v, truly %v", sure, likely, truly)
	}
	top := annPoint{c8: bytes.Repeat([]byte{255}, annDimMax), hi: 1}
	if top.seal(); annDot8(top.c8, top.c8) != 255*255*annDimMax {
		t.Fatal("annDot8 overflows")
	}
}

func df249Graph(t *testing.T, s *Store, rows df249Model, def VectorIndexDef) (*AnnResult, string) {
	t.Helper()
	def.Source, def.Field = df249Create(t, s, rows), IndexField{Path: "v"}
	return must2(s.AnnCreate(def, AnnRefreshOptions{})), def.Source
}

// Equal rows and definitions give equal indexes: in another store, with other rows before, on one core, and after an interruption.
func TestDF249AnnDeterministic(t *testing.T) {
	df249Set(t, &annStepOps, 700) // a build is several generations
	r := rand.New(rand.NewPCG(3, 3))
	rows := df249Model{}
	for i := range 3000 {
		rows[int64(i)] = df249Vec(r, 16, nil, 1)
		if i%50 == 0 {
			rows[int64(i)] = rows[0]
		}
	}
	def := VectorIndexDef{Dim: 16, Degree: 12, Effort: 50}
	a := newTestStore(t)
	x, _ := df249Graph(t, a, rows, def)
	if x.Steps < 4 || x.State.Linked != 3000 || x.State.Entries == 0 {
		t.Fatalf("%+v", x)
	}
	// The definition names the source, whose ID differs: compare pages, not roots.
	pages := func(s *Store, id string) map[string]string {
		rd := must2(s.RecordsOpen(id, 0))
		defer rd.Close()
		out := map[string]string{}
		must2(rd.Scan(RecordsScan{From: "\x01", Values: true}, func(r Record) error { out[r.Key] = string(r.Value); return nil }))
		return out
	}
	want := pages(a, x.ID)
	b := newTestStore(t)
	id := df249Create(t, b, df249Model{5: rows[7], 9000: rows[1]})
	part := maps.Clone(rows)
	maps.DeleteFunc(part, func(k int64, _ []float32) bool { return k%2 == 0 })
	df249Put(t, b, id, part, []int64{9000})
	maps.DeleteFunc(rows, func(k int64, _ []float32) bool { return k%2 != 0 })
	df249Put(t, b, id, rows, nil)
	def.Source, def.Field = id, IndexField{Path: "v"}
	old := runtime.GOMAXPROCS(1)
	y := must2(b.AnnCreate(def, AnnRefreshOptions{}))
	runtime.GOMAXPROCS(old)
	if !maps.Equal(want, pages(b, y.ID)) {
		t.Fatal("another index on one core")
	}
	// A refresh of several generations that is cut: the index answers for what it did, not for what it was on the way to, and is then brought there.
	was := must2(b.RecordsOpen(id, 0))
	all := maps.Clone(part)
	maps.Copy(all, rows)
	some := df249Model{}
	for i := range 900 {
		some[int64(i*3)] = df249Vec(r, 16, nil, 1)
	}
	df249Put(t, b, id, some, nil)
	func() {
		defer func() { recover(); testHook = nil }()
		testHook = func(p string) {
			if p == hookIndexStep {
				panic("cut")
			}
		}
		b.AnnRefresh(y.ID, AnnRefreshOptions{})
		t.Error("not several generations")
	}()
	ask := func() []float32 { return df249Vec(r, 16, nil, 1) }
	if _, _, err := b.AnnNearest(t.Context(), y.ID, was, AnnQuery{Vector: ask(), K: 3}, false); err != nil {
		t.Fatalf("what it answered for: %v", err)
	}
	now := must2(b.RecordsOpen(id, 0))
	if _, _, err := b.AnnNearest(t.Context(), y.ID, now, AnnQuery{Vector: ask(), K: 3}, false); !errors.Is(err, errAnnStale) {
		t.Fatalf("what it was on the way to: %v", err)
	}
	must2(b.AnnRefresh(y.ID, AnnRefreshOptions{}))
	maps.Copy(all, some)
	df249Check(t, b, y.ID, id, now.root.Gen, all, r, "l2sq", ask)
	now.Close()
	if g := must2(b.RecordsFork(id, was.root.Gen, "")); g.Gen != 1 {
		t.Fatal("no fork")
	} else {
		id = g.ID
	}
	was.Close()
	def.Source = id
	// Interrupted between two generations: what there is answers nothing, and a refresh makes the same.
	for cut := 1; cut < x.Steps; cut += 2 {
		ann := ""
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("not interrupted")
				}
			}()
			n := 0
			withTestHook(t, func(p string) {
				if p == hookIndexStep {
					if n++; n == cut {
						panic("cut")
					}
				}
			})
			ann = newUUIDv7()
			b.annCreateAs(ann, def, AnnRefreshOptions{})
		}()
		testHook = nil
		src := must2(b.RecordsOpen(id, 0))
		if _, err := b.AnnFor(ann, src.root); !errors.Is(err, errAnnStale) {
			t.Fatalf("a partial index: %v", err)
		}
		if _, err := b.AnnOpen(ann, 0); !errors.Is(err, errAnnStale) {
			t.Fatalf("a partial index: %v", err)
		}
		src.Close()
		must2(b.AnnRefresh(ann, AnnRefreshOptions{}))
		if !maps.Equal(want, pages(b, ann)) {
			t.Fatalf("another index after an interruption at %d", cut)
		}
		if g := must2(b.RecordsGenerations(ann)); len(g) != 1 {
			t.Fatalf("partial generations stay: %v", g)
		}
	}
}

// Rows in islands, in key order, copies of few rows, in two dimensions, all equal: every vertex is led to (AnnVerify) and a walk finds nearly
// all there is, for work that is a small part of a scan's.
func TestDF249AnnTopology(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 4))
	var centers [][]float32
	for range 50 {
		centers = append(centers, df249Vec(r, 24, nil, 100))
	}
	var few [][]float32
	for range 10 {
		few = append(few, df249Vec(r, 24, nil, 1))
	}
	free := func(int) []float32 { return df249Vec(r, 24, nil, 1) }
	for _, c := range []struct {
		name  string
		dim   int
		bits  int
		floor float64
		row   func(i int) []float32
		ask   func(i int) []float32
	}{
		{"islands", 24, 16, .95, func(i int) []float32 { return df249Vec(r, 24, centers[:1+i/60], 1) }, func(i int) []float32 { return df249Vec(r, 24, centers[:1+i%50], 1) }},
		{"copies", 24, 8, .9, func(i int) []float32 {
			if i%2 == 0 {
				return few[i/2%10]
			}
			return free(i)
		}, free},
		{"plane", 2, 8, .99, func(int) []float32 { return []float32{r.Float32(), r.Float32()} }, func(int) []float32 { return []float32{r.Float32(), r.Float32()} }},
		{"equal", 24, 8, 1, func(int) []float32 { return few[0] }, free},
		{"center", 24, 8, .9, func(i int) []float32 { // one row is the nearest to all others
			if i == 1700 {
				return make([]float32, 24)
			}
			return free(i)
		}, free},
	} {
		s := newTestStore(t)
		rows := df249Model{}
		for i := range 3000 {
			rows[int64(i)] = c.row(i)
		}
		x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: c.dim, Degree: 16, Effort: 64})
		if x.State.Bits != c.bits || x.State.Linked != 3000 {
			t.Errorf("%s: %+v", c.name, x.State)
		}
		v := must2(s.AnnVerify(x.ID, 0))
		if len(v.Problems) > 0 {
			t.Fatalf("%s: %v", c.name, v.Problems)
		}
		if c.name == "equal" && v.Twins != 2999 || c.name == "copies" && v.Twins != 1490 {
			t.Errorf("%s: %d twins", c.name, v.Twins)
		}
		src := must2(s.RecordsOpen(id, 0))
		ix := must2(s.AnnFor(x.ID, src.root))
		found, compared := 0, 0
		for i := range 100 {
			q := c.ask(i)
			d, _ := df249Truth(rows, "l2sq", q, nil)
			a := must2(ix.Search(t.Context(), src, AnnQuery{Vector: q, K: 10}))
			if a.How != "walk" || a.Complete {
				t.Fatalf("%s: %+v", c.name, a)
			}
			compared += a.Compared
			for _, h := range a.Hits {
				found += b2i(h.Distance <= d[9])
			}
		}
		t.Logf("%s: recall %.3f, compared %d of 3000, links %d", c.name, float64(found)/1000, compared/100, v.Links)
		if float64(found)/1000 < c.floor || compared/100 > 1400 {
			t.Errorf("%s: recall %.3f, compared %d", c.name, float64(found)/1000, compared/100)
		}
		ix.Close()
		src.Close()
	}
}

// Rows of kinds that the index has not seen come in by refreshes, each far from all before: they are found as if the index had been built with them.
func TestDF249AnnSkew(t *testing.T) {
	df249Set(t, &annBatch, 1) // as large as they may be
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(10, 10))
	rows := df249Model{}
	place := func(kind int) []float32 {
		c := df249Vec(rand.New(rand.NewPCG(11, uint64(kind))), 24, nil, 20)
		return df249Vec(r, 24, [][]float32{c}, 1)
	}
	for i := range 2000 {
		rows[int64(i)] = place(i % 10)
	}
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 24, Degree: 12, Effort: 48})
	for step := range 4 {
		some := df249Model{}
		for i := range 400 {
			some[int64(2000+400*step+i)] = place(10 + 10*step + i%10)
		}
		maps.Copy(rows, some)
		df249Put(t, s, id, some, nil)
		if y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.How != "refreshed" || y.Linked != 400 {
			t.Fatalf("%+v", y)
		}
	}
	if e := df249State(s, x.ID).Entries; e != 44+16+15+14+13 { // isqrt of the build, then twice the share of each tail
		t.Errorf("%d entries", e)
	}
	some := df249Model{}
	for i := range 400 { // copies of a row that is there
		some[int64(9000+i)] = rows[5]
	}
	maps.Copy(rows, some)
	df249Put(t, s, id, some, nil)
	must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if c := must2(s.AnnVerify(x.ID, 0)); len(c.Problems) > 0 || c.Twins != 400 {
		t.Fatal(c.Twins, c.Problems)
	}
	src := must2(s.RecordsOpen(id, 0))
	defer src.Close()
	ix := must2(s.AnnFor(x.ID, src.root))
	defer ix.Close()
	found := 0
	for i := range 200 {
		q := place(i % 50)
		d, _ := df249Truth(rows, "l2sq", q, nil)
		for _, h := range must2(ix.Search(t.Context(), src, AnnQuery{Vector: q, K: 10})).Hits {
			found += b2i(h.Distance <= d[9])
		}
	}
	t.Logf("recall %.4f, entries %d", float64(found)/2000, ix.State().Entries)
	if float64(found)/2000 < .97 {
		t.Errorf("recall %.4f", float64(found)/2000)
	}
}

// Pages of every kind that do not say what an index can say are refused, by reads and by the check; so are definitions, rows and questions.
func TestDF249AnnRefusals(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(5, 5))
	rows := df249Model{}
	for i := range 2000 {
		rows[int64(i)] = df249Vec(r, 8, nil, 1)
	}
	rows[1] = rows[0] // twins
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 8, Degree: 8, Effort: 40})
	df249Put(t, s, id, df249Model{5: df249Vec(r, 8, nil, 1)}, nil) // a tail and a dead one
	x = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	good := must2(s.RecordsOpen(x.ID, 0))
	defer good.Close()
	get := func(k string) []byte {
		b, ok, err := good.Get(k)
		if err != nil || !ok {
			t.Fatal(k, ok, err)
		}
		return bytes.Clone(b)
	}
	const perLinks = 64
	g := must2(s.AnnOpen(x.ID, 0))
	defer g.Close()
	edit := func(v uint32, fn func(l *annLinks, at int)) RecordOp {
		page := int(v) / perLinks
		l := must2(annLinksOf(get(annPageKey(annLinkKey, page)), uint32(page*perLinks), min(perLinks, 2000-page*perLinks), 2000, 12))
		if l.twins == nil {
			l.twins = map[int][]uint32{}
		}
		fn(l, int(v)%perLinks)
		return RecordOp{Op: "put", Key: annPageKey(annLinkKey, page), Value: l.encode(uint32(page * perLinks))}
	}
	linked := func(from uint32) uint32 { // a vertex in the graph without twins that is no entry
		for v := from; ; v++ {
			if k, _, _, _ := g.g.linksOf(v, &annIO{}); k == annLinked && !slices.Contains(g.g.entries, v) {
				return v
			}
		}
	}
	a, b := linked(100), linked(900)
	twin, _, err := g.Node(df249Key(1))
	mustOK(t, err)
	if k, _, _, _ := g.g.linksOf(twin, &annIO{}); k != annTwin {
		twin, _, _ = g.Node(df249Key(0))
	}
	vp := annPageKey(annVertKey, 0)
	put := func(k string, v []byte) []RecordOp { return []RecordOp{{Op: "put", Key: k, Value: v}} }
	lost := []RecordOp{} // no link leads to a
	for page := range annPages(2000, perLinks) {
		lost = append(lost, edit(uint32(page*perLinks), func(l *annLinks, _ int) {
			for i := range l.links {
				if l.kind[i] != annTwin {
					l.links[i] = slices.DeleteFunc(slices.Clone(l.links[i]), func(v uint32) bool { return v == a })
				}
			}
		}))
	}
	for name, ops := range map[string][]RecordOp{
		"link to itself":        {edit(a, func(l *annLinks, i int) { l.links[i] = []uint32{a} })},
		"link out of the graph": {edit(a, func(l *annLinks, i int) { l.links[i] = []uint32{2000} })},
		"too many links":        {edit(a, func(l *annLinks, i int) { l.links[i] = []uint32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13} })},
		"link twice":            {edit(a, func(l *annLinks, i int) { l.links[i] = []uint32{b, b} })},
		"link to a twin":        {edit(a, func(l *annLinks, i int) { l.links[i] = []uint32{twin} })},
		"twin of nothing":       {edit(a, func(l *annLinks, i int) { l.kind[i], l.links[i] = annTwin, []uint32{b} })},
		"not in the graph":      {edit(a, func(l *annLinks, i int) { l.kind[i], l.links[i] = annFree, nil })},
		"no way leads there":    lost,
		"links cut":             put(annPageKey(annLinkKey, 3), get(annPageKey(annLinkKey, 3))[:50]),
		"links and more":        put(annPageKey(annLinkKey, 3), append(get(annPageKey(annLinkKey, 3)), 0)),
		"vertices cut":          put(vp, get(vp)[:200]),
		"another code":          put(vp, func() []byte { b := get(vp); b[len(b)-3] ^= 64; return b }()),
		"page gone":             {{Op: "delete", Key: annPageKey(annLinkKey, 7)}},
		"row gone":              {{Op: "delete", Key: annRowKey + df249Key(77)}},
		"row of another":        put(annRowKey+df249Key(77), get(annRowKey+df249Key(78))),
		"row of the dead":       put(annRowKey+df249Key(77), []byte{0xff, 0xff, 3}),
		"entries":               put(annEntryKey, []byte{0xff, 0xff, 3}),
		"entry a twin": put(annEntryKey, func() []byte {
			l := slices.Clone(g.g.entries)
			l[0] = twin
			slices.Sort(l)
			return annPutList(nil, slices.Compact(l))
		}()),
		"front":      put(annFrontKey, func() []byte { b := get(annFrontKey); b[len(b)-3] ^= 64; return b }()),
		"front gone": {{Op: "delete", Key: annFrontKey}},
		"dead gone":  {{Op: "delete", Key: annPageKey(annDeadKey, 0)}},
		"state":      put(annKeyState, []byte(`{}`)),
		"definition": put(annKeyDef, []byte(`{"version":9}`)),
	} {
		f := must2(s.RecordsFork(x.ID, 0, ""))
		_, err := s.RecordsCommit(f.ID, &RecordBatch{Ops: ops, Note: f.Note, index: true})
		mustOK(t, err)
		c, err := s.AnnVerify(f.ID, 0)
		if err == nil && len(c.Problems) == 0 {
			t.Errorf("%s: the check finds nothing", name)
		}
		src := must2(s.RecordsOpen(id, 0)) // an answer is an error or has true distances
		for i := range 5 {
			q := rows[int64(77+i)]
			if a, _, err := s.AnnNearest(t.Context(), f.ID, src, AnnQuery{Vector: q, K: 3, Scan: i == 4}, true); err == nil {
				for _, h := range a.Hits {
					v, ok, err := s.df249Row(src, h.Key)
					if err != nil || !ok || annDistance("l2sq", q, v) != h.Distance {
						t.Errorf("%s: an untrue hit %v: %v", name, h, err)
					}
				}
			}
		}
		src.Close()
	}
	// What changes an index or makes one.
	if _, err := s.RecordsCommit(x.ID, &RecordBatch{Ops: put("a", []byte("b"))}); !errors.Is(err, errIndexRecords) {
		t.Errorf("an ordinary batch: %v", err)
	}
	if _, err := s.RecordsCommit(must2(s.RecordsCreate("")).ID, &RecordBatch{Ops: put("a", nil), Note: annNote + "ready"}); !errors.Is(err, errRecords) {
		t.Errorf("a batch with the note: %v", err)
	}
	other := df249Create(t, s, df249Model{1: rows[1], 2: rows[2]})
	if _, err := s.RecordsMerge(x.ID, &RecordsMergeRequest{From: RecordsAt{ID: other}}); !errors.Is(err, errIndexRecords) {
		t.Errorf("a merge into an index: %v", err)
	}
	tx := &TypedBatch{Ops: []TypedOp{df249Op(df244Schema(t, df249Schema), 3, "", rows[3])}}
	if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: other, Typed: tx, Indexes: []string{x.ID}}}}); !errors.Is(err, errAnn) {
		t.Errorf("a transaction with the index of another collection: %v", err)
	}
	if _, err := s.IndexOpen(x.ID, 0); !errors.Is(err, errNoIndex) {
		t.Errorf("as an index of section 16zz7: %v", err)
	}
	if _, err := s.AnnOpen(id, 0); !errors.Is(err, errNoAnn) {
		t.Errorf("the source as an index: %v", err)
	}
	def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: 8}
	for name, fn := range map[string]func(d *VectorIndexDef){
		"dim": func(d *VectorIndexDef) { d.Dim = 0 }, "metric": func(d *VectorIndexDef) { d.Metric = "l1" }, "field": func(d *VectorIndexDef) { d.Field.Path = "w" },
		"type": func(d *VectorIndexDef) { d.Field.Path = "tag" }, "degree": func(d *VectorIndexDef) { d.Degree = 1000 }, "bits": func(d *VectorIndexDef) { d.Bits = 4 },
		"source": func(d *VectorIndexDef) { d.Source = x.ID }, "length": func(d *VectorIndexDef) { d.Dim = 9 }, "element": func(d *VectorIndexDef) { d.Element = "float64" },
	} {
		d := def
		fn(&d)
		before := len(must2(s.Records()))
		if _, err := s.AnnCreate(d, AnnRefreshOptions{}); err == nil {
			t.Errorf("definition: %s", name)
		}
		if len(must2(s.Records())) != before {
			t.Errorf("definition: %s: something is left", name)
		}
	}
	src := must2(s.RecordsOpen(id, 0))
	for name, q := range map[string]AnnQuery{"dim": {Vector: make([]float32, 7), K: 1}, "k": {Vector: make([]float32, 8)}, "nan": {Vector: []float32{float32(math.NaN()), 0, 0, 0, 0, 0, 0, 0}, K: 1}} {
		if _, err := g.Search(t.Context(), src, q); !errors.Is(err, errAnn) {
			t.Errorf("question: %s: %v", name, err)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := g.Search(ctx, src, AnnQuery{Vector: rows[0], K: 3}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	src.Close()
	old := must2(s.RecordsOpen(id, 2))
	if _, err := g.Search(t.Context(), old, AnnQuery{Vector: rows[0], K: 3}); !errors.Is(err, errAnnStale) {
		t.Errorf("a reader asked for another generation: %v", err)
	}
	old.Close()
	// A row that is no vector stops a refresh, which names it, and the index stays at what it answers for.
	for name, v := range map[string][]float32{"long": make([]float32, 9), "inf": {0, 0, 0, float32(math.Inf(1)), 0, 0, 0, 0}} {
		df249Put(t, s, id, df249Model{4242: v}, nil)
		if _, err := s.AnnRefresh(x.ID, AnnRefreshOptions{}); !errors.Is(err, errAnnVector) || !strings.Contains(err.Error(), fmt.Sprintf("%q", df249Key(4242))) {
			t.Errorf("a row: %s: %v", name, err)
		}
	}
	if got := must2(s.RecordsRootAt(x.ID, 0)).Gen; got != x.Root.Gen {
		t.Errorf("a refused refresh made generation %d", got)
	}
	df249Set(t, &annBuildBytes, 100000)
	df249Put(t, s, id, nil, []int64{4242})
	if _, err := s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true}); !errors.Is(err, errAnn) {
		t.Errorf("a build over its memory: %v", err)
	}
}

// df249Row reads a row's vector without the index's code.
func (s *Store) df249Row(src *RecordsReader, key string) ([]float32, bool, error) {
	rd, err := typedReaderOf(src)
	if err != nil {
		return nil, false, err
	}
	id := int64(0)
	if b := key[1:]; key[0] >= 0x20 {
		id = int64(binary.BigEndian.Uint64(append(make([]byte, 8-len(b)), b...)))
	}
	r, ok, err := rd.Get([]TypedValue{TypedInt(id)}, []string{"v"}, false)
	if err != nil || !ok {
		return nil, ok, err
	}
	b := r.Values[0].B
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v, true, nil
}

// What happens to collections happens to an index: forks, files, retention, garbage collection; a change that leaves vectors alone costs
// nothing but the binding; a stage's index answers for what was published from it; the report stays.
func TestDF249AnnLifecycle(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	r := rand.New(rand.NewPCG(6, 6))
	rows := df249Model{}
	for i := range 2500 {
		rows[int64(i)] = df249Vec(r, 300, nil, 1) // large values, in records of their own
	}
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 300, Degree: 12, Effort: 40, Metric: "cosine"})
	ask := func() []float32 { return df249Vec(r, 300, nil, 1) }
	must2(s.AnnSetReport(x.ID, []byte("measured")))
	// Other fields only.
	b := &TypedBatch{}
	for i := range 500 {
		b.Ops = append(b.Ops, df249Op(df244Schema(t, df249Schema), int64(i*5), "renamed", rows[int64(i*5)]))
	}
	must2(s.TypedCommit(id, b))
	y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if y.How != "refreshed" || y.Changes != 500 || y.Added+y.Gone != 0 || y.Chunks != 0 || y.State.Vertices != 2500 {
		t.Fatalf("other fields changed: %+v", y)
	}
	// Few rows: pages of few, and the others shared.
	some := df249Model{9001: ask(), 9002: ask(), 17: ask()}
	maps.Copy(rows, some)
	delete(rows, 30)
	df249Put(t, s, id, some, []int64{30})
	y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if y.Added != 3 || y.Gone != 2 || y.Linked != 0 || y.Bytes+y.NodeBytes > 60<<10 {
		t.Fatalf("few rows: %+v", y)
	}
	g := must2(s.RecordsRootAt(id, 0)).Gen
	df249Check(t, s, x.ID, id, g, rows, r, "cosine", ask)
	rd := must2(s.AnnOpen(x.ID, 0))
	if b := must2(rd.Report()); string(b) != "measured" {
		t.Fatalf("report %q", b)
	}
	at0 := must2(s.RecordsOpen(id, 0))
	for k, v := range some { // in the tail, and found for sure
		if a := must2(rd.Search(t.Context(), at0, AnnQuery{Vector: v, K: 1})); a.How != "walk" || a.Hits[0].Key != df249Key(k) {
			t.Fatalf("row %d, just added: %+v", k, a)
		}
	}
	at0.Close()
	// What walks of others need.
	v, ok, err := rd.Node(df249Key(17))
	if err != nil || !ok || int(v) < rd.State().Linked || !slices.Contains(rd.Entries(), v) {
		t.Fatalf("row 17 is vertex %d %v %v", v, ok, err)
	}
	if _, ok, err := rd.Node(df249Key(30)); ok || err != nil {
		t.Fatal("row 30 is there", err)
	}
	all := make([]uint32, rd.Nodes())
	for i := range all {
		all[i] = uint32(i)
	}
	keys, live, err := rd.Tuples(all)
	mustOK(t, err)
	q := ask()
	measure := must2(rd.Measure(q))
	out := make([]float64, len(all))
	mustOK(t, measure(all, out))
	_, at := df249Truth(rows, "cosine", q, nil)
	n := 0
	for i, k := range keys {
		if d, ok := at[k]; live[i] && (!ok || math.Abs(d-out[i]) > .01) {
			t.Fatalf("vertex %d: measured %v, truly %v", i, out[i], d)
		} else if live[i] {
			n++
		}
	}
	if n != len(rows) {
		t.Fatalf("%d live vertices of %d rows", n, len(rows))
	}
	mustOK(t, rd.Links(all, func(v uint32, l []uint32) {
		if len(l) == 0 && int(v) < rd.State().Linked {
			t.Errorf("vertex %d has no links", v)
		}
	}))
	rd.Close()
	// A fork of both; a fork of the source is answered for by contents.
	src2 := must2(s.RecordsFork(id, 0, ""))
	ann2 := must2(s.RecordsFork(x.ID, 0, ""))
	for _, l := range [][2]string{{x.ID, src2.ID}, {ann2.ID, id}, {ann2.ID, src2.ID}} {
		src := must2(s.RecordsOpen(l[1], 0))
		if a, _, err := s.AnnNearest(t.Context(), l[0], src, AnnQuery{Vector: q, K: 5}, false); err != nil || len(a.Hits) != 5 {
			t.Fatalf("a fork: %v", err)
		}
		src.Close()
	}
	// A stage: the fork goes on, the index follows it there, and then answers for the source that took the stage's rows.
	more := df249Model{}
	for i := range 400 {
		more[int64(20000+i)] = ask()
	}
	df249Put(t, s, src2.ID, more, nil)
	y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{Source: src2.ID}))
	if y.State.Source != src2.ID || y.Linked == 0 {
		t.Fatalf("a stage: %+v", y)
	}
	df249Put(t, s, id, more, nil)
	maps.Copy(rows, more)
	df249Check(t, s, x.ID, id, 0, rows, r, "cosine", ask)
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.Changes != 0 || y.State.Source != id {
		t.Fatalf("the same rows under another name: %+v", y)
	}
	// What the index was made from is gone, and so is the row with the last key: all rows are compared with their codes.
	delete(rows, 20399)
	df249Put(t, s, id, nil, []int64{20399})
	must2(s.RecordsRetain(id, 1))
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.Compared != "rows" || y.Gone != 1 || y.Added != 0 || y.How != "refreshed" {
		t.Fatalf("by rows: %+v", y)
	}
	df249Check(t, s, x.ID, id, 0, rows, r, "cosine", ask)
	// Built again, it keeps the report.
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true})); y.How != "rebuilt" || y.State.Dead != 0 || y.State.Vertices != len(rows) {
		t.Fatalf("built again: %+v", y)
	}
	again := must2(s.AnnOpen(x.ID, 0))
	if b := must2(again.Report()); string(b) != "measured" {
		t.Fatalf("report %q", b)
	}
	again.Close()
	// Generations that no generation of the source needs go.
	if n := must2(s.AnnPrune(x.ID)); len(must2(s.RecordsGenerations(x.ID))) != 1 {
		t.Fatalf("pruned %d, left %v", n, must2(s.RecordsGenerations(x.ID)))
	}
	// In a file, to another store.
	o := newTestStore(t)
	for _, c := range []string{id, x.ID} {
		var f bytes.Buffer
		must2(s.RecordsExport(&f, c, 0, 0))
		must2(o.RecordsImport(&f, false))
	}
	df249Check(t, o, x.ID, id, 0, rows, r, "cosine", ask)
	// Nothing is left of an index that is deleted; the source is as it was.
	mustOK(t, s.RecordsDelete(x.ID))
	mustOK(t, s.RecordsDelete(ann2.ID))
	df249GC(t, s)
	src := must2(s.RecordsOpen(id, 0))
	defer src.Close()
	if a := must2(s.AnnScan(t.Context(), y.def(t, o), src, AnnQuery{Vector: q, K: 5})); len(a.Hits) != 5 {
		t.Fatal("a scan without an index")
	}
}

// Questions on old and new generations while others are made, with room in memory for a part of the pages only.
func TestDF249AnnConcurrent(t *testing.T) {
	df249Set(t, &annCacheBytes, 200<<10)
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(8, 8))
	rows := df249Model{}
	for i := range 2000 {
		rows[int64(i)] = df249Vec(r, 32, nil, 1)
	}
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 32, Degree: 8, Effort: 32})
	type state struct {
		src *RecordsReader
		m   df249Model
	}
	states := make(chan state, 64)
	states <- state{must2(s.RecordsOpen(id, 0)), maps.Clone(rows)}
	var wg sync.WaitGroup
	for n := range 4 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(9, uint64(n)))
			for st := range states {
				for range 15 {
					q := df249Vec(r, 32, nil, 1)
					a, _, err := s.AnnNearest(context.Background(), x.ID, st.src, AnnQuery{Vector: q, K: 5}, false)
					if err != nil || len(a.Hits) != 5 {
						t.Errorf("%v %+v", err, a)
						return
					}
					_, at := df249Truth(st.m, "l2sq", q, nil)
					for _, h := range a.Hits {
						if d, ok := at[h.Key]; !ok || d != h.Distance {
							t.Errorf("row %q at %v, truly %v", h.Key, h.Distance, d)
						}
					}
				}
				st.src.Close()
			}
		})
	}
	for range 12 {
		some := df249Model{}
		for range 90 {
			some[int64(r.IntN(2600))] = df249Vec(r, 32, nil, 1)
		}
		maps.Copy(rows, some)
		df249Put(t, s, id, some, nil)
		must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
		states <- state{must2(s.RecordsOpen(id, 0)), maps.Clone(rows)}
	}
	close(states)
	wg.Wait()
	if c := must2(s.AnnVerify(x.ID, 0)); len(c.Problems) > 0 {
		t.Fatal(c.Problems)
	}
}

func (y *AnnResult) def(t *testing.T, s *Store) VectorIndexDef {
	r := must2(s.AnnOpen(y.ID, 0))
	defer r.Close()
	return r.Def()
}

func df249State(s *Store, id string) *AnnState {
	r := must2(s.AnnOpen(id, 0))
	defer r.Close()
	return new(r.State())
}

// df249GC collects what nothing names, three times: what a pass retires a later one deletes.
func df249GC(t *testing.T, s *Store) {
	t.Helper()
	for range 3 {
		_, err := s.maintainOnline(t.Context(), b4Opts())
		mustOK(t, err)
	}
}

func FuzzDF249Decode(f *testing.F) {
	l := &annLinks{kind: []byte{1, 2, 3, 0}, links: [][]uint32{{2, 9}, {2}, {0, 7}, nil}, twins: map[int][]uint32{2: {1, 5}}}
	f.Add(l.encode(0), uint8(0))
	v := &annVerts{keys: []string{"a", "bc"}, pts: []annPoint{{lo: -1, hi: 2, c8: []byte{0, 255}}, {lo: 1, hi: 1, c8: []byte{0, 0}}}}
	f.Add(v.encode(), uint8(1))
	w := &annVerts{keys: []string{"a", "bc"}, pts: []annPoint{{lo: -1, hi: 2, c16: []uint16{0, 65535}}, {lo: 1, hi: 1, c16: []uint16{0, 0}}}}
	f.Add(w.encode(), uint8(2))
	f.Fuzz(func(t *testing.T, b []byte, what uint8) {
		if what%3 == 0 {
			l, err := annLinksOf(b, 0, 4, 10, 6)
			if err != nil {
				if !errors.Is(err, errAnnCorrupt) {
					t.Fatal(err)
				}
				return
			}
			for i, k := range l.kind {
				for _, x := range slices.Concat(l.links[i], l.twins[i]) {
					if x >= 10 || x == uint32(i) {
						t.Fatalf("vertex %d kind %d has %d", i, k, x)
					}
				}
				if len(l.links[i]) > 6 || !slices.IsSorted(l.links[i]) || !slices.IsSorted(l.twins[i]) {
					t.Fatal("links")
				}
			}
			if !bytes.Equal(l.encode(0), b) {
				t.Fatalf("%x is another form of %x", b, l.encode(0))
			}
			return
		}
		v, err := annVertsOf(b, 2, 2, 8*int(what%3))
		if err != nil {
			if !errors.Is(err, errAnnCorrupt) {
				t.Fatal(err)
			}
			return
		}
		if !bytes.Equal(v.encode(), b) {
			t.Fatalf("%x is another form of %x", b, v.encode())
		}
	})
}
