package main

// Tests of section 16zz22 (DF260): property graphs. The oracle is a graph of this file, written from the section's text: maps of vertices and edges, and rules that
// look at all of them. It shares no code with the engine and knows nothing of records, keys of maps or batches' staging.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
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

const df260SchemaText = `{"vertex_properties":[{"name":"n","type":"int64","nullable":true},{"name":"s","type":"text","nullable":true},{"name":"f","type":"float64"}],
"labels":[{"name":"A"},{"name":"B"},{"name":"R","requires":["n"]}],
"edge_properties":[{"name":"w","type":"int64","nullable":true},{"name":"body","type":"text"}],
"types":[{"name":"any"},{"name":"one","unique":true},{"name":"pair","undirected":true,"unique":true},{"name":"und","undirected":true},{"name":"ab","from":["A"],"to":["B","R"],"no_loops":true},{"name":"req","requires":["w"]}]}`

func df260Schema(t *testing.T, text string) *GraphSchema {
	t.Helper()
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(text), x))
	return x
}

type df260V struct {
	key    string
	labels []string // in the order of the schema
	props  map[string]string
}

type df260E struct {
	key      string
	typ      string
	from, to uint64
	props    map[string]string
}

type df260Graph struct {
	v    map[uint64]df260V
	e    map[uint64]df260E
	next [2]uint64
}

func newDF260() *df260Graph {
	return &df260Graph{v: map[uint64]df260V{}, e: map[uint64]df260E{}}
}

func (m *df260Graph) clone() *df260Graph {
	return &df260Graph{maps.Clone(m.v), maps.Clone(m.e), m.next}
}

var df260Labels = []string{"A", "B", "R"}
var df260Types = []string{"any", "one", "pair", "und", "ab", "req"}

// whole says which promise a graph breaks.
func (m *df260Graph) whole() string {
	keys := map[string]bool{}
	has := func(l []string, want ...string) bool {
		return slices.ContainsFunc(l, func(x string) bool { return slices.Contains(want, x) })
	}
	for id, v := range m.v {
		if v.key != "" && keys["v"+v.key] {
			return fmt.Sprint("two vertices with the key of ", id)
		}
		keys["v"+v.key] = true
		if _, ok := v.props["n"]; has(v.labels, "R") && !ok {
			return fmt.Sprint("R without n: ", id)
		}
	}
	pairs := map[string]bool{}
	for id, e := range m.e {
		if e.key != "" && keys["e"+e.key] {
			return fmt.Sprint("two edges with the key of ", id)
		}
		keys["e"+e.key] = true
		a, ok1 := m.v[e.from]
		b, ok2 := m.v[e.to]
		if !ok1 || !ok2 {
			return fmt.Sprint("dangling: ", id)
		}
		switch e.typ {
		case "one", "pair":
			x, y := e.from, e.to
			if e.typ == "pair" {
				x, y = min(x, y), max(x, y)
			}
			p := fmt.Sprint(e.typ, x, "-", y)
			if pairs[p] {
				return "twice: " + p
			}
			pairs[p] = true
		case "ab":
			if !has(a.labels, "A") || !has(b.labels, "B", "R") || e.from == e.to {
				return fmt.Sprint("ab: ", id)
			}
		case "req":
			if _, ok := e.props["w"]; !ok {
				return fmt.Sprint("req without w: ", id)
			}
		}
	}
	return ""
}

func df260Props(p map[string]string, names ...string) string {
	var l []string
	for _, n := range names {
		if v, ok := p[n]; ok {
			l = append(l, fmt.Sprintf("%q:%s", n, v))
		}
	}
	if l == nil {
		return ""
	}
	return `,"properties":{` + strings.Join(l, ",") + "}"
}

func df260Key(k string) string {
	if k == "" {
		return ""
	}
	return fmt.Sprintf(`,"key":%q`, k)
}

func (m *df260Graph) vertex(id uint64) string {
	v := m.v[id]
	l := ""
	if len(v.labels) > 0 {
		l = `,"labels":["` + strings.Join(v.labels, `","`) + `"]`
	}
	return fmt.Sprintf(`{"id":%d%s%s%s}`, id, df260Key(v.key), l, df260Props(v.props, "n", "s", "f"))
}

func (m *df260Graph) edge(id uint64) string {
	e := m.e[id]
	return fmt.Sprintf(`{"id":%d%s,"type":%q,"from":%d,"to":%d%s}`, id, df260Key(e.key), e.typ, e.from, e.to, df260Props(e.props, "w", "body"))
}

func (m *df260Graph) edges(ok func(id uint64, e df260E) bool) []uint64 {
	var l []uint64
	for id, e := range m.e {
		if ok(id, e) {
			l = append(l, id)
		}
	}
	return l
}

// order sorts edges as the section says, seen from the first end (or with in from the second).
func (m *df260Graph) order(l []uint64, in bool) []uint64 {
	slices.SortFunc(l, func(a, b uint64) int {
		x, y := m.e[a], m.e[b]
		if in {
			x.from, x.to, y.from, y.to = x.to, x.from, y.to, y.from
		}
		k := func(e df260E, id uint64) []uint64 {
			return []uint64{e.from, uint64(slices.Index(df260Types, e.typ)), e.to, id}
		}
		return slices.Compare(k(x, a), k(y, b))
	})
	return l
}

func (m *df260Graph) text() (out []string) {
	for _, id := range slices.Sorted(maps.Keys(m.v)) {
		out = append(out, `{"vertex":`+m.vertex(id)+"}")
	}
	for _, id := range m.order(m.edges(func(uint64, df260E) bool { return true }), false) {
		out = append(out, `{"edge":`+m.edge(id)+"}")
	}
	return out
}

// df260Step is one operation as the model takes it, and as JSON.
type df260Step struct {
	json string
	do   func(m *df260Graph) bool // false: it is refused
}

func df260Cells(r *rand.Rand, edge, null bool) (map[string]string, string) {
	p := map[string]string{}
	names := []string{"n", "s", "f"}
	if edge {
		names = []string{"w", "body"}
	}
	for _, n := range names {
		switch {
		case r.IntN(3) == 0:
		case n != "f" && n != "body" && r.IntN(4) == 0 && null:
			p[n] = "null"
		case n == "f":
			p[n] = fmt.Sprintf("%d.%d", r.IntN(90)+1, 1+r.IntN(8))
		case n == "s" || n == "body":
			p[n] = fmt.Sprintf("%q", strings.Repeat(string(rune('a'+r.IntN(20))), []int{0, 3, 200, 900, 5000}[r.IntN(5)]))
		default:
			p[n] = fmt.Sprint(r.IntN(2000) - 1000)
		}
	}
	return p, strings.TrimPrefix(df260Props(p, names...), ",")
}

func df260Some(r *rand.Rand, l []string) []string {
	out := []string{}
	for _, x := range l {
		if r.IntN(2) == 0 {
			out = append(out, x)
		}
	}
	return out
}

// try gives the graph after fn, if fn says that it can be and it is whole.
func (m *df260Graph) try(fn func(n *df260Graph) bool) bool {
	n := m.clone()
	if !fn(n) || n.whole() != "" {
		return false
	}
	*m = *n
	return true
}

// df260Random makes an operation that is mostly possible in m.
func df260Random(r *rand.Rand, m *df260Graph) df260Step {
	pick := func(n map[uint64]bool) uint64 { l := slices.Sorted(maps.Keys(n)); return l[r.IntN(len(l))] }
	vs, es := map[uint64]bool{}, map[uint64]bool{}
	for id := range m.v {
		vs[id] = true
	}
	for id := range m.e {
		es[id] = true
	}
	gone := func(side int) (uint64, bool) { // an ID that was used
		for range 10 {
			if m.next[side] == 0 {
				break
			}
			id := r.Uint64N(m.next[side])
			if side == 0 && !vs[id] || side == 1 && !es[id] {
				return id, true
			}
		}
		return 0, false
	}
	// id is how an insert names itself: the graph's choice, one ahead, one again, or one that is refused.
	id := func(side int) (text string, extra string, of func(m *df260Graph) (uint64, bool)) {
		switch r.IntN(10) {
		case 0:
			ahead := m.next[side] + r.Uint64N(300)
			return fmt.Sprintf(`"id":%d,`, ahead), "", func(m *df260Graph) (uint64, bool) { return ahead, ahead >= m.next[side] }
		case 1, 2:
			if old, ok := gone(side); ok {
				again := r.IntN(4) > 0
				if again {
					extra = `,"again":true`
				}
				return fmt.Sprintf(`"id":%d,`, old), extra, func(m *df260Graph) (uint64, bool) {
					_, v := m.v[old]
					_, e := m.e[old]
					return old, again && !(side == 0 && v || side == 1 && e)
				}
			}
		}
		return "", "", func(m *df260Graph) (uint64, bool) { return m.next[side], true }
	}
	key := func(side int) string {
		if r.IntN(3) > 0 {
			return ""
		}
		return fmt.Sprintf("k%d", r.IntN(40))
	}
	ref := func(v uint64) string {
		if k := m.v[v].key; k != "" && r.IntN(2) == 0 {
			return fmt.Sprintf("%q", k)
		}
		return fmt.Sprint(v)
	}
	switch k := r.IntN(20); {
	case k < 6 || len(vs) < 2: // a vertex
		idText, extra, of := id(0)
		ky := key(0)
		p, props := df260Cells(r, false, true)
		labels := df260Some(r, df260Labels)
		lt, _ := json.Marshal(labels)
		f := fmt.Sprintf(`%s"labels":%s`, idText, lt)
		if ky != "" {
			f += fmt.Sprintf(`,"key":%q`, ky)
		}
		if props != "" {
			f += "," + props
		}
		return df260Step{fmt.Sprintf(`{"op":"insert","vertex":{%s}%s}`, f, extra), func(m *df260Graph) bool {
			return m.try(func(m *df260Graph) bool {
				id, ok := of(m)
				m.v[id], m.next[0] = df260V{ky, labels, p}, max(m.next[0], id+1)
				return ok
			})
		}}
	case k < 13: // an edge
		a, b := pick(vs), pick(vs)
		if r.IntN(30) == 0 {
			a = m.next[0] + 1000
		}
		typ := df260Types[r.IntN(len(df260Types))]
		idText, extra, of := id(1)
		ky := key(1)
		p, props := df260Cells(r, true, true)
		f := fmt.Sprintf(`%s"type":%q,"from":%s,"to":%s`, idText, typ, ref(a), ref(b))
		if ky != "" {
			f += fmt.Sprintf(`,"key":%q`, ky)
		}
		if props != "" {
			f += "," + props
		}
		return df260Step{fmt.Sprintf(`{"op":"insert","edge":{%s}%s}`, f, extra), func(m *df260Graph) bool {
			return m.try(func(m *df260Graph) bool {
				id, ok := of(m)
				m.e[id], m.next[1] = df260E{ky, typ, a, b, p}, max(m.next[1], id+1)
				return ok
			})
		}}
	case k < 15: // a vertex goes
		v := pick(vs)
		cascade := r.IntN(2) == 0
		return df260Step{fmt.Sprintf(`{"op":"delete","vertex":{"id":%d},"cascade":%v}`, v, cascade), func(m *df260Graph) bool {
			at := m.edges(func(_ uint64, e df260E) bool { return e.from == v || e.to == v })
			if _, ok := m.v[v]; ok && len(at) > 0 && !cascade {
				return false
			}
			for _, id := range at {
				delete(m.e, id)
			}
			delete(m.v, v)
			return true
		}}
	case k < 17 && len(es) > 0: // an edge goes
		e := pick(es)
		return df260Step{fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, e), func(m *df260Graph) bool { delete(m.e, e); return true }}
	case k < 19 || len(es) == 0: // a vertex changes
		v := pick(vs)
		p, props := df260Cells(r, false, true)
		f := fmt.Sprintf(`"id":%d`, v)
		if props != "" {
			f += "," + props
		}
		unset := ""
		if _, ok := p["n"]; !ok && r.IntN(3) == 0 {
			f, unset = f+`,"unset":["n"]`, "n"
		}
		var labels []string
		if r.IntN(2) == 0 {
			labels = df260Some(r, df260Labels)
			lt, _ := json.Marshal(labels)
			f += fmt.Sprintf(`,"labels":%s`, lt)
		}
		ky, rename := key(0), r.IntN(3) == 0
		if rename {
			f += fmt.Sprintf(`,"rename":%q`, ky)
		}
		return df260Step{fmt.Sprintf(`{"op":"update","vertex":{%s}}`, f), func(m *df260Graph) bool {
			return m.try(func(m *df260Graph) bool {
				x, ok := m.v[v]
				if x.props = maps.Clone(x.props); ok {
					maps.Copy(x.props, p)
					delete(x.props, unset)
					if labels != nil {
						x.labels = labels
					}
					if rename {
						x.key = ky
					}
					m.v[v] = x
				}
				return ok
			})
		}}
	}
	e := pick(es) // an edge is put anew, with what it has to have
	old := m.e[e]
	p, props := df260Cells(r, true, true)
	f := fmt.Sprintf(`"id":%d,"type":%q,"from":%d,"to":%d`, e, old.typ, old.from, old.to)
	if props != "" {
		f += "," + props
	}
	return df260Step{fmt.Sprintf(`{"op":"put","edge":{%s}}`, f), func(m *df260Graph) bool {
		return m.try(func(m *df260Graph) bool {
			x, ok := m.e[e]
			if _, a := m.v[old.from]; !a {
				return false
			}
			if _, b := m.v[old.to]; !b {
				return false
			}
			if !ok { // it went in this batch: its ID was passed
				return false
			}
			x.props = p
			m.e[e] = x
			return x.typ == old.typ && x.from == old.from && x.to == old.to
		})
	}}
}

func df260Batch(t *testing.T, lines ...string) *GraphBatch {
	t.Helper()
	b := &GraphBatch{}
	mustOK(t, json.Unmarshal([]byte(`{"ops":[`+strings.Join(lines, ",")+`]}`), b))
	return b
}

func df260Do(t *testing.T, s *Store, id string, lines ...string) *GraphResult {
	t.Helper()
	res, err := s.GraphCommit(id, df260Batch(t, lines...))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func df260Text(t *testing.T, s *Store, id string, gen uint64) (lines []string, all string) {
	t.Helper()
	g, err := s.GraphOpen(id, gen)
	mustOK(t, err)
	defer g.Close()
	var b bytes.Buffer
	end, err := g.Export(&b)
	mustOK(t, err)
	lines = strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	before := strings.LastIndex(b.String(), `{"end":`)
	if fmt.Sprintf("%x", sha256.Sum256(b.Bytes()[:before])) != end.SHA256 || !strings.Contains(lines[len(lines)-1], end.SHA256) {
		t.Fatal("the end does not prove the text")
	}
	return lines[1 : len(lines)-1], b.String()
}

// df260Read compares everything that can be read of a generation with the model.
func df260Read(t *testing.T, s *Store, id string, gen uint64, m *df260Graph, r *rand.Rand) {
	t.Helper()
	got, _ := df260Text(t, s, id, gen)
	if want := m.text(); !slices.Equal(got, want) {
		for i := range max(len(got), len(want)) {
			if i >= len(got) || i >= len(want) || got[i] != want[i] {
				t.Fatalf("generation %d: %d lines, want %d; line %d:\n%.300s\n%.300s", gen, len(got), len(want), i, append(got, "-")[min(i, len(got))], append(want, "-")[min(i, len(want))])
			}
		}
	}
	g := must2(s.GraphOpen(id, gen))
	defer g.Close()
	if v, e := g.Counts(); v != uint64(len(m.v)) || e != uint64(len(m.e)) {
		t.Fatalf("counts %d %d", v, e)
	}
	if a, b := g.NextIDs(); [2]uint64{a, b} != m.next {
		t.Fatalf("next IDs %d %d, want %d", a, b, m.next)
	}
	ids := slices.Sorted(maps.Keys(m.v))
	for range min(12, len(ids)) {
		v := ids[r.IntN(len(ids))]
		for d, dir := range map[GraphDirection]string{GraphOut: "out", GraphIn: "in", GraphBoth: "both"} {
			var types []uint32
			if r.IntN(2) == 0 {
				types = []uint32{uint32(1 + r.IntN(6)), uint32(1 + r.IntN(6))}
			}
			ok := func(e df260E) bool {
				return types == nil || slices.Contains(types, uint32(slices.Index(df260Types, e.typ)+1))
			}
			both := func(e df260E) bool { return e.typ == "pair" || e.typ == "und" }
			out := m.order(m.edges(func(_ uint64, e df260E) bool { return ok(e) && e.from == v && (d != GraphIn || both(e)) }), false)
			in := m.order(m.edges(func(_ uint64, e df260E) bool {
				return ok(e) && e.to == v && (d != GraphOut || both(e)) && !(e.from == v && (d != GraphIn || both(e)))
			}), true)
			var want, have []string
			for _, id := range slices.Concat(out, in) {
				want = append(want, m.edge(id))
			}
			sel := must2(g.pick(gphEdges, nil, false))
			for after := ""; ; { // some at a time
				n := 0
				mustOK(t, g.Adjacent(v, GraphAdjacency{Dir: d, Types: types, GraphScan: GraphScan{After: after}}, func(e *GraphEdge, place string) error {
					have, after = append(have, string(sel.appendEdge(nil, e))), place
					if n++; n == 3 {
						return GraphStop()
					}
					return nil
				}))
				if n < 3 {
					break
				}
			}
			if n := must2(g.Degree(v, d, types)); !slices.Equal(want, have) || n != int64(len(want)) {
				t.Fatalf("generation %d: %s of %d (types %v): degree %d\n%.400q\nwant\n%.400q", gen, dir, v, types, n, have, want)
			}
		}
		if k := m.v[v].key; k != "" {
			if at, ok, err := g.VertexByKey(k); err != nil || !ok || at != v {
				t.Fatal("key", k, at, ok, err)
			}
		}
	}
	for _, l := range df260Labels {
		var want, have []string
		for _, v := range ids {
			if slices.Contains(m.v[v].labels, l) {
				want = append(want, m.vertex(v))
			}
		}
		n, _ := g.Label(l)
		sel := must2(g.pick(gphVertices, nil, false))
		for after := ""; ; { // some at a time
			i := 0
			mustOK(t, g.Vertices(GraphScan{Label: n, After: after}, func(v *GraphVertex) error {
				have, after = append(have, string(sel.appendVertex(nil, v))), v.Place()
				if i++; i == 5 {
					return GraphStop()
				}
				return nil
			}))
			if i < 5 {
				break
			}
		}
		if !slices.Equal(want, have) {
			t.Fatalf("generation %d: %d vertices with %s, want %d", gen, len(have), l, len(want))
		}
	}
	for id := range m.e {
		if r.IntN(len(m.e)) > 8 {
			continue
		}
		e, ok, err := g.Edge(id, nil)
		sel := must2(g.pick(gphEdges, nil, false))
		if err != nil || !ok || string(sel.appendEdge(nil, &e)) != m.edge(id) {
			t.Fatal("edge", id, ok, err)
		}
	}
	for _, v := range []uint64{m.next[0], m.next[0] + 5} {
		if _, ok, err := g.Vertex(v, nil); ok || err != nil {
			t.Fatal("a vertex that never was:", ok, err)
		}
	}
}

func df260Changed(a, b *df260Graph) (out []string) {
	for _, id := range slices.Sorted(maps.Keys(b.v)) {
		if _, ok := a.v[id]; !ok || a.vertex(id) != b.vertex(id) {
			out = append(out, "v+"+b.vertex(id))
		}
	}
	for id := range a.v {
		if _, ok := b.v[id]; !ok || a.vertex(id) != b.vertex(id) {
			out = append(out, "v-"+a.vertex(id))
		}
	}
	for id := range b.e {
		if _, ok := a.e[id]; !ok || a.edge(id) != b.edge(id) {
			out = append(out, "e+"+b.edge(id))
		}
	}
	for id := range a.e {
		if _, ok := b.e[id]; !ok || a.edge(id) != b.edge(id) {
			out = append(out, "e-"+a.edge(id))
		}
	}
	slices.Sort(out)
	return out
}

func df260Diff(t *testing.T, s *Store, id string, a, b uint64) (out []string) {
	t.Helper()
	x, y := must2(s.GraphOpen(id, a)), must2(s.GraphOpen(id, b))
	defer x.Close()
	defer y.Close()
	after := ""
	for more := true; more; { // some at a time
		n := 0
		more = false
		mustOK(t, GraphDiff(x, y, GraphScan{After: after}, func(c *GraphChange) error {
			if n++; n > 7 {
				more = true
				return GraphStop()
			}
			for i, g := range []*GraphReader{x, y} {
				sv, se := must2(g.pick(0, nil, false)), must2(g.pick(1, nil, false))
				if v := []*GraphVertex{c.FromV, c.ToV}[i]; v != nil {
					out = append(out, "v"+"-+"[i:i+1]+string(sv.appendVertex(nil, v)))
				}
				if e := []*GraphEdge{c.FromE, c.ToE}[i]; e != nil {
					out = append(out, "e"+"-+"[i:i+1]+string(se.appendEdge(nil, e)))
				}
			}
			after = c.Place
			return nil
		}))
	}
	slices.Sort(out)
	return out
}

// admitted checks a generation whole and against the one before it.
func df260Admit(t *testing.T, s *Store, id string, gen uint64) {
	t.Helper()
	r := must2(s.RecordsRootAt(id, gen))
	if _, err := s.graphAdmit(r, nil); err != nil {
		t.Fatal(err)
	}
	if gen > 1 {
		if _, err := s.graphAdmit(r, must2(s.RecordsRootAt(id, gen-1))); err != nil {
			t.Fatal("against the one before:", err)
		}
	}
}

// Random batches against the model: a batch is all or nothing and refused exactly when the model refuses one of its steps, and every generation stays what it was, is a graph, and differs from others in what the model says.
func TestDF260Model(t *testing.T) {
	t.Cleanup(func(n int) func() { return func() { gphLoadRows = n } }(gphLoadRows))
	gphLoadRows = 100 // a load in parts
	for seed := range uint64(4) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 260))
			s := newTestStore(t)
			id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
			m := newDF260()
			models := map[uint64]*df260Graph{1: m.clone()}
			refused := 0
			for range 70 {
				n := m.clone()
				var lines []string
				ok := true
				for range 1 + r.IntN(25) {
					st := df260Random(r, n)
					if was := n.clone(); !st.do(n) {
						if *n = *was; r.IntN(8) > 0 { // mostly go on without it
							continue
						}
						lines, ok = append(lines, st.json), false
						break
					}
					lines = append(lines, st.json)
				}
				if len(lines) == 0 {
					continue
				}
				head := must2(s.RecordsRootAt(id, 0)).Gen
				res, err := s.GraphCommit(id, df260Batch(t, lines...))
				if !ok {
					refused++
					if err == nil {
						t.Fatalf("taken, and the model refuses the last of\n%s", strings.Join(lines, "\n"))
					}
					if now := must2(s.RecordsRootAt(id, 0)).Gen; now != head {
						t.Fatal("a refused batch made a generation")
					}
					continue
				}
				if err != nil {
					t.Fatalf("%v\n%s", err, strings.Join(lines, "\n"))
				}
				n.next[0], n.next[1] = max(n.next[0], m.next[0]), max(n.next[1], m.next[1])
				m = n
				if !res.Committed {
					if d := df260Changed(models[head], m); len(d) > 0 {
						t.Fatal("no generation for", d)
					}
					m.next = models[head].next
					continue
				}
				df260Admit(t, s, id, res.Root.Gen)
				models[res.Root.Gen] = m.clone()
			}
			if refused < 3 || len(models) < 30 {
				t.Fatalf("%d refused, %d generations: too few", refused, len(models))
			}
			s.purgeReadCaches()
			gens := slices.Sorted(maps.Keys(models))
			for _, gen := range gens {
				if gen%3 == seed%3 || gen == gens[len(gens)-1] {
					df260Read(t, s, id, gen, models[gen], r)
				}
			}
			for range 12 {
				a, b := gens[r.IntN(len(gens))], gens[r.IntN(len(gens))]
				if got, want := df260Diff(t, s, id, a, b), df260Changed(models[a], models[b]); !slices.Equal(got, want) {
					t.Fatalf("%d to %d:\n%.500q\nwant\n%.500q", a, b, got, want)
				}
			}
			// The same graph by other ways has the same contents: a load of its text in a random order, in little memory and in parts, and batches that say it from nothing.
			_, text := df260Text(t, s, id, 0)
			lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
			body := lines[1 : len(lines)-1]
			r.Shuffle(len(body), func(i, j int) { body[i], body[j] = body[j], body[i] })
			other := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "another note")).ID
			res, err := s.GraphLoad(t.Context(), other, GraphLines(strings.NewReader(strings.Join(body, "\n"))), GraphLoadOptions{Memory: 1 << 20})
			mustOK(t, err)
			if head := must2(s.RecordsRootAt(id, 0)); res.Root.Contents() != head.Contents() || res.Root.Records != head.Records || res.Root.KeyBytes != head.KeyBytes || res.Root.ValueBytes != head.ValueBytes {
				t.Fatal("a load of the text has other contents")
			}
			df260Admit(t, s, other, 2)
			if _, again := df260Text(t, s, other, 0); again != text {
				t.Fatal("the text of the text is another")
			}
		})
	}
}

// What is refused, and with which error; nothing is changed by any of it.
func TestDF260Rules(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a","labels":["A"]}}`, `{"op":"insert","vertex":{"key":"b","labels":["B"],"properties":{"n":null}}}`, `{"op":"insert","vertex":{"id":9}}`,
		`{"op":"insert","edge":{"key":"x","type":"ab","from":{"op":0},"to":"b"}}`, `{"op":"insert","edge":{"type":"pair","from":"b","to":9}}`, `{"op":"insert","edge":{"type":"und","from":9,"to":9}}`)
	_, before := df260Text(t, s, id, 0)
	for _, c := range []struct {
		op   string
		want error
	}{
		{`{"op":"insert","edge":{"type":"any","from":"a","to":3}}`, errRecordsCheck},
		{`{"op":"insert","edge":{"type":"any","from":"a","to":"nobody"}}`, errRecordsCheck},
		{`{"op":"insert","edge":{"type":"none","from":"a","to":"b"}}`, errGraph},
		{`{"op":"insert","edge":{"type":"any","from":"a"}}`, errGraph},
		{`{"op":"insert","edge":{"type":"pair","from":9,"to":"b"}}`, errRecordsCheck}, // the other way round
		{`{"op":"insert","edge":{"type":"ab","from":"b","to":"a"}}`, errRecordsCheck},
		{`{"op":"insert","edge":{"type":"req","from":"b","to":"a"}}`, errRecordsCheck},
		{`{"op":"insert","edge":{"key":"x","type":"any","from":"b","to":"a"}}`, errRecordsCheck},
		{`{"op":"insert","vertex":{"id":9}}`, errRecordsCheck},
		{`{"op":"insert","vertex":{"id":9},"again":true}`, errRecordsCheck},
		{`{"op":"insert","vertex":{"id":5}}`, errRecordsCheck}, // passed
		{`{"op":"insert","vertex":{"id":18446744073709551615}}`, errGraph},
		{`{"op":"insert","vertex":{"labels":["R"]}}`, errRecordsCheck},
		{`{"op":"insert","vertex":{"labels":["A","A"]}}`, errGraph},
		{`{"op":"insert","vertex":{"labels":["Z"]}}`, errGraph},
		{`{"op":"insert","vertex":{"properties":{"f":null}}}`, errGraph},
		{`{"op":"insert","vertex":{"properties":{"_id":4}}}`, errGraph},
		{`{"op":"insert","vertex":{"properties":{"n":1.5}}}`, errRecords},
		{`{"op":"insert","vertex":{"properties":{"n":1,"n":2}}}`, errRecords},
		{`{"op":"insert","vertex":{"key":"` + strings.Repeat("k", 1025) + `"}}`, errGraph},
		{`{"op":"delete","vertex":{"key":"a"}}`, errRecordsCheck},
		{`{"op":"delete","vertex":{"id":9}}`, errRecordsCheck}, // a loop is an edge
		{`{"op":"delete","vertex":{"id":7},"if":"present"}`, errRecordsCheck},
		{`{"op":"delete","edge":{"key":"x"},"cascade":true}`, errGraph},
		{`{"op":"update","vertex":{"key":"a","labels":["B"]}}`, errRecordsCheck}, // an edge needs A
		{`{"op":"update","vertex":{"key":"a","rename":"b"}}`, errRecordsCheck},
		{`{"op":"update","vertex":{"id":7}}`, errRecordsCheck},
		{`{"op":"update","edge":{"key":"x","to":9}}`, errGraph},
		{`{"op":"put","edge":{"key":"x","type":"ab","from":"b","to":"b"}}`, errRecordsCheck},
		{`{"op":"put","edge":{"key":"x","type":"any","from":"a","to":"b"}}`, errRecordsCheck},
		{`{"op":"check","vertex":{"key":"a","labels":["B"]}}`, errRecordsCheck},
		{`{"op":"check","vertex":{"key":"b","unset":["n"]}}`, errRecordsCheck}, // null is not missing
		{`{"op":"check","edge":{"key":"x","from":9}}`, errRecordsCheck},
		{`{"op":"check","vertex":{"key":"a"},"if":"absent"}`, errRecordsCheck},
		{`{"op":"check","vertex":{"id":0,"key":"a"}}`, errGraph},
		{`{"op":"insert","edge":{"type":"any","from":{"op":0},"to":"b"}}`, errGraph}, // itself
		{`{"op":"merge","vertex":{"id":1}}`, errGraph},
		{`{"op":"insert"}`, errGraph},
	} {
		_, err := s.GraphCommit(id, df260Batch(t, `{"op":"insert","vertex":{}}`, strings.Replace(c.op, `{"op":0}`, `{"op":1}`, 1)))
		if !errors.Is(err, c.want) {
			t.Errorf("%.200s: %v", c.op, err)
		}
	}
	if _, now := df260Text(t, s, id, 0); now != before || must2(s.RecordsRootAt(id, 0)).Gen != 2 {
		t.Fatal("a refused batch changed something")
	}
	for _, c := range []struct{ text, why string }{
		{`{"vertex":{"id":30}}` + "\n" + `{"edge":{"type":"any","from":30,"to":31}}`, "vertex 31"},
		{`{"edge":{"type":"any","from":"new","to":9}}`, "new"},
		{`{"vertex":{"id":30}}` + "\n" + `{"vertex":{"id":30}}`, "vertex 30"},
		{`{"vertex":{"id":9},"again":true}`, "vertex 9"},
		{`{"vertex":{"id":5}}`, "vertex 5"},
		{`{"vertex":{"key":"a"}}`, `"a"`},
		{`{"edge":{"id":70,"type":"any","from":9,"to":0}}` + "\n" + `{"edge":{"id":70,"type":"any","from":0,"to":9}}`, "edge 70"},
		{`{"edge":{"key":"x","type":"any","from":9,"to":0}}`, `"x"`},
		{`{"edge":{"type":"pair","from":9,"to":1}}`, "more than one"},
		{`{"edge":{"type":"pair","from":9,"to":0}}` + "\n" + `{"edge":{"type":"pair","from":0,"to":9}}`, "more than one"},
		{`{"edge":{"type":"one","from":9,"to":0}}` + "\n" + `{"edge":{"type":"one","from":9,"to":0}}`, "more than one"},
		{`{"edge":{"type":"ab","from":9,"to":1}}`, "one of the labels"},
		{`{"edge":{"type":"ab","from":0,"to":9}}`, "one of the labels"},
		{`{"vertex":{"labels":["R"]}}`, `"n"`},
		{`{"vertex":{"labels":["R"]}`, "line 1"},
		{`{"vertex":{}}` + "\n" + `{"end":{"vertices":1,"edges":0,"sha256":"00"}}`, "end"},
	} {
		if _, err := s.GraphLoad(t.Context(), id, GraphLines(strings.NewReader(c.text)), GraphLoadOptions{}); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("load of %s: %v", c.text, err)
		}
	}
	if must2(s.RecordsRootAt(id, 0)).Gen != 2 {
		t.Fatal("a refused load made a generation")
	}
	// What can be: an ID again, a key that moves within a batch, an edge that comes back elsewhere under its ID, and a batch that ends as it began.
	res := df260Do(t, s, id, `{"op":"delete","edge":{"key":"x"}}`, `{"op":"insert","edge":{"id":0,"key":"x","type":"any","from":"b","to":"a"},"again":true}`,
		`{"op":"update","vertex":{"key":"a","rename":""}}`, `{"op":"insert","vertex":{"id":5,"key":"a"},"again":true}`, `{"op":"insert","vertex":{}}`, `{"op":"delete","vertex":{"of":{"op":4}}}`)
	if !slices.Equal(res.IDs, []uint64{0, 0, 0, 5, 10, 10}) || res.Vertices != 4 {
		t.Fatalf("%+v", res)
	}
	df260Admit(t, s, id, 3)
	if res := df260Do(t, s, id, `{"op":"update","vertex":{"id":5,"properties":{"n":1}}}`, `{"op":"update","vertex":{"id":5,"unset":["n"]}}`); res.Committed {
		t.Fatal("nothing changed, and there is a generation")
	}
	if n := must2(s.RecordsRootAt(id, 0)); n.Gen != 3 {
		t.Fatal(n.Gen)
	}
	// What a batch itself did counts, and what it undid does not.
	df260Do(t, s, id, `{"op":"insert","vertex":{"id":40,"labels":["A","B"]}}`, `{"op":"insert","vertex":{"id":41}}`, `{"op":"insert","edge":{"type":"pair","from":41,"to":40}}`,
		`{"op":"insert","edge":{"id":90,"type":"one","from":40,"to":41}}`, `{"op":"delete","edge":{"id":90}}`, `{"op":"insert","edge":{"type":"one","from":40,"to":41}}`)
	for _, c := range []string{`{"op":"insert","vertex":{"id":60}},{"op":"delete","vertex":{"id":60}},{"op":"insert","vertex":{"id":60}}`,
		`{"op":"insert","edge":{"type":"one","from":41,"to":40}},{"op":"insert","edge":{"type":"one","from":41,"to":40}}`, `{"op":"insert","edge":{"type":"one","from":40,"to":41}}`,
		`{"op":"insert","edge":{"type":"ab","from":40,"to":40}}`, `{"op":"insert","edge":{"type":"pair","from":40,"to":41}}`} {
		if _, err := s.GraphCommit(id, df260Batch(t, c)); !errors.Is(err, errRecordsCheck) {
			t.Errorf("%s: %v", c, err)
		}
	}
	for _, c := range []string{`{"edge":{"type":"ab","from":40,"to":40}}`, `{"edge":{"type":"pair","from":40,"to":41}}`, `{"edge":{"type":"pair","from":41,"to":40}}`, `{"edge":{"type":"one","from":40,"to":41}}`} {
		if _, err := s.GraphLoad(t.Context(), id, GraphLines(strings.NewReader(c)), GraphLoadOptions{}); !errors.Is(err, errRecordsCheck) {
			t.Errorf("load of %s: %v", c, err)
		}
	}
	// Schemas.
	for _, c := range []string{`{"types":[{"name":"T","from":["X"]}]}`, `{"labels":[{"name":"a:b"}]}`, `{"labels":[{"name":"L"},{"name":"L"}]}`, `{"vertex_properties":[{"name":"_id","type":"int64"}]}`,
		`{"vertex_properties":[{"name":"d","type":"int64","default":3}]}`, `{"vertex_properties":[{"name":"v","type":"vector(float32,3)"}]}`, `{"types":[{"name":"T","requires":["p"]}]}`} {
		if _, err := s.GraphCreate(df260Schema(t, c), ""); !errors.Is(err, errGraph) {
			t.Errorf("schema %s: %v", c, err)
		}
	}
}

// Schemas grow beside what they describe: no element is rewritten, and what it means stays.
func TestDF260Evolution(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	df260Do(t, s, id, `{"op":"insert","vertex":{"labels":["A"],"properties":{"n":5,"s":"`+strings.Repeat("s", 4000)+`"}}}`, `{"op":"insert","vertex":{"labels":["B"]}}`, `{"op":"insert","edge":{"type":"ab","from":0,"to":1,"properties":{"w":3}}}`)
	evolve := func(text string) error {
		b := &GraphBatch{}
		mustOK(t, json.Unmarshal([]byte(text), b))
		_, err := s.GraphCommit(id, b)
		return err
	}
	for _, x := range []string{`{"evolve":{"types":[{"name":"ab","from":["A"],"to":["B"],"no_loops":true}]}}`, `{"evolve":{"types":[{"name":"any","unique":true}]}}`, `{"evolve":{"labels":[{"name":"A","requires":["n"]}]}}`,
		`{"evolve":{"vertex_properties":[{"op":"drop","name":"n"}]}}`, `{"evolve":{"rename_labels":{"A":"B"}}}`, `{"evolve":{"vertex_properties":[{"op":"add","field":{"name":"z","type":"int64","default":1}}]}}`, `{"evolve":{"types":[{"name":"und"}]}}`} {
		if err := evolve(x); err == nil {
			t.Error("taken: ", x)
		}
	}
	mustOK(t, evolve(`{"evolve":{"vertex_properties":[{"op":"rename","name":"s","to":"text"},{"op":"add","field":{"name":"born","type":"timestamp"}},{"op":"drop","name":"f"}],"edge_properties":[{"op":"rename","name":"w","to":"weight"}],
		"rename_labels":{"A":"Author"},"labels":[{"name":"New","requires":["born"]}],"types":[{"name":"ab","to":["B","R","New"]},{"name":"wrote","from":["Author"]}]},
		"ops":[{"op":"insert","vertex":{"labels":["New"],"properties":{"born":"2001-02-03T04:05:06Z"}}},{"op":"insert","edge":{"type":"wrote","from":0,"to":2}},{"op":"insert","edge":{"type":"ab","from":1,"to":2}}]}`))
	df260Admit(t, s, id, 3)
	got, _ := df260Text(t, s, id, 0)
	want := []string{`{"vertex":{"id":0,"labels":["Author"],"properties":{"n":5,"text":"` + strings.Repeat("s", 4000) + `"}}}`, `{"vertex":{"id":1,"labels":["B"]}}`, `{"vertex":{"id":2,"labels":["New"],"properties":{"born":"2001-02-03T04:05:06Z"}}}`,
		`{"edge":{"id":0,"type":"ab","from":0,"to":1,"properties":{"weight":3}}}`, `{"edge":{"id":1,"type":"wrote","from":0,"to":2}}`, `{"edge":{"id":2,"type":"ab","from":1,"to":2}}`}
	if !slices.Equal(got, want) {
		t.Fatalf("%.600q", got)
	}
	// The old row is as it was; one that changes is written by the new schema, and keeps its large value where it is.
	d := must2(s.RecordsDiff(id, 2, "", 3, false))
	if slices.ContainsFunc(d.Changes, func(c RecordChange) bool { return c.Key == gphVertexKey(0) }) {
		t.Fatal("a schema rewrote a vertex")
	}
	res := df260Do(t, s, id, `{"op":"update","vertex":{"id":0,"properties":{"n":6}}}`)
	d = must2(s.RecordsDiff(id, 3, "", 4, false))
	if len(d.Changes) != 1 || res.ChunksNew != 0 {
		t.Fatalf("%d records changed, %d chunks", len(d.Changes), res.ChunksNew)
	}
	df260Admit(t, s, id, 4)
	if g := must2(s.GraphOpen(id, 2)); g.Schema().Labels[0].Name != "A" {
		t.Fatal("an old generation has the new schema")
	} else {
		g.Close()
	}
}

// df260Plant makes a generation as no writer would, from the head, and says what the checks say of it.
func df260Plant(t *testing.T, s *Store, id string, note string, ops ...RecordOp) (whole, against error) {
	t.Helper()
	rd := must2(s.RecordsOpen(id, 0))
	defer rd.Close()
	p := must2(s.recPlan(rd.root.tree, ops))
	st := VolumeCommitStats{}
	k := s.newVolSink(1, &st)
	defer k.abort()
	r := rd.root.succeed(cmpNote(note, rd.root.Note))
	mustOK(t, p.apply(s, k, r))
	mustOK(t, k.flush())
	_, whole = s.graphAdmit(r, nil)
	_, against = s.graphAdmit(r, rd.root)
	return whole, against
}

func cmpNote(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Every promise of the section, broken in a root from elsewhere, is found by both checks.
func TestDF260Admission(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	big := strings.Repeat("b", 3000)
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a","labels":["A"],"properties":{"s":"`+big+`"}}}`, `{"op":"insert","vertex":{"key":"b","labels":["B"]}}`, `{"op":"insert","vertex":{"labels":["R"],"properties":{"n":1}}}`, `{"op":"insert","vertex":{}}`,
		`{"op":"insert","edge":{"key":"x","type":"ab","from":0,"to":1}}`, `{"op":"insert","edge":{"type":"one","from":1,"to":2,"properties":{"body":"`+big+`"}}}`, `{"op":"insert","edge":{"type":"pair","from":1,"to":2}}`, `{"op":"insert","edge":{"type":"any","from":2,"to":2}}`)
	g := must2(s.GraphOpen(id, 0))
	defer g.Close()
	row := func(key string) []byte { b, _, err := g.rd.Get(key); mustOK(t, err); return b }
	v := func(id uint64) string { return gphVertexKey(id) }
	link := func(typ uint32, from, to, id uint64) gphLink { return gphLink{from: from, to: to, id: id, typ: typ} }
	put := func(k string, b []byte) RecordOp { return RecordOp{Op: "put", Key: k, Value: b} }
	del := func(k string) RecordOp { return RecordOp{Op: "delete", Key: k} }
	add := func(l gphLink) []RecordOp { // an edge, as it should be stored
		return []RecordOp{put(l.key(), []byte{0, 1, 0}), put(l.in(), nil), put(gphPlaceKey(l.id), l.ends())}
	}
	note := func(nv, ne, v, e int) string { return fmt.Sprintf("%s%d %d %d %d", gphNote, nv, ne, v, e) }
	ab, one := link(5, 0, 1, 0), link(2, 1, 2, 1)
	empty := row(v(3))
	if w, a := df260Plant(t, s, id, note(4, 5, 4, 5), add(link(1, 0, 3, 4))...); w != nil || a != nil {
		t.Fatal("a good edge is refused:", w, a)
	}
	schema := row(gphDefNames)
	for i, c := range []struct {
		what string
		note string
		ops  []RecordOp
	}{
		{"an edge to nowhere", note(4, 5, 4, 5), add(link(1, 0, 9, 4))},
		{"an edge from nowhere", note(4, 5, 4, 5), add(link(1, 9, 0, 4))},
		{"a vertex gone below its edges", note(4, 4, 3, 4), []RecordOp{del(v(2))}},
		{"no way in", "", []RecordOp{del(one.in())}},
		{"no place", "", []RecordOp{del(gphPlaceKey(1))}},
		{"another place", "", []RecordOp{put(gphPlaceKey(1), ab.ends())}},
		{"a way in without an edge", "", []RecordOp{put(link(1, 0, 3, 3).in(), nil)}},
		{"an edge gone, its ways not", note(4, 4, 4, 3), []RecordOp{del(link(3, 1, 2, 2).key())}},
		{"an edge gone, its place not", note(4, 4, 4, 3), []RecordOp{del(link(3, 1, 2, 2).key()), del(link(3, 1, 2, 2).in())}},
		{"a new edge without a way in", note(4, 5, 4, 5), slices.Delete(add(link(1, 0, 3, 4)), 1, 2)},
		{"a new edge without a place", note(4, 5, 4, 5), add(link(1, 0, 3, 4))[:2]},
		{"a new vertex whose key is not there", note(5, 4, 5, 4), []RecordOp{put(v(4), append([]byte{0, 2, 'z'}, empty[2:]...))}},
		{"a new vertex whose label is not listed", note(5, 4, 5, 4), []RecordOp{put(v(4), append([]byte{1, 1}, empty[1:]...))}},
		{"two of a unique type", note(4, 5, 4, 5), add(link(2, 1, 2, 4))},
		{"two of a unique type, back", note(4, 5, 4, 5), add(link(3, 2, 1, 4))},
		{"a loop that is not allowed", note(4, 5, 4, 5), add(link(5, 0, 0, 4))},
		{"an end without the label", note(4, 5, 4, 5), add(link(5, 1, 2, 4))},
		{"a label lost that an edge needs", "", []RecordOp{put(v(1), append([]byte{1, 1, 2, 'b'}, row(v(1))[4:]...))}},
		{"a vertex gone with its label, below its edges", note(4, 4, 3, 4), []RecordOp{del(v(2)), del(gphLabelKey(3, 2))}},
		{"a label lost everywhere that an edge needs", "", []RecordOp{put(v(1), append([]byte{1, 1, 2, 'b'}, row(v(1))[4:]...)), del(gphLabelKey(2, 1)), put(gphLabelKey(1, 1), nil)}},
		{"a type that is not there", note(4, 5, 4, 5), add(link(7, 0, 1, 4))},
		{"a type's property", note(4, 5, 4, 5), add(link(6, 0, 1, 4))},
		{"a label's property", "", []RecordOp{put(v(3), append([]byte{1, 3}, empty[1:]...))}},
		{"a label that is not there", "", []RecordOp{put(v(3), append([]byte{1, 4}, empty[1:]...))}},
		{"labels out of order", "", []RecordOp{put(v(3), append([]byte{2, 2, 1}, empty[1:]...))}},
		{"bytes after a row", "", []RecordOp{put(v(3), append(bytes.Clone(empty), 0))}},
		{"an ID above the next", note(4, 4, 5, 4), []RecordOp{put(v(4), empty)}},
		{"counts", note(4, 4, 5, 4), []RecordOp{put(gphNameKey(0, "b"), []byte{0x21, 1})}},
		{"a key that leads elsewhere", "", []RecordOp{put(gphNameKey(0, "b"), []byte{0x21, 2})}},
		{"a key that nobody has", "", []RecordOp{put(gphNameKey(0, "c"), []byte{0x21, 2})}},
		{"a key that is not there", "", []RecordOp{del(gphNameKey(1, "x"))}},
		{"a large value gone", "", []RecordOp{del(typedLargeKey(3, v(0)))}},
		{"another large value", "", []RecordOp{put(typedLargeKey(3, v(0)), bytes.Repeat([]byte("c"), 3000))}},
		{"a large value of nobody", "", []RecordOp{put(typedLargeKey(3, v(1)), []byte(big))}},
		{"a large value of an edge gone", "", []RecordOp{del(typedLargeKey(3, one.key()))}},
		{"a label that is not listed", "", []RecordOp{del(gphLabelKey(2, 1))}},
		{"a label listed that is not there", "", []RecordOp{put(gphLabelKey(2, 3), nil)}},
		{"a label of nobody", "", []RecordOp{put(gphLabelKey(1, 9), nil)}},
		{"a label lost, still listed", "", []RecordOp{put(v(2), append([]byte{0}, row(v(2))[2:]...))}},
		{"a partition that is none", "", []RecordOp{put("\x71", nil)}},
		{"a vertex key with a zero", note(5, 4, 5, 4), []RecordOp{put(gphPartVertex+"\x22\x00\x04", empty)}},
		{"a value in a way in", "", []RecordOp{put(one.in(), []byte("x"))}},
		{"schema without types", "", []RecordOp{put(gphDefNames, []byte(`{"vertex_schema":1,"edge_schema":1,"labels":[],"types":[]}`))}},
		{"schema, another spelling", "", []RecordOp{put(gphDefNames, append(bytes.Clone(schema), ' '))}},
		{"no schema", "", []RecordOp{del(gphDefNames)}},
		{"a schema that tightens", "", []RecordOp{put(gphDefNames, bytes.Replace(schema, []byte(`{"name":"any"}`), []byte(`{"name":"any","no_loops":true}`), 1))}},
		{"note", gphNote + "04 4 4 4", []RecordOp{put(v(3), empty)}},
	} {
		whole, against := df260Plant(t, s, id, c.note, c.ops...)
		if whole == nil && c.what != "a schema that tightens" {
			t.Errorf("%d, %s: the whole check finds nothing", i, c.what)
		}
		if against == nil {
			t.Errorf("%d, %s: the check against the head finds nothing", i, c.what)
		}
	}
	if _, a := df260Plant(t, s, id, note(3, 4, 4, 4)); a == nil {
		t.Error("an ID that is new again")
	}
	// An import refuses such a file before a root gets its name.
	x := newTestStore(t)
	var b bytes.Buffer
	must2(s.RecordsExport(&b, id, 0, 0))
	must2(x.RecordsImport(bytes.NewReader(b.Bytes()), false))
	res, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{del(one.in())}, Note: must2(s.RecordsRootAt(id, 0)).Note, index: true})
	mustOK(t, err)
	b.Reset()
	must2(s.RecordsExport(&b, id, res.Root.Gen-1, 0))
	if _, err := x.RecordsImport(&b, false); err == nil || must2(x.RecordsRootAt(id, 0)).Gen != 2 {
		t.Fatal("imported:", err)
	}
	if _, err := s.GraphCheck(id, 0); err == nil {
		t.Fatal("check")
	}
}

// Graphs live as collections do: forks, old generations brought back, files, archives, retention, collection; and what would break them is refused.
func TestDF260Lifecycle(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "my note")).ID
	if !slices.Contains(s.formatSnapshot().Features, gphFeature) {
		t.Fatal("no feature")
	}
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a"}}`, `{"op":"insert","vertex":{"key":"b","properties":{"s":"`+strings.Repeat("q", 9000)+`"}}}`, `{"op":"insert","edge":{"type":"any","from":"a","to":"b"}}`)
	_, two := df260Text(t, s, id, 2)
	df260Do(t, s, id, `{"op":"delete","vertex":{"key":"b"},"cascade":true}`, `{"op":"insert","vertex":{"id":20}}`)
	head := must2(s.RecordsRootAt(id, 0))
	for what, err := range map[string]error{
		"a batch of records":    df260Err(s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "k"}}})),
		"a merge":               df260Err(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: id, Generation: 1}})),
		"a transaction's batch": df260Err(s.Transact(t.Context(), TransactionRequest{Roots: []TransactionRoot{{Records: id, Expect: 3, Batch: []RecordOp{{Op: "put", Key: "k"}}}}})),
	} {
		if !errors.Is(err, errGraphRecords) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, err := s.RecordsCreate(gphNote + "0 0 0 0"); err == nil {
		t.Error("a collection called itself a graph")
	}
	// A generation brought back is what it was, and no ID is new again.
	res := must2(s.recordsOp(t.Context(), "POST revert", "id="+id+"&gen=2", nil))
	_ = res
	if _, now := df260Text(t, s, id, 0); now != two || must2(s.RecordsRootAt(id, 0)).Gen != 4 {
		t.Fatal("not brought back")
	}
	df260Admit(t, s, id, 4)
	if r := df260Do(t, s, id, `{"op":"insert","vertex":{}}`, `{"op":"insert","edge":{"type":"any","from":0,"to":{"op":0}}}`); r.IDs[0] != 21 || r.IDs[1] != 1 {
		t.Fatalf("after going back: %v", r.IDs)
	}
	g := must2(s.GraphOpen(id, 0))
	if g.Note() != "my note" {
		t.Fatalf("note %q", g.Note())
	}
	g.Close()
	fork := must2(s.RecordsFork(id, 2, "forked"))
	if r := df260Do(t, s, fork.ID, `{"op":"insert","vertex":{"key":"c"}}`); r.IDs[0] != 2 || must2(s.GraphCheck(fork.ID, 0)).Vertices != 3 {
		t.Fatalf("fork: %v", r.IDs)
	}
	// An archive of everything, and a file of records with its history.
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	x := must2(OpenStore(d))
	defer x.Close()
	for gen := uint64(1); gen <= 5; gen++ {
		if must2(x.RecordsRootAt(id, gen)).Commitment() != must2(s.RecordsRootAt(id, gen)).Commitment() {
			t.Fatal("an archived generation is another")
		}
		_, a := df260Text(t, s, id, gen)
		if _, b := df260Text(t, x, id, gen); a != b {
			t.Fatal("an archived generation reads differently")
		}
	}
	if !slices.Contains(x.formatSnapshot().Features, gphFeature) {
		t.Fatal("the archive's import left out the feature")
	}
	// A capture keeps its generation from retention; the last large value goes with the last generation that has it.
	c := must2(s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app", Members: []CaptureMember{{Name: "g", Kind: "records", ID: id}}}, nil))
	df260Do(t, s, id, `{"op":"delete","vertex":{"key":"b"},"cascade":true}`)
	must2(s.RecordsRetain(id, 1))
	must2(s.GraphCheck(id, 5))
	if _, err := s.GraphOpen(id, 3); !errors.Is(err, errNoSuchRecords) {
		t.Fatal("retained:", err)
	}
	_ = c
	s.Close()
	must2(gcCollect(s.root, true))
	s = must2(OpenStore(s.root))
	defer s.Close()
	must2(s.GraphCheck(id, 5))
	if _, now := df260Text(t, s, fork.ID, 1); now != two {
		t.Fatal("the fork lost something")
	}
	if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
		t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
	}
	_ = head
}

// A workspace forks a graph with its index; what one side alone did comes home whole, and what both did is a conflict that names the side to take.
func TestDF260Workspace(t *testing.T) {
	s := df163Open(t, t.TempDir())
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "app")).ID
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a","properties":{"n":1}}}`, `{"op":"insert","vertex":{"key":"b","properties":{"n":2}}}`)
	ix := must2(s.IndexCreate(IndexDef{Source: id, Format: "graph.vertices", Fields: []IndexField{{Path: "n"}}}, IndexRefreshOptions{})).Root.ID
	app := must2(s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app", Members: []CaptureMember{{Name: "g", Kind: "records", ID: id}, {Name: "ix", Kind: "records", ID: ix}}}, nil))
	work := df211Fork(t, s, app.Series)
	w := df211Members(t, s, work.Series)["g"].ID
	if w == id || must2(s.GraphCheck(w, 0)).Vertices != 2 {
		t.Fatal("the fork")
	}
	wix := must2(s.IndexOpen(df211Members(t, s, work.Series)["ix"].ID, 0))
	if wix.Def().Source != w || wix.Answers(must2(s.RecordsRootAt(w, 0))) == "" {
		t.Fatal("the fork's index")
	}
	wix.Close()
	df260Do(t, s, w, `{"op":"insert","edge":{"type":"any","from":"a","to":"b"}}`)
	_, want := df260Text(t, s, w, 0)
	must2(df211Apply(s, app.Series, work.Series))
	if _, got := df260Text(t, s, id, 0); got != want {
		t.Fatal("what the workspace did is not there")
	}
	if x := must2(s.IndexOpen(ix, 0)); x.Answers(must2(s.RecordsRootAt(id, 0))) == "" {
		t.Fatal("the index stayed behind")
	} else {
		x.Close()
	}
	df260Do(t, s, w, `{"op":"insert","vertex":{"key":"c"}}`)
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"d"}}`, `{"op":"insert","vertex":{"key":"e"}}`)
	_, ours := df260Text(t, s, id, 0)
	if r, err := df211Apply(s, app.Series, work.Series); err != nil || r.Conflicts != 1 || r.Members[0].Conflicts[0].Kind != "graph" {
		t.Fatalf("both sides changed it: %+v %v", r, err)
	}
	if _, got := df260Text(t, s, id, 0); got != ours {
		t.Fatal("a conflict changed the graph")
	}
	must2(df211Apply(s, app.Series, work.Series, "g", "theirs"))
	g := must2(s.GraphOpen(id, 0))
	defer g.Close()
	if v, _ := g.NextIDs(); v != 4 || g.Note() != "app" { // c has the ID 2, and 3 was that of e
		t.Fatalf("next %d, note %q", v, g.Note())
	}
	if _, got := df260Text(t, s, w, 0); got == ours {
		t.Fatal("nothing was taken")
	} else if _, now := df260Text(t, s, id, 0); now != got {
		t.Fatal("their graph was not taken")
	}
	df260Admit(t, s, id, must2(s.RecordsRootAt(id, 0)).Gen)
}

func df260Err[T any](_ T, err error) error { return err }

// A graph, an index of its vertices and a collection of other rows change in one decision, or not at all.
func TestDF260Transaction(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a","properties":{"n":1}}}`, `{"op":"insert","vertex":{"key":"b","properties":{"n":2}}}`, `{"op":"insert","vertex":{}}`, `{"op":"insert","edge":{"type":"any","from":"a","to":"b","properties":{"w":7}}}`)
	rows := must2(s.RecordsCreate("")).ID
	ix := must2(s.IndexCreate(IndexDef{Source: id, Format: "graph.vertices", Fields: []IndexField{{Path: "n"}}}, IndexRefreshOptions{})).Root.ID
	ie := must2(s.IndexCreate(IndexDef{Source: id, Format: "graph.edges", Fields: []IndexField{{Path: "w"}, {Path: "_key"}}}, IndexRefreshOptions{})).Root.ID
	if _, err := s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: "n", Type: "int"}}}, IndexRefreshOptions{}); err == nil {
		t.Fatal("an index of a graph as JSON")
	}
	find := func(ix, format string, v int64) (out []uint64) {
		t.Helper()
		src := must2(s.RecordsRootAt(id, 0))
		a, err := s.IndexSelect(t.Context(), ix, 0, IndexQuery{Eq: []IndexValue{IndexInt64(v)}}, func(e IndexEntry) error {
			out = append(out, must2(GraphElementOf(format, e.Key)))
			return nil
		})
		mustOK(t, err)
		if at := must2(s.IndexOpen(ix, 0)); at.Answers(src) == "" || at.Close() != nil {
			t.Fatalf("the index does not answer for the head: %+v", a)
		}
		return out
	}
	if l := find(ix, "graph.vertices", 2); !slices.Equal(l, []uint64{1}) {
		t.Fatal(l)
	}
	do := func(ops ...string) (TransactionResult, error) {
		return s.Transact(t.Context(), TransactionRequest{Roots: []TransactionRoot{{Records: id, Graph: df260Batch(t, ops...), Indexes: []string{ix, ie}}, {Records: rows, Batch: []RecordOp{{Op: "put", Key: "now", Value: []byte(ops[0])}}}}})
	}
	res, err := do(`{"op":"update","vertex":{"key":"a","properties":{"n":2}}}`, `{"op":"insert","edge":{"key":"e","type":"any","from":"b","to":2,"properties":{"w":8}}}`, `{"op":"delete","edge":{"id":0}}`)
	mustOK(t, err)
	if g := res.Roots[0].Graph; g == nil || g.Edges != 1 || g.Root.Gen != 3 || g.IDs[1] != 1 {
		t.Fatalf("%+v", res.Roots[0])
	}
	if l := find(ix, "graph.vertices", 2); !slices.Equal(l, []uint64{0, 1}) {
		t.Fatal(l)
	}
	if a, b := find(ie, "graph.edges", 8), find(ie, "graph.edges", 7); !slices.Equal(a, []uint64{1}) || b != nil {
		t.Fatal(a, b)
	}
	if _, err := do(`{"op":"delete","vertex":{"key":"b"}}`); !errors.Is(err, errRecordsCheck) {
		t.Fatal(err)
	}
	if a, b := must2(s.RecordsRootAt(id, 0)).Gen, must2(s.RecordsRootAt(rows, 0)).Gen; a != 3 || b != 2 {
		t.Fatal("a refused transaction changed something:", a, b)
	}
	df260Admit(t, s, id, 3)
	for _, x := range []string{ix, ie} {
		if c := must2(s.IndexVerify(t.Context(), x, 0)); c == nil {
			t.Fatal("index")
		}
	}
}

// Vertices and edges as relations: what a condition bounds changes no answer.
func TestDF260Relation(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 2600))
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	m := newDF260()
	for len(m.e) < 150 {
		var lines []string
		for range 60 {
			if st := df260Random(r, m); st.do(m) {
				lines = append(lines, st.json)
			}
		}
		df260Do(t, s, id, lines...)
	}
	read := func(path, where string, columns ...string) (out []string, st RelStats) {
		t.Helper()
		q := &RelRequest{Version: 1, From: RelFrom{Kind: "graph", ID: id, Path: path}, Limit: 7, Batch: 5}
		for _, c := range columns {
			q.Select = append(q.Select, RelOut{Name: c, Expr: RelName(c)})
		}
		if where != "" {
			e, err := RelOfText(where)
			mustOK(t, err)
			q.Where = &e
		}
		for {
			res, err := s.RelationRead(t.Context(), q, func(res *RelResult, b *RelBatch) (int, error) {
				for _, r := range b.Places() {
					out = append(out, string(res.AppendRow(nil, b, r)))
				}
				return b.Rows(), nil
			})
			mustOK(t, err)
			st.add(&res.Stats)
			if q.After = res.Next; res.Next == "" {
				return out, st
			}
		}
	}
	str := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	vrow := func(id uint64) string {
		v := m.v[id]
		out := fmt.Sprintf(`{"_id":%d`, id)
		if v.key != "" {
			out += `,"_key":` + str(v.key)
		}
		out += `,"_labels":` + str(strings.Join(v.labels, ":"))
		for _, n := range []string{"n", "s", "f"} {
			if x, ok := v.props[n]; ok {
				out += fmt.Sprintf(",%q:%s", n, x)
			}
		}
		return out + "}"
	}
	var all []string
	ids := slices.Sorted(maps.Keys(m.v))
	for _, v := range ids {
		all = append(all, vrow(v))
	}
	if got, _ := read("vertices", ""); !slices.Equal(got, all) {
		t.Fatalf("%.300q\n%.300q", got, all)
	}
	x := ids[len(ids)/2]
	for where, ok := range map[string]func(v uint64) bool{
		fmt.Sprintf("_id = %d", x):                     func(v uint64) bool { return v == x },
		fmt.Sprintf("_id >= %d AND _id < %d", x, x+40): func(v uint64) bool { return v >= x && v < x+40 },
		fmt.Sprintf("_id <= %d", x):                    func(v uint64) bool { return v <= x },
		fmt.Sprintf("_id > %d", x):                     func(v uint64) bool { return v > x },
		fmt.Sprintf("_id <= %d AND n > 0", x): func(v uint64) bool {
			n := m.v[v].props["n"]
			return v <= x && n != "" && n != "null" && n[0] != '-' && n != "0"
		},
		"_labels = 'A:B'": func(v uint64) bool { return slices.Equal(m.v[v].labels, []string{"A", "B"}) },
	} {
		var want []string
		for _, v := range ids {
			if ok(v) {
				want = append(want, vrow(v))
			}
		}
		got, st := read("vertices", where)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: %.300q\nwant %.300q", where, got, want)
		}
		if strings.HasPrefix(where, "_id =") && st.Rows != 1 {
			t.Fatalf("%s read %d rows", where, st.Rows)
		}
	}
	es := m.order(m.edges(func(uint64, df260E) bool { return true }), false)
	e := m.e[es[len(es)/2]]
	for where, ok := range map[string]func(id uint64, e df260E) bool{
		"":                                    func(uint64, df260E) bool { return true },
		fmt.Sprintf("_from = %d", e.from):     func(_ uint64, x df260E) bool { return x.from == e.from },
		fmt.Sprintf("_to = %d", e.to):         func(_ uint64, x df260E) bool { return x.to == e.to },
		fmt.Sprintf("_id = %d", es[3]):        func(id uint64, _ df260E) bool { return id == es[3] },
		fmt.Sprintf("_id = %d", m.next[1]+50): func(uint64, df260E) bool { return false },
		fmt.Sprintf("_from = %d AND _type = '%s'", e.from, e.typ): func(_ uint64, x df260E) bool { return x.from == e.from && x.typ == e.typ },
		fmt.Sprintf("_from = %d AND _type = 'no'", e.from):        func(uint64, df260E) bool { return false },
	} {
		var want []string
		for _, id := range es {
			if x := m.e[id]; ok(id, x) {
				w := ""
				if v, ok := x.props["w"]; ok {
					w = `,"w":` + v
				}
				want = append(want, fmt.Sprintf(`{"_id":%d,"_from":%d,"_type":%q%s}`, id, x.from, x.typ, w))
			}
		}
		if got, _ := read("edges", where, "_id", "_from", "_type", "w"); !slices.Equal(got, want) {
			t.Fatalf("%s: %.300q\nwant %.300q", where, got, want)
		}
	}
	for _, from := range []RelFrom{{Kind: "graph", ID: id}, {Kind: "graph", ID: id, Path: "faces"}, {Kind: "graph", ID: must2(s.RecordsCreate("")).ID, Path: "edges"}} {
		if x, err := s.RelationOpen(from); err == nil {
			x.Close()
			t.Error("opened", from)
		}
	}
}

// Readers of pinned generations, writers, loads, retention and online collection at once: every reader sees a whole graph, and none with an edge that leads nowhere.
func TestDF260Online(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	var ops []string
	for i := range 120 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d}}`, i))
	}
	for i := range 120 { // a ring: every vertex has one edge out and one in, whatever goes and comes
		ops = append(ops, fmt.Sprintf(`{"op":"insert","edge":{"type":"any","from":%d,"to":%d}}`, i, (i+1)%120))
	}
	df260Do(t, s, id, ops...)
	stop, fail := make(chan struct{}), make(chan error, 16)
	var ws, bg sync.WaitGroup
	for w := range 2 {
		ws.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 261))
			for step := range 30 { // a vertex is taken out of the ring and put into it elsewhere
				g, err := s.GraphOpen(id, 0)
				if err != nil {
					fail <- err
					return
				}
				v := uint64(r.IntN(120))
				var in, out, at, after uint64
				err = errors.Join(g.Adjacent(v, GraphAdjacency{Dir: GraphOut, GraphScan: GraphScan{Bare: true}}, func(e *GraphEdge, _ string) error { out = e.To; return nil }),
					g.Adjacent(v, GraphAdjacency{Dir: GraphIn, GraphScan: GraphScan{Bare: true}}, func(e *GraphEdge, _ string) error { in = e.From; return nil }))
				for at = v; at == v || at == in; {
					at = uint64(r.IntN(120))
				}
				var old uint64
				err = errors.Join(err, g.Adjacent(at, GraphAdjacency{Dir: GraphOut, GraphScan: GraphScan{Bare: true}}, func(e *GraphEdge, _ string) error { after, old = e.To, e.ID; return nil }))
				head := g.Root().Gen
				g.Close()
				if err != nil {
					fail <- err
					return
				}
				b := df260Batch(t, fmt.Sprintf(`{"op":"delete","vertex":{"id":%d},"cascade":true}`, v), fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, old),
					fmt.Sprintf(`{"op":"insert","vertex":{"id":%d,"properties":{"s":%q}},"again":true}`, v, strings.Repeat(fmt.Sprint(step), 1500)), fmt.Sprintf(`{"op":"insert","edge":{"type":"any","from":%d,"to":%d}}`, in, out),
					fmt.Sprintf(`{"op":"insert","edge":{"type":"any","from":%d,"to":%d}}`, at, v), fmt.Sprintf(`{"op":"insert","edge":{"type":"any","from":%d,"to":%d}}`, v, after))
				b.Expect = head
				if _, err := s.GraphCommit(id, b); err != nil && !errors.Is(err, errRecordsConflict) {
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
	loop := func(fn func() error) {
		bg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				if err := fn(); err != nil {
					fail <- err
					return
				}
			}
		})
	}
	loop(func() error {
		g, err := s.GraphOpen(id, 0)
		if err != nil {
			return err
		}
		defer g.Close()
		at, n := uint64(7), 0
		for ; n == 0 || at != 7 && n < 1000; n++ { // once round
			if err := g.Adjacent(at, GraphAdjacency{Dir: GraphOut}, func(e *GraphEdge, _ string) error { at = e.To; return nil }); err != nil {
				return err
			}
		}
		if n != 120 {
			return fmt.Errorf("the ring has %d vertices", n)
		}
		return nil
	})
	loop(func() error { // loads, whose nodes have no root until the end
		f, err := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "T"}}}, "")
		if err != nil {
			return err
		}
		i := uint64(0)
		_, err = s.GraphLoad(t.Context(), f.ID, func() (*GraphItem, error) {
			if i++; i > 6000 {
				return nil, nil
			}
			if i%3 == 0 {
				return &GraphItem{Edge: &GraphElement{Type: "T", From: GraphID(i - 1), To: GraphID(i - 2)}}, nil
			}
			id := i
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}, GraphLoadOptions{Memory: 1 << 20})
		if err == nil {
			_, err = s.GraphCheck(f.ID, 0)
		}
		return errors.Join(err, s.RecordsDelete(f.ID))
	})
	loop(func() error {
		if rep, err := s.maintainOnline(t.Context(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
			return fmt.Errorf("%w %+v", err, rep.Issues)
		}
		s.purgeReadCaches()
		return nil
	})
	ws.Wait()
	close(stop)
	bg.Wait()
	close(fail)
	for err := range fail {
		t.Fatal(err)
	}
	must2(s.GraphCheck(id, 0))
	if v := must2(s.Verify(true)); !v.OK() {
		t.Fatalf("verify: %+v", v.Issues)
	}
}

// A batch and a load that are cut before their root has its name leave the graph as it was, and nothing that stays.
func TestDF260Cut(t *testing.T) {
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	df260Do(t, s, id, `{"op":"insert","vertex":{"key":"a"}}`)
	_, want := df260Text(t, s, id, 0)
	batch := df260Batch(t, `{"op":"insert","vertex":{"key":"b","properties":{"s":"`+strings.Repeat("z", 50000)+`"}}}`, `{"op":"insert","edge":{"type":"any","from":"a","to":"b"}}`)
	load := `{"vertex":{"key":"b","properties":{"s":"` + strings.Repeat("z", 50000) + `"}}}` + "\n" + `{"edge":{"type":"any","from":"a","to":"b"}}`
	for _, do := range []func() (*GraphResult, error){func() (*GraphResult, error) { return s.GraphCommit(id, batch) },
		func() (*GraphResult, error) {
			return s.GraphLoad(t.Context(), id, GraphLines(strings.NewReader(load)), GraphLoadOptions{})
		}} {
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
			do()
		}()
		testHook = nil
		s.Close()
		must2(gcCollect(dir, true))
		s = must2(OpenStore(dir))
		if _, now := df260Text(t, s, id, 0); now != want {
			t.Fatal("the cut left something")
		}
		if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
			t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
		}
	}
	a := must2(s.GraphCommit(id, batch)).Root
	must2(s.recordsOp(t.Context(), "POST revert", "id="+id+"&gen=2", nil))
	// What was brought back has passed the IDs: the same elements come again only under new ones.
	b := must2(s.GraphLoad(t.Context(), id, GraphLines(strings.NewReader(load)), GraphLoadOptions{})).Root
	if a.Contents() == b.Contents() || must2(s.GraphCheck(id, 0)).Edges != 1 {
		t.Fatal("IDs were given twice")
	}
	s.Close()
}

const df260ML = `<?xml version="1.0"?><graphml xmlns="http://graphml.graphdrawing.org/xmlns"><desc>x</desc>
<key id="k0" for="node" attr.name="color" attr.type="string"><default>yellow</default></key><key id="k1" for="edge" attr.name="weight" attr.type="double"/>
<key id="k2" for="all" attr.name="ok" attr.type="boolean"/><key id="k3" for="node" attr.name="kind" attr.type="string"/><key id="g" for="graph" attr.name="t" attr.type="int"/>
<graph id="G" edgedefault="undirected"><data key="g">4</data><edge id="e0" source="n0" target="n1"><data key="k1">-INF</data></edge>
<node id="n0"><data key="k0">gr&#xE9;en &amp; blue</data><data key="k3">P:Q</data></node><node id="n1"><data key="k2">1</data></node>
<edge source="n0" target="n1"><data key="k1">1.5</data></edge><edge id="e2" directed="true" source="n1" target="n1"/></graph></graphml>`

// GraphML and edge lists become graphs: parallel edges, loops, keys, defaults, both kinds of edges.
func TestDF260Files(t *testing.T) {
	s := newTestStore(t)
	of := func(text string) func() (io.ReadCloser, error) {
		return func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(text)), nil }
	}
	res, err := s.graphImportAs(t.Context(), newUUIDv7(), of(df260ML), graphFile{Format: "graphml", ML: GraphMLOptions{LabelKey: "kind"}})
	mustOK(t, err)
	got, text := df260Text(t, s, res.Root.ID, 0)
	want := []string{`{"vertex":{"id":0,"key":"n0","labels":["P","Q"],"properties":{"color":"gréen \u0026 blue"}}}`, `{"vertex":{"id":1,"key":"n1","properties":{"color":"yellow","ok":true}}}`,
		`{"edge":{"id":0,"key":"e0","type":"edge","from":0,"to":1,"properties":{"weight":"-Infinity"}}}`, `{"edge":{"id":1,"type":"edge","from":0,"to":1,"properties":{"weight":1.5}}}`, `{"edge":{"id":2,"key":"e2","type":"edge (directed)","from":1,"to":1}}`}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
	again, err := s.graphImportAs(t.Context(), newUUIDv7(), of(text), graphFile{})
	mustOK(t, err)
	if again.Root.Contents() != must2(s.RecordsRootAt(res.Root.ID, 0)).Contents() {
		t.Fatal("the text made another graph")
	}
	before := len(must2(s.Records()))
	for _, bad := range []string{strings.Replace(df260ML, `<node id="n1">`, `<node id="n1"><graph edgedefault="directed"/>`, 1), strings.Replace(df260ML, "</graph>", "<hyperedge/></graph>", 1), strings.Replace(df260ML, `target="n1"/>`, `target="n7"/>`, 1),
		strings.Replace(df260ML, `>1.5<`, `>x<`, 1), strings.Replace(df260ML, `<node id="n1">`, `<node id="n0">`, 1), df260ML[:700], strings.Replace(df260ML, `key="k2"`, `key="k9"`, 1)} {
		if _, err := s.graphImportAs(t.Context(), newUUIDv7(), of(bad), graphFile{Format: "graphml"}); err == nil {
			t.Errorf("taken: %s", bad)
		}
	}
	if _, err := s.graphImportAs(t.Context(), newUUIDv7(), of(text[:len(text)-60]), graphFile{}); err == nil {
		t.Error("a text with a broken end is taken")
	}
	if n := len(must2(s.Records())); n != before {
		t.Fatalf("%d collections left by refused files", n-before)
	}
	id := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	f := graphFile{Format: "pairs", Type: "any", Props: []string{"w"}}
	res, err = s.graphLoadFile(t.Context(), id, of("# a list\n7\t3\t10\n3 7 11\r\n7,3,10\n\n0 0 -1"), f)
	mustOK(t, err)
	if got, _ := df260Text(t, s, id, 0); res.Vertices != 3 || !slices.Equal(got[3:], []string{`{"edge":{"id":3,"type":"any","from":0,"to":0,"properties":{"w":-1}}}`, `{"edge":{"id":1,"type":"any","from":3,"to":7,"properties":{"w":11}}}`,
		`{"edge":{"id":0,"type":"any","from":7,"to":3,"properties":{"w":10}}}`, `{"edge":{"id":2,"type":"any","from":7,"to":3,"properties":{"w":10}}}`}) {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"1 2", "1 x 3", "1 2 3 4", "-1 2 3"} {
		if _, err := s.graphLoadFile(t.Context(), id, of(bad), f); err == nil {
			t.Errorf("taken: %q", bad)
		}
	}
}

// The server, for one owner; another sees nothing of the graph.
func TestDF260Server(t *testing.T) {
	s := newTestStore(t)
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
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(a, "POST", "graph/create", url.Values{"note": {"n"}}, df260SchemaText, 200), &root))
	only := url.Values{"id": {root.ID}}
	on := func(q string) url.Values { return url.Values{"id": {root.ID}, "q": {q}} }
	batch := `{"ops":[{"op":"insert","vertex":{"key":"a","properties":{"n":1}}},{"op":"insert","vertex":{"key":"b"}},{"op":"insert","edge":{"key":"x","type":"any","from":"a","to":"b","properties":{"w":2}}},{"op":"insert","edge":{"type":"und","from":"b","to":"a"}}]}`
	call(a, "POST", "graph/batch", only, batch, 200)
	call(a, "POST", "graph/batch", only, batch, 412)
	call(a, "POST", "graph/batch", only, `{"expect":1,"ops":[{"op":"delete","vertex":{"id":9}}]}`, 409)
	call(a, "POST", "graph/batch", only, `{"ops":[{"op":"delete","vertex":{}}]}`, 400)
	call(a, "POST", "batch", only, `{"ops":[{"op":"put","key":"a","value":"2"}]}`, 409)
	call(a, "POST", "graph/load", url.Values{"id": {root.ID}, "format": {"pairs"}, "type": {"any"}}, "50 51\n51 50\n", 200)
	has := func(got []byte, want string) {
		t.Helper()
		if !bytes.Contains(got, []byte(want)) {
			t.Fatalf("%s\nlacks %s", got, want)
		}
	}
	has(call(a, "GET", "graph/get", on(`{"vertices":["a",77],"edges":["x"]}`), "", 200), `"vertices":[{"id":0,"key":"a","properties":{"n":1}},null],"edges":[{"id":0,"key":"x","type":"any","from":0,"to":1,"properties":{"w":2}}]`)
	has(call(a, "GET", "graph/adjacent", on(`{"vertex":"a","dir":"in","fields":[]}`), "", 200), `"edges":[{"id":1,"type":"und","from":1,"to":0}]`)
	has(call(a, "GET", "graph/adjacent", on(`{"vertex":"a","dir":"both","count":true}`), "", 200), `"count":2`)
	has(call(a, "GET", "graph/diff", url.Values{"id": {root.ID}, "gen": {"2"}}, "", 200), `"changes":[{"vertex":{"to":{"id":50}}},{"vertex":{"to":{"id":51}}},{"edge":{"to":{"id":2,"type":"any","from":50,"to":51}}}`)
	has(call(a, "GET", "graph/show", only, "", 200), `"next_vertex":52,"next_edge":4,"note":"n"`)
	has(call(a, "POST", "relation", nil, `{"version":1,"from":{"kind":"graph","id":"`+root.ID+`","path":"vertices"},"select":["_key"],"where":{"op":"eq","args":[{"field":"n"},{"value":1}]}}`, 200), `"rows":[{"_key":"a"}]`)
	// Pages are of the generation that the first was of.
	var page GraphReply
	var ids []string
	for after := ""; ; after = page.Next {
		page = GraphReply{}
		mustOK(t, json.Unmarshal(call(a, "GET", "graph/scan", on(fmt.Sprintf(`{"of":"vertices","limit":1,"fields":[],"after":%q}`, after)), "", 200), &page))
		for _, v := range page.Vertices {
			ids = append(ids, string(v))
		}
		if len(ids) == 1 {
			call(a, "POST", "graph/batch", only, `{"ops":[{"op":"delete","vertex":{"id":51},"cascade":true}]}`, 200)
			call(a, "GET", "graph/scan", on(fmt.Sprintf(`{"of":"edges","limit":1,"fields":[],"after":%q}`, page.Next)), "", 400)
		}
		if page.Next == "" {
			break
		}
	}
	if len(ids) != 4 || ids[3] != `{"id":51}` {
		t.Fatal(ids)
	}
	text := call(a, "GET", "graph/export", only, "", 200)
	var made GraphResult
	mustOK(t, json.Unmarshal(call(b, "POST", "graph/import", nil, string(text), 200), &made))
	if made.Vertices != 3 || made.Edges != 2 || s.ownerOf("records", made.Root.ID).rec.Name != "two" {
		t.Fatalf("%+v", made)
	}
	call(a, "GET", "graph/check", only, "", 200)
	call(a, "GET", "graph/scan", on(`{"of":"faces"}`), "", 400)
	call(a, "GET", "graph/adjacent", on(`{"vertex":900}`), "", 404)
	for _, op := range []string{"GET graph/show", "GET graph/get", "GET graph/scan", "GET graph/adjacent", "GET graph/diff", "GET graph/check", "GET graph/export", "POST graph/batch", "POST graph/load"} {
		m, p, _ := strings.Cut(op, " ")
		call(b, m, p, only, batch, 404)
	}
	call(b, "GET", "graph/diff", url.Values{"id": {made.Root.ID}, "to_id": {root.ID}}, "", 404)
	call(b, "POST", "relation", nil, `{"version":1,"from":{"kind":"graph","id":"`+root.ID+`","path":"vertices"}}`, 404)
}

func TestDF260CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	dir := filepath.Join(t.TempDir(), "s")
	tmp := t.TempDir()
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
	mustOK(t, json.Unmarshal([]byte(run(true, "create", file("s.json", df260SchemaText))), &root))
	id := root.ID
	run(true, "batch", id, file("b", "{\"op\":\"insert\",\"vertex\":{\"key\":\"a\",\"properties\":{\"n\":4}}}\n\n{\"op\":\"insert\",\"edge\":{\"type\":\"any\",\"from\":\"a\",\"to\":{\"op\":0}}}\n"), "-note", "x")
	run(false, "batch", id, file("c", `{"op":"delete","vertex":{"key":"a"}}`))
	run(true, "load", id, file("p", "5 6\n6 5\n5 6\n"), "-format", "pairs", "-type", "und")
	if got := run(true, "vertex", id, `"a"`); got != `{"id":0,"key":"a","properties":{"n":4}}`+"\n" {
		t.Fatal(got)
	}
	if got := run(true, "adjacent", id, "5", "-limit", "2", "-fields", "-"); got != `{"id":1,"type":"und","from":5,"to":6}`+"\n"+`{"id":3,"type":"und","from":5,"to":6}`+"\n" {
		t.Fatal(got)
	}
	if got := run(true, "adjacent", id, "a", "-key", "-dir", "both", "-count"); got != "1\n" {
		t.Fatal(got)
	}
	run(false, "vertex", id, "99")
	if got := run(true, "diff", id, "-gen", "2"); strings.Count(got, "\n") != 5 {
		t.Fatal(got)
	}
	run(true, "evolve", id, file("e", `{"labels":[{"name":"New"}]}`))
	run(true, "batch", id, file("f", `{"op":"update","vertex":{"id":6,"labels":["New"]}}`))
	if got := run(true, "vertices", id, "-label", "New"); got != `{"id":6,"labels":["New"]}`+"\n" {
		t.Fatal(got)
	}
	run(true, "check", id)
	out := filepath.Join(tmp, "out")
	run(true, "export", id, "-out", out)
	var made GraphResult
	mustOK(t, json.Unmarshal([]byte(run(true, "import", out)), &made))
	if a := run(true, "export", made.Root.ID); a != string(must2(os.ReadFile(out))) || strings.Count(run(true, "edges", made.Root.ID), "\n") != 4 || strings.Count(run(true, "vertices", id), "\n") != 3 {
		t.Fatal(a)
	}
	run(false, "show", newUUIDv7())
}

// What is read of bytes from elsewhere: a record of an element, a key, a note. Whatever is taken is written the same again.
func FuzzDF260Decode(f *testing.F) {
	f.Add([]byte{2, 1, 3, 4, 'a', 'b', 'c', 1, 0})
	f.Add([]byte("\x30\x21\x05\x21\x01\x20\x22\x01\x02"))
	f.Add([]byte(gphNote + "5 6 1 2\nnote"))
	f.Fuzz(func(t *testing.T, b []byte) {
		for side := range 2 {
			if l, k, row, err := gphTakeHead(side, b, nil); err == nil {
				if again := append(gphAppendHead(nil, side, l, k), row...); !bytes.Equal(again, b) && len(binary.AppendUvarint(nil, 1)) == 1 && !df260Loose(b) {
					t.Fatalf("%x is read, and written as %x", b, again)
				}
			}
		}
		if len(b) > 0 && (b[0] == gphPartEdge[0] || b[0] == gphPartIn[0]) {
			if l, err := gphLinkOf(string(b)); err == nil && l.key() != string(b) && l.in() != string(b) {
				t.Fatalf("key %x", b)
			}
		}
		if st, err := gphParseNote(string(b)); err == nil && st.note() != string(b) {
			t.Fatalf("note %q", b)
		}
	})
}

// df260Loose: a length or number longer than it has to be, which the reader of uvarints may refuse or not; graphAdmit compares bytes.
func df260Loose(b []byte) bool {
	for i := 1; i < len(b); i++ {
		if b[i] == 0 && b[i-1] >= 0x80 {
			return true
		}
	}
	return false
}
