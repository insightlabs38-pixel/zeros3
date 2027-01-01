package main

// Tests of section 16zz24 (DF262): traversals.
import (
	"bufio"
	"cmp"
	"compress/gzip"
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
	zones int // >0: a vertex is (zone, number)
}

func (m *df262Model) vertex(v int) string {
	if m.zones > 0 {
		return fmt.Sprintf(`["z%d",%d]`, v%m.zones, v)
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
		if form == "keys" || form == "label" || form == "load" {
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
			ix = []string{df262Index(t, s, g.Edges.ID, []string{"dst", "kind"}, nil), df262Index(t, s, g.Edges.ID, []string{"dst:desc"}, nil)}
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
	var rows []string
	for v, c := range m.color {
		if m.zones > 0 {
			key = fmt.Sprintf(`"zone":"z%d",`, v%m.zones)
		}
		color := "null"
		if c != "" {
			color = strconv.Quote(c)
		}
		rows = append(rows, fmt.Sprintf(`{"op":"put","row":{%s"id":%d,"color":%s}}`, key, v, color))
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
	forms := []string{"keys", "label", "load", "ids", "zones", "json"}
	for _, form := range forms {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			seeds, _ := strconv.ParseUint(cmp.Or(os.Getenv("ZEROS3_DF262_SEEDS"), "6"), 10, 64)
			for seed := range seeds {
				r := rand.New(rand.NewPCG(seed, 262))
				s := newTestStore(t)
				m := df262Random(r, 5+r.IntN(4), 6+r.IntN(12))
				g := df262Put(t, s, r, form, m)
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
				for i := range 60 {
					from, to, step := pick(1+r.IntN(2)), pick(1+r.IntN(2)), df262Steps(r)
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
		})
	}
}

var _ = []any{bufio.NewReader, gzip.NewReader, errors.New, math.Abs, big.NewInt, http.StatusOK, httptest.NewServer, url.Parse, os.Open, filepath.Join}
