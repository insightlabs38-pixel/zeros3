package main

// Tests of section 16zz24 (DF262): traversals.
import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ---- a model: edges in a slice and searches by trying ---------------------------------------------------------------------

type df262Edge struct {
	n        int // a number of its own
	src, dst int
	kind     string
	w        int64
	p        int // -1: null
	id       string
	at       int // its place by ID
}

type df262Model struct {
	edges []df262Edge // by ID
	color map[int]string
	zones int  // >0: a vertex is (zone, number)
	text  bool // a vertex is a text, of which many begin with another one
}

// df262Name is a text for a vertex: "a", "a\x00", "a\x00\x00", "b", ...
func df262Name(v int) string { return string(rune('a'+v/3)) + strings.Repeat("\x00", v%3) }

func (m *df262Model) vertex(v int) string {
	if m.zones > 0 {
		return fmt.Sprintf(`["z%d",%d]`, v%m.zones, v)
	}
	if m.text {
		b, _ := json.Marshal(df262Name(v))
		return string(b)
	}
	return strconv.Itoa(v)
}

func (m *df262Model) vcmp(a, b int) int {
	if m.zones > 0 {
		return cmp.Or(a%m.zones-b%m.zones, a-b)
	}
	return a - b
}

type df262Step struct {
	dir   string
	kinds []string
	least int64 // w >= least
	p     int   // p <> this, where null is no; -1: not asked
	color string
	min   int
	max   int // -1: any
}

func (s df262Step) json(many bool) map[string]any {
	j := map[string]any{"direction": s.dir}
	if s.kinds != nil {
		j["labels"] = s.kinds
	}
	var and []any
	if s.least > 0 {
		and = append(and, map[string]any{"op": "ge", "args": []any{map[string]any{"field": "w"}, map[string]any{"value": s.least}}})
	}
	if s.p >= 0 {
		and = append(and, map[string]any{"op": "ne", "args": []any{map[string]any{"field": "p"}, map[string]any{"value": s.p}}})
	}
	if len(and) == 1 {
		j["where"] = and[0]
	} else if len(and) > 1 {
		j["where"] = map[string]any{"op": "and", "args": and}
	}
	if s.color != "" {
		j["vertex"] = map[string]any{"op": "ne", "args": []any{map[string]any{"field": "color"}, map[string]any{"value": s.color}}}
	}
	if many {
		j["min"], j["max"] = s.min, s.max
	}
	return j
}

type df262Hop struct {
	e    *df262Edge
	to   int
	back bool
}

// hops are the edges that a step may take from v, by ID.
func (m *df262Model) hops(s df262Step, v int) (out []df262Hop) {
	for i := range m.edges {
		e := &m.edges[i]
		if s.kinds != nil && !slices.Contains(s.kinds, e.kind) || e.w < s.least || s.p >= 0 && (e.p < 0 || e.p == s.p) {
			continue
		}
		enter := func(to int) bool { return s.color == "" || m.color[to] != "" && m.color[to] != s.color }
		if e.src == v && s.dir != "in" && enter(e.dst) {
			out = append(out, df262Hop{e, e.dst, false})
		}
		if e.dst == v && s.dir != "out" && !(s.dir == "both" && e.src == v) && enter(e.src) {
			out = append(out, df262Hop{e, e.src, e.src != e.dst})
		}
	}
	return out
}

type df262Path struct {
	from int
	hops []df262Hop
	cost int64
}

func (p df262Path) end() int {
	if len(p.hops) == 0 {
		return p.from
	}
	return p.hops[len(p.hops)-1].to
}

func (m *df262Model) less(a, b df262Path, weighted bool) bool {
	if weighted && a.cost != b.cost {
		return a.cost < b.cost
	}
	if len(a.hops) != len(b.hops) {
		return len(a.hops) < len(b.hops)
	}
	return m.before(a, b) < 0
}

// before is the order of paths by first vertex, then edges.
func (m *df262Model) before(a, b df262Path) int {
	return cmp.Or(m.vcmp(a.from, b.from), slices.CompareFunc(a.hops, b.hops, func(x, y df262Hop) int { return x.e.at - y.e.at }))
}

// best are the least paths to every vertex: whole paths are made better until none gets better.
func (m *df262Model) best(s df262Step, from []int, weighted bool) map[int]df262Path {
	out := map[int]df262Path{}
	for _, v := range from {
		out[v] = df262Path{from: v}
	}
	for again := true; again; {
		again = false
		for v, p := range out {
			for _, h := range m.hops(s, v) {
				q := df262Path{p.from, append(slices.Clip(slices.Clone(p.hops)), h), p.cost + h.e.w}
				if had, ok := out[h.to]; !ok || m.less(q, had, weighted) {
					out[h.to] = q
					again = true
				}
			}
		}
	}
	return out
}

func (m *df262Model) line(p df262Path, weighted bool) string {
	var v, e, b []string
	v = append(v, m.vertex(p.from))
	for i, h := range p.hops {
		v, e = append(v, m.vertex(h.to)), append(e, h.e.id)
		if h.back {
			b = append(b, strconv.Itoa(i))
		}
	}
	s := fmt.Sprintf(`{"vertices":[%s],"edges":[%s],"length":%d`, strings.Join(v, ","), strings.Join(e, ","), len(p.hops))
	if b != nil {
		s += `,"against":[` + strings.Join(b, ",") + "]"
	}
	if weighted {
		s += fmt.Sprintf(`,"cost":%d`, p.cost)
	}
	return s + "}"
}

// fits says whether hops are steps of a pattern from step i on, of which n were taken.
func (m *df262Model) fits(steps []df262Step, hops []df262Hop, v, i, n int) bool {
	if i == len(steps) {
		return len(hops) == 0
	}
	s := steps[i]
	if n >= s.min && m.fits(steps, hops, v, i+1, 0) {
		return true
	}
	if len(hops) == 0 || s.max >= 0 && n >= s.max {
		return false
	}
	return slices.Contains(m.hops(s, v), hops[0]) && m.fits(steps, hops[1:], hops[0].to, i, n+1)
}

func (m *df262Model) walks(steps []df262Step, from, to []int, unique string) (out []df262Path) {
	most := 0
	for _, s := range steps {
		if s.max < 0 {
			most = 1 << 30
			break
		}
		most += s.max
	}
	var all []df262Step // any step, for what may come next
	all = steps
	var walk func(p df262Path)
	walk = func(p df262Path) {
		if (len(to) == 0 || slices.Contains(to, p.end())) && m.fits(steps, p.hops, p.from, 0, 0) {
			out = append(out, df262Path{p.from, slices.Clone(p.hops), 0})
		}
		if len(p.hops) >= most {
			return
		}
		var next []df262Hop
		for _, s := range all {
			for _, h := range m.hops(s, p.end()) {
				if !slices.Contains(next, h) {
					next = append(next, h)
				}
			}
		}
		slices.SortFunc(next, func(a, b df262Hop) int { return a.e.at - b.e.at })
		for _, h := range next {
			if unique == "edge" && slices.ContainsFunc(p.hops, func(x df262Hop) bool { return x.e == h.e }) ||
				unique == "vertex" && (h.to == p.from || slices.ContainsFunc(p.hops, func(x df262Hop) bool { return x.to == h.to })) {
				continue
			}
			walk(df262Path{p.from, append(slices.Clip(p.hops), h), 0})
		}
	}
	from = slices.Clone(from)
	slices.SortFunc(from, m.vcmp)
	for _, v := range slices.Compact(from) {
		walk(df262Path{from: v})
	}
	return out
}

// ---- graphs in a store ------------------------------------------------------------------------------------------------------

func df262Typed(t *testing.T, s *Store, schema string, batches ...[]string) string {
	t.Helper()
	root, err := s.TypedCreate(df244Schema(t, schema), "")
	mustOK(t, err)
	for _, ops := range batches {
		b := TypedBatch{}
		for _, o := range ops {
			b.Raw = append(b.Raw, json.RawMessage(o))
		}
		_, err := s.TypedCommit(root.ID, &b)
		mustOK(t, err)
	}
	return root.ID
}

func df262Index(t *testing.T, s *Store, id string, fields, include []string) string {
	t.Helper()
	d := IndexDef{Source: id}
	for _, f := range fields {
		d.Fields = append(d.Fields, IndexField{Path: strings.TrimSuffix(f, ":desc"), Desc: strings.HasSuffix(f, ":desc")})
	}
	for _, f := range include {
		d.Include = append(d.Include, IndexField{Path: f})
	}
	r, err := s.IndexCreate(d, IndexRefreshOptions{})
	mustOK(t, err)
	return r.ID
}

// df262Put makes a graph in one of several forms, with a past: edges that are gone again, and indexes that were refreshed since.
func df262Put(t *testing.T, s *Store, r *rand.Rand, form string, m *df262Model) (g TraverseGraph) {
	t.Helper()
	null := func(p int) string {
		if p < 0 {
			return "null"
		}
		return strconv.Itoa(p)
	}
	g = TraverseGraph{Source: []string{"src"}, Target: []string{"dst"}, Label: "kind"}
	num := func(e *df262Edge) string { return strconv.Itoa(1000 - 7*e.n) }
	id := num
	order := func(a, b *df262Edge) int { return b.n - a.n }
	schema := `{"fields":[{"name":"eid","type":"int32"},{"name":"src","type":"int32"},{"name":"dst","type":"int64"},{"name":"kind","type":"text"},{"name":"w","type":"int32"},{"name":"p","type":"int64","nullable":true}],"key":["eid"]}`
	row := func(e *df262Edge) string {
		return fmt.Sprintf(`{"eid":%s,"src":%d,"dst":%d,"kind":%q,"w":%d,"p":%s}`, num(e), e.src, e.dst, e.kind, e.w, null(e.p))
	}
	switch form {
	case "keys", "label", "load":
		key := `["src","dst","kind","eid"]`
		id = func(e *df262Edge) string { return fmt.Sprintf(`[%d,%d,%q,%d]`, e.src, e.dst, e.kind, 1000-7*e.n) }
		order = func(a, b *df262Edge) int {
			return cmp.Or(a.src-b.src, a.dst-b.dst, strings.Compare(a.kind, b.kind), b.n-a.n)
		}
		if form == "label" {
			key = `["src","kind","dst","eid"]`
			id = func(e *df262Edge) string { return fmt.Sprintf(`[%d,%q,%d,%d]`, e.src, e.kind, e.dst, 1000-7*e.n) }
			order = func(a, b *df262Edge) int {
				return cmp.Or(a.src-b.src, strings.Compare(a.kind, b.kind), a.dst-b.dst, b.n-a.n)
			}
		}
		schema = strings.Replace(schema, `["eid"]`, key, 1)
	case "zones":
		m.zones = 3
		g.Source, g.Target = []string{"sz", "src"}, []string{"dz", "dst"}
		schema = strings.Replace(schema, `{"name":"src"`, `{"name":"sz","type":"text"},{"name":"dz","type":"text"},{"name":"src"`, 1)
		row = func(e *df262Edge) string {
			return fmt.Sprintf(`{"eid":%s,"src":%d,"dst":%d,"kind":%q,"w":%d,"p":%s,"sz":"z%d","dz":"z%d"}`, num(e), e.src, e.dst, e.kind, e.w, null(e.p), e.src%3, e.dst%3)
		}
	case "text":
		m.text = true
		schema = strings.Replace(strings.Replace(strings.Replace(schema, `"src","type":"int32"`, `"src","type":"text"`, 1), `"dst","type":"int64"`, `"dst","type":"text"`, 1), `["eid"]`, `["src","eid"]`, 1)
		id = func(e *df262Edge) string { return fmt.Sprintf(`[%s,%s]`, m.vertex(e.src), num(e)) }
		order = func(a, b *df262Edge) int { return cmp.Or(a.src-b.src, b.n-a.n) }
		row = func(e *df262Edge) string {
			return fmt.Sprintf(`{"eid":%s,"src":%s,"dst":%s,"kind":%q,"w":%d,"p":%s}`, num(e), m.vertex(e.src), m.vertex(e.dst), e.kind, e.w, null(e.p))
		}
	case "json":
		id = func(e *df262Edge) string { return fmt.Sprintf(`"e%04d"`, 1000-7*e.n) }
	}
	for i := range m.edges {
		m.edges[i].id = id(&m.edges[i])
	}
	slices.SortFunc(m.edges, func(a, b df262Edge) int { return order(&a, &b) })
	for i := range m.edges {
		m.edges[i].at = i
	}
	// what was there before: some of the edges, and others
	var first, then []string
	for i := range m.edges {
		if op := `{"op":"put","row":` + row(&m.edges[i]) + `}`; r.IntN(2) == 0 {
			first = append(first, op)
		} else {
			then = append(then, op)
		}
	}
	for i := range 4 {
		e := df262Edge{n: 100 + i, src: r.IntN(6), dst: r.IntN(6), kind: "a", p: -1}
		first = append(first, `{"op":"put","row":`+row(&e)+`}`)
		key := "[" + num(&e) + "]"
		if form == "keys" || form == "label" || form == "load" || form == "text" {
			key = id(&e)
		}
		then = append(then, `{"op":"delete","key":`+key+`}`)
	}
	g.Edges = RelFrom{Kind: "records"}
	if form == "json" {
		root := must2(s.RecordsCreate(""))
		b := &RecordBatch{}
		for i := range m.edges {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: strings.Trim(m.edges[i].id, `"`), Value: []byte(row(&m.edges[i]))})
		}
		must2(s.RecordsCommit(root.ID, b))
		g.Edges.ID = root.ID
		mustOK(t, json.Unmarshal([]byte(`[{"name":"id","type":"text","key":1},{"name":"src","type":"int32"},{"name":"dst","type":"int64"},{"name":"kind","type":"text"},{"name":"w","type":"int32"},{"name":"p","type":"int64"}]`), &g.Edges.Fields))
	} else {
		g.Edges.ID = df262Typed(t, s, schema, first)
		var ix []string
		switch form {
		case "keys":
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"w", "dst"}, nil), df262Index(t, s, g.Edges.ID, []string{"dst"}, []string{"w", "p"})}
		case "label":
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"dst:desc"}, nil)}
			if r.IntN(3) > 0 {
				ix = append(ix, df262Index(t, s, g.Edges.ID, []string{"dst", "kind"}, nil))
			}
		case "text":
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"dst", "src"}, []string{"w"})}
		case "ids":
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"dst"}, []string{"src", "w"}), df262Index(t, s, g.Edges.ID, []string{"src", "kind"}, nil)}
		case "zones":
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"dz", "dst", "kind"}, nil), df262Index(t, s, g.Edges.ID, []string{"sz", "src", "w"}, []string{"dst", "dz"})}
		}
		b := TypedBatch{}
		for _, o := range then {
			b.Raw = append(b.Raw, json.RawMessage(o))
		}
		_, err := s.TypedCommit(g.Edges.ID, &b)
		mustOK(t, err)
		for _, x := range ix {
			_, err := s.IndexRefresh(x, IndexRefreshOptions{Rebuild: r.IntN(2) == 0})
			mustOK(t, err)
		}
	}
	vs, key := `{"fields":[{"name":"id","type":"int32"},{"name":"color","type":"text","nullable":true}],"key":["id"]}`, ""
	if m.zones > 0 {
		vs = `{"fields":[{"name":"zone","type":"text"},{"name":"id","type":"int32"},{"name":"color","type":"text","nullable":true}],"key":["zone","id"]}`
	}
	if m.text {
		vs = strings.Replace(vs, "int32", "text", 1)
	}
	name := strconv.Itoa
	if m.text {
		name = m.vertex
	}
	var rows []string
	for v, c := range m.color {
		if m.zones > 0 {
			key = fmt.Sprintf(`"zone":"z%d",`, v%m.zones)
		}
		color := "null"
		if c != "" {
			color = strconv.Quote(c)
		}
		rows = append(rows, fmt.Sprintf(`{"op":"put","row":{%s"id":%s,"color":%s}}`, key, name(v), color))
	}
	g.Vertices = &RelFrom{Kind: "records", ID: df262Typed(t, s, vs, rows)}
	return g
}

func df262Random(r *rand.Rand, vertices, edges int) *df262Model {
	m := &df262Model{color: map[int]string{}}
	for v := range vertices {
		m.color[v] = []string{"red", "blue", "green", ""}[r.IntN(4)]
	}
	for i := range edges {
		e := df262Edge{n: i, src: r.IntN(vertices), dst: r.IntN(vertices), kind: string(rune('a' + r.IntN(3))), w: int64(r.IntN(4)), p: r.IntN(4) - 1}
		if r.IntN(4) == 0 && i > 0 { // beside another one
			e.src, e.dst = m.edges[i-1].src, m.edges[i-1].dst
		}
		m.edges = append(m.edges, e)
	}
	return m
}

type df262Answer struct {
	rows []string
	head *TraverseHead
	end  *TraverseEnd
}

func df262Ask(ctx context.Context, s *Store, q any) (a df262Answer, err error) {
	b, err := json.Marshal(q)
	if err != nil {
		return a, err
	}
	req := &TraverseRequest{}
	if err := exactJSON(b, req); err != nil {
		return a, err
	}
	a.end, err = s.Traverse(ctx, req, func(h *TraverseHead) error { a.head = h; return nil }, func(b []byte) error {
		if !json.Valid(b) {
			return fmt.Errorf("no JSON: %s", b)
		}
		a.rows = append(a.rows, string(b))
		return nil
	})
	return a, err
}

func df262Steps(r *rand.Rand) df262Step {
	s := df262Step{dir: []string{"out", "out", "in", "both"}[r.IntN(4)], p: -1, min: 1, max: 1}
	if r.IntN(3) == 0 {
		s.kinds = [][]string{{"a"}, {"c", "a"}, {"b"}, {"zz"}}[r.IntN(4)]
	}
	if r.IntN(3) == 0 {
		s.least = int64(1 + r.IntN(2))
	}
	if r.IntN(4) == 0 {
		s.p = r.IntN(3)
	}
	if r.IntN(3) == 0 {
		s.color = []string{"red", "blue"}[r.IntN(2)]
	}
	return s
}

// Random graphs in each form, random questions, every way, against the model: rows, witnesses, order and ends.
func TestDF262Model(t *testing.T) {
	for _, form := range []string{"keys", "label", "load", "ids", "zones", "text", "json"} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			df262Check(t, form, 6, false)
		})
	}
}

// Graphs in which nearly everything is a tie, between several ends: few vertices, many edges, weights of 0 and 1.
func TestDF262Ties(t *testing.T) {
	for form, seeds := range map[string]uint64{"ids": 20, "keys": 5} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			df262Check(t, form, seeds, true)
		})
	}
}

// Indexes whose newest postings lie beside the base.
func TestDF262Runs(t *testing.T) {
	fold, over := idxFoldBytes, idxRebuild
	idxFoldBytes, idxRebuild = -1, 1e9
	defer func() { idxFoldBytes, idxRebuild = fold, over }()
	for _, form := range []string{"ids", "label", "zones"} {
		df262Check(t, form, 3, false)
	}
}

func df262Check(t *testing.T, form string, seeds uint64, ties bool) {
	if n, err := strconv.ParseUint(os.Getenv("ZEROS3_DF262_SEEDS"), 10, 64); err == nil {
		seeds = n
	}
	runs := 0
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 262))
		s := newTestStore(t)
		m := df262Random(r, 5+r.IntN(4), 6+r.IntN(12))
		ends, questions := 2, 60
		if ties {
			m = df262Random(r, 6+r.IntN(3), 16+r.IntN(10))
			for i := range m.edges {
				m.edges[i].w = int64(r.IntN(3) / 2)
			}
			ends, questions = 4, 30
		}
		g := df262Put(t, s, r, form, m)
		if idxFoldBytes < 0 {
			src := must2(s.TraverseOpen(g)).(*trvRecords)
			for _, ix := range src.ix {
				if ix != nil {
					runs += len(ix.st.Runs)
				}
			}
			mustOK(t, src.Close())
		}
		n := len(m.color)
		pick := func(k int) (out []int) {
			for range k {
				out = append(out, r.IntN(n))
			}
			return out
		}
		names := func(l []int) (out []json.RawMessage) {
			for _, v := range l {
				out = append(out, json.RawMessage(m.vertex(v)))
			}
			return out
		}
		for i := range questions {
			from, to, step := pick(1+r.IntN(ends)), pick(1+r.IntN(ends)), df262Steps(r)
			if ties {
				i = 1 + i%2
				step.color, step.kinds, step.least, step.p = "", nil, 0, -1
			}
			q := map[string]any{"graph": g, "from": names(from)}
			var want []string
			end := "exhausted"
			check := func(what string) {
				t.Helper()
				a, err := df262Ask(t.Context(), s, q)
				if err != nil || !slices.Equal(a.rows, want) || a.end.End != end || a.end.Rows != int64(len(want)) {
					b, _ := json.Marshal(q)
					t.Fatalf("%s %d %d %s: %v, end %+v, want %s\n got %s\nwant %s\n%s\nedges %+v\ncolors %v", form, seed, i, what, err, a.end, end, strings.Join(a.rows, "\n     "), strings.Join(want, "\n     "), b, m.edges, m.color)
				}
			}
			switch i % 4 {
			case 0: // reach
				weighted := r.IntN(2) == 0
				best := m.best(step, from, weighted)
				var l []df262Path
				most, over := int64(r.IntN(5)), false
				for _, p := range best {
					if at := int64(len(p.hops)); !weighted && at > most || weighted && p.cost > most {
						over = true
						continue
					}
					l = append(l, p)
				}
				slices.SortFunc(l, func(a, b df262Path) int {
					return cmp.Or(cmp.Compare(a.cost*int64(b2i(weighted)), b.cost*int64(b2i(weighted))), len(a.hops)-len(b.hops), m.vcmp(a.end(), b.end()))
				})
				deepest := 0
				for _, p := range l {
					line := fmt.Sprintf(`{"vertex":%s,"depth":%d`, m.vertex(p.end()), len(p.hops))
					deepest = len(p.hops)
					if weighted {
						line += fmt.Sprintf(`,"cost":%d`, p.cost)
					}
					if n := len(p.hops); n > 0 {
						h, u := p.hops[n-1], p.from
						if n > 1 {
							u = p.hops[n-2].to
						}
						if line += fmt.Sprintf(`,"before":%s,"edge":%s`, m.vertex(u), h.e.id); h.back {
							line += `,"against":true`
						}
						line += fmt.Sprintf(`,"edge_fields":{"w":%d}`, h.e.w)
					}
					color := "null"
					if c := m.color[p.end()]; c != "" {
						color = strconv.Quote(c)
					}
					want = append(want, line+`,"vertex_fields":{"color":`+color+`}}`)
				}
				q["find"], q["step"], q["witness"], q["edge_fields"], q["vertex_fields"] = "reach", step.json(false), true, []string{"w"}, []string{"color"}
				if weighted {
					q["weight"], q["max_cost"] = map[string]any{"field": "w"}, most
					if over {
						end = "max_cost"
					}
				} else if q["max_depth"] = most; over || deepest == int(most) { // it does not look whether the last ones have edges
					end = "max_depth"
				}
				check("reach")
			case 1, 2: // path
				weighted := i%4 == 2
				var best *df262Path
				for v, p := range m.best(step, from, weighted) {
					if slices.Contains(to, v) && (best == nil || m.less(p, *best, weighted)) {
						best = &p
					}
				}
				q["find"], q["step"], q["to"] = "path", step.json(false), names(to)
				if weighted {
					q["weight"] = map[string]any{"field": "w"}
				}
				if best != nil {
					end = "found"
					want = []string{m.line(*best, weighted)}
				}
				for _, way := range []string{"one", "both", ""} {
					q["way"] = way
					check("path " + way)
				}
				if best == nil {
					continue
				}
				bound := "max_depth"
				if weighted {
					bound = "max_cost"
				}
				least := int64(len(best.hops))
				if weighted {
					least = best.cost
				}
				q[bound] = least
				for _, q["way"] = range []string{"one", "both"} {
					check("path, just so far")
				}
				if least > 0 {
					q[bound] = least - 1
					end, want = bound, nil
					for _, q["way"] = range []string{"one", "both"} {
						a, err := df262Ask(t.Context(), s, q)
						if err != nil || len(a.rows) != 0 || a.end.End != bound {
							t.Fatalf("%s %d %d: a path of %d within %d: %v, %+v, %v", form, seed, i, least, least-1, a.rows, a.end, err)
						}
					}
				}
				if weighted {
					continue
				}
				delete(q, bound)
				same := step
				same.min, same.max = len(best.hops), max(1, len(best.hops))
				var all []df262Path
				for _, p := range m.walks([]df262Step{same}, from, to, "none") {
					if len(p.hops) == len(best.hops) {
						all = append(all, p)
					}
				}
				want = nil
				for _, p := range all {
					want = append(want, m.line(p, false))
				}
				q["all"], end = true, "found"
				for _, q["way"] = range []string{"one", "both"} {
					check("all paths")
					a, _ := df262Ask(t.Context(), s, q)
					if a.end.Count != strconv.Itoa(len(all)) {
						t.Fatalf("%s %d %d: %s paths counted, not %d", form, seed, i, a.end.Count, len(all))
					}
				}
				q["limit"] = 1
				end, want = "limit", want[:1]
				check("first path")
			case 3: // walks
				unique := []string{"edge", "vertex", "none"}[r.IntN(3)]
				steps := []df262Step{step}
				for range r.IntN(3) {
					steps = append(steps, df262Steps(r))
				}
				var js []any
				for k := range steps {
					steps[k].min = r.IntN(3)
					if steps[k].max = max(1, steps[k].min+r.IntN(2)); unique == "vertex" && r.IntN(3) == 0 {
						steps[k].max = -1
					}
					js = append(js, steps[k].json(true))
				}
				q["find"], q["steps"], q["unique"] = "walks", js, unique
				if r.IntN(2) == 0 {
					to = nil
				} else {
					q["to"] = names(to)
				}
				l := m.walks(steps, from, to, unique)
				if len(l) > 300 {
					l, end = l[:300], "limit"
					q["limit"] = 300
				}
				for _, p := range l {
					want = append(want, m.line(p, false))
				}
				check("walks")
			}
		}
	}
	if idxFoldBytes < 0 && runs == 0 {
		t.Error("no index has a run")
	}
}

// ---- published graphs, judged by NetworkX ---------------------------------------------------------------------------------------

type df262Golden struct {
	Edges, Vertices int
	Pairs           []struct {
		From, To, Count   int
		Edges, Own, Stops *int
		Km                float64
	}
	Reach []struct {
		From          int
		Out, In, Both []int
		Within        int
		Far           float64
	}
	Walks []struct{ From, To, Simple int }
}

// df262Flights are OpenFlights' routes (testdata/df262, code/golden.py) as a file of a tree, and as typed collections with an index.
func df262Flights(t *testing.T, s *Store) (golden df262Golden, file, typed TraverseGraph) {
	t.Helper()
	b, err := os.ReadFile("testdata/df262/golden.json")
	mustOK(t, err)
	mustOK(t, json.Unmarshal(b, &golden))
	dir := t.TempDir()
	for _, name := range []string{"routes.parquet", "airports.parquet"} {
		b, err := os.ReadFile("testdata/df262/" + name)
		mustOK(t, err)
		mustOK(t, os.WriteFile(filepath.Join(dir, name), b, 0o644))
	}
	tree := must2(s.FileTreeCreate())
	tr := must2(s.FileTreeOpen(tree.Tree, 0))
	_, err = tr.SyncDir(dir, "", FileTreeSyncOptions{})
	mustOK(t, err)
	must2(tr.Commit())
	mustOK(t, tr.Close())
	load := func(name, schema string) string {
		rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: tree.Tree, Path: name}))
		defer rel.Close()
		var cols []string
		for _, f := range rel.Fields() {
			cols = append(cols, f.Name)
		}
		op := must2(rel.Scan(RelScanOptions{Columns: cols}))
		defer op.Close()
		var ops []string
		for n := 0; ; {
			b, err := op.Next(t.Context())
			mustOK(t, err)
			if b == nil {
				break
			}
			for _, r := range b.Places() {
				row := fmt.Sprintf(`{"op":"insert","row":{"n":%d`, n)
				if n++; name == "airports.parquet" {
					row = `{"op":"insert","row":{"x":0`
				}
				for i, f := range rel.Fields() {
					v := b.Cols[i].Value(f.Type, r)
					row += `,"` + f.Name + `":` + string(f.Type.appendJSON(nil, &v))
				}
				ops = append(ops, row+"}}")
			}
		}
		return df262Typed(t, s, schema, ops)
	}
	file = TraverseGraph{Edges: RelFrom{Kind: "tree", ID: tree.Tree, Path: "routes.parquet"}, Source: []string{"src"}, Target: []string{"dst"}, Label: "airline"}
	typed = file
	typed.Edges = RelFrom{Kind: "records", ID: load("routes.parquet", `{"fields":[{"name":"src","type":"int32"},{"name":"dst","type":"int32"},{"name":"n","type":"int32"},{"name":"airline","type":"text"},{"name":"share","type":"bool"},{"name":"stops","type":"int32"},{"name":"km","type":"float64"}],"key":["src","dst","n"]}`)}
	typed.Vertices = &RelFrom{Kind: "records", ID: load("airports.parquet", `{"fields":[{"name":"id","type":"int32"},{"name":"country","type":"text"},{"name":"x","type":"int32"}],"key":["id"]}`)}
	df262Index(t, s, typed.Edges.ID, []string{"dst"}, []string{"km"})
	return golden, file, typed
}

type df262Row struct {
	Vertices, Edges []json.RawMessage
	Vertex          json.RawMessage
	Length, Depth   int
	Cost            float64
}

func TestDF262Golden(t *testing.T) {
	s := newTestStore(t)
	golden, file, typed := df262Flights(t, s)
	num := func(v int) []json.RawMessage { return []json.RawMessage{json.RawMessage(strconv.Itoa(v))} }
	field := func(name string) *RelExpr { e := RelName(name); return &e }
	for name, g := range map[string]TraverseGraph{"file": file, "typed": typed} {
		ask := func(q TraverseRequest) (rows []df262Row, end *TraverseEnd) {
			t.Helper()
			q.Graph = g
			a, err := df262Ask(t.Context(), s, &q)
			mustOK(t, err)
			if name == "typed" && (a.head.Out != "keys" || a.head.In != "index") || name == "file" && a.head.Out != "load" {
				t.Fatalf("%s: edges are read by %s and %s", name, a.head.Out, a.head.In)
			}
			for _, x := range a.rows {
				var r df262Row
				mustOK(t, json.Unmarshal([]byte(x), &r))
				rows = append(rows, r)
			}
			return rows, a.end
		}
		pairs := golden.Pairs
		if name == "file" { // each request reads the file
			pairs = pairs[:12]
		}
		for _, p := range pairs {
			for _, way := range []string{"one", "both"} {
				q := TraverseRequest{Find: "path", From: num(p.From), To: num(p.To), Way: way}
				rows, end := ask(q)
				if p.Edges == nil {
					if len(rows) != 0 || end.End != "exhausted" {
						t.Fatalf("%s %d-%d: %v, %+v, and there is no path", name, p.From, p.To, rows, end)
					}
					continue
				}
				if len(rows) != 1 || rows[0].Length != *p.Edges || end.End != "found" {
					t.Fatalf("%s %d-%d %s: %v, %+v, want %d edges", name, p.From, p.To, way, rows, end, *p.Edges)
				}
				q.All = true
				if all, end := ask(q); len(all) != p.Count || end.Count != strconv.Itoa(p.Count) || fmt.Sprint(all[0]) != fmt.Sprint(rows[0]) {
					t.Fatalf("%s %d-%d %s: %d of %s paths, want %d", name, p.From, p.To, way, len(all), end.Count, p.Count)
				}
				q.All = false
				q.Weight = field("km")
				if rows, _ := ask(q); rows[0].Cost != p.Km {
					t.Fatalf("%s %d-%d %s: %v km, want %v", name, p.From, p.To, way, rows[0].Cost, p.Km)
				}
				q.Weight = field("stops")
				if rows, _ := ask(q); rows[0].Cost != float64(*p.Stops) {
					t.Fatalf("%s %d-%d %s: %v stops, want %v", name, p.From, p.To, way, rows[0].Cost, *p.Stops)
				}
				q.Weight, q.Step = nil, &TraverseStep{Where: &RelExpr{Op: "not", Args: []RelExpr{RelName("share")}}}
				if rows, _ := ask(q); (len(rows) == 1) != (p.Own != nil) || p.Own != nil && rows[0].Length != *p.Own {
					t.Fatalf("%s %d-%d %s, without shared flights: %v, want %v", name, p.From, p.To, way, rows, p.Own)
				}
			}
		}
		for i, x := range golden.Reach {
			if name == "file" && i > 1 {
				break
			}
			for dir, want := range map[string][]int{"out": x.Out, "in": x.In, "both": x.Both} {
				rows, _ := ask(TraverseRequest{Find: "reach", From: num(x.From), Step: &TraverseStep{Direction: dir}})
				got := make([]int, len(want))
				for _, r := range rows {
					if r.Depth >= len(want) {
						t.Fatalf("%s from %d %s: depth %d", name, x.From, dir, r.Depth)
					}
					got[r.Depth]++
				}
				if !slices.Equal(got, want) {
					t.Fatalf("%s from %d %s: %v, want %v", name, x.From, dir, got, want)
				}
			}
			rows, _ := ask(TraverseRequest{Find: "reach", From: num(x.From), Weight: field("km"), MaxCost: json.RawMessage("9000")})
			if len(rows) != x.Within || rows[len(rows)-1].Cost != x.Far {
				t.Fatalf("%s from %d: %d within 9000 km, want %d", name, x.From, len(rows), x.Within)
			}
		}
		three := 3
		for _, x := range golden.Walks {
			rows, end := ask(TraverseRequest{Find: "walks", From: num(x.From), To: num(x.To), Steps: []TraverseStep{{Max: &three}}, Unique: "vertex"})
			if len(rows) != x.Simple || end.End != "exhausted" {
				t.Fatalf("%s %d-%d: %d simple paths of 3 edges at most, want %d", name, x.From, x.To, len(rows), x.Simple)
			}
		}
	}
}

// ---- costs -----------------------------------------------------------------------------------------------------------------------

// Sums are exact: of decimals, of integers to their last bit, of floats that no float can hold on the way.
func TestDF262Costs(t *testing.T) {
	s := newTestStore(t)
	line := func(typ string, weights ...string) TraverseGraph {
		var ops []string
		for i, w := range weights {
			ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"a":%d,"b":%d,"n":0,"w":%s}}`, i, i+1, w))
		}
		id := df262Typed(t, s, `{"fields":[{"name":"a","type":"int32"},{"name":"b","type":"int32"},{"name":"n","type":"int32"},{"name":"w","type":"`+typ+`","nullable":true}],"key":["a","b","n"]}`, ops)
		df262Index(t, s, id, []string{"b"}, nil)
		return TraverseGraph{Edges: RelFrom{Kind: "records", ID: id}, Source: []string{"a"}, Target: []string{"b"}}
	}
	path := func(g TraverseGraph, n int, way string, more map[string]any) (string, error) {
		q := map[string]any{"graph": g, "find": "path", "from": []int{0}, "to": []int{n}, "weight": map[string]any{"field": "w"}, "way": way}
		for k, v := range more {
			q[k] = v
		}
		a, err := df262Ask(t.Context(), s, q)
		if err != nil || len(a.rows) != 1 {
			return fmt.Sprint(a.rows, a.end), err
		}
		_, cost, _ := strings.Cut(a.rows[0], `"cost":`)
		return strings.TrimSuffix(cost, "}"), nil
	}
	tenths, eps := make([]string, 10), make([]string, 10)
	sum := new(big.Float).SetPrec(300)
	for i := range tenths {
		tenths[i], eps[i] = "0.1", "1e-16"
		sum.Add(sum, big.NewFloat(1e-16))
	}
	sum.Add(sum, big.NewFloat(1))
	eps = append([]string{"1"}, eps...) // one by one each is rounded away
	near, _ := sum.Float64()
	for _, x := range []struct {
		typ, want string
		w         []string
		err       error
	}{
		{"float64", "1.0", tenths, nil},
		{"float64", strconv.FormatFloat(near, 'g', -1, 64), eps, nil},
		{"float64", "0.0", []string{"0", "-0.0", "0"}, nil},
		{"float32", "0.75", []string{"0.5", "0.25"}, nil},
		{"float64", "", []string{"1e30", "1e-30"}, errTraverseWeight},
		{"float64", "2e+30", []string{"1e30", "1e30"}, nil},
		{"float64", "2e-30", []string{"1e-30", "1e-30"}, nil},
		{"float64", "", []string{"1", `"NaN"`}, errTraverseWeight},
		{"float64", "", []string{"1", `"Infinity"`}, errTraverseWeight},
		{"float64", "", []string{"1", "-1e-300"}, errTraverseWeight},
		{"int64", "", []string{"5", "-1"}, errTraverseWeight},
		{"int64", "", []string{"5", "null"}, errTraverseWeight},
		{"int64", "9223372036854775807", []string{"9223372036854775806", "1"}, nil},
		{"int64", "", []string{"9223372036854775807", "1"}, errTraverseWeight},
		{"uint64", "18446744073709551615", []string{"18446744073709551614", "1"}, nil},
		{"decimal(12,2)", `"1000000000.01"`, []string{"999999999.99", "0.02"}, nil},
		{"decimal(38,0)", "", []string{`"99999999999999999999999999999999999999"`, "1"}, errTraverseWeight},
	} {
		g := line(x.typ, x.w...)
		for _, way := range []string{"one", "both"} {
			got, err := path(g, len(x.w), way, nil)
			if !errors.Is(err, x.err) || err == nil && got != x.want {
				t.Errorf("%s %v, %s: %s, %v, want %s, %v", x.typ, x.w, way, got, err, x.want, x.err)
			}
		}
	}
	// A negative weight that a search does not come to is found if all are to be looked at first, if a step may take the edge.
	g := line("int64", "1", "2", "3", "-4")
	if got, err := path(g, 2, "one", nil); err != nil || got != "3" {
		t.Errorf("before the negative weight: %s, %v", got, err)
	}
	if got, err := path(g, 2, "one", map[string]any{"check_weights": true}); !errors.Is(err, errTraverseWeight) || !strings.Contains(err.Error(), "[3,4,0]") {
		t.Errorf("all weights: %s, %v", got, err)
	}
	if got, err := path(g, 2, "one", map[string]any{"check_weights": true, "step": map[string]any{"where": map[string]any{"op": "lt", "args": []any{map[string]any{"field": "a"}, map[string]any{"value": 3}}}}}); err != nil || got != "3" {
		t.Errorf("all weights that count: %s, %v", got, err)
	}
	// Bounds of costs: a decimal between two, and one larger than any cost.
	g = line("decimal(4,1)", "1.5", "1.5")
	for _, x := range [][2]string{{"2.99", "max_cost"}, {"3", `"3.0"`}, {"1e40", `"3.0"`}} {
		for _, way := range []string{"one", "both"} {
			if got, err := path(g, 2, way, map[string]any{"max_cost": json.RawMessage(x[0])}); err != nil || !strings.Contains(got, x[1]) {
				t.Errorf("at most %s: %s, %v", x[0], got, err)
			}
		}
	}
	g = line("float64", "0.1", "1e-9")
	for _, x := range [][2]string{{"0.1", "max_cost"}, {"1e20", "0.100000001"}, {"1e300", "0.100000001"}, {"0", "max_cost"}} {
		for _, way := range []string{"one", "both"} {
			if got, err := path(g, 2, way, map[string]any{"max_cost": json.RawMessage(x[0])}); err != nil || !strings.Contains(got, x[1]) {
				t.Errorf("at most %s: %s, %v", x[0], got, err)
			}
		}
	}
	// Random costs in units that change all the time, against big rationals.
	r := rand.New(rand.NewPCG(1, 262))
	for range 2000 {
		w := trvWeighOf(TypedType{Kind: TypedFloat64})
		var sum trvCost
		w.all = append(w.all, func(n int) (ok bool) { sum, ok = sum.shift(n); return ok })
		want := new(big.Rat)
		for range 1 + r.IntN(12) {
			f := math.Ldexp(float64(r.Uint64N(1<<53)), -r.IntN(70)-20)
			c, err := w.float(f)
			mustOK(t, err)
			var ok bool
			if sum, ok = sum.add(c); !ok {
				t.Fatal("too wide")
			}
			want.Add(want, new(big.Rat).SetFloat64(f))
		}
		v, err := w.value(sum)
		if f, _ := want.Float64(); err != nil || v.F != f {
			t.Fatalf("%v, want %v (%v)", v.F, f, err)
		}
	}
}

// ---- what is refused, and where answers stop ----------------------------------------------------------------------------------------

func df262Chain(t *testing.T, s *Store, n int) TraverseGraph { // 0 -> 1 -> ... -> n
	var ops []string
	for i := range n {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"a":%d,"b":%d,"w":1,"z":%d}}`, i, i+1, i%5))
	}
	id := df262Typed(t, s, `{"fields":[{"name":"a","type":"int64"},{"name":"b","type":"int64"},{"name":"w","type":"int32"},{"name":"z","type":"int32"},{"name":"f","type":"float64","optional":true}],"key":["a","b"]}`, ops)
	return TraverseGraph{Edges: RelFrom{Kind: "records", ID: id}, Source: []string{"a"}, Target: []string{"b"}}
}

func TestDF262Refused(t *testing.T) {
	s := newTestStore(t)
	g := df262Chain(t, s, 20)
	ok := map[string]any{"graph": g, "find": "path", "from": []int{0}, "to": []int{5}}
	lit := func(op string, v any) map[string]any {
		return map[string]any{"op": op, "args": []any{map[string]any{"field": "z"}, map[string]any{"value": v}}}
	}
	graph := func(f func(*TraverseGraph)) TraverseGraph { h := g; f(&h); return h }
	if _, err := df262Ask(t.Context(), s, ok); err != nil {
		t.Fatal(err)
	}
	text := df262Typed(t, s, `{"fields":[{"name":"id","type":"text"}],"key":["id"]}`)
	for i, x := range []struct {
		with map[string]any
		err  error
	}{
		{map[string]any{"version": 9}, errTraverse}, {map[string]any{"find": "all"}, errTraverse}, {map[string]any{"from": []int{}}, errTraverse},
		{map[string]any{"from": []any{"x"}}, errTraverse}, {map[string]any{"from": []any{[]int{1}}}, errTraverse}, {map[string]any{"to": nil}, errTraverse},
		{map[string]any{"find": "reach"}, errTraverse}, {map[string]any{"steps": []any{map[string]any{}}}, errTraverse}, {map[string]any{"step": map[string]any{"direction": "up"}}, errTraverse},
		{map[string]any{"step": map[string]any{"min": 1}}, errTraverse}, {map[string]any{"step": map[string]any{"labels": []string{"a"}}}, errTraverse}, {map[string]any{"step": map[string]any{"vertex": lit("eq", 1)}}, errTraverse},
		{map[string]any{"step": map[string]any{"where": lit("eq", "x")}}, errRel}, {map[string]any{"weight": map[string]any{"field": "nope"}}, errRel},
		{map[string]any{"weight": lit("eq", 1)}, errTraverse}, {map[string]any{"weight": map[string]any{"field": "w"}, "max_depth": 3}, errTraverse}, {map[string]any{"max_cost": 3}, errTraverse},
		{map[string]any{"weight": map[string]any{"field": "w"}, "max_cost": -1}, errTraverse}, {map[string]any{"weight": map[string]any{"field": "w"}, "all": true}, errTraverse}, {map[string]any{"max_depth": -1}, errTraverse},
		{map[string]any{"unique": "edge"}, errTraverse}, {map[string]any{"way": "three"}, errTraverse}, {map[string]any{"witness": true}, errTraverse}, {map[string]any{"edge_fields": []string{"nope"}}, errTraverse},
		{map[string]any{"edge_fields": []string{"w", "w"}}, errTraverse}, {map[string]any{"vertex_fields": []string{"id"}}, errTraverse}, {map[string]any{"limit": -1}, errTraverse},
		{map[string]any{"find": "walks", "steps": []any{map[string]any{"min": 3, "max": 2}}}, errTraverse}, {map[string]any{"find": "walks", "steps": []any{map[string]any{"max": 0}}}, errTraverse},
		{map[string]any{"find": "walks", "steps": []any{map[string]any{"max": -1}}, "unique": "none"}, errTraverse}, {map[string]any{"find": "walks", "steps": []any{map[string]any{"max": 64}}}, errTraverse},
		{map[string]any{"graph": graph(func(h *TraverseGraph) { h.Source = nil })}, errTraverse}, {map[string]any{"graph": graph(func(h *TraverseGraph) { h.Target = []string{"a", "b"} })}, errTraverse},
		{map[string]any{"graph": graph(func(h *TraverseGraph) { h.Target = []string{"f"} })}, errTraverse}, {map[string]any{"graph": graph(func(h *TraverseGraph) { h.Label = "nope" })}, errTraverse},
		{map[string]any{"graph": graph(func(h *TraverseGraph) { h.Vertices = &RelFrom{Kind: "records", ID: text} })}, errTraverse}, {map[string]any{"graph": graph(func(h *TraverseGraph) { h.Vertices = &h.Edges })}, errTraverse},
		{map[string]any{"graph": graph(func(h *TraverseGraph) { h.Edges.ID = newUUIDv7() })}, errNoSuchRecords}, {map[string]any{"graph": graph(func(h *TraverseGraph) { h.Edges.Generation = 7 })}, errNoSuchRecords},
	} {
		q := map[string]any{}
		for _, m := range []map[string]any{ok, x.with} {
			for k, v := range m {
				if q[k] = v; v == nil {
					delete(q, k)
				}
			}
		}
		if a, err := df262Ask(t.Context(), s, q); !errors.Is(err, x.err) || a.end != nil || len(a.rows) > 0 || a.head != nil {
			t.Errorf("%d: %v: %v, %v", i, x.with, a, err)
		}
	}
	// An expression without a value, in an edge and in a weight; the edge is named. One that is not looked at does no harm.
	div := map[string]any{"op": "ge", "args": []any{map[string]any{"op": "div", "args": []any{map[string]any{"value": 1}, map[string]any{"field": "z"}}}, map[string]any{"value": 0}}}
	for _, way := range []string{"one", "both"} {
		_, err := df262Ask(t.Context(), s, map[string]any{"graph": g, "find": "path", "from": []int{4}, "to": []int{9}, "way": way, "step": map[string]any{"where": div}})
		if !errors.Is(err, errRelValue) || !strings.Contains(err.Error(), "edge [") {
			t.Errorf("%s: %v", way, err)
		}
		if a, err := df262Ask(t.Context(), s, map[string]any{"graph": g, "find": "path", "from": []int{1}, "to": []int{2}, "way": way, "step": map[string]any{"where": div}}); err != nil || len(a.rows) != 1 {
			t.Errorf("%s: %v, %v", way, a.rows, err)
		}
	}
	// Graphs that are not whole: an edge without an end, one to a vertex without a row, a question about a vertex that is not there.
	half := df262Typed(t, s, `{"fields":[{"name":"e","type":"int32"},{"name":"a","type":"int32"},{"name":"b","type":"int32","nullable":true}],"key":["e"]}`,
		[]string{`{"op":"put","row":{"e":1,"a":1,"b":2}}`, `{"op":"put","row":{"e":2,"a":2,"b":null}}`, `{"op":"put","row":{"e":3,"a":2,"b":4}}`})
	h := TraverseGraph{Edges: RelFrom{Kind: "records", ID: half}, Source: []string{"a"}, Target: []string{"b"}}
	for _, form := range []string{"load", "index"} {
		if form == "index" {
			df262Index(t, s, half, []string{"a"}, []string{"b"})
		}
		a, err := df262Ask(t.Context(), s, map[string]any{"graph": h, "find": "reach", "from": []int{1}})
		if !errors.Is(err, errTraverseGraph) || !strings.Contains(err.Error(), "edge 2 has no b") || a.end != nil || a.head.Out != form {
			t.Errorf("%s: %v, %v", form, a, err)
		}
	}
	v := df262Typed(t, s, `{"fields":[{"name":"id","type":"int32"},{"name":"c","type":"int32"}],"key":["id"]}`, []string{`{"op":"put","row":{"id":0,"c":1}}`, `{"op":"put","row":{"id":1,"c":1}}`, `{"op":"put","row":{"id":3,"c":1}}`})
	h = g
	h.Vertices = &RelFrom{Kind: "records", ID: v}
	judge := map[string]any{"vertex": map[string]any{"op": "eq", "args": []any{map[string]any{"field": "c"}, map[string]any{"value": 1}}}}
	for _, weight := range []any{nil, map[string]any{"field": "w"}} {
		if a, err := df262Ask(t.Context(), s, map[string]any{"graph": h, "find": "reach", "from": []int{0}, "step": judge, "weight": weight}); !errors.Is(err, errTraverseGraph) || !strings.Contains(err.Error(), "vertex 2") {
			t.Errorf("a vertex without a row: %v, %v", a, err)
		}
	}
	if _, err := df262Ask(t.Context(), s, map[string]any{"graph": h, "find": "path", "from": []int{0}, "to": []int{2}}); !errors.Is(err, errTraverseVertex) {
		t.Errorf("to a vertex that is not there: %v", err)
	}
}

// Budgets, limits and cancelled requests: an answer that is not whole has no end, and one that stops says why.
func TestDF262Ends(t *testing.T) {
	s := newTestStore(t)
	g := df262Chain(t, s, 3000)
	ask := func(ctx context.Context, more map[string]any) (df262Answer, error) {
		q := map[string]any{"graph": g, "find": "reach", "from": []int{0}}
		for k, v := range more {
			q[k] = v
		}
		return df262Ask(ctx, s, q)
	}
	for _, x := range []struct {
		with map[string]any
		rows int
		end  string
	}{
		{nil, 3001, "exhausted"}, {map[string]any{"max_depth": 10}, 11, "max_depth"}, {map[string]any{"max_depth": 0}, 1, "max_depth"}, {map[string]any{"limit": 7}, 7, "limit"},
		{map[string]any{"max_depth": 3000}, 3001, "max_depth"}, {map[string]any{"max_depth": 3001}, 3001, "exhausted"}, {map[string]any{"min_depth": 2998}, 3, "exhausted"},
		{map[string]any{"from": []int{2999}}, 2, "exhausted"}, {map[string]any{"from": []int{77777}}, 1, "exhausted"},
		{map[string]any{"weight": map[string]any{"field": "w"}}, 3001, "exhausted"}, {map[string]any{"weight": map[string]any{"field": "w"}, "max_cost": 20}, 21, "max_cost"},
		{map[string]any{"weight": map[string]any{"field": "w"}, "limit": 300}, 300, "limit"},
		{map[string]any{"find": "walks", "steps": []any{map[string]any{"max": -1}}, "from": []int{2000}}, 1000, "exhausted"},
		{map[string]any{"find": "walks", "steps": []any{map[string]any{"max": -1}}, "from": []int{2000}, "to": []int{2999, 2500}}, 2, "exhausted"},
		{map[string]any{"find": "walks", "steps": []any{map[string]any{"max": -1}}, "from": []int{2000}, "to": []int{1999}}, 0, "exhausted"},
	} {
		a, err := ask(t.Context(), x.with)
		if err != nil || len(a.rows) != x.rows || a.end.End != x.end {
			t.Errorf("%v: %d rows, %+v, %v; want %d, %s", x.with, len(a.rows), a.end, err, x.rows, x.end)
		}
	}
	for _, more := range []map[string]any{{}, {"weight": map[string]any{"field": "w"}}, {"find": "path", "to": []int{2900}, "way": "one"}, {"find": "path", "to": []int{2900}, "way": "both"},
		{"find": "path", "to": []int{2900}, "way": "both", "weight": map[string]any{"field": "w"}}, {"find": "walks", "steps": []any{map[string]any{"max": -1}}}} {
		more["max_edges"] = 1000
		if a, err := ask(t.Context(), more); !errors.Is(err, errTraverseBudget) || a.end != nil {
			t.Errorf("%v: 1000 edges: %v, %v", more, a.end, err)
		}
		delete(more, "max_edges")
		more["memory"] = 40000
		if a, err := ask(t.Context(), more); !errors.Is(err, errTraverseBudget) || a.end != nil {
			t.Errorf("%v: 40 kB: %v, %v", more, a.end, err)
		}
		delete(more, "memory")
		ctx, stop := context.WithCancel(t.Context())
		stop()
		if a, err := ask(ctx, more); !errors.Is(err, context.Canceled) || a.end != nil {
			t.Errorf("%v: cancelled: %v, %v", more, a.end, err)
		}
	}
	// Rows of vertices that are together longer than what a batch brings in.
	var ops []string
	for i := range 700 {
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"t":"%d%s"}}`, i, i, strings.Repeat("x", 20000)))
	}
	long := g
	long.Vertices = &RelFrom{Kind: "records", ID: df262Typed(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"t","type":"text"}],"key":["id"]}`, ops)}
	var from []int
	for i := range 700 {
		from = append(from, i)
	}
	a, err := ask(t.Context(), map[string]any{"graph": long, "from": from, "max_depth": 0, "vertex_fields": []string{"t"}, "step": map[string]any{"vertex": map[string]any{"op": "ne", "args": []any{map[string]any{"field": "t"}, map[string]any{"value": "5"}}}}})
	if err != nil || len(a.rows) != 700 || !strings.HasPrefix(a.rows[699], `{"vertex":699,"depth":0,"vertex_fields":{"t":"699xxx`) {
		t.Errorf("long rows: %d, %v", len(a.rows), err)
	}
	if bagGrants.held != 0 {
		t.Errorf("%d bytes are still granted", bagGrants.held)
	}
	// The caller stops in the middle; what it got is its own matter.
	n, stopped := 0, errors.New("stop")
	if end, err := s.Traverse(t.Context(), &TraverseRequest{Graph: g, Find: "reach", From: []json.RawMessage{json.RawMessage("0")}}, nil, func([]byte) error {
		if n++; n == 5 {
			return stopped
		}
		return nil
	}); err != stopped || end != nil || n != 5 {
		t.Errorf("stopped after %d: %v, %v", n, end, err)
	}
}

// A graph is read as it was at the generations that were asked for, or that were the heads when it was opened, whatever is committed meanwhile; an index that does not answer for them is not used.
func TestDF262Pinned(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 262))
	m := df262Random(r, 6, 14)
	m.color = map[int]string{0: "", 1: "", 2: "", 3: "", 4: "", 5: ""}
	g := df262Put(t, s, r, "ids", m)
	reach := func(g TraverseGraph) []string {
		a, err := df262Ask(t.Context(), s, map[string]any{"graph": g, "find": "reach", "from": []int{0, 1}, "witness": true})
		mustOK(t, err)
		return a.rows
	}
	before := reach(g)
	head := must2(s.RecordsRootAt(g.Edges.ID, 0)).Gen
	src := must2(s.TraverseOpen(g))
	defer src.Close()
	must := func(ops ...string) {
		b := TypedBatch{}
		for _, o := range ops {
			b.Raw = append(b.Raw, json.RawMessage(o))
		}
		_, err := s.TypedCommit(g.Edges.ID, &b)
		mustOK(t, err)
	}
	var gone []string
	for _, e := range m.edges {
		gone = append(gone, `{"op":"delete","key":[`+e.id+`]}`)
	}
	must(append(gone, `{"op":"put","row":{"eid":1,"src":0,"dst":5,"kind":"a","w":0,"p":0}}`)...)
	q := &TraverseRequest{Find: "reach", Witness: true, From: []json.RawMessage{json.RawMessage("0"), json.RawMessage("1")}}
	var open []string
	for range 2 {
		open = nil
		_, err := TraverseOn(t.Context(), src, q, nil, func(b []byte) error { open = append(open, string(b)); return nil })
		mustOK(t, err)
	}
	old := g
	old.Edges.Generation = head
	if now := reach(old); !slices.Equal(open, before) || !slices.Equal(now, before) || len(before) < 4 {
		t.Errorf("before the change\n%s\nopen since\n%s\nasked for\n%s", before, open, now)
	}
	a, err := df262Ask(t.Context(), s, map[string]any{"graph": g, "find": "reach", "from": []int{0, 1}})
	if err != nil || len(a.rows) != 3 || a.head.Out != "load" || a.head.Graph.Edges.Generation != head+1 || a.head.Graph.Edges.Commitment == "" {
		t.Errorf("the new state: %v, %+v, %v", a.rows, a.head, err)
	}
	wrong := old
	wrong.Edges.Commitment = strings.Repeat("0", 64)
	if _, err := df262Ask(t.Context(), s, map[string]any{"graph": wrong, "find": "reach", "from": []int{0}}); !errors.Is(err, errRecordsConflict) {
		t.Errorf("another commitment: %v", err)
	}
}

// Traversals as relations: what is reached, filtered and projected by the operators of section 16zz18, and rows joined with edges, against the model.
func TestDF262Operators(t *testing.T) {
	for seed := range uint64(12) {
		r := rand.New(rand.NewPCG(seed, 99))
		s := newTestStore(t)
		m := df262Random(r, 7, 16)
		g := df262Put(t, s, r, []string{"keys", "label", "load", "ids", "json"}[seed%5], m)
		src := must2(s.TraverseOpen(g))
		defer src.Close()
		rows := func(op RelOp, err error) (out []string) {
			t.Helper()
			mustOK(t, err)
			for {
				b, err := op.Next(t.Context())
				mustOK(t, err)
				if b == nil {
					mustOK(t, op.Close())
					return out
				}
				for _, i := range b.Places() {
					var line []byte
					for k, f := range op.Fields() {
						v := b.Cols[k].Value(f.Type, i)
						line = f.Type.appendJSON(append(line, ' '), &v)
					}
					out = append(out, string(line[1:]))
				}
			}
		}
		step := df262Steps(r)
		var st TraverseStep
		mustOK(t, json.Unmarshal(must2(json.Marshal(step.json(false))), &st))
		w := RelName("w")
		for _, weighted := range []bool{false, true} {
			weight := &w
			if !weighted {
				weight = nil
			}
			op, err := TraverseReach(t.Context(), src, [][]TypedValue{{TypedInt(0)}}, st, weight, -1, 1<<20)
			mustOK(t, err)
			op, err = RelWhere(op, RelOf("ge", RelName("depth"), RelLit("1")))
			var l []df262Path
			for _, p := range m.best(step, []int{0}, weighted) {
				if len(p.hops) > 0 {
					l = append(l, p)
				}
			}
			slices.SortFunc(l, func(a, b df262Path) int {
				return cmp.Or(cmp.Compare(a.cost*int64(b2i(weighted)), b.cost*int64(b2i(weighted))), len(a.hops)-len(b.hops), a.end()-b.end())
			})
			var want []string
			for _, p := range l {
				x := fmt.Sprintf("%d %d", p.end(), len(p.hops))
				if weighted {
					x += fmt.Sprint(" ", p.cost)
				}
				want = append(want, x)
			}
			if got := rows(op, err); !slices.Equal(got, want) {
				t.Errorf("%d: reached %q, want %q", seed, got, want)
			}
		}
		var in [][]TypedValue
		var want []string
		for i := range 40 {
			v := r.IntN(9) - 1 // -1: null; 7: no such vertex
			x := TypedInt(int64(v))
			if v < 0 {
				x = TypedValue{State: TypedNull}
			}
			in = append(in, []TypedValue{TypedInt(int64(i)), x})
			for _, h := range m.hops(step, v) {
				p := "null"
				if h.e.p >= 0 {
					p = strconv.Itoa(h.e.p)
				}
				want = append(want, fmt.Sprintf("%d %d %q %s %d", i, v, h.e.kind, p, h.to))
			}
		}
		fields := []RelField{{Name: "row", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt32}}}
		op, err := TraverseExpand(t.Context(), src, RelRows(fields, in, 1+r.IntN(20)), []string{"v"}, st, []string{"kind", "p"}, "e_", 1<<20)
		if got := rows(op, err); !slices.Equal(got, want) {
			t.Errorf("%d: %+v expanded\n %s\nwant\n %s", seed, step, strings.Join(got, "\n "), strings.Join(want, "\n "))
		}
		if seed == 0 { // a vertex of more edges than a batch has, twice
			var ops []string
			for i := range 2500 {
				ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"a":%d,"b":%d}}`, i/2400, 10000-i))
			}
			star := must2(s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "records", ID: df262Typed(t, s, `{"fields":[{"name":"a","type":"int32"},{"name":"b","type":"int32"}],"key":["a","b"]}`, ops)}, Source: []string{"a"}, Target: []string{"b"}}))
			op, err := TraverseExpand(t.Context(), star, RelRows(fields, [][]TypedValue{{TypedInt(1), TypedInt(0)}, {TypedInt(2), TypedInt(1)}, {TypedInt(3), TypedInt(0)}}, 9), []string{"v"}, TraverseStep{}, nil, "", 1<<20)
			var want []string
			for _, x := range [][3]int{{1, 0, 7601}, {2, 1, 7501}, {3, 0, 7601}} {
				for b := x[2]; b <= 10000 && b < x[2]+2400-2300*x[1]; b++ {
					want = append(want, fmt.Sprint(x[0], x[1], b))
				}
			}
			if got := rows(op, err); !slices.Equal(got, want) {
				t.Errorf("a star: %d rows, want %d", len(got), len(want))
			}
			for _, in := range []string{"out", "in"} {
				op, err := TraverseReach(t.Context(), star, [][]TypedValue{{TypedInt(0)}, {TypedInt(9999)}}, TraverseStep{Direction: in}, nil, 1, 0)
				if got := rows(op, err); len(got) != map[string]int{"out": 2401, "in": 2}[in] {
					t.Errorf("a star, %s: %d rows", in, len(got))
				}
			}
			star.Close()
		}
		if _, err := TraverseExpand(t.Context(), src, RelRows(fields, in, 9), []string{"nope"}, st, nil, "", 0); !errors.Is(err, errTraverse) {
			t.Errorf("a field that is not there: %v", err)
		}
	}
}

// Over HTTP and by the command: the same lines; owners read their own; an answer that was cut off anywhere is none.
func TestDF262Serve(t *testing.T) {
	s := newTestStore(t)
	g := df262Chain(t, s, 1200)
	c := df145Serve(t, s)
	ask := func(c syncClientConfig, q *TraverseRequest) (rows []string, end *TraverseEnd, err error) {
		end, err = traverseRemote(t.Context(), c, q, func(*TraverseHead) error { return nil }, func(b []byte) error { rows = append(rows, string(b)); return nil })
		return rows, end, err
	}
	zero, far := []json.RawMessage{json.RawMessage("0")}, []json.RawMessage{json.RawMessage("1100")}
	for _, q := range []*TraverseRequest{{Graph: g, Find: "reach", From: zero}, {Graph: g, Find: "path", From: zero, To: far}, {Graph: g, Find: "path", From: far, To: zero}} {
		a, err := df262Ask(t.Context(), s, q)
		mustOK(t, err)
		if rows, end, err := ask(c, q); err != nil || !slices.Equal(rows, a.rows) || end.End != a.end.End {
			t.Errorf("%s: %d rows, %+v, %v", q.Find, len(rows), end, err)
		}
	}
	for code, q := range map[string]*TraverseRequest{"InvalidArgument": {Graph: g, Find: "nope", From: zero}, "BudgetExhausted": {Graph: g, Find: "reach", From: zero, MaxEdges: 600},
		"NoSuchRecords": {Graph: TraverseGraph{Edges: RelFrom{Kind: "records", ID: newUUIDv7()}, Source: []string{"a"}, Target: []string{"b"}}, Find: "reach", From: zero}} {
		if _, end, err := ask(c, q); err == nil || end != nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %+v, %v", code, end, err)
		}
	}
	var whole []byte
	cut := 0
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(whole[:cut]) }))
	defer h.Close()
	whole = []byte(`{"head":{"graph":{"edges":{"kind":"records","id":""},"source":[],"target":[]},"edges_by_source":"keys","edges_by_target":"load"}}` + "\n" + `{"vertex":1,"depth":0}` + "\n" + `{"end":{"end":"exhausted","rows":1}}` + "\n")
	for cut = range len(whole) + 1 {
		if _, end, err := ask(syncClientConfig{Endpoint: h.URL, Creds: c.Creds, Region: c.Region}, &TraverseRequest{}); (err == nil) != (cut == len(whole)) || err == nil && end.Rows != 1 {
			t.Errorf("cut off at %d: %v", cut, err)
		}
	}
	// Owners: an edge collection or vertices of somebody else are not there.
	df231Owner(t, s, "team")
	team := df231At(c, "team")
	if _, _, err := ask(team, &TraverseRequest{Graph: g, Find: "reach", From: zero}); err == nil {
		t.Error("an owner reads a collection that is not its own")
	}
	var root struct{ ID string }
	_, err := df239Call(team, http.MethodPost, zeros3RecordsPrefix+"typed/create", url.Values{}, []byte(`{"fields":[{"name":"a","type":"int64"},{"name":"b","type":"int64"}],"key":["a","b"]}`), &root)
	mustOK(t, err)
	_, err = s.TypedCommit(root.ID, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"a":0,"b":1}}`)}})
	mustOK(t, err)
	own := TraverseGraph{Edges: RelFrom{Kind: "records", ID: root.ID}, Source: []string{"a"}, Target: []string{"b"}}
	if rows, _, err := ask(team, &TraverseRequest{Graph: own, Find: "reach", From: zero}); err != nil || len(rows) != 2 {
		t.Errorf("its own: %v, %v", rows, err)
	}
	people := df262Typed(t, s, `{"fields":[{"name":"id","type":"int64"}],"key":["id"]}`, []string{`{"op":"put","row":{"id":0}}`})
	own.Vertices = &RelFrom{Kind: "records", ID: people}
	if _, _, err := ask(team, &TraverseRequest{Graph: own, Find: "reach", From: zero}); err == nil {
		t.Error("an owner reads vertices that are not its own")
	}
	// The command, on the store itself and on the server.
	run := func(args ...string) (string, string, error) {
		var out, say strings.Builder
		err := traverseCommand(args, strings.NewReader(""), &out, &say)
		return out.String(), say.String(), err
	}
	edges := "records:" + g.Edges.ID
	remote := []string{"-endpoint", c.Endpoint, "-region", c.Region, "-access-key", c.Creds.AccessKeyID, "-secret-key", c.Creds.SecretAccessKey}
	ways := []string{"path", edges, "-source", "a", "-target", "b", "-from", "3", "-to", "600", "-all"}
	there, _, err := run(append(ways, remote...)...)
	mustOK(t, err)
	mustOK(t, s.Close())
	local := []string{"-store", s.root}
	if out, say, err := run(append([]string{"path", edges, "-source", "a", "-target", "b", "-from", "3", "-to", "6", "-weight", "w", "-where", "z <> 9", "-edge-fields", "z", "-v"}, local...)...); err != nil ||
		out != `{"vertices":[3,4,5,6],"edges":[[3,4],[4,5],[5,6]],"length":3,"cost":3,"edge_fields":[{"z":3},{"z":4},{"z":0}]}`+"\n" || !strings.Contains(say, `"end":"found"`) {
		t.Errorf("path: %s, %s, %v", out, say, err)
	}
	if out, _, err := run(append([]string{"walks", edges, "-source", "a", "-target", "b", "-from", "3", "-min", "2", "-max", "3"}, local...)...); err != nil || strings.Count(out, "\n") != 2 {
		t.Errorf("walks: %s, %v", out, err)
	}
	if out, _, err := run(append([]string{"reach", edges, "-source", "a", "-target", "b", "-from", "1190", "-min-depth", "3", "-max-depth", "4"}, local...)...); err != nil || out != "{\"vertex\":1193,\"depth\":3}\n{\"vertex\":1194,\"depth\":4}\n" {
		t.Errorf("reach: %s, %v", out, err)
	}
	file := filepath.Join(t.TempDir(), "q.json")
	mustOK(t, os.WriteFile(file, must2(json.Marshal(&TraverseRequest{Graph: g, Find: "reach", From: zero, MaxEdges: 10})), 0o644))
	if _, _, err := run(append([]string{"run", file}, local...)...); !errors.Is(err, errTraverseBudget) {
		t.Errorf("run: %v", err)
	}
	if here, _, err := run(append(ways, local...)...); err != nil || here != there || strings.Count(here, "\n") != 1 {
		t.Errorf("the server says %s, the store %s, %v", there, here, err)
	}
}
