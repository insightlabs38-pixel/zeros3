package main

// Tests of section 16zz25 (DF263): graph patterns in queries, exchange and lifecycle of graphs.
import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A model of patterns that shares nothing with the engine: it tries every vertex and edge, one after the other.

type gmVert struct {
	label string
	tab   int
	id    string // as element_id says it
	w     *int
}

type gmEdge struct {
	label    string
	id       string
	rank     int // in the order of names
	from, to int // vertices; -1: there is none
	w        int
	both     bool // it has no direction
}

type gmGraph struct {
	verts []gmVert
	edges []gmEdge

	labels, types [][]string // what patterns ask for; nil: nothing
}

type gmElem struct {
	name     string
	labels   []string
	most     int // a condition w <= most; -1: none
	dir      int
	quant    bool
	min, max int // max -1: no end
}

type gmPattern struct {
	pick, mode string
	elems      []gmElem
}

func (e *gmElem) fits(label string, w *int) bool {
	some := len(e.labels) == 0
	for _, l := range strings.Split(label, ":") { // a vertex of a graph of the store can have several
		some = some || slices.Contains(e.labels, l)
	}
	return some && (e.most < 0 || w != nil && *w <= e.most)
}

func (p *gmPattern) text(name string) string {
	s := name + " = "
	if p.pick != "" {
		s += map[string]string{"any": "ANY SHORTEST ", "all": "ALL SHORTEST "}[p.pick]
	} else if p.mode != "walk" {
		s += strings.ToUpper(p.mode) + " "
	}
	for i, e := range p.elems {
		in := e.name
		if len(e.labels) > 0 {
			in += " IS " + strings.Join(e.labels, "|")
		}
		if e.most >= 0 {
			in += fmt.Sprintf(" WHERE %s.w <= %d", e.name, e.most)
		}
		if i%2 == 0 {
			s += "(" + in + ")"
			continue
		}
		s += map[int]string{1: "-[", 0: "-[", -1: "<-["}[e.dir] + in + map[int]string{1: "]->", 0: "]-", -1: "]-"}[e.dir]
		if e.quant {
			if e.max < 0 {
				s += fmt.Sprintf("{%d,}", e.min)
			} else {
				s += fmt.Sprintf("{%d,%d}", e.min, e.max)
			}
		}
	}
	return s
}

type gmPath struct{ v, e []int }

// hops are the edges by which v can be left.
func (g *gmGraph) hops(v int, e *gmElem) (out [][2]int) {
	for i, x := range g.edges {
		if x.from < 0 || x.to < 0 || !e.fits(x.label, &x.w) {
			continue
		}
		both := e.dir == 0 || x.both
		if (both || e.dir > 0) && x.from == v {
			out = append(out, [2]int{i, x.to})
		}
		if (both || e.dir < 0) && x.to == v && !(both && x.from == x.to) {
			out = append(out, [2]int{i, x.from})
		}
	}
	return out
}

// walks are the paths of a quantified edge that begin at v, for each end as the pattern picks them.
func (g *gmGraph) walks(v int, e *gmElem, mode, pick string) (out []gmPath) {
	most := e.max
	if most < 0 {
		most = len(g.verts)*(e.min+1) + 1
		if mode == "trail" {
			most = len(g.edges)
		}
	}
	if pick == "" {
		var rec func(p gmPath)
		rec = func(p gmPath) {
			if len(p.e) >= e.min {
				out = append(out, gmPath{slices.Clone(p.v), slices.Clone(p.e)})
			}
			if len(p.e) == most || mode == "simple" && len(p.e) > 0 && p.v[0] == p.v[len(p.v)-1] {
				return
			}
			for _, h := range g.hops(p.v[len(p.v)-1], e) {
				switch {
				case mode == "trail" && slices.Contains(p.e, h[0]), mode == "acyclic" && slices.Contains(p.v, h[1]), mode == "simple" && slices.Contains(p.v[1:], h[1]):
					continue
				}
				rec(gmPath{append(p.v[:len(p.v):len(p.v)], h[1]), append(p.e[:len(p.e):len(p.e)], h[0])})
			}
		}
		rec(gmPath{v: []int{v}})
		return out
	}
	// By length: how each vertex is reached with exactly n edges, all ways of the shortest n that is long enough.
	done := map[int]bool{}
	at := map[int]bool{v: true}
	for n := 0; n <= most; n++ {
		if n >= e.min {
			for end := range g.verts {
				if !at[end] || done[end] {
					continue
				}
				done[end] = true
				var all []gmPath
				can := make([]map[int]bool, n+1) // vertices from which the end is so many edges away
				can[0] = map[int]bool{end: true}
				for k := 1; k <= n; k++ {
					can[k] = map[int]bool{}
					for u := range g.verts {
						for _, h := range g.hops(u, e) {
							if can[k-1][h[1]] {
								can[k][u] = true
							}
						}
					}
				}
				var rec func(p gmPath)
				rec = func(p gmPath) {
					if len(p.e) == n {
						all = append(all, gmPath{slices.Clone(p.v), slices.Clone(p.e)})
						return
					}
					for _, h := range g.hops(p.v[len(p.v)-1], e) {
						if can[n-len(p.e)-1][h[1]] {
							rec(gmPath{append(p.v[:len(p.v):len(p.v)], h[1]), append(p.e[:len(p.e):len(p.e)], h[0])})
						}
					}
				}
				rec(gmPath{v: []int{v}})
				if pick == "any" {
					all = []gmPath{slices.MinFunc(all, func(a, b gmPath) int {
						return slices.CompareFunc(a.e, b.e, func(x, y int) int { return cmp.Compare(g.edges[x].rank, g.edges[y].rank) })
					})}
				}
				out = append(out, all...)
			}
		}
		next := map[int]bool{}
		for u := range at {
			for _, h := range g.hops(u, e) {
				next[h[1]] = true
			}
		}
		at = next
	}
	return out
}

// match calls fn for each match of the patterns: what variables of vertices and single edges are, and the paths.
func (g *gmGraph) match(ps []*gmPattern, fn func(vars map[string]int, paths []gmPath)) {
	vars := map[string]int{}
	paths := make([]gmPath, len(ps))
	var rec func(p, i int)
	rec = func(p, i int) {
		if p == len(ps) {
			fn(vars, paths)
			return
		}
		x := ps[p]
		if i == len(x.elems) {
			rec(p+1, 0)
			return
		}
		vertex := func(v int, next func()) {
			e := &x.elems[i]
			if i > 0 {
				e = &x.elems[i+1]
			}
			if !e.fits(g.verts[v].label, g.verts[v].w) {
				return
			}
			if was, ok := vars[e.name]; ok {
				if was == v {
					next()
				}
				return
			}
			vars[e.name] = v
			next()
			delete(vars, e.name)
		}
		if i == 0 {
			for v := range g.verts {
				vertex(v, func() {
					paths[p] = gmPath{v: []int{v}}
					rec(p, 1)
				})
			}
			return
		}
		e := &x.elems[i]
		was := paths[p]
		from := was.v[len(was.v)-1]
		if !e.quant && x.pick == "" && x.mode == "walk" {
			for _, h := range g.hops(from, e) {
				vertex(h[1], func() {
					vars[e.name] = h[0]
					paths[p] = gmPath{append(was.v[:len(was.v):len(was.v)], h[1]), append(was.e[:len(was.e):len(was.e)], h[0])}
					rec(p, i+2)
					delete(vars, e.name)
				})
			}
		} else {
			for _, w := range g.walks(from, e, x.mode, x.pick) {
				vertex(w.v[len(w.v)-1], func() {
					paths[p] = gmPath{append(was.v[:len(was.v):len(was.v)], w.v[1:]...), append(was.e[:len(was.e):len(was.e)], w.e...)}
					rec(p, i+2)
				})
			}
		}
		paths[p] = was
	}
	rec(0, 0)
}

func (g *gmGraph) ids(p gmPath, edges bool) string {
	var l []string
	if edges {
		for _, e := range p.e {
			l = append(l, g.edges[e].id)
		}
	} else {
		for _, v := range p.v {
			l = append(l, g.verts[v].id)
		}
	}
	return "[" + strings.Join(l, ",") + "]"
}

// gmMake makes a random graph: two kinds of vertices with keys of one type, and one with a key of two fields; edges between them, some of which hang, lead
// back to where they begin, or are there twice. The same as collections.
func gmMake(t *testing.T, s *Store, rnd *rand.Rand, n, m int) (*gmGraph, map[string]SQLFrom) {
	g := &gmGraph{labels: [][]string{{"A"}, {"B"}, {"A", "B"}, {"A"}, {"C"}, nil}, types: [][]string{{"R"}, {"S"}, {"T"}, {"R", "S", "T"}, {"S", "T"}, {"R", "U"}, nil}}
	rows := map[string][]string{}
	put := func(tab, row string) { rows[tab] = append(rows[tab], `{"op":"insert","row":`+row+`}`) }
	at := map[string]int{}
	vert := func(label string, tab int, id, tuple, key string) {
		v := gmVert{label: label, tab: tab, id: id}
		w := "null"
		if x := rnd.IntN(12); x < 10 {
			v.w = &x
			w = strconv.Itoa(x)
		}
		at[label+tuple] = len(g.verts)
		g.verts = append(g.verts, v)
		put(strings.ToLower(label), fmt.Sprintf(`{%s,"w":%s,"name":"%s %s"}`, key, w, label, strings.ReplaceAll(tuple, `"`, "")))
	}
	for i := range n {
		k := strconv.Itoa(i*7 - 20)
		vert("A", 0, `["A",`+k+`]`, k, `"id":`+k)
		if i%2 == 0 {
			vert("B", 1, `["B",`+k+`]`, k, `"id":`+k)
		}
		if i%3 == 0 {
			k := fmt.Sprintf(`"t\u0000%d",%d`, i%2, i)
			vert("C", 2, `["C",`+k+`]`, k, fmt.Sprintf(`"s":"t\u0000%d","n":%d`, i%2, i))
		}
	}
	pick := func(label string) (tuple string) {
		if i := rnd.IntN(n + 1); label == "C" {
			return fmt.Sprintf(`"t\u0000%d",%d`, i%2, i/3*3)
		} else {
			return strconv.Itoa(i*7 - 20) // the last one is not there
		}
	}
	rank := map[string]int{}
	for tab, x := range []struct{ name, a, b string }{{"R", "A", "A"}, {"S", "A", "B"}, {"T", "B", "A"}, {"U", "C", "A"}} {
		type made struct {
			key []int
			e   gmEdge
		}
		var l []made
		for i := range m {
			from, to := pick(x.a), pick(x.b)
			w := rnd.IntN(10)
			e := gmEdge{label: x.name, from: -1, to: -1, w: w}
			if k, ok := at[x.a+from]; ok {
				e.from = k
			}
			if k, ok := at[x.b+to]; ok {
				e.to = k
			}
			var key []int
			switch x.name {
			case "R": // in the order of where edges begin
				f, _ := strconv.Atoi(from)
				key = []int{f, i}
				e.id = fmt.Sprintf(`["R",%s,%d]`, from, i)
				put("r", fmt.Sprintf(`{"src":%s,"i":%d,"dst":%s,"w":%d}`, from, i, to, w))
			case "U":
				var q []any
				json.Unmarshal([]byte("["+from+"]"), &q)
				key = []int{i}
				e.id = fmt.Sprintf(`["U",%d]`, i)
				s, _ := json.Marshal(q[0])
				put("u", fmt.Sprintf(`{"id":%d,"s":%s,"n":%v,"dst":%s,"w":%d}`, i, s, q[1], to, w))
			default:
				key = []int{i}
				e.id = fmt.Sprintf(`["%s",%d]`, x.name, i)
				if i%11 == 10 { // an end without a value
					e.from, from = -1, "null"
				}
				put(strings.ToLower(x.name), fmt.Sprintf(`{"id":%d,"src":%s,"dst":%s,"w":%d}`, i, from, to, w))
			}
			l = append(l, made{key, e})
		}
		slices.SortFunc(l, func(a, b made) int { return slices.Compare(a.key, b.key) })
		for i, y := range l {
			y.e.rank = tab<<20 + i
			rank[y.e.id] = y.e.rank
			g.edges = append(g.edges, y.e)
		}
	}
	id := `{"name":"id","type":"int64"}`
	w := `{"name":"w","type":"int32","nullable":true},{"name":"name","type":"text"}`
	ends := `{"name":"src","type":"int32","nullable":true},{"name":"dst","type":"int64"},{"name":"w","type":"int32"}`
	schema := map[string]string{
		"a": `{"fields":[` + id + `,` + w + `],"key":["id"]}`, "b": `{"fields":[` + id + `,` + w + `],"key":["id"]}`,
		"c": `{"fields":[{"name":"s","type":"text"},{"name":"n","type":"int32"},` + w + `],"key":["s","n"]}`,
		"r": `{"fields":[{"name":"src","type":"int64"},{"name":"i","type":"int32"},{"name":"dst","type":"int32"},{"name":"w","type":"int32"}],"key":["src","i"]}`,
		"s": `{"fields":[` + id + `,` + ends + `],"key":["id"]}`, "t": `{"fields":[` + id + `,` + ends + `],"key":["id"]}`,
		"u": `{"fields":[` + id + `,{"name":"s","type":"text"},{"name":"n","type":"int64"},{"name":"dst","type":"int64"},{"name":"w","type":"int32"}],"key":["id"]}`,
	}
	from := map[string]SQLFrom{}
	for name, x := range schema {
		from[name] = SQLFrom{Records: df259New(t, s, x, rows[name]...)}
	}
	from["g"] = SQLFrom{Graph: &SQLGraph{
		Vertices: []SQLGraphVertices{{From: "a", Label: "A"}, {From: "b", Label: "B"}, {From: "c", Label: "C"}},
		Edges: []SQLGraphEdges{
			{From: "r", Label: "R", Source: SQLGraphEnd{"A", []string{"src"}}, Target: SQLGraphEnd{"A", []string{"dst"}}},
			{From: "s", Label: "S", Source: SQLGraphEnd{"A", []string{"src"}}, Target: SQLGraphEnd{"B", []string{"dst"}}},
			{From: "t", Label: "T", Source: SQLGraphEnd{"B", []string{"src"}}, Target: SQLGraphEnd{"A", []string{"dst"}}},
			{From: "u", Label: "U", Source: SQLGraphEnd{"C", []string{"s", "n"}}, Target: SQLGraphEnd{"A", []string{"dst"}}},
		}}}
	return g, from
}

// patterns makes up patterns.
func (g *gmGraph) patterns(rnd *rand.Rand) []*gmPattern {
	n := 0
	var verts []gmElem
	vertex := func() gmElem {
		if len(verts) > 0 && rnd.IntN(4) == 0 {
			return gmElem{name: verts[rnd.IntN(len(verts))].name, most: -1}
		}
		n++
		e := gmElem{name: fmt.Sprintf("v%d", n), most: -1, labels: g.labels[rnd.IntN(len(g.labels))]}
		if rnd.IntN(2) == 0 {
			e.most = rnd.IntN(10)
		}
		verts = append(verts, e)
		return e
	}
	var out []*gmPattern
	for range 1 + rnd.IntN(2) {
		p := &gmPattern{mode: "walk"}
		links := rnd.IntN(3)
		if k := rnd.IntN(6); k < 5 {
			links = max(links, 1)
			if k < 4 {
				links = 1
			}
			switch k {
			case 0:
				p.pick = "any"
			case 1:
				p.pick = "all"
			case 2:
				p.mode = []string{"trail", "acyclic", "simple"}[rnd.IntN(3)]
			}
		}
		p.elems = append(p.elems, vertex())
		for range links {
			n++
			e := gmElem{name: fmt.Sprintf("e%d", n), most: -1, dir: rnd.IntN(3) - 1, labels: g.types[rnd.IntN(len(g.types))], min: 1, max: 1}
			if rnd.IntN(3) == 0 {
				e.most = rnd.IntN(10)
			}
			if rnd.IntN(2) == 0 || links == 1 && rnd.IntN(3) > 0 {
				e.quant, e.min = true, rnd.IntN(3)
				e.max = max(1, e.min+rnd.IntN(3))
				if p.pick != "" && rnd.IntN(2) == 0 {
					e.max = -1
				}
			}
			p.elems = append(p.elems, e, vertex())
		}
		out = append(out, p)
	}
	return out
}

// Answers are those of the model, whichever way they are found.
func TestDF263Patterns(t *testing.T) {
	gmCheck(t, 263, func(t *testing.T, s *Store, rnd *rand.Rand) (*gmGraph, map[string]SQLFrom) {
		return gmMake(t, s, rnd, 6+rnd.IntN(8), 8+rnd.IntN(10))
	})
}

func gmCheck(t *testing.T, salt uint64, make func(*testing.T, *Store, *rand.Rand) (*gmGraph, map[string]SQLFrom)) {
	defer func() { gtForce, sqlEager = 0, false }()
	graphs, each := 3, 60
	if *df263Long > 0 {
		graphs, each = *df263Long, 400
	}
	for seed := range graphs {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			rnd := rand.New(rand.NewPCG(uint64(seed), salt))
			s := newTestStore(t)
			g, from := make(t, s, rnd)
			some := 0
			for i := 0; i < each; i++ {
				ps := g.patterns(rnd)
				bare := rnd.IntN(3) == 0 // names alone: then vertices need not be read where edges speak of them
				var cols []string
				var vs, es []string
				var texts []string
				for k, p := range ps {
					texts = append(texts, p.text(fmt.Sprintf("p%d", k)))
					if bare {
						cols = append(cols, fmt.Sprintf("path_length(p%d) AS l%d", k, k))
					} else {
						cols = append(cols, fmt.Sprintf("path_length(p%d) AS l%d, edges(p%d) AS e_%d, vertices(p%d) AS v_%d", k, k, k, k, k, k))
					}
					for j, e := range p.elems {
						if j%2 == 0 && !slices.Contains(vs, e.name) {
							vs = append(vs, e.name)
						} else if j%2 == 1 && !e.quant && p.pick == "" && p.mode == "walk" {
							es = append(es, e.name)
						}
					}
				}
				for _, v := range append(vs, es...) {
					if bare {
						cols = append(cols, fmt.Sprintf("element_id(%s) AS id_%s", v, v))
						continue
					}
					cols = append(cols, fmt.Sprintf("element_id(%s) AS id_%s, %s.w AS w_%s, label(%s) AS l_%s", v, v, v, v, v, v))
				}
				rows, step := 0, ""
				if len(ps) == 1 {
					if rows = rnd.IntN(4); rows == 2 || rows == 3 && len(ps[0].elems) == 1 {
						rows = 0
					}
				}
				switch rows {
				case 1:
					step = " ONE ROW PER VERTEX (x)"
					cols = append(cols, "element_number(x) AS nx, element_id(x) AS ix, x.w AS wx, label(x) AS lx")
				case 3:
					step = " ONE ROW PER STEP (x, y, z)"
					cols = append(cols, "element_number(x) AS nx, element_id(x) AS ix, x.w AS wx, label(x) AS lx, element_number(y) AS ny, element_id(y) AS iy, y.w AS wy, label(y) AS ly",
						"element_number(z) AS nz, element_id(z) AS iz, z.w AS wz, label(z) AS lz")
				}
				text := "SELECT * FROM GRAPH_TABLE (g MATCH " + strings.Join(texts, ", ") + step + " COLUMNS (" + strings.Join(cols, ", ") + "))"
				var want []string
				g.match(ps, func(vars map[string]int, paths []gmPath) {
					var r []any
					for _, p := range paths {
						if r = append(r, len(p.e)); !bare {
							r = append(r, g.ids(p, true), g.ids(p, false))
						}
					}
					for _, v := range vs {
						x := &g.verts[vars[v]]
						if r = append(r, x.id); bare {
							continue
						} else if x.w == nil {
							r = append(r, nil, x.label)
						} else {
							r = append(r, *x.w, x.label)
						}
					}
					for _, e := range es {
						x := &g.edges[vars[e]]
						if r = append(r, x.id); !bare {
							r = append(r, x.w, x.label)
						}
					}
					if rows == 0 {
						want = append(want, fmt.Sprint(r))
						return
					}
					vertex := func(i int) []any {
						x := &g.verts[paths[0].v[i]]
						var w any
						if x.w != nil {
							w = *x.w
						}
						return []any{2*i + 1, x.id, w, x.label}
					}
					for i := range paths[0].v {
						y := append(slices.Clone(r), vertex(i)...)
						if rows == 3 {
							if i < len(paths[0].e) {
								e := &g.edges[paths[0].e[i]]
								y = append(append(y, 2*i+2, e.id, e.w, e.label), vertex(i+1)...)
							} else if i > 0 {
								break
							} else {
								y = append(y, nil, nil, nil, nil, nil, nil, nil, nil)
							}
						}
						want = append(want, fmt.Sprint(y))
					}
				})
				if len(want) > 20000 {
					continue
				}
				slices.Sort(want)
				if len(want) > 0 {
					some++
				}
				for _, force := range []int{0, 1 + 4, 2 + 4, 1 + 8 + 16, 2 + 8} {
					gtForce, sqlEager = force, force&1 != 0
					a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: text, From: from})
					var got []string
					for _, r := range a.rows {
						got = append(got, fmt.Sprint(r))
					}
					slices.Sort(got)
					if err != nil || !slices.Equal(got, want) {
						x, _ := df259Ask(t.Context(), s, &SQLRequest{SQL: text, From: from, Explain: true})
						plan := ""
						if x.head != nil {
							plan = x.head.Plan
						}
						only := func(a, b []string) (out []string) {
							b = slices.Clone(b)
							for _, x := range a {
								if k := slices.Index(b, x); k >= 0 {
									b = slices.Delete(b, k, k+1)
								} else if out = append(out, x); len(out) > 3 {
									break
								}
							}
							return out
						}
						t.Fatalf("%s\nforce %d: %v: %d rows, want %d\nmore %q\nless %q\n%s", text, force, err, len(got), len(want), only(got, want), only(want, got), plan)
					}
				}
			}
			if some < each/5 {
				t.Errorf("%d of %d patterns match anything", some, each)
			}
		})
	}
}

var df263Long = flag.Int("df263long", 0, "graphs with 400 patterns each for TestDF263Patterns")

// FuzzDF263Parse binds and plans any text over a declared graph: an error has a place in the text, and a plan has the columns of the query.
func FuzzDF263Parse(f *testing.F) {
	for _, q := range []string{
		`SELECT * FROM GRAPH_TABLE (g MATCH (a:A WHERE a.w > 1)-[r:R|S]->(b) COLUMNS (a.id AS x, b.w, r.id AS e))`,
		`SELECT p, n FROM GRAPH_TABLE (g MATCH p = ANY SHORTEST (a)-[e]->{1,4}(b:B) WHERE a.w = 3 COLUMNS (path_length(p) AS n, vertices(p) AS p)) t JOIN a ON a.id = t.n ORDER BY n`,
		`SELECT count(*) FROM GRAPH_TABLE (g MATCH ALL SHORTEST (a)<-[e:S]-*(b) COLUMNS (1 AS one))`,
		`SELECT * FROM GRAPH_TABLE (g MATCH TRAIL (a IS A)-[e WHERE e.w < 5]-{0,3}(b) ONE ROW PER STEP (x, y, z) COLUMNS (x.id AS i, y.w, z.id))`,
		`SELECT * FROM GRAPH_TABLE (g MATCH ACYCLIC (a)~[e]~+(b) ONE ROW PER VERTEX (v) COLUMNS (v.id, element_id(v) AS v, vertices(a)))`,
		`WITH t AS (SELECT * FROM GRAPH_TABLE (g MATCH SIMPLE (a)->?(b) KEEP ANY COLUMNS (a.*))) SELECT * FROM t, GRAPH_TABLE (g MATCH (x) COLUMNS (x.w))`,
	} {
		f.Add(q)
	}
	num := func(names ...string) (l []sqlField) {
		for _, n := range names {
			l = append(l, sqlField{name: n, typ: TypedType{Kind: TypedInt64}, null: n == "w"})
		}
		return l
	}
	srcs := []*sqlSource{{name: "a", rows: 9, fields: num("id", "w")}, {name: "b", rows: 5, fields: num("id", "w")}, {name: "r", rows: 30, fields: num("id", "f", "t", "w")}, {name: "s", rows: 20, fields: num("id", "f", "t", "w")}}
	edges := func(name, label, a, b string) SQLGraphEdges {
		return SQLGraphEdges{From: name, Label: label, Key: []string{"id"}, Source: SQLGraphEnd{a, []string{"f"}}, Target: SQLGraphEnd{b, []string{"t"}}}
	}
	g, err := gtDeclared("g", &SQLGraph{
		Vertices: []SQLGraphVertices{{From: "a", Label: "A", Key: []string{"id"}}, {From: "b", Label: "B", Key: []string{"id"}}},
		Edges:    []SQLGraphEdges{edges("r", "R", "A", "A"), edges("s", "S", "A", "B")}}, srcs)
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, text string) {
		q, p, err := sqlParse(text, []json.RawMessage{})
		if err != nil {
			if !errors.Is(err, errSQL) && !errors.Is(err, errSQLOffers) {
				t.Fatal(err)
			}
			return
		}
		b := &sqlBinder{text: text, srcs: map[*sqlFrom]*sqlSource{}, graphs: map[*sqlFrom]*gtGraph{}}
		for _, f := range p.names {
			if f.graph != nil {
				b.graphs[f] = g
			} else if i := slices.IndexFunc(srcs, func(s *sqlSource) bool { return strings.EqualFold(s.name, f.name.text) }); i >= 0 {
				b.srcs[f] = srcs[i]
			}
		}
		r, names, err := b.query(q, nil, nil)
		if err != nil {
			var at *sqlError
			if !errors.As(err, &at) || at.at < 0 || at.at > len(text) {
				t.Fatalf("%q: %v", text, err)
			}
			t.Log(err)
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
