package main

// Tests of section 16zz28 (DF266): graphs in time. The oracle is a list of vertices and edges with their intervals in this file, asked by looking at each element at each instant; it shares no code
// with the engine, and knows nothing of nodes, differences or searches.

import (
	"bytes"
	"context"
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
	"time"
)

const df266SchemaText = `{"vertex_properties":[{"name":"valid_from","type":"int64","nullable":true},{"name":"valid_to","type":"int64","nullable":true},{"name":"rev","type":"int64"},{"name":"n","type":"text"}],"labels":[{"name":"A"},{"name":"B"}],
"edge_properties":[{"name":"valid_from","type":"int64","nullable":true},{"name":"valid_to","type":"int64","nullable":true},{"name":"rev","type":"int64"},{"name":"w","type":"text"}],
"types":[{"name":"d"},{"name":"u","undirected":true},{"name":"is"}]}`

// df266Iv is [from, to), math.MinInt64 and math.MaxInt64: no bound.
type df266Iv [2]int64

func (i df266Iv) at(t int64) bool { return i[0] <= t && t < i[1] }

type df266E struct {
	typ      string
	from, to uint64
	iv       df266Iv
}

type df266Model struct {
	v map[uint64]df266Iv
	e map[uint64]df266E
}

func (m *df266Model) clone() *df266Model { return &df266Model{maps.Clone(m.v), maps.Clone(m.e)} }

// rules of the definition that is tested
type df266Rule struct {
	clip    bool
	periods bool
	only    string // a type
}

func (r df266Rule) json() TemporalRule {
	x := TemporalRule{Ends: map[bool]string{true: "clip", false: "ignore"}[r.clip]}
	if r.periods {
		x.Periods = "is"
	}
	if r.only != "" {
		x.Types = []string{r.only}
	}
	return x
}

func (m *df266Model) vertexAt(r df266Rule, v uint64, t int64) bool {
	has, on := false, false
	if r.periods {
		for _, e := range m.e {
			if e.typ == "is" && e.from == v && e.to == v {
				has, on = true, on || e.iv.at(t)
			}
		}
	}
	return on || !has && m.v[v].at(t)
}

func (m *df266Model) counts(r df266Rule, e df266E) bool {
	return (!r.periods || e.typ != "is") && (r.only == "" || e.typ == r.only)
}

// at lists the edges that are valid at an instant.
func (m *df266Model) at(r df266Rule, t int64) (out []uint64) {
	on := map[uint64]bool{}
	for v := range m.v {
		on[v] = !r.clip || m.vertexAt(r, v, t)
	}
	for id, e := range m.e {
		if m.counts(r, e) && e.iv.at(t) && on[e.from] && on[e.to] {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func (m *df266Model) result(r df266Rule, t int64) (map[uint64]TemporalVertex, TemporalSums) {
	out, near := map[uint64]TemporalVertex{}, map[uint64]map[uint64]bool{}
	var s TemporalSums
	for _, id := range m.at(r, t) {
		e := m.e[id]
		s.Edges++
		for i, v := range []uint64{e.from, e.to} {
			if near[v] == nil {
				near[v] = map[uint64]bool{}
			}
			x := out[v]
			x.ID = v
			x.Out += int64(b2i(i == 0 || e.typ == "u" && e.from != e.to))
			x.In += int64(b2i(i == 1 || e.typ == "u" && e.from != e.to))
			out[v] = x
		}
		if e.from != e.to {
			near[e.from][e.to], near[e.to][e.from] = true, true
		}
	}
	for v, l := range near {
		x := out[v]
		x.Neighbours = int64(len(l))
		for a := range l {
			for b := range l {
				if a < b && near[a][b] {
					x.Triangles++
				}
			}
		}
		x.Component = v
		for seen, todo := map[uint64]bool{v: true}, []uint64{v}; len(todo) > 0; todo = todo[1:] {
			for w := range near[todo[0]] {
				if !seen[w] {
					seen[w] = true
					x.Component = min(x.Component, w)
					todo = append(todo, w)
				}
			}
		}
		out[v] = x
		s.Vertices++
		s.Pairs += x.Neighbours
		s.Triangles += x.Triangles
		s.Wedges += x.Neighbours * (x.Neighbours - 1) / 2
		s.Components += int64(b2i(x.Component == v))
	}
	s.Pairs, s.Triangles = s.Pairs/2, s.Triangles/3
	return out, s
}

func df266Bound(t int64) any {
	if t == math.MinInt64 || t == math.MaxInt64 {
		return nil
	}
	return t
}

func df266Props(iv df266Iv, null bool) json.RawMessage {
	m := map[string]any{}
	for i, n := range []string{"valid_from", "valid_to"} {
		if b := df266Bound(iv[i]); b != nil || null {
			m[n] = b
		}
	}
	return must2(json.Marshal(m))
}

func df266Interval(r *rand.Rand) df266Iv {
	iv := df266Iv{int64(r.IntN(40)) - 10, math.MaxInt64}
	switch r.IntN(8) {
	case 0:
		iv[0] = math.MinInt64
	case 1:
		iv[1] = iv[0] // never
	case 2:
		iv[1] = iv[0] - int64(r.IntN(5)) // never too
	}
	if iv[1] == math.MaxInt64 && r.IntN(4) > 0 {
		iv[1] = max(iv[0], -12) + int64(r.IntN(25))
	}
	return iv
}

// step makes a random batch and what it does.
func (m *df266Model) step(r *rand.Rand, next *[2]uint64, n int) *GraphBatch {
	b := &GraphBatch{}
	some := func(ids []uint64) uint64 { slices.Sort(ids); return ids[r.IntN(len(ids))] }
	for range n {
		vs, es := slices.Collect(maps.Keys(m.v)), slices.Collect(maps.Keys(m.e))
		iv := df266Interval(r)
		p := df266Props(iv, r.IntN(3) == 0)
		x := r.IntN(20)
		switch {
		case x < 2 || len(vs) < 3:
			if r.IntN(2) == 0 {
				iv = df266Iv{math.MinInt64, math.MaxInt64}
				p = nil
			}
			id := next[0]
			next[0]++
			m.v[id] = iv
			b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &id, Properties: p}})
		case x < 12 || len(es) == 0:
			e := df266E{[]string{"d", "d", "u", "u", "is"}[r.IntN(5)], some(vs), some(vs), iv}
			if e.typ == "is" && r.IntN(4) > 0 || r.IntN(15) == 0 {
				e.to = e.from
			}
			id := next[1]
			next[1]++
			m.e[id] = e
			b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{ID: &id, Type: e.typ, From: GraphID(e.from), To: GraphID(e.to), Properties: p}})
		case x < 14:
			id := some(es)
			e := m.e[id]
			e.iv = iv
			m.e[id] = e
			b.Ops = append(b.Ops, GraphOp{Op: "put", Edge: &GraphElement{ID: &id, Type: e.typ, From: GraphID(e.from), To: GraphID(e.to), Properties: p}})
		case x < 15: // nothing of time
			id := some(es)
			b.Ops = append(b.Ops, GraphOp{Op: "update", Edge: &GraphElement{ID: &id, Properties: json.RawMessage(fmt.Sprintf(`{"w":"%d"}`, r.IntN(99)))}})
		case x < 17:
			id := some(vs)
			m.v[id] = iv
			b.Ops = append(b.Ops, GraphOp{Op: "put", Vertex: &GraphElement{ID: &id, Properties: p}})
		case x < 19:
			id := some(es)
			delete(m.e, id)
			b.Ops = append(b.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &id}})
		default:
			id := some(vs)
			delete(m.v, id)
			maps.DeleteFunc(m.e, func(_ uint64, e df266E) bool { return e.from == id || e.to == id })
			b.Ops = append(b.Ops, GraphOp{Op: "delete", Vertex: &GraphElement{ID: &id}, Cascade: true})
		}
	}
	return b
}

func df266Contents(r *RecordsRoot) [32]byte { return r.Contents() }

// df266Result compares a result with the model.
func df266Result(t *testing.T, s *Store, id string, gen uint64, m *df266Model, rule df266Rule, at int64) {
	t.Helper()
	x, err := s.TemporalOpen(id, gen)
	mustOK(t, err)
	defer x.Close()
	want, sums := m.result(rule, at)
	got := map[uint64]TemporalVertex{}
	mustOK(t, x.Vertices(nil, func(v *TemporalVertex) error { got[v.ID] = *v; return nil }))
	if !maps.Equal(got, want) || x.Sums() != sums || x.Binding().At != fmt.Sprint(at) {
		t.Fatalf("at %d\n got %v %+v\nwant %v %+v", at, got, x.Sums(), want, sums)
	}
}

// Results and indexes that go on by differences are those made anew, to the byte, and both are what the model says, whatever changed, in both directions of both times.
func TestDF266Model(t *testing.T) {
	defer func(a float64, b, c, h int, w float64) {
		tgrShare, tgrLeast, tgrWorkMin, tgrHub, tgrWork = a, b, c, h, w
	}(tgrShare, tgrLeast, tgrWorkMin, tgrHub, tgrWork)
	tgrHub = 3
	took := map[string]int{}
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 266))
		rule := df266Rule{clip: seed%3 > 0, periods: seed%2 == 1}
		if seed >= 4 {
			rule.only = []string{"d", "u"}[seed%2]
		}
		if seed == 5 { // gives up in the middle now and then
			tgrShare, tgrLeast, tgrWorkMin, tgrWork = .1, 6, 20, .1
		}
		s := newTestStore(t)
		root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
		mustOK(t, err)
		g := root.ID
		next := [2]uint64{}
		states := []*df266Model{{}, {map[uint64]df266Iv{}, map[uint64]df266E{}}}
		index, err := s.TemporalCreate(t.Context(), g, 0, TemporalDef{Kind: "index", TemporalRule: rule.json(), Vertices: seed < 4}, "")
		mustOK(t, err)
		result, err := s.TemporalCreate(t.Context(), g, 0, TemporalDef{Kind: "result", TemporalRule: rule.json()}, "3")
		mustOK(t, err)
		how := map[string]int{}
		at := int64(3)
		for i := range 45 {
			m := states[len(states)-1].clone()
			size := 1 + r.IntN(6)
			if i < 3 {
				size = 30
			}
			b := m.step(r, &next, size)
			did, err := s.GraphCommit(g, b)
			mustOK(t, err)
			for uint64(len(states)) <= did.Root.Gen {
				states = append(states, m)
			}
			gen := did.Root.Gen
			if r.IntN(5) == 0 { // an older generation, and later back
				gen = 1 + r.Uint64N(gen)
			}
			ix, err := s.TemporalRefresh(t.Context(), index.Root.ID, TemporalRefreshOptions{Generation: gen})
			mustOK(t, err)
			how["index "+ix.How]++
			o := TemporalRefreshOptions{Generation: gen, Index: []string{"", index.Root.ID}[r.IntN(2)]}
			if r.IntN(3) > 0 {
				at = int64(r.IntN(50)) - 15
				o.At = fmt.Sprint(at)
			}
			res, err := s.TemporalRefresh(t.Context(), result.Root.ID, o)
			mustOK(t, err)
			how["result "+res.How]++
			m = states[gen]
			df266Result(t, s, result.Root.ID, 0, m, rule, at)
			if i%3 == 0 {
				for _, x := range []*TemporalMade{ix, res} {
					def := TemporalDef{Kind: x.Binding.Kind, TemporalRule: rule.json(), Vertices: seed < 4 && x == ix}
					anew, err := s.TemporalCreate(t.Context(), g, gen, def, x.Binding.At)
					mustOK(t, err)
					if anew.How != "anew" || df266Contents(anew.Root) != df266Contents(x.Root) || anew.Root.Records != x.Root.Records || anew.Root.KeyBytes != x.Root.KeyBytes || anew.Root.ValueBytes != x.Root.ValueBytes {
						t.Fatalf("seed %d step %d: %s by %s is not what it is anew", seed, i, x.Binding.Kind, x.How)
					}
					if c, err := s.TemporalVerify(t.Context(), x.Root.ID, 0); err != nil || !c.Verified {
						t.Fatal(c, err)
					}
				}
			}
			df266Edges(t, s, g, gen, index.Root.ID, m, rule, r, took)
		}
		if how["index differences"] == 0 || how["result differences"] == 0 || (seed == 5) != (how["result anew"] > 0) {
			t.Errorf("seed %d: %v", seed, how)
		}
		// Every generation of a result is still what it was.
		gens, err := s.RecordsGenerations(result.Root.ID)
		mustOK(t, err)
		for _, gen := range gens[:min(len(gens), 12)] {
			x, err := s.TemporalOpen(result.Root.ID, gen)
			mustOK(t, err)
			var then int64
			fmt.Sscan(x.Binding().At, &then)
			of := x.Binding().Generation
			x.Close()
			df266Result(t, s, result.Root.ID, gen, states[of], rule, then)
		}
	}
	if took["index by vertex"] < 50 || took["vertex"] < 50 || took["index"] < 50 || took["scan"] < 50 {
		t.Error(took)
	}
}

// df266Edges asks for edges at an instant, in a window and at a vertex, by every way.
func df266Edges(t *testing.T, s *Store, id string, gen uint64, index string, m *df266Model, rule df266Rule, r *rand.Rand, took map[string]int) {
	t.Helper()
	g, err := s.GraphOpen(id, gen)
	mustOK(t, err)
	defer g.Close()
	at := int64(r.IntN(60)) - 20
	until := at + 1 + int64(r.IntN(12))
	q := TemporalQuery{At: fmt.Sprint(at)}
	if r.IntN(2) == 0 {
		q = TemporalQuery{Since: fmt.Sprint(at), Until: fmt.Sprint(until)}
	} else {
		until = at + 1
	}
	want := map[uint64][]int64{} // edge: the instants of the window at which it is valid
	for i := at; i < until; i++ {
		for _, e := range m.at(rule, i) {
			want[e] = append(want[e], i)
		}
	}
	dirs := []string{"out", "in", "both"}
	for way := range 4 {
		q, ix := q, ""
		part := func(uint64) bool { return true }
		if way%3 == 0 {
			ix = index
		} else {
			q.TemporalRule = rule.json()
		}
		if way >= 2 {
			vs := slices.Sorted(maps.Keys(m.v))
			if len(vs) == 0 {
				return
			}
			v := vs[r.IntN(len(vs))]
			dir := dirs[r.IntN(3)]
			q.Vertex, q.Dir = GraphID(v), dir
			part = func(id uint64) bool {
				e := m.e[id]
				return e.from == v && (dir != "in" || e.typ == "u") || e.to == v && (dir != "out" || e.typ == "u")
			}
		}
		got := map[uint64][]int64{}
		last, order := "", true
		by, err := s.TemporalEdges(t.Context(), g, &q, ix, func(e *TemporalEdge, place string) error {
			if got[e.ID] != nil {
				t.Errorf("edge %d twice", e.ID)
			}
			order, last = order && place > last, place
			if x := m.e[e.ID]; x.from != e.From || x.to != e.To || g.TypeName(e.Type) != x.typ {
				t.Errorf("edge %d is %+v", e.ID, e)
			}
			got[e.ID] = []int64{}
			for _, p := range e.Valid {
				if p.to <= at || p.from >= until {
					t.Errorf("edge %d: %v is not in the window", e.ID, p)
				}
				for i := max(at, p.from); i < min(until, p.to); i++ {
					got[e.ID] = append(got[e.ID], i)
				}
			}
			return nil
		})
		mustOK(t, err)
		if way == 3 && by == "index" {
			by += " by vertex"
		}
		took[by]++
		some := maps.Clone(want)
		maps.DeleteFunc(some, func(id uint64, _ []int64) bool { return !part(id) })
		if !order || !maps.EqualFunc(got, some, slices.Equal) {
			t.Fatalf("by %s, %+v: ordered %v\n got %v\nwant %v", by, q, order, got, some)
		}
	}
}

// The node of an interval is on the way of each of its instants, and what the index gives for a window or between two instants is what each interval says, at the ends of time too.
func TestDF266Nodes(t *testing.T) {
	s := newTestStore(t)
	root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
	mustOK(t, err)
	r := rand.New(rand.NewPCG(1, 2))
	edge := []int64{math.MinInt64 + 1, math.MinInt64 + 2, -3, -2, -1, 0, 1, 2, 3, 1 << 40, 1<<40 + 1, math.MaxInt64 - 2, math.MaxInt64 - 1}
	pick := func() int64 {
		if r.IntN(2) == 0 {
			return edge[r.IntN(len(edge))]
		}
		return int64(r.Uint64() >> r.IntN(64) * uint64(1-2*r.IntN(2)))
	}
	b := &GraphBatch{Ops: []GraphOp{{Op: "insert", Vertex: &GraphElement{}}}}
	var ivs []df266Iv
	for len(ivs) < 600 {
		iv := df266Iv{pick(), pick()}
		if r.IntN(9) == 0 {
			iv[0] = math.MinInt64
		}
		if r.IntN(9) == 0 {
			iv[1] = math.MaxInt64
		}
		if iv[0] == math.MinInt64 && len(ivs) < 2 {
			iv[1] = math.MinInt64 + 1
		}
		if iv[0] == math.MaxInt64 {
			continue
		}
		ivs = append(ivs, iv)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "d", From: GraphID(0), To: GraphID(0), Properties: df266Props(iv, false)}})
		if iv[0] >= iv[1] {
			continue
		}
		n := tgrNode(tgrSpan{iv[0], iv[1]})
		for _, at := range []int64{iv[0], iv[1] - 1, iv[0] + int64(uint64(iv[1]-1-iv[0])/3), pick()} {
			if !iv.at(at) {
				continue
			}
			if k := tgrU(at); k != n {
				on := false
				for l := range 64 {
					on = on || tgrOn(k, l) == n
				}
				if !on {
					t.Fatalf("%v: node %x is not on the way to %d", iv, n, at)
				}
			}
		}
	}
	_, err = s.GraphCommit(root.ID, b)
	mustOK(t, err)
	made, err := s.TemporalCreate(t.Context(), root.ID, 0, TemporalDef{Kind: "index"}, "")
	mustOK(t, err)
	ix, err := s.TemporalOpen(made.Root.ID, 0)
	mustOK(t, err)
	defer ix.Close()
	for range 800 {
		a, b := pick(), pick()
		if r.IntN(20) == 0 {
			a = math.MinInt64
		}
		if a, b = min(a, b), max(a, b); b == math.MaxInt64 {
			continue
		}
		in, on := map[uint64]int{}, map[uint64]int{}
		mustOK(t, ix.overlapping(tgrStart, tgrEnd, a, b, func(l gphLink, s tgrSpan) error {
			if ivs[l.id] != (df266Iv{s.from, s.to}) {
				t.Errorf("edge %d: %v", l.id, s)
			}
			in[l.id]++
			return nil
		}))
		if a < b {
			mustOK(t, ix.toggles(a, b, func(l gphLink, is bool) error { on[l.id] += 2*b2i(is) - 1; return nil }))
		}
		for i, iv := range ivs {
			if want := b2i(iv[0] < iv[1] && iv[0] <= b && iv[1] > a); in[uint64(i)] != want {
				t.Fatalf("[%d, %d]: edge %v is given %d times", a, b, iv, in[uint64(i)])
			}
			if want := b2i(iv.at(b)) - b2i(iv.at(a)); on[uint64(i)] != want {
				t.Fatalf("%d to %d: edge %v is %d and not %d", a, b, iv, on[uint64(i)], want)
			}
		}
	}
}

// Shapes that chance rarely makes: a hub beside small vertices, a long ring that is cut once and then again, and a vertex that comes back, whose edges then are valid in pieces.
func TestDF266Shapes(t *testing.T) {
	s := newTestStore(t)
	root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
	mustOK(t, err)
	m := &df266Model{map[uint64]df266Iv{}, map[uint64]df266E{}}
	always := df266Iv{math.MinInt64, math.MaxInt64}
	b := &GraphBatch{}
	flush := func() {
		t.Helper()
		_, err := s.GraphCommit(root.ID, b)
		mustOK(t, err)
		b = &GraphBatch{}
	}
	next := uint64(0)
	edge := func(typ string, from, to uint64, iv df266Iv) (id uint64) {
		id = next
		next++
		m.e[id] = df266E{typ, from, to, iv}
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: typ, From: GraphID(from), To: GraphID(to), Properties: df266Props(iv, false)}})
		return id
	}
	const ring, hub = 120, 400
	for v := range uint64(hub + 1) {
		m.v[v] = always
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{}})
	}
	var cut []uint64
	for v := range uint64(ring) {
		cut = append(cut, edge("d", v, (v+1)%ring, df266Iv{0, 100}))
	}
	for v := uint64(ring); v < hub; v++ {
		edge("u", hub, v, df266Iv{0, 100})
		if v%2 == 1 {
			edge("d", v, v-1, df266Iv{0, 100})
		}
	}
	flush()
	rule := df266Rule{clip: true, periods: true}
	ix, err := s.TemporalCreate(t.Context(), root.ID, 0, TemporalDef{Kind: "index", TemporalRule: rule.json(), Vertices: true}, "")
	mustOK(t, err)
	res, err := s.TemporalCreate(t.Context(), root.ID, 0, TemporalDef{Kind: "result", TemporalRule: rule.json()}, "10")
	mustOK(t, err)
	check := func() {
		t.Helper()
		flush()
		for _, x := range []*TemporalMade{ix, res} {
			did, err := s.TemporalRefresh(t.Context(), x.Root.ID, TemporalRefreshOptions{})
			mustOK(t, err)
			if did.How != "differences" {
				t.Errorf("%+v", did)
			}
			_, err = s.TemporalVerify(t.Context(), x.Root.ID, 0)
			mustOK(t, err)
		}
		df266Result(t, s, res.Root.ID, 0, m, rule, 10)
	}
	drop := func(id uint64) {
		delete(m.e, id)
		b.Ops = append(b.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &id}})
	}
	drop(cut[70])
	check() // still one
	drop(cut[20])
	check() // two; the part without the least vertex has another name
	for v := uint64(ring); v < ring+6; v++ {
		edge("d", ring+6, v, df266Iv{5, 20}) // small ones with several neighbours in common with the hub
	}
	check()
	for v := uint64(ring + 20); v < ring+25; v++ {
		edge("d", 50, v, df266Iv{5, 20})
	}
	check()
	edge("u", 50, hub, df266Iv{5, 20}) // five triangles at once, looked for from the small one
	check()
	edge("d", 30, 100, df266Iv{5, 20})
	edge("d", hub, 3, df266Iv{5, 20})
	check()
	// Vertex 300 is there from 0 to 30, in two periods that meet, and again from 40 on.
	for _, iv := range []df266Iv{{0, 9}, {9, 30}, {40, math.MaxInt64}} {
		edge("is", 300, 300, iv)
	}
	check()
	g := must2(s.GraphOpen(root.ID, 0))
	defer g.Close()
	for _, q := range []TemporalQuery{{Since: "5", Until: "60"}, {Since: "5", Until: "60", Vertex: GraphID(hub), Dir: "both"}} {
		n := 0
		way, err := s.TemporalEdges(t.Context(), g, &q, ix.Root.ID, func(e *TemporalEdge, _ string) error {
			if e.From == hub && e.To == 300 || e.To == hub && e.From == 300 {
				if n++; !slices.Equal(e.Valid, []tgrSpan{{0, 30}, {40, 100}}) {
					t.Errorf("%v", e.Valid)
				}
			}
			return nil
		})
		if err != nil || n != 1 || way != "index" {
			t.Errorf("%s: %d times, %v", way, n, err)
		}
	}
	if _, err := s.TemporalFor(res.Root.ID, g.Root(), "11"); !errors.Is(err, errTemporalStale) {
		t.Error(err)
	}
}

// ---- events ------------------------------------------------------------------------------

func df266Events(t *testing.T, lines ...string) (out []TemporalEvent) {
	t.Helper()
	for _, l := range lines {
		var e TemporalEvent
		mustOK(t, exactJSON([]byte(l), &e))
		out = append(out, e)
	}
	return out
}

// df266Said is what the events come to, by key: the event of the greatest revision, as JSON without the ID.
func df266Said(t *testing.T, s *Store, id string) []string {
	t.Helper()
	lines, _ := df260Text(t, s, id, 0)
	names := map[string]string{}
	var out []string
	for _, l := range lines {
		var x struct {
			Vertex, Edge map[string]any
		}
		if json.Unmarshal([]byte(l), &x) != nil {
			continue
		}
		if x.Vertex != nil {
			names[fmt.Sprint(x.Vertex["id"])] = fmt.Sprint(x.Vertex["key"])
			delete(x.Vertex, "id")
		}
		if x.Edge != nil {
			delete(x.Edge, "id")
			for _, k := range []string{"from", "to"} {
				x.Edge[k] = names[fmt.Sprint(x.Edge[k])]
			}
		}
		if x.Vertex != nil || x.Edge != nil {
			out = append(out, string(must2(json.Marshal([]any{x.Vertex, x.Edge}))))
		}
	}
	slices.Sort(out)
	return out
}

// Any order of the same events, cut in any batches, with repetitions, gives the same elements: those of the greatest revisions.
func TestDF266Events(t *testing.T) {
	rules := &TemporalRules{Make: true}
	for seed := range uint64(5) {
		r := rand.New(rand.NewPCG(seed, 5))
		last := map[string]string{} // key: what the last revision comes to
		named := map[string]bool{}
		var events []string
		for i := range 30 {
			for rev := range 1 + r.IntN(4) {
				iv := df266Iv{int64(r.IntN(50)), int64(51 + r.IntN(50))}
				valid := string(must2(json.Marshal([]any{df266Bound(iv[0]), df266Bound(iv[1])})))
				gone := r.IntN(5) == 0
				if i < 8 {
					key := fmt.Sprintf("v%d", i)
					if gone {
						events = append(events, fmt.Sprintf(`{"vertex":{"key":%q},"rev":%d,"retract":true}`, key, rev))
						last[key] = fmt.Sprintf(`[{"key":%q,"properties":{"rev":%d,"valid_from":0,"valid_to":0}},null]`, key, rev)
					} else {
						events = append(events, fmt.Sprintf(`{"vertex":{"key":%q,"labels":["A"],"properties":{"n":"x%d"}},"rev":%d,"valid":%s}`, key, rev, rev, valid))
						last[key] = fmt.Sprintf(`[{"key":%q,"labels":["A"],"properties":{"n":"x%d","rev":%d,"valid_from":%d,"valid_to":%d}},null]`, key, rev, rev, iv[0], iv[1])
					}
					continue
				}
				key, typ := fmt.Sprintf("e%d", i), []string{"d", "u"}[r.IntN(2)]
				a, b := fmt.Sprintf("v%d", r.IntN(12)), fmt.Sprintf("v%d", r.IntN(12))
				named[a], named[b] = true, true
				if gone {
					events = append(events, fmt.Sprintf(`{"edge":{"key":%q,"type":%q,"from":%q,"to":%q},"rev":%d,"retract":true}`, key, typ, a, b, rev))
					last[key] = fmt.Sprintf(`[null,{"from":%q,"key":%q,"properties":{"rev":%d,"valid_from":0,"valid_to":0},"to":%q,"type":%q}]`, a, key, rev, b, typ)
				} else {
					events = append(events, fmt.Sprintf(`{"edge":{"key":%q,"type":%q,"from":%q,"to":%q,"properties":{"w":"%d"}},"rev":%d,"valid":%s}`, key, typ, a, b, rev, rev, valid))
					last[key] = fmt.Sprintf(`[null,{"from":%q,"key":%q,"properties":{"rev":%d,"valid_from":%d,"valid_to":%d,"w":"%d"},"to":%q,"type":%q}]`, a, key, rev, iv[0], iv[1], rev, b, typ)
				}
			}
		}
		for v := range named {
			if last[v] == "" {
				last[v] = fmt.Sprintf(`[{"key":%q},null]`, v)
			}
		}
		want := slices.Sorted(maps.Values(last))
		for try := range 3 {
			s := newTestStore(t)
			root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
			mustOK(t, err)
			l := slices.Clone(events)
			said := 0
			if try > 0 {
				for range 20 {
					l = append(l, events[r.IntN(len(events))])
				}
				r.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
			}
			for len(l) > 0 {
				n := min(len(l), 1+r.IntN(40))
				res, err := s.TemporalApply(t.Context(), root.ID, rules, df266Events(t, l[:n]...), 0, "")
				mustOK(t, err)
				if res.New+res.Changed+res.Late+res.Repeated != n || res.Committed != (res.New+res.Changed > 0) {
					t.Fatalf("%d events: %+v", n, res)
				}
				said += res.Late + res.Repeated
				l = l[n:]
			}
			got := df266Said(t, s, root.ID)
			// Ends that only an event of a lesser revision named may have been made, or not, by the order.
			got = slices.DeleteFunc(got, func(x string) bool {
				return !slices.Contains(want, x) && strings.Contains(x, `{"key":"v`) && !strings.Contains(x, "rev")
			})
			some := slices.DeleteFunc(slices.Clone(want), func(x string) bool {
				return !slices.Contains(got, x) && strings.Contains(x, `{"key":"v`) && !strings.Contains(x, "rev")
			})
			if !slices.Equal(got, some) || said == 0 && try > 0 {
				t.Fatalf("seed %d try %d\n got %s\nwant %s", seed, try, strings.Join(got, "\n"), strings.Join(some, "\n"))
			}
			again, err := s.TemporalApply(t.Context(), root.ID, rules, df266Events(t, events...), 0, "")
			if err != nil || again.Committed || again.Root.Gen != must2(s.RecordsRootAt(root.ID, 0)).Gen {
				t.Fatalf("the same again: %+v %v", again, err)
			}
		}
	}
}

// What events may not say, and what rules refuse, before anything has a name.
func TestDF266Rules(t *testing.T) {
	s := newTestStore(t)
	root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
	mustOK(t, err)
	id := root.ID
	do := func(rules TemporalRules, lines ...string) (*TemporalApplied, error) {
		return s.TemporalApply(t.Context(), id, &rules, df266Events(t, lines...), 0, "")
	}
	ok := func(rules TemporalRules, lines ...string) *TemporalApplied {
		t.Helper()
		r, err := do(rules, lines...)
		mustOK(t, err)
		return r
	}
	no := func(rules TemporalRules, why string, lines ...string) {
		t.Helper()
		gen := must2(s.RecordsRootAt(id, 0)).Gen
		if _, err := do(rules, lines...); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%v: %v, not %q", lines, err, why)
		}
		if now := must2(s.RecordsRootAt(id, 0)).Gen; now != gen {
			t.Errorf("%v: a generation was made", lines)
		}
	}
	var all TemporalRules
	ok(all, `{"vertex":{"key":"a"},"rev":1,"valid":[0,100]}`, `{"vertex":{"key":"b"},"rev":1,"valid":[10,null]}`)
	no(all, "is not there", `{"edge":{"key":"e","type":"d","from":"a","to":"zz"},"rev":1,"valid":[1,2]}`)
	no(all, "its type and ends", `{"edge":{"key":"e"},"rev":1,"retract":true}`)
	for _, l := range []string{`{"edge":{"key":"e","type":"d","from":"a","to":"b"},"rev":1}`, `{"edge":{"key":"e","type":"d","from":"a","to":"b"},"valid":[1,2]}`, `{"vertex":{"key":"a"},"rev":9,"valid":[2,2]}`, `{"vertex":{"key":"a"},"rev":9,"valid":[3,2]}`,
		`{"vertex":{"key":"a"},"rev":9,"valid":[1,2],"retract":true}`, `{"vertex":{"key":"a","properties":{"rev":1}},"rev":9,"valid":[1,2]}`, `{"vertex":{"key":"a","properties":{"valid_to":1}},"rev":9,"valid":[1,2]}`,
		`{"vertex":{"id":0},"rev":9,"valid":[1,2]}`, `{"rev":9,"valid":[1,2]}`, `{"vertex":{"key":"a"},"edge":{"key":"e"},"rev":9,"valid":[1,2]}`, `{"vertex":{"key":"a"},"rev":9,"valid":["1",2]}`, `{"vertex":{"key":"a"},"rev":9,"valid":[1]}`, `{"vertex":{"key":"a"},"rev":9,"valid":[1,2,3]}`, `{"vertex":{"key":"a"},"rev":9,"valid":null}`, `{"vertex":{"key":"a"},"rev":9,"valid":[1,9223372036854775807]}`} {
		no(all, "graph: ", l)
	}
	no(all, "by the same revision", `{"vertex":{"key":"a"},"rev":1,"valid":[0,101]}`)
	no(all, "by the same revision", `{"vertex":{"key":"a","labels":["A"]},"rev":1,"valid":[0,100]}`)
	no(all, "by the same revision", `{"vertex":{"key":"c"},"rev":1,"valid":[0,101]}`, `{"vertex":{"key":"c"},"rev":1,"valid":[0,100]}`)
	r := ok(all, `{"vertex":{"key":"a"},"rev":1,"valid":[0,100]}`, `{"vertex":{"key":"a"},"rev":0,"valid":[7,8]}`)
	if r.Repeated != 1 || r.Late != 1 || r.Committed {
		t.Errorf("%+v", r)
	}
	within, disjoint := TemporalRules{Within: true}, TemporalRules{Disjoint: true}
	no(within, "while vertex 0", `{"edge":{"key":"e","type":"d","from":"a","to":"b"},"rev":1,"valid":[10,101]}`)
	no(within, "while vertex 1", `{"edge":{"key":"e","type":"d","from":"a","to":"b"},"rev":1,"valid":[9,100]}`)
	ok(within, `{"edge":{"key":"e","type":"d","from":"a","to":"b"},"rev":1,"valid":[10,100]}`)
	no(within, "while vertex 1", `{"vertex":{"key":"b"},"rev":2,"valid":[11,null]}`) // by what changes at an end
	ok(within, `{"vertex":{"key":"b"},"rev":2,"valid":[11,null]}`, `{"edge":{"key":"e","type":"d","from":"a","to":"b"},"rev":2,"valid":[20,30]}`)
	no(disjoint, "at the same time", `{"edge":{"key":"f","type":"d","from":"a","to":"b"},"rev":1,"valid":[29,40]}`)
	no(disjoint, "at the same time", `{"edge":{"key":"f","type":"d","from":"b","to":"b"},"rev":1,"valid":[1,5]}`, `{"edge":{"key":"g","type":"d","from":"b","to":"b"},"rev":1,"valid":[4,9]}`)
	ok(disjoint, `{"edge":{"key":"f","type":"d","from":"a","to":"b"},"rev":1,"valid":[30,40]}`, `{"edge":{"key":"g","type":"d","from":"b","to":"a"},"rev":1,"valid":[20,40]}`, `{"edge":{"key":"h","type":"u","from":"a","to":"b"},"rev":1,"valid":[20,40]}`)
	no(disjoint, "at the same time", `{"edge":{"key":"i","type":"u","from":"b","to":"a"},"rev":1,"valid":[39,40]}`)
	// An edge that gets other ends is another edge under its key; a retraction needs no ends where they are known, and something said later counts again.
	was := must2(s.GraphOpen(id, 0))
	e1, _, _ := was.EdgeByKey("g")
	was.Close()
	if r := ok(all, `{"edge":{"key":"g","type":"u","from":"b","to":"a"},"rev":2,"valid":[20,40]}`, `{"edge":{"key":"f"},"rev":2,"retract":true}`); r.Moved != 1 || r.Retracted != 1 || r.Changed != 2 {
		t.Errorf("%+v", r)
	}
	now := must2(s.GraphOpen(id, 0))
	if e2, ok, _ := now.EdgeByKey("g"); !ok || e1 == e2 {
		t.Error(e1, e2)
	}
	now.Close()
	if c, err := s.TemporalCheck(t.Context(), id, 0, &within); err != nil || c.Edges != 4 || c.Never != 1 || c.Broken != 0 {
		t.Errorf("%+v %v", c, err)
	}
	if c, err := s.TemporalCheck(t.Context(), id, 0, &disjoint); err != nil || c.Broken != 2 || c.Some[0].Key == "" {
		t.Errorf("%+v %v", c, err)
	}
	ok(all, `{"edge":{"key":"f","type":"d","from":"a","to":"b"},"rev":3,"valid":[1,2]}`)
	if _, err := s.TemporalApply(t.Context(), id, &all, df266Events(t, `{"edge":{"key":"f"},"rev":4,"retract":true}`), 1, ""); !errors.Is(err, errRecordsConflict) {
		t.Error(err)
	}
	// Instants as text have a zone.
	text := strings.ReplaceAll(strings.ReplaceAll(df266SchemaText, `"valid_from","type":"int64"`, `"valid_from","type":"timestamp"`), `"valid_to","type":"int64"`, `"valid_to","type":"timestamp"`)
	root, err = s.GraphCreate(df260Schema(t, text), "")
	mustOK(t, err)
	id = root.ID
	no(all, "zone", `{"vertex":{"key":"a"},"rev":1,"valid":["2024-01-01T00:00:00",null]}`)
	no(all, "instant", `{"vertex":{"key":"a"},"rev":1,"valid":[5,null]}`)
	no(all, "instant", `{"vertex":{"key":"a"},"rev":1,"valid":["2024-01-01T00:00:00.0000001Z",null]}`)
	ok(all, `{"vertex":{"key":"a"},"rev":1,"valid":["2024-01-01T00:00:00+02:00","2024-01-01T00:00:00Z"]}`)
	h, err := s.TemporalHistory(t.Context(), id, gphVertices, GraphKey("a"), &TemporalRule{})
	if err != nil || len(h) != 1 || string(h[0].Valid) != `[["2023-12-31T22:00:00Z","2024-01-01T00:00:00Z"]]` {
		t.Errorf("%+v %v", h, err)
	}
}

// ---- life ------------------------------------------------------------------------------

func df266Graph(t *testing.T, s *Store, n, edges int, seed uint64) string {
	t.Helper()
	root, err := s.GraphCreate(df260Schema(t, df266SchemaText), "")
	mustOK(t, err)
	r := rand.New(rand.NewPCG(seed, 9))
	b := &GraphBatch{}
	for i := range n {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{Key: fmt.Sprintf("v%d", i)}})
	}
	for i := range edges {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Key: fmt.Sprintf("e%d", i), Type: "d", From: GraphID(r.Uint64N(uint64(n))), To: GraphID(r.Uint64N(uint64(n))), Properties: df266Props(df266Interval(r), false)}})
	}
	_, err = s.GraphCommit(root.ID, b)
	mustOK(t, err)
	return root.ID
}

// A refresh that is cut off leaves the generation before, in the store that goes on and in what a crash would have left on disk; the next one goes on from there. Nobody can write into a derived collection otherwise.
func TestDF266Interrupted(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(filepath.Join(dir, "s"))
	mustOK(t, err)
	defer func() { s.Close() }()
	id := df266Graph(t, s, 40, 200, 1)
	rule := TemporalRule{}
	ix, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "index", TemporalRule: rule}, "")
	mustOK(t, err)
	res, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result", TemporalRule: rule}, "5")
	mustOK(t, err)
	_, err = s.GraphCommit(id, &GraphBatch{Ops: []GraphOp{{Op: "delete", Edge: &GraphElement{Key: "e7"}}, {Op: "insert", Edge: &GraphElement{Type: "u", From: GraphID(0), To: GraphID(3)}}}})
	mustOK(t, err)
	defer func() { testHook = nil }()
	for i, x := range []*TemporalMade{ix, res, res} {
		ctx, stop := context.WithCancel(t.Context())
		crash := filepath.Join(dir, fmt.Sprint("crash", i))
		testHook = func(p string) {
			if p == hookTemporal {
				mustOK(t, os.CopyFS(crash, os.DirFS(s.root)))
				stop()
			}
		}
		if _, err := s.TemporalRefresh(ctx, x.Root.ID, TemporalRefreshOptions{Anew: i == 2}); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		testHook = nil
		left, err := OpenStore(crash)
		mustOK(t, err)
		for _, s := range []*Store{s, left} {
			head := must2(s.RecordsRootAt(x.Root.ID, 0))
			if head.Gen != 1 || head.Commitment() != x.Root.Commitment() {
				t.Fatalf("%+v", head)
			}
			_, err := s.TemporalVerify(t.Context(), x.Root.ID, 0)
			mustOK(t, err)
			if s == left || i != 1 { // the store itself goes on once for each
				m, err := s.TemporalRefresh(t.Context(), x.Root.ID, TemporalRefreshOptions{})
				mustOK(t, err)
				if m.How != "differences" || m.Root.Gen != 2 {
					t.Errorf("%+v", m)
				}
				_, err = s.TemporalVerify(t.Context(), x.Root.ID, 0)
				mustOK(t, err)
				_, err = s.TemporalVerify(t.Context(), x.Root.ID, 1)
				mustOK(t, err)
			}
		}
		mustOK(t, left.Close())
		if i == 0 {
			mustOK(t, s.Close())
			s, err = OpenStore(filepath.Join(dir, "s"))
			mustOK(t, err)
		}
	}
	put := &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("b")}}}
	if _, err := s.RecordsCommit(res.Root.ID, put); !errors.Is(err, errIndexRecords) {
		t.Error(err)
	}
	if _, err := s.RecordsCommit(res.Root.ID, &RecordBatch{Note: res.Root.Note, Ops: put.Ops}); err == nil {
		t.Error("a batch took the note of a result")
	}
	put.index, put.Note = true, must2(s.RecordsRootAt(ix.Root.ID, 0)).Note // as a build that knows no such collections might
	_, err = s.RecordsCommit(ix.Root.ID, put)
	mustOK(t, err)
	for _, err := range []error{df260Err(s.TemporalOpen(ix.Root.ID, 0)), df260Err(s.TemporalRefresh(t.Context(), ix.Root.ID, TemporalRefreshOptions{})), df260Err(s.TemporalFor(ix.Root.ID, must2(s.RecordsRootAt(id, 0)), ""))} {
		if !errors.Is(err, errTemporalRow) {
			t.Error(err)
		}
	}
}

// Readers of old generations see what they were, while events come and results follow.
func TestDF266Concurrent(t *testing.T) {
	s := newTestStore(t)
	id := df266Graph(t, s, 40, 200, 4)
	ix, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "index", Vertices: true}, "")
	mustOK(t, err)
	res, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result"}, "5")
	mustOK(t, err)
	var wg sync.WaitGroup
	done := make(chan struct{})
	for i := range 3 {
		wg.Go(func() {
			for n := 0; ; n++ {
				select {
				case <-done:
					if n > 0 {
						return
					}
				default:
				}
				x := []*TemporalMade{ix, res}[(n+i)%2]
				head, err := s.RecordsRootAt(x.Root.ID, 0)
				if err == nil {
					_, err = s.TemporalVerify(t.Context(), x.Root.ID, 1+uint64(n)%head.Gen)
				}
				if err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	for i := range 25 {
		_, err := s.TemporalApply(t.Context(), id, &TemporalRules{}, df266Events(t, fmt.Sprintf(`{"edge":{"key":"n%d","type":"d","from":"v%d","to":"v%d"},"rev":%d,"valid":[%d,null]}`, i%9, i%7, i%11, i, i%8)), 0, "")
		mustOK(t, err)
		_, err = s.TemporalRefresh(t.Context(), ix.Root.ID, TemporalRefreshOptions{})
		mustOK(t, err)
		_, err = s.TemporalRefresh(t.Context(), res.Root.ID, TemporalRefreshOptions{At: fmt.Sprint(i % 10), Index: ix.Root.ID})
		mustOK(t, err)
	}
	close(done)
	wg.Wait()
}

// When going on is not possible or not worth it, all is made anew, and the answer says why; names may change; derived collections go with the rest of the store.
func TestDF266Life(t *testing.T) {
	s := newTestStore(t)
	id := df266Graph(t, s, 60, 400, 2)
	ix, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "index"}, "")
	mustOK(t, err)
	res, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result"}, "5")
	mustOK(t, err)
	few, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result", Measures: []string{"degrees"}}, "5")
	mustOK(t, err)
	if few.Sums.Triangles+few.Sums.Components != 0 || few.Sums.Edges != res.Sums.Edges || few.Sums.Wedges != res.Sums.Wedges || res.Sums.Triangles == 0 {
		t.Errorf("%+v %+v", few.Sums, res.Sums)
	}
	batch := func(text string) uint64 {
		b := &GraphBatch{}
		mustOK(t, json.Unmarshal([]byte(text), b))
		r, err := s.GraphCommit(id, b)
		mustOK(t, err)
		return r.Root.Gen
	}
	refresh := func(x *TemporalMade, o TemporalRefreshOptions, how, why string) *TemporalMade {
		t.Helper()
		m, err := s.TemporalRefresh(t.Context(), x.Root.ID, o)
		mustOK(t, err)
		if m.How != how || !strings.Contains(m.Why, why) {
			t.Errorf("%s %q, not %s %q", m.How, m.Why, how, why)
		}
		_, err = s.TemporalVerify(t.Context(), x.Root.ID, 0)
		mustOK(t, err)
		return m
	}
	all := []*TemporalMade{ix, res, few}
	stale := batch(`{"ops":[{"op":"delete","edge":{"key":"e3"}}]}`)
	g := must2(s.GraphOpen(id, stale))
	if _, err := s.TemporalEdges(t.Context(), g, &TemporalQuery{At: "3"}, ix.Root.ID, nil); !errors.Is(err, errTemporalStale) {
		t.Error(err)
	}
	g.Close()
	if _, err := s.TemporalRefresh(t.Context(), res.Root.ID, TemporalRefreshOptions{At: "9", Index: ix.Root.ID}); !errors.Is(err, errTemporalStale) {
		t.Error(err)
	}
	for _, x := range all {
		refresh(x, TemporalRefreshOptions{}, "differences", "")
		refresh(x, TemporalRefreshOptions{}, "same", "")
		refresh(x, TemporalRefreshOptions{Anew: true}, "anew", "asked")
	}
	batch(`{"ops":[{"op":"insert","vertex":{"key":"more"}}]}`) // an element that counts for nothing
	for _, x := range all {
		if m := refresh(x, TemporalRefreshOptions{}, "differences", ""); m.Changed != 0 {
			t.Errorf("%+v", m)
		}
	}
	batch(`{"evolve":{"edge_properties":[{"op":"rename","name":"valid_to","to":"ended"}]},"ops":[{"op":"update","edge":{"key":"e5","properties":{"ended":7}}}]}`)
	for _, x := range all {
		refresh(x, TemporalRefreshOptions{}, "anew", "changed")
	}
	batch(`{"ops":[{"op":"delete","edge":{"key":"e9"}}]}`)
	_, err = s.RecordsRetain(id, 1)
	mustOK(t, err)
	if _, err := s.TemporalVerify(t.Context(), res.Root.ID, 0); !errors.Is(err, errNoSuchRecords) {
		t.Error(err)
	}
	for _, x := range all {
		refresh(x, TemporalRefreshOptions{}, "anew", "gone")
	}
	l, err := s.TemporalDerived(id)
	if err != nil || len(l) != 3 || !l[0].Current || l[2].Binding.Graph != id {
		t.Errorf("%+v %v", l, err)
	}
	// A fork of the graph has the same contents, so what was made of the one answers for the other, as does a fork of a result; an export brings a result to another store.
	fork, err := s.RecordsFork(id, 0, "")
	mustOK(t, err)
	g = must2(s.GraphOpen(fork.ID, 0))
	n := 0
	way, err := s.TemporalEdges(t.Context(), g, &TemporalQuery{At: "3", Bare: true}, ix.Root.ID, func(*TemporalEdge, string) error { n++; return nil })
	if err != nil || way != "index" || n == 0 {
		t.Error(way, n, err)
	}
	g.Close()
	copied, err := s.RecordsFork(res.Root.ID, 0, "")
	mustOK(t, err)
	_, err = s.TemporalVerify(t.Context(), copied.ID, 0)
	mustOK(t, err)
	to := newTestStore(t)
	for _, x := range []string{id, res.Root.ID} {
		var b bytes.Buffer
		_, err = s.RecordsExport(&b, x, 0, 0)
		mustOK(t, err)
		_, err = to.RecordsImport(&b, false)
		mustOK(t, err)
	}
	_, err = to.TemporalVerify(t.Context(), res.Root.ID, 0)
	mustOK(t, err)
	for _, bad := range []TemporalDef{{Kind: "x"}, {Kind: "index", Measures: []string{"degrees"}}, {Kind: "result", Measures: []string{"x"}}, {Kind: "index", TemporalRule: TemporalRule{From: "w"}}, {Kind: "index", TemporalRule: TemporalRule{Ends: "x"}},
		{Kind: "index", TemporalRule: TemporalRule{Types: []string{"no"}}}, {Kind: "index", TemporalRule: TemporalRule{Periods: "is", Types: []string{"is"}}}, {Kind: "index", TemporalRule: TemporalRule{To: "nowhere"}}, {Kind: "result", Vertices: true}} {
		if _, err := s.TemporalCreate(t.Context(), id, 0, bad, ""); !errors.Is(err, errGraph) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if _, err := s.TemporalOpen(id, 0); !errors.Is(err, errNoTemporal) {
		t.Error(err)
	}
}

// A series says at each instant what a result made there says, by an index or not; differences between generations of a result are exact; a history has both times.
func TestDF266Series(t *testing.T) {
	defer func(a float64, b int) { tgrShare, tgrLeast = a, b }(tgrShare, tgrLeast)
	s := newTestStore(t)
	id := df266Graph(t, s, 50, 300, 3)
	ix, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "index"}, "")
	mustOK(t, err)
	res, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result"}, "0")
	mustOK(t, err)
	how := map[string]int{}
	for i, index := range []string{"", ix.Root.ID, ix.Root.ID} {
		if i == 2 {
			tgrShare, tgrLeast = .2, 1
		}
		at := int64(-12)
		mustOK(t, s.TemporalSeries(t.Context(), res.Root.ID, 0, "-12", "40", "3", index, func(x *TemporalStep) error {
			m, err := s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result"}, x.At)
			mustOK(t, err)
			if *m.Sums != x.Sums || x.At != fmt.Sprint(at) {
				t.Errorf("%+v, and made there %+v", x, m.Sums)
			}
			at += 3
			how[x.How]++
			return nil
		}))
		if at != 42 {
			t.Error(at)
		}
	}
	if how["anew"] == 0 || how["differences"] == 0 {
		t.Error(how)
	}
	for _, bad := range [][3]string{{"0", "1", "0"}, {"0", "1", "-1"}, {"0", "x", "1"}, {"0", "1000000", "1"}} {
		if err := s.TemporalSeries(t.Context(), res.Root.ID, 0, bad[0], bad[1], bad[2], "", func(*TemporalStep) error { return nil }); !errors.Is(err, errGraph) {
			t.Error(bad, err)
		}
	}
	tgrShare, tgrLeast = 1, 1000
	_, err = s.TemporalRefresh(t.Context(), res.Root.ID, TemporalRefreshOptions{At: "12"})
	mustOK(t, err)
	a, b := must2(s.TemporalOpen(res.Root.ID, 1)), must2(s.TemporalOpen(res.Root.ID, 2))
	defer a.Close()
	defer b.Close()
	read := func(x *TemporalReader) map[uint64]TemporalVertex {
		m := map[uint64]TemporalVertex{}
		mustOK(t, x.Vertices(nil, func(v *TemporalVertex) error { m[v.ID] = *v; return nil }))
		return m
	}
	was, is := read(a), read(b)
	n := 0
	mustOK(t, TemporalDiff(a, b, nil, func(c *TemporalChange) error {
		v := *c
		if v.From == nil {
			v.From = &TemporalVertex{}
		}
		if v.To == nil {
			v.To = &TemporalVertex{}
		}
		k := max(v.From.ID, v.To.ID)
		if was[k] != *v.From || is[k] != *v.To || *v.From == *v.To {
			t.Errorf("vertex %d: %+v to %+v", k, v.From, v.To)
		}
		delete(was, k)
		delete(is, k)
		n++
		return nil
	}))
	if n == 0 || len(was) == 0 || !maps.Equal(was, is) {
		t.Errorf("%d changes, and the rest differs", n)
	}
	// Two times: what was known then of when it was.
	e := GraphKey("e1")
	for _, to := range []int64{50, 60} {
		time.Sleep(2 * time.Millisecond)
		_, err = s.GraphCommit(id, &GraphBatch{Ops: []GraphOp{{Op: "update", Edge: &GraphElement{Key: "e1", Properties: df266Props(df266Iv{45, to}, false)}}}})
		mustOK(t, err)
		_, err = s.GraphCommit(id, &GraphBatch{Ops: []GraphOp{{Op: "insert", Vertex: &GraphElement{}}}}) // nothing of it
		mustOK(t, err)
	}
	h, err := s.TemporalHistory(t.Context(), id, gphEdges, e, &TemporalRule{})
	mustOK(t, err)
	if len(h) != 3 || h[0].Generation != 2 || string(h[1].Valid) != "[[45,50]]" || string(h[2].Valid) != "[[45,60]]" {
		t.Errorf("%s", must2(json.Marshal(h)))
	}
	for i, want := range []bool{false, false, true} {
		gen, err := s.GraphKnown(id, h[i].Created)
		mustOK(t, err)
		g := must2(s.GraphOpen(id, gen))
		on := false
		_, err = s.TemporalEdges(t.Context(), g, &TemporalQuery{At: "55"}, "", func(x *TemporalEdge, _ string) error { on = on || x.Key == "e1"; return nil })
		mustOK(t, err)
		if i > 0 && on != want || gen != h[i].Generation {
			t.Errorf("known at %v: generation %d, valid %v", h[i].Created, gen, on)
		}
		g.Close()
	}
	if _, err := s.GraphKnown(id, h[0].Created.Add(-time.Hour)); !errors.Is(err, errNoSuchRecords) {
		t.Error(err)
	}
}

// ---- outside ------------------------------------------------------------------------------

func TestDF266Server(t *testing.T) {
	s := newTestStore(t)
	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	call := func(c syncClientConfig, method, op string, q url.Values, body string, want int) []byte {
		t.Helper()
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s %v: %d %s", method, op, q, resp.StatusCode, data)
		}
		return data
	}
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(a, "POST", "graph/create", nil, df266SchemaText, 200), &root))
	with := func(id string, more ...string) url.Values {
		q := url.Values{"id": {id}}
		for i := 0; i < len(more); i += 2 {
			q.Set(more[i], more[i+1])
		}
		return q
	}
	g := func(more ...string) url.Values { return with(root.ID, more...) }
	const tm = "graph/temporal/"
	var ix, res TemporalMade
	mustOK(t, json.Unmarshal(call(a, "POST", tm+"create", g(), `{"kind":"index"}`, 200), &ix))
	mustOK(t, json.Unmarshal(call(a, "POST", tm+"create", g("at", "5"), `{"kind":"result"}`, 200), &res))
	events := `"events":[{"edge":{"key":"x","type":"d","from":"a","to":"b","properties":{"w":"1"}},"rev":1,"valid":[0,10]},{"edge":{"key":"y","type":"u","from":"b","to":"c"},"rev":1,"valid":[5,null]},{"edge":{"key":"z","type":"d","from":"c","to":"a"},"rev":1,"valid":[null,7]}]`
	call(a, "POST", tm+"apply", g(), `{"rules":{},`+events+`}`, 412)
	apply := `{"rules":{"make":true},` + events + `,"refresh":["` + ix.Root.ID + `","` + res.Root.ID + `"]}`
	has := func(got []byte, want string) {
		t.Helper()
		if !bytes.Contains(got, []byte(want)) {
			t.Fatalf("%s\nlacks %s", got, want)
		}
	}
	has(call(a, "POST", tm+"apply", g(), apply, 200), `"made":3`)
	has(call(a, "POST", tm+"apply", g(), apply, 200), `"committed":false`)
	has(call(a, "GET", tm+"edges", g("index", ix.Root.ID, "q", `{"at":"6"}`), "", 200), `"way":"index","edges":[{"id":0,"key":"x","type":"d","from":0,"to":1,"properties":{"valid_from":0,"valid_to":10,"rev":1,"w":"1"},"valid":[[0,10]]},{"id":1,"key":"y","type":"u","from":1,"to":2,"properties":{"valid_from":5,"rev":1},"valid":[[5,null]]},{"id":2,`)
	has(call(a, "GET", tm+"edges", g("q", `{"since":"8","until":"20","bare":true}`), "", 200), `"way":"scan","edges":[{"id":0,"type":"d","from":0,"to":1,"valid":[[0,10]]},{"id":1,"type":"u","from":1,"to":2,"valid":[[5,null]]}]`)
	has(call(a, "GET", tm+"edges", g("q", `{"at":"6","vertex":"b","dir":"both","count":true}`), "", 200), `"way":"vertex","count":2`)
	var page TemporalReply
	for i, after := 0, ""; i < 3; i, after = i+1, page.Next {
		page = TemporalReply{}
		mustOK(t, json.Unmarshal(call(a, "GET", tm+"edges", g("index", ix.Root.ID, "q", fmt.Sprintf(`{"at":"6","limit":1,"bare":true,"after":%q}`, after)), "", 200), &page))
		if len(page.Edges) != 1 || (page.Next == "") != (i == 2) {
			t.Fatalf("%+v", page)
		}
		if i == 0 {
			call(a, "GET", tm+"edges", g("index", ix.Root.ID, "q", fmt.Sprintf(`{"at":"7","limit":1,"bare":true,"after":%q}`, page.Next)), "", 400)
		}
	}
	has(call(a, "GET", tm+"result", with(res.Root.ID, "vertices", "1,77"), "", 200), `"sums":{"edges":3,"pairs":3,"vertices":3,"triangles":1,"components":1,"wedges":3},"vertices":[{"id":1,"out":1,"in":2,"neighbours":2,"triangles":1,"component":0},null]`)
	has(call(a, "GET", tm+"result", with(res.Root.ID, "vertices", "all", "limit", "2"), "", 200), `"next":1`)
	has(call(a, "GET", tm+"result", with(res.Root.ID, "vertices", "all", "after", "1"), "", 200), `"vertices":[{"id":2,`)
	has(call(a, "POST", tm+"refresh", with(res.Root.ID, "at", "9", "index", ix.Root.ID), "", 200), `"how":"differences","changed":1`)
	has(call(a, "GET", tm+"diff", with(res.Root.ID, "gen", "2", "limit", "1"), "", 200), `"changes":[{"from":{"id":0,"out":1,"in":1,"neighbours":2,"triangles":1,"component":0},"to":{"id":0,"out":1,"in":0,"neighbours":1,"triangles":0,"component":0}}],"next":0`)
	has(call(a, "GET", tm+"series", with(res.Root.ID, "since", "0", "until", "12", "step", "6"), "", 200), `[{"at":"0","sums":{"edges":2,`)
	has(call(a, "GET", tm+"verify", with(res.Root.ID), "", 200), `"verified":true`)
	has(call(a, "GET", tm+"history", g("q", `{"edge":"x"}`), "", 200), `"valid":[[0,10]]`)
	has(call(a, "GET", tm+"check", g("q", `{"disjoint":true}`), "", 200), `"broken":0`)
	has(call(a, "GET", tm+"list", g(), "", 200), `"current":true`)
	call(a, "GET", tm+"edges", g("q", `{}`), "", 400)
	call(a, "GET", tm+"edges", g("q", `{"at":"1"}`, "known", "2001-01-01T00:00:00Z"), "", 404)
	call(a, "GET", tm+"edges", g("q", `{"at":"1"}`, "known", "2999-01-01T00:00:00Z"), "", 200)
	call(a, "GET", tm+"result", with(ix.Root.ID), "", 400)
	call(a, "GET", tm+"result", g(), "", 400)
	call(a, "POST", tm+"frobnicate", g(), "", 501)
	call(a, "POST", "graph/batch", g(), `{"ops":[{"op":"delete","edge":{"key":"x"}}]}`, 200)
	call(a, "GET", tm+"edges", g("index", ix.Root.ID, "q", `{"at":"6"}`), "", 409)
	// Another owner sees none of it, by no name.
	var other RecordsRoot
	mustOK(t, json.Unmarshal(call(b, "POST", "graph/create", nil, df266SchemaText, 200), &other))
	for _, x := range []struct{ op, id, body string }{{"GET edges", root.ID, ""}, {"POST create", root.ID, `{"kind":"index"}`}, {"POST refresh", ix.Root.ID, ""}, {"POST apply", root.ID, apply}, {"GET result", res.Root.ID, ""}, {"GET history", root.ID, ""}, {"GET verify", res.Root.ID, ""}, {"GET series", res.Root.ID, ""},
		{"GET check", root.ID, ""}, {"GET list", root.ID, ""}, {"GET diff", res.Root.ID, ""}} {
		m, p, _ := strings.Cut(x.op, " ")
		call(b, m, tm+p, with(x.id), x.body, 404)
	}
	call(b, "GET", tm+"edges", with(other.ID, "index", ix.Root.ID, "q", `{"at":"6"}`), "", 404)
	call(b, "POST", tm+"apply", with(other.ID), apply, 404)
	var copied bytes.Buffer // an import may name a graph of another owner
	_, err := s.RecordsExport(&copied, res.Root.ID, 0, 0)
	mustOK(t, err)
	var got RecordsImportResult
	mustOK(t, json.Unmarshal(call(b, "POST", "import", url.Values{"as_new": {"1"}}, copied.String(), 200), &got))
	mine := ""
	for _, id := range must2(s.Records()) {
		if o := s.ownerOf("records", id); o != nil && o.rec.Name == "two" && id != other.ID {
			mine = id
		}
	}
	for _, op := range []string{"POST refresh", "GET verify", "GET series"} {
		m, p, _ := strings.Cut(op, " ")
		call(b, m, tm+p, with(mine), "", 404)
	}
	call(b, "GET", tm+"result", with(mine), "", 200)
}

func TestDF266CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir, tmp := filepath.Join(t.TempDir(), "s"), t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(tmp, name)
		mustOK(t, os.WriteFile(p, []byte(text), 0o644))
		return p
	}
	run := func(ok bool, args ...string) string {
		t.Helper()
		c := exec.Command(bin, append([]string{"graph"}, append(args, "-store", dir)...)...)
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		if err := c.Run(); (err == nil) != ok {
			t.Fatalf("%v: %v %s", args, err, errs.String())
		}
		return out.String()
	}
	var root RecordsRoot
	mustOK(t, json.Unmarshal([]byte(run(true, "create", file("s.json", df266SchemaText))), &root))
	id := root.ID
	var ix, res TemporalMade
	mustOK(t, json.Unmarshal([]byte(run(true, "temporal", "create", id, "index", "-vertices")), &ix))
	mustOK(t, json.Unmarshal([]byte(run(true, "temporal", "create", id, "result", "-at", "3", "-measures", "triangles")), &res))
	ev := file("ev", `{"edge":{"key":"x","type":"d","from":"a","to":"b"},"rev":1,"valid":[0,10]}`+"\n"+`{"edge":{"key":"y","type":"d","from":"b","to":"c"},"rev":1,"valid":[4,null]}`+"\n")
	run(false, "temporal", "apply", id, ev)
	run(true, "temporal", "apply", id, ev, "-rules", `{"make":true}`, "-refresh", ix.Root.ID+","+res.Root.ID)
	if got := run(true, "temporal", "edges", id, "-at", "5", "-index", ix.Root.ID, "-bare"); got != `{"id":0,"type":"d","from":0,"to":1,"valid":[[0,10]]}`+"\n"+`{"id":1,"type":"d","from":1,"to":2,"valid":[[4,null]]}`+"\n" {
		t.Error(got)
	}
	if got := run(true, "temporal", "edges", id, "-since", "20", "-count"); got != "1\n" {
		t.Error(got)
	}
	if got := run(true, "temporal", "edges", id, "-at", "5", "-vertex", "b", "-key", "-dir", "in", "-fields", "rev", "-limit", "1"); got != `{"id":0,"key":"x","type":"d","from":0,"to":1,"properties":{"rev":1},"valid":[[0,10]]}`+"\n" {
		t.Error(got)
	}
	run(true, "temporal", "refresh", res.Root.ID, "-at", "5", "-index", ix.Root.ID)
	if got := run(true, "temporal", "diff", res.Root.ID, "-gen", "2"); strings.Count(got, "\n") != 2 {
		t.Error(got)
	}
	if got := run(true, "temporal", "show", res.Root.ID, "-vertex", "1"); got != `{"id":1,"out":1,"in":1,"neighbours":2,"triangles":0,"component":0}`+"\n" {
		t.Error(got)
	}
	if got := run(true, "temporal", "series", res.Root.ID, "-since", "0", "-until", "11", "-step", "5"); strings.Count(got, "\n") != 3 {
		t.Error(got)
	}
	for _, c := range [][]string{{"verify", res.Root.ID}, {"list", id}, {"list"}, {"check", id, "-rules", `{"disjoint":true}`}, {"history", id, "-edge", "x", "-key"}, {"show", res.Root.ID, "-all"}, {"show", res.Root.ID}} {
		if run(true, append([]string{"temporal"}, c...)...) == "" {
			t.Error(c)
		}
	}
	run(false, "temporal", "edges", id)
	run(false, "temporal", "what")
}

// Rows from elsewhere are read or refused, and what is read is written the same again.
func FuzzDF266Decode(f *testing.F) {
	f.Add([]byte("\x10\x80\x00\x00\x00\x00\x00\x00\x04\x80\x00\x00\x00\x00\x00\x00\x03\x21\x05"), []byte{0, 4, 1, 1, 2})
	f.Add([]byte("\x20\x80\x00\x00\x00\x00\x00\x00\x04\x80\x00\x00\x00\x00\x00\x00\x07\x21\x05"), []byte{0, 4, 1, 1, 2})
	f.Add([]byte("\x30\x21\x05"), []byte{0, 1, 2, 3, 0, 4})
	f.Fuzz(func(t *testing.T, key, raw []byte) {
		if len(key) == 0 {
			return
		}
		byEnd := key[0] == tgrEnd[0]
		if l, s, err := tgrPiece(string(key[:1]), string(key), byEnd, raw); err == nil {
			if s.from >= s.to {
				t.Fatal(s)
			}
			found := false
			(&tgrDef{}).index(&tgrEdge{l, []tgrSpan{s}}, func(k string, v []byte) {
				found = found || (k[:1] == tgrEnd) == byEnd && k[1:] == string(key[1:]) && (df260Loose(raw[1:]) || bytes.Equal(v, raw[1:]))
			})
			if !found {
				t.Fatalf("%x %x", key, raw)
			}
		}
		d := &tgrDef{Triangles: true, Components: true}
		if v, err := d.vertexOf(string(key), raw); err == nil {
			if tgrVertKey(v.ID)[1:] != string(key[1:]) || !df260Loose(raw[1:]) && !bytes.Equal(d.vertexRow(&v), raw[1:]) {
				t.Fatalf("%x %x", key, raw)
			}
		}
		if n, err := tgrTimesOf(raw); err == nil && len(raw) > 1 && !df260Loose(raw[1:]) && !bytes.Equal(tgrTimes(n), raw[1:]) {
			t.Fatalf("%x", raw)
		}
		var l tgrLevels
		tgrNumbers(raw, &l.edges, &l.pieces)
	})
}
