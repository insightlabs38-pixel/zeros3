package main

// Tests of section 16zz27 (DF265): joins of many inputs at once.
import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var df265Long = flag.Int("df265long", 0, "graphs with 300 patterns each for TestDF265Patterns")

// mwtTune sets the variables of the section, and puts them back when the test ends.
func mwtTune(t *testing.T) {
	force, batch, memo, long, far, lot, alone := mwForce, mwBatch, mwMemoMost, mwLong, mwFarBatch, mwLotSize, mwAlone
	t.Cleanup(func() {
		mwForce, mwBatch, mwMemoMost, mwLong, mwFarBatch, mwLotSize, mwAlone = force, batch, memo, long, far, lot, alone
	})
}

// mwtPatterns makes up a pattern whose edges go to and fro between a few vertices.
func (g *gmGraph) mwtPatterns(rnd *rand.Rand) []*gmPattern {
	nv := 2 + rnd.IntN(3)
	seen := map[int]bool{}
	vertex := func(v int) gmElem {
		e := gmElem{name: fmt.Sprintf("v%d", v), most: -1}
		if !seen[v] {
			if seen[v] = true; rnd.IntN(6) == 0 {
				e.labels = g.labels[rnd.IntN(len(g.labels))]
			}
			if rnd.IntN(6) == 0 {
				e.most = 2 + rnd.IntN(10)
			}
		}
		return e
	}
	var out []*gmPattern
	n := 0
	at := rnd.IntN(nv)
	for left := 2 + rnd.IntN(4); left > 0; {
		p := &gmPattern{mode: "walk", elems: []gmElem{vertex(at)}}
		for k := 1 + rnd.IntN(3); k > 0 && left > 0; k-- {
			n++
			e := gmElem{name: fmt.Sprintf("e%d", n), most: -1, dir: rnd.IntN(3) - 1, min: 1, max: 1}
			if rnd.IntN(3) == 0 {
				e.labels = g.types[rnd.IntN(len(g.types))]
			}
			if rnd.IntN(8) == 0 {
				e.most = rnd.IntN(10)
			}
			to := rnd.IntN(nv)
			p.elems = append(p.elems, e, vertex(to))
			at = to
			left--
		}
		out = append(out, p)
		for { // the next one begins at a vertex that is there
			if at = rnd.IntN(nv); seen[at] {
				break
			}
		}
	}
	return out
}

func mwtSame(t *testing.T, s *Store, from map[string]SQLFrom, text string, memory int64, want []string) {
	t.Helper()
	slices.Sort(want)
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: text, From: from, Memory: memory})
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
		t.Fatalf("%s\nforce %d batch %d memo %d long %d: %v: %d rows, want %d\n got %.1500q\nwant %.1500q\n%s", text, mwForce, mwBatch, mwMemoMost, mwLong, err, len(got), len(want), got, want, plan)
	}
}

// Patterns with cycles have the answers of the model that tries all edges: rows, how many there are, sums, and distinct values, whether many inputs are joined at once or not.
func TestDF265Patterns(t *testing.T) {
	mwtTune(t)
	graphs, each := 6, 40
	if *df265Long > 0 {
		graphs, each = *df265Long, 300
	}
	for seed := range graphs {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			rnd := rand.New(rand.NewPCG(uint64(seed), 265))
			s := newTestStore(t)
			var g *gmGraph
			var from map[string]SQLFrom
			if seed%3 == 2 {
				g, from = gmMake(t, s, rnd, 4+rnd.IntN(5), 10+rnd.IntN(10))
			} else {
				g, from = gmNative(t, s, rnd)
			}
			some := 0
			for range each {
				ps := g.mwtPatterns(rnd)
				var texts, vs, es []string
				for k, p := range ps {
					texts = append(texts, strings.TrimPrefix(p.text(fmt.Sprintf("p%d", k)), fmt.Sprintf("p%d = ", k)))
					for j, e := range p.elems {
						if j%2 == 1 {
							es = append(es, e.name)
						} else if !slices.Contains(vs, e.name) {
							vs = append(vs, e.name)
						}
					}
				}
				where, differ := "", []string{}
				if len(vs) > 1 && rnd.IntN(3) == 0 {
					differ = []string{vs[0], vs[1]}
					where = fmt.Sprintf(" WHERE NOT vertex_equal(%s, %s)", vs[0], vs[1])
				} else if rnd.IntN(3) == 0 {
					differ = es[:2]
					where = fmt.Sprintf(" WHERE NOT edge_equal(%s, %s)", es[0], es[1])
				}
				var show, cols []string
				for _, v := range append(slices.Clone(vs), es...) {
					switch rnd.IntN(4) {
					case 0:
						show, cols = append(show, v), append(cols, fmt.Sprintf("element_id(%s) AS %s", v, v))
					case 1:
						show, cols = append(show, v+".w"), append(cols, fmt.Sprintf("%s.w AS w%s", v, v))
					}
				}
				v := vs[rnd.IntN(len(vs))]
				var rows, count, sums, once, differs []string
				values := map[int]bool{}
				n, sum, has := 0, 0, 0
				group, groupW, groupN := map[string]int{}, map[string]int{}, map[string]int{}
				vars := map[string]bool{}
				for _, x := range vs {
					vars[x] = true
				}
				g.match(ps, func(at map[string]int, _ []gmPath) {
					if len(differ) > 0 && at[differ[0]] == at[differ[1]] {
						return
					}
					var r []any
					for _, c := range show {
						name, w, _ := strings.Cut(c, ".")
						switch {
						case vars[name] && w == "":
							r = append(r, g.verts[at[name]].id)
						case vars[name] && g.verts[at[name]].w == nil:
							r = append(r, nil)
						case vars[name]:
							r = append(r, *g.verts[at[name]].w)
						case w == "":
							r = append(r, g.edges[at[name]].id)
						default:
							r = append(r, g.edges[at[name]].w)
						}
					}
					rows = append(rows, fmt.Sprint(r))
					n++
					x := g.verts[at[v]]
					if group[x.id]++; x.w != nil {
						sum, has, values[*x.w] = sum+*x.w, has+1, true
						groupW[x.id] += *x.w
						groupN[x.id]++
					}
				})
				if n > 0 {
					some++
				}
				total := any(nil)
				if has > 0 {
					total = sum
				}
				count = []string{fmt.Sprint([]any{n, has, total})}
				if has > 0 {
					total = 0
					for w := range values {
						total = total.(int) + w
					}
				}
				differs = []string{fmt.Sprint([]any{has, len(values), total})}
				for id, k := range group {
					w := any(nil)
					if groupN[id] > 0 {
						w = groupW[id]
					}
					sums, once = append(sums, fmt.Sprint([]any{id, k, w})), append(once, fmt.Sprint([]any{id}))
				}
				graph := "GRAPH_TABLE (g MATCH " + strings.Join(texts, ", ") + where + " COLUMNS ("
				for _, force := range []int{2, 2, 1, 0} {
					mwForce, mwBatch, mwMemoMost, mwLong, mwFarBatch = force, 1+rnd.IntN(6), 1<<rnd.IntN(6), 1+rnd.IntN(5), 64*(1+rnd.IntN(2))
					mwLotSize, mwAlone = 1+rnd.IntN(3), int64(rnd.IntN(2)*rnd.IntN(60))
					if len(cols) > 0 {
						mwtSame(t, s, from, "SELECT * FROM "+graph+strings.Join(cols, ", ")+"))", 0, rows)
					}
					mwtSame(t, s, from, "SELECT count(*), count(w), sum(w) FROM "+graph+v+".w AS w))", 0, count)
					mwtSame(t, s, from, "SELECT count(w), count(DISTINCT w), sum(DISTINCT w) FROM "+graph+v+".w AS w))", 0, differs)
					mwtSame(t, s, from, "SELECT i, count(*), sum(w) FROM "+graph+"element_id("+v+") AS i, "+v+".w AS w)) GROUP BY i", 0, sums)
					mwtSame(t, s, from, "SELECT DISTINCT i FROM "+graph+"element_id("+v+") AS i))", 0, once)
				}
			}
			if some < each/5 {
				t.Errorf("%d of %d patterns match anything", some, each)
			}
		})
	}
}

// mwtVal is a value of a test's table: a number, a text, or null.
type mwtVal struct {
	null bool
	n    int64
	s    string
}

func (v mwtVal) json(text bool) string {
	if v.null {
		return "null"
	}
	if text {
		return strconv.Quote(v.s)
	}
	return strconv.FormatInt(v.n, 10)
}

// Joins of collections by columns of several types, in circles and not, are those that trying all combinations of rows finds; and so are counts, sums, averages and least values of them.
func TestDF265Joins(t *testing.T) {
	mwtTune(t)
	s := newTestStore(t)
	cols := []struct{ name, typ string }{{"a", "int32"}, {"b", "int64"}, {"u", "uint64"}, {"s", "text"}, {"d", "decimal(9,2)"}}
	kind := []int{0, 0, 0, 1, 2}
	rnd := rand.New(rand.NewPCG(9, 265))
	rounds := 60
	if *df265Long > 0 {
		rounds = 100 * *df265Long
	}
	used := 0
	for range rounds {
		from := map[string]SQLFrom{}
		var rows [][][]mwtVal
		n := 2 + rnd.IntN(3)
		for i := range n {
			fields := `{"name":"id","type":"int32"},{"name":"f","type":"float64"}`
			for _, c := range cols {
				fields += `,{"name":"` + c.name + `","type":"` + c.typ + `","nullable":true}`
			}
			var l [][]mwtVal
			var ops []string
			for k := range rnd.IntN(16) {
				r := make([]mwtVal, len(cols))
				row := fmt.Sprintf(`{"id":%d,"f":%v`, k, mwtFloat(k))
				for c := range cols {
					v := mwtVal{null: rnd.IntN(8) == 0, n: int64(rnd.IntN(4))}
					if v.s = strings.Repeat("x\u00e9", int(v.n)); cols[c].name != "u" && rnd.IntN(6) == 0 {
						v.n = -1
					}
					r[c] = v
					text := v.json(kind[c] == 1)
					if kind[c] == 2 && !v.null {
						text = fmt.Sprintf(`"%d.50"`, max(v.n, 0))
						r[c].n = max(v.n, 0)
					}
					row += `,"` + cols[c].name + `":` + text
				}
				ops, l = append(ops, `{"op":"insert","row":`+row+`}}`), append(l, r)
			}
			rows = append(rows, l)
			from[fmt.Sprintf("t%d", i)] = SQLFrom{Records: df259New(t, s, `{"fields":[`+fields+`],"key":["id"]}`, ops...)}
		}
		type eq struct{ i, c, j, d int }
		var eqs []eq
		text := " FROM t0"
		for i := 1; i < n; i++ {
			var on []string
			for range 1 + rnd.IntN(3) {
				c := rnd.IntN(len(cols))
				d := rnd.IntN(len(cols))
				for kind[d] != kind[c] {
					d = rnd.IntN(len(cols))
				}
				e := eq{rnd.IntN(i), c, i, d}
				eqs, on = append(eqs, e), append(on, fmt.Sprintf("t%d.%s = t%d.%s", e.i, cols[c].name, i, cols[d].name))
			}
			text += fmt.Sprintf(" JOIN t%d ON %s", i, strings.Join(on, " AND "))
		}
		where, op := "", rnd.IntN(8)
		if ops := []string{"<", "<=", ">", ">=", "<>"}; op < len(ops) {
			where = fmt.Sprintf(" WHERE t0.b %s t%d.b", ops[op], n-1)
		}
		var all, groups []string
		at := make([]int, n)
		count, least := 0, int64(1<<40)
		var whole any
		sum := 0.0
		by := map[string]int{}
		var rec func(i int)
		rec = func(i int) {
			for _, e := range eqs {
				if e.j == i-1 {
					x, y := rows[e.i][at[e.i]][e.c], rows[e.j][at[e.j]][e.d]
					if x.null || y.null || kind[e.c] == 1 && x.s != y.s || kind[e.c] != 1 && x.n != y.n {
						return
					}
				}
			}
			if i < n {
				for k := range rows[i] {
					at[i] = k
					rec(i + 1)
				}
				return
			}
			if x, y := rows[0][at[0]][1], rows[n-1][at[n-1]][1]; op < 5 {
				if x.null || y.null || op == 0 && x.n >= y.n || op == 1 && x.n > y.n || op == 2 && x.n <= y.n || op == 3 && x.n < y.n || op == 4 && x.n == y.n {
					return
				}
			}
			all = append(all, fmt.Sprint(at))
			count++
			sum += mwtFloat(at[0])
			if x := rows[0][at[0]][0]; !x.null {
				whole = cmp.Or(whole, any(int64(0))).(int64) + x.n
			}
			least = min(least, int64(at[n-1]))
			by[rows[n-1][at[n-1]][3].json(true)]++
		}
		rec(0)
		if count > 30000 {
			continue
		}
		if count > 0 {
			used++
		}
		for k, c := range by {
			if k == "null" {
				groups = append(groups, fmt.Sprint([]any{nil, c}))
			} else {
				k, _ = strconv.Unquote(k)
				groups = append(groups, fmt.Sprint([]any{k, c}))
			}
		}
		ids := "t0.id AS i0"
		for i := 1; i < n; i++ {
			ids += fmt.Sprintf(", t%d.id AS i%d", i, i)
		}
		total, mean, low := any(nil), any(nil), any(nil)
		if count > 0 {
			total, mean, low = mwtShow(sum), mwtShow(sum/float64(count)), least
		}
		for _, force := range []int{2, 1} {
			mwForce, mwBatch, mwMemoMost, mwLotSize, mwAlone = force, 1+rnd.IntN(5), 1<<rnd.IntN(6), 1+rnd.IntN(3), int64(rnd.IntN(2)*rnd.IntN(60))
			mwtSame(t, s, from, "SELECT "+ids+text+where, 0, slices.Clone(all))
			mwtSame(t, s, from, fmt.Sprintf("SELECT count(*), sum(t0.f), avg(t0.f), min(t%d.id), sum(t0.a)", n-1)+text+where, 0, []string{fmt.Sprint([]any{count, total, mean, low, whole})})
			mwtSame(t, s, from, fmt.Sprintf("SELECT t%d.s, count(*)", n-1)+text+where+fmt.Sprintf(" GROUP BY t%d.s", n-1), 0, groups)
		}
	}
	if used < rounds/4 {
		t.Errorf("%d of %d joins have rows", used, rounds)
	}
}

func mwtShow(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%.1f", f)
	}
	return fmt.Sprint(f)
}

// mwtFloat is a number whose sums are exact in a float.
func mwtFloat(k int) float64 { return float64(k)*0.5 - 2 }

// mwtHub makes a graph with a vertex of many edges, some of them twice, in a circle with others: 0 -> i -> i%7+n.. and 0 -> those, and back.
func mwtHub(t *testing.T, s *Store, n int, index bool) (id string, edges [][2]int) {
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[{"name":"w","type":"int32","optional":true}],"labels":[],"edge_properties":[{"name":"w","type":"int32","optional":true}],"types":[{"name":"E"},{"name":"F"}]}`), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	b := &GraphBatch{}
	for i := range n + 8 {
		v := uint64(i)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	add := func(a, z int) {
		edges = append(edges, [2]int{a, z})
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: []string{"E", "F"}[len(edges)%2], From: GraphID(uint64(a)), To: GraphID(uint64(z))}})
	}
	for i := 1; i < n; i++ {
		if add(0, i); i%5 == 0 {
			add(0, i)
		}
		if i%3 == 0 {
			add(i, n+i%7)
		}
		if i%11 == 0 {
			add(i, 0)
		}
	}
	for i := range 7 {
		add(0, n+i)
	}
	add(0, 0)
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	if index {
		_, err := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
		mustOK(t, err)
	}
	return r.ID, edges
}

// mwtTriangles counts a->b->c, a->c, by trying edges.
func mwtTriangles(edges [][2]int) (n int) {
	out, pairs := map[int][]int{}, map[[2]int]int{}
	for _, e := range edges {
		out[e[0]] = append(out[e[0]], e[1])
		pairs[e]++
	}
	for _, e := range edges {
		for _, c := range out[e[1]] {
			n += pairs[[2]int{e[0], c}]
		}
	}
	return n
}

const mwtTriangle = "SELECT count(*) FROM GRAPH_TABLE (g MATCH (a)-[x]->(b)-[y]->(c), (a)-[z]->(c) COLUMNS (1 AS one))"

// The edges of a vertex with many are read where they are, with an index and without one; generations that were are still answered for.
func TestDF265Hubs(t *testing.T) {
	mwtTune(t)
	mwForce = 2
	for _, index := range []bool{false, true} {
		s := newTestStore(t)
		id, edges := mwtHub(t, s, 3000, index)
		from := map[string]SQLFrom{"g": {Records: id}}
		want := mwtTriangles(edges)
		var rows []string
		for _, e := range edges {
			for _, f := range edges {
				if e[0] == 0 && f[0] == e[1] && f[1] == 0 && e[1] != 0 {
					rows = append(rows, fmt.Sprint([]any{e[1]}))
				}
			}
		}
		for _, long := range []int{16, 700, 1 << 15} {
			mwLong, mwFarBatch, mwAlone = long, 128, int64(long)
			mwtSame(t, s, from, mwtTriangle, 0, []string{fmt.Sprint([]any{want})})
			mwtSame(t, s, from, "SELECT b FROM GRAPH_TABLE (g MATCH (a WHERE a._id = 0)-[x]->(b WHERE b._id > 0)-[y]->(a) COLUMNS (b._id AS b))", 0, slices.Clone(rows))
			mwtSame(t, s, from, "SELECT DISTINCT a, c FROM GRAPH_TABLE (g MATCH (a)-[x]->(b)-[y]->(c), (c)<-[z]-(a) WHERE a._id > c._id COLUMNS (a._id AS a, c._id AS c))", 0, mwtLoops(edges))
		}
		// A change, and the generation before it.
		gone := uint64(0)
		_, err := s.GraphCommit(id, &GraphBatch{Ops: []GraphOp{{Op: "delete", Edge: &GraphElement{ID: &gone}}, {Op: "insert", Edge: &GraphElement{Type: "E", From: GraphID(3), To: GraphID(0)}}}})
		mustOK(t, err)
		now := append(slices.Clone(edges[1:]), [2]int{3, 0})
		mwtSame(t, s, from, mwtTriangle, 0, []string{fmt.Sprint([]any{mwtTriangles(now)})})
		mwtSame(t, s, map[string]SQLFrom{"g": {Records: id, Generation: 2}}, mwtTriangle, 0, []string{fmt.Sprint([]any{want})})
		mwtSame(t, s, from, strings.Replace(mwtTriangle, "g MATCH", "g FOR SYSTEM_VERSION AS OF 2 MATCH", 1), 0, []string{fmt.Sprint([]any{want})})
	}
}

// mwtLoops are the pairs a > c with a->b->c and a->c.
func mwtLoops(edges [][2]int) (out []string) {
	has, seen := map[[2]int]bool{}, map[[2]int]bool{}
	for _, e := range edges {
		has[e] = true
	}
	next := map[int][]int{}
	for _, e := range edges {
		next[e[0]] = append(next[e[0]], e[1])
	}
	for _, e := range edges {
		for _, c := range next[e[1]] {
			if k := [2]int{e[0], c}; e[0] > c && has[k] && !seen[k] {
				seen[k] = true
				out = append(out, fmt.Sprint([]any{e[0], c}))
			}
		}
	}
	return out
}

// What does not fit into the memory of a query goes on by joins of two, or is read again; an answer nobody reads to its end costs what was read of it; what cannot be counted is refused.
func TestDF265Bounds(t *testing.T) {
	mwtTune(t)
	s := newTestStore(t)
	id, edges := mwtHub(t, s, 6000, true)
	from := map[string]SQLFrom{"g": {Records: id}}
	want := []string{fmt.Sprint([]any{mwtTriangles(edges)})}
	for _, mib := range []int64{5, 6, 8, 64} {
		for _, force := range []int{2, 0} {
			mwForce = force
			mwtSame(t, s, from, mwtTriangle, mib<<20, slices.Clone(want))
			// Something is asked of an edge: all of them are held.
			mwtSame(t, s, from, strings.Replace(mwtTriangle, "[y]", "[y WHERE y.w IS NULL]", 1), mib<<20, slices.Clone(want))
		}
	}
	// Long texts that the answer needs of every input.
	var ops []string
	for i := range 3000 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"k":%d,"t":"%s"}}`, i, i/3*3+(i+1)%3, strings.Repeat(string(rune('a'+i%26)), 1000+i)))
	}
	long := map[string]SQLFrom{"t": {Records: df259New(t, s, `{"fields":[{"name":"id","type":"int32"},{"name":"k","type":"int32"},{"name":"t","type":"text"}],"key":["id"]}`, ops...)}}
	sum := 0
	for i := range 3000 {
		sum += 1000 + i
	}
	mwForce = 2
	for _, mib := range []int64{6, 128} {
		text := "SELECT count(*), sum(length(x.t)), min(y.t) < max(z.t) FROM t x JOIN t y ON y.id = x.k JOIN t z ON z.id = y.k AND z.k = x.id"
		mwtSame(t, s, long, text, mib<<20, []string{fmt.Sprint([]any{3000, sum, true})})
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: text, From: long, Memory: mib << 20})
		mustOK(t, err)
		if at := strings.Contains(string(a.end.Stats), `"op":"meet"`); at != (mib == 128) {
			t.Errorf("%d MiB: at once %v", mib, at)
		}
	}
	mwForce = 0
	n := 0
	stop := errors.New("enough")
	_, err := s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: "SELECT b, c, d FROM GRAPH_TABLE (g MATCH (a)-[x]->(b), (a)-[y]->(c), (a)-[z]->(d)-[u]->(a) COLUMNS (b._id AS b, c._id AS c, d._id AS d))", From: from}, func(*SQLHead) error { return nil }, func([]byte) error {
		if n++; n == 5000 {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || n != 5000 {
		t.Errorf("an answer that is left: %d rows, %v", n, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	n = 0
	_, err = s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "SELECT b, c, d FROM GRAPH_TABLE (g MATCH (a)-[x]->(b), (a)-[y]->(c), (a)-[z]->(d)-[u]->(a) COLUMNS (b._id AS b, c._id AS c, d._id AS d))", From: from}, func(*SQLHead) error { return nil }, func([]byte) error {
		if n++; n == 3000 {
			cancel()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("a question that is cancelled: %v", err)
	}
	// 7000 to the 5th are more than 2^63, and to the 4th fewer.
	star := func(k int) string {
		l := make([]string, k)
		for i := range l {
			l[i] = fmt.Sprintf("(a)-[x%d]->(b%d)", i, i)
		}
		return "SELECT count(*) AS n FROM GRAPH_TABLE (g MATCH " + strings.Join(l, ", ") + " WHERE a._id = 0 COLUMNS (1 AS one))"
	}
	d := 0
	for _, e := range edges {
		d += b2i(e[0] == 0)
	}
	mwtSame(t, s, from, star(4), 0, []string{fmt.Sprint([]any{d * d * d * d})})
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: star(5), From: from}); !errors.Is(err, errMwMany) && !errors.Is(err, errBagCount) {
		t.Errorf("a count of more than 2^63 rows: %v", err)
	}
	// 2^60 for each of eight vertices fit, and all of them together not into 63.
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[],"labels":[],"edge_properties":[],"types":[{"name":"E"}]}`), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	b := &GraphBatch{}
	for i := range 9 {
		v := uint64(i)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	for i := range 8 * 1024 {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "E", From: GraphID(uint64(i % 8)), To: GraphID(8)}})
	}
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	mwLotSize, mwAlone = 1, 0
	from = map[string]SQLFrom{"g": {Records: r.ID}}
	all := strings.Replace(star(6), " WHERE a._id = 0", "", 1)
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: all, From: from}); !errors.Is(err, errBagCount) {
		t.Errorf("a count of 2^63 rows: %v", err)
	}
	mwtSame(t, s, from, strings.Replace(all, "WHERE", "", 1)[:len(all)-len(" COLUMNS (1 AS one))")]+" WHERE a._id < 7 COLUMNS (1 AS one))", 0, []string{fmt.Sprint([]any{int64(7) << 60})})
}

// A chain and a wheel of many edges find an order soon.
func TestDF265Long(t *testing.T) {
	mwtTune(t)
	s := newTestStore(t)
	id, edges := mwtHub(t, s, 40, true)
	from := map[string]SQLFrom{"g": {Records: id}}
	chain, wheel := "(v0)", "(h)"
	for i := range 15 {
		chain += fmt.Sprintf("-[e%d]->(v%d)", i, i+1)
	}
	for i := range 7 {
		wheel += fmt.Sprintf(", (h)-[s%d]->(r%d), (r%d)-[t%d]-(r%d)", i, i, i, i, (i+1)%7)
	}
	ways := map[int]int{} // walks of 15 edges, by their last vertex
	for i := range 48 {
		ways[i] = 1
	}
	for range 15 {
		next := map[int]int{}
		for _, e := range edges {
			next[e[1]] += ways[e[0]]
		}
		ways = next
	}
	n := 0
	for _, w := range ways {
		n += w
	}
	mwtSame(t, s, from, "SELECT count(*) FROM GRAPH_TABLE (g MATCH "+chain+" COLUMNS (1 AS one))", 0, []string{fmt.Sprint([]any{n})})
	both, out := map[[2]int]int{}, map[[2]int]int{}
	for _, e := range edges {
		out[e]++
		both[e]++
		if e[0] != e[1] {
			both[[2]int{e[1], e[0]}]++
		}
	}
	n = 0
	for h := range 48 { // closed walks of 7 edges over what h leads to
		for first := range 48 {
			at := map[int]int{first: out[[2]int{h, first}]}
			for i := range 7 {
				next := map[int]int{}
				for v, w := range at {
					for u := range 48 {
						if k := both[[2]int{v, u}]; k > 0 && w > 0 {
							if i < 6 {
								k *= out[[2]int{h, u}]
							}
							next[u] += w * k
						}
					}
				}
				at = next
			}
			n += at[first]
		}
	}
	mwtSame(t, s, from, "SELECT count(*) FROM GRAPH_TABLE (g MATCH "+strings.TrimPrefix(wheel, "(h), ")+" COLUMNS (1 AS one))", 0, []string{fmt.Sprint([]any{n})})
}

// Which plan is taken: circles at once, counts without listing, chains that are listed by joins of two; and where joins of two have little between them, those.
func TestDF265Choice(t *testing.T) {
	mwtTune(t)
	s := newTestStore(t)
	id, _ := mwtHub(t, s, 6000, true)
	var few, many []string
	for i := range 9000 {
		if many = append(many, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"a":%d,"b":%d}}`, i, i%8000, i%7)); i < 40 {
			few = append(few, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"a":%d,"b":%d}}`, i, i, i%7))
		}
	}
	schema := `{"fields":[{"name":"id","type":"int32"},{"name":"a","type":"int32"},{"name":"b","type":"int32"}],"key":["id"]}`
	from := map[string]SQLFrom{"g": {Records: id}, "few": {Records: df259New(t, s, schema, few...)}, "many": {Records: df259New(t, s, schema, many...)}}
	for _, q := range []struct {
		sql  string
		meet bool
	}{
		{mwtTriangle, true},
		{"SELECT b FROM GRAPH_TABLE (g MATCH (a)-[x]->(b)-[y]->(c), (a)-[z]->(c) COLUMNS (b._id AS b))", true},
		{"SELECT count(*) FROM GRAPH_TABLE (g MATCH (a)-[x]->(b), (a)-[y]->(c) COLUMNS (1 AS one))", true},
		{"SELECT b FROM GRAPH_TABLE (g MATCH (a)-[x]->(b)-[y]->(c) COLUMNS (b._id AS b))", false},
		{"SELECT x.id FROM few x JOIN many y ON y.a = x.a JOIN many z ON z.id = y.id AND z.b = x.b", false},
	} {
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q.sql, From: from, Explain: true})
		mustOK(t, err)
		if got := strings.Contains(a.head.Plan, "meet at once"); got != q.meet {
			t.Errorf("%s: at once %v, want %v\n%s", q.sql, got, q.meet, a.head.Plan)
		}
	}
}

// Edges that are rows of a collection, with an index that has them by vertex and without: patterns of joins are what trying all edges finds, also after changes, for what was before, and where the index is old.
func TestDF265Typed(t *testing.T) {
	mwtTune(t)
	rnd := rand.New(rand.NewPCG(4, 265))
	s := newTestStore(t)
	rounds := 3
	if *df265Long > 0 {
		rounds = 3 * *df265Long
	}
	type edge struct {
		id, a, b int
		label    string // "": null
	}
	for round := range rounds {
		id := df259New(t, s, `{"fields":[{"name":"id","type":"int32"},{"name":"a","type":"int64"},{"name":"b","type":"int32"},{"name":"l","type":"text","nullable":true}],"key":["id"]}`)
		n := 6 + rnd.IntN(8)
		var gens [][]edge
		edges := map[int]edge{}
		change := func(k int) {
			var ops []string
			for _, i := range rnd.Perm(60)[:k] {
				if _, ok := edges[i]; ok && rnd.IntN(3) == 0 {
					delete(edges, i)
					ops = append(ops, fmt.Sprintf(`{"op":"delete","key":[%d]}`, i))
					continue
				}
				e := edge{i, rnd.IntN(n) * rnd.IntN(3) * 7, rnd.IntN(n) * rnd.IntN(3) * 7, []string{"", "x", "y", "y"}[rnd.IntN(4)]}
				edges[i] = e
				ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"a":%d,"b":%d,"l":%s}}`, i, e.a, e.b, mwtVal{null: e.label == "", s: e.label}.json(true)))
			}
			var l []edge
			df259Put(t, s, id, ops...)
			for _, e := range edges {
				l = append(l, e)
			}
			gens = append(gens, l)
		}
		for range 40 { // rows alone at first, so that deletes have something
			i := rnd.IntN(60)
			edges[i] = edge{i, rnd.IntN(n) * 7, rnd.IntN(n) * 7, []string{"", "x", "y", "y"}[rnd.IntN(4)]}
		}
		var ops []string
		for i, e := range edges {
			ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"a":%d,"b":%d,"l":%s}}`, i, e.a, e.b, mwtVal{null: e.label == "", s: e.label}.json(true)))
		}
		df259Put(t, s, id, ops...)
		var l []edge
		for _, e := range edges {
			l = append(l, e)
		}
		gens = append(gens, l)
		if round%3 > 0 {
			def := AdjacencyDef{Source: id, From: IndexField{Path: "a"}, To: IndexField{Path: "b"}, Label: &IndexField{Path: "l"}}
			if round%3 == 2 {
				def.Label = nil
			}
			x, err := s.AdjCreate(def, AdjRefreshOptions{})
			mustOK(t, err)
			if round%2 == 0 {
				change(12)
				_, err = s.AdjRefresh(x.Root.ID, AdjRefreshOptions{})
				mustOK(t, err)
				change(5) // it does not answer for this one
			}
		}
		by := 0
		for range 50 {
			g := rnd.IntN(len(gens))
			k := 2 + rnd.IntN(3)
			nv := 2 + rnd.IntN(3)
			type atom struct {
				a, b  int
				label string
			}
			var atoms []atom
			var from, where []string
			at := make([]string, nv)
			for i := range k {
				y := atom{rnd.IntN(nv), rnd.IntN(nv), ""}
				if i > 0 {
					y.a = []int{atoms[rnd.IntN(i)].a, atoms[rnd.IntN(i)].b}[rnd.IntN(2)]
				}
				if rnd.IntN(3) == 0 {
					y.label = []string{"x", "y", "z"}[rnd.IntN(3)]
					where = append(where, fmt.Sprintf("e%d.l = '%s'", i, y.label))
				}
				for _, z := range []struct {
					v    int
					name string
				}{{y.a, fmt.Sprintf("e%d.a", i)}, {y.b, fmt.Sprintf("e%d.b", i)}} {
					if at[z.v] != "" {
						where = append(where, at[z.v]+" = "+z.name)
					} else {
						at[z.v] = z.name
					}
				}
				if y.a == y.b && at[y.a] != fmt.Sprintf("e%d.a", i) {
					where = append(where, fmt.Sprintf("e%d.a = e%d.b", i, i))
				}
				atoms, from = append(atoms, y), append(from, fmt.Sprintf("e FOR SYSTEM_VERSION AS OF %d AS e%d", g+2, i))
			}
			less, one := -1, -1
			if at[1] != "" && at[0] != "" && rnd.IntN(2) == 0 {
				less = rnd.IntN(5)
				where = append(where, at[0]+[]string{" < ", " <= ", " > ", " >= ", " <> "}[less]+at[1])
			}
			if at[0] != "" && rnd.IntN(4) == 0 {
				one = 7 * rnd.IntN(n)
				where = append(where, fmt.Sprintf("%s = %d", at[0], one))
			}
			val := make([]int, nv)
			has := make([]bool, nv)
			count := 0
			var rows, named []string
			ids := make([]int, k)
			once := map[string]bool{}
			show := slices.IndexFunc(at, func(s string) bool { return s != "" })
			var rec func(i int)
			rec = func(i int) {
				if i == k {
					x, y := val[0], val[1]
					if less == 0 && x >= y || less == 1 && x > y || less == 2 && x <= y || less == 3 && x < y || less == 4 && x == y || one >= 0 && val[0] != one {
						return
					}
					count++
					r := []any{}
					for v := range val {
						if at[v] != "" {
							r = append(r, val[v])
						}
					}
					rows = append(rows, fmt.Sprint(r))
					named = append(named, fmt.Sprint([]any{ids[0], ids[k-1], val[show]}))
					once[fmt.Sprint([]any{val[show]})] = true
					return
				}
				y := atoms[i]
				for _, e := range gens[g] {
					if y.label != "" && e.label != y.label || has[y.a] && val[y.a] != e.a || has[y.b] && val[y.b] != e.b || y.a == y.b && e.a != e.b {
						continue
					}
					was, was2 := has[y.a], has[y.b]
					old, old2 := val[y.a], val[y.b]
					has[y.a], has[y.b], val[y.a], val[y.b] = true, true, e.a, e.b
					ids[i] = e.id
					rec(i + 1)
					val[y.a], val[y.b] = old, old2
					has[y.a], has[y.b] = was, was2
				}
			}
			rec(0)
			var cols []string
			for v := range at {
				if at[v] != "" {
					cols = append(cols, fmt.Sprintf("%s AS v%d", at[v], v))
				}
			}
			text := " FROM " + strings.Join(from, ", ")
			if len(where) > 0 {
				text += " WHERE " + strings.Join(where, " AND ")
			}
			var single []string
			for r := range once {
				single = append(single, r)
			}
			for _, force := range []int{2, 1, 0} {
				mwForce, mwBatch, mwMemoMost, mwLong, mwFarBatch = force, 1+rnd.IntN(5), 1<<rnd.IntN(6), 2+rnd.IntN(8), 64*(1+rnd.IntN(2))
				mwLotSize, mwAlone = 1+rnd.IntN(3), int64(rnd.IntN(2)*rnd.IntN(60))
				src := map[string]SQLFrom{"e": {Records: id}}
				mwtSame(t, s, src, "SELECT count(*)"+text, 0, []string{fmt.Sprint([]any{count})})
				mwtSame(t, s, src, "SELECT DISTINCT "+cols[0]+text, 0, slices.Clone(single))
				if len(rows) < 20000 {
					mwtSame(t, s, src, "SELECT "+strings.Join(cols, ", ")+text, 0, slices.Clone(rows))
					mwtSame(t, s, src, fmt.Sprintf("SELECT e0.id AS i, e%d.id AS j, %s", k-1, cols[0])+text, 0, slices.Clone(named))
				}
				if force == 2 {
					a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "SELECT count(*)" + text, From: src})
					mustOK(t, err)
					by += strings.Count(string(a.end.Stats), "by vertex")
				}
			}
		}
		if round%3 > 0 != (by > 0) {
			t.Errorf("round %d: %d questions were answered by an index", round, by)
		}
	}
}

// Where packs are remote, the lists that values of a step lead to are asked for together.
func TestDF265Remote(t *testing.T) {
	mwtTune(t)
	df261Set(t, 5000, 1200, 1<<19)
	dir := t.TempDir()
	s := df245Must(OpenStore(dir))(t)
	const n = 24000
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[],"labels":[],"edge_properties":[],"types":[{"name":"E"}]}`), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	b := &GraphBatch{}
	out := map[int][]int{}
	rnd := rand.New(rand.NewPCG(5, 265))
	add := func(a, z int) {
		out[a] = append(out[a], z)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "E", From: GraphID(uint64(a)), To: GraphID(uint64(z))}})
	}
	for i := range n {
		v := uint64(i)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	for i := range n { // vertices that 0 leads to are far apart
		if add(i, rnd.IntN(n)); i%120 == 7 {
			add(0, i)
			add(i, (i+120)%n)
		}
		add(i, rnd.IntN(n))
		add(i, rnd.IntN(n))
	}
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	_, err = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
	mustOK(t, err)
	mustOK(t, s.Close())
	net := df255Cold(t, dir, true)
	s = df255Fresh(t, dir, net)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	to, want := map[int]int{}, 0
	for _, c := range out[0] {
		to[c]++
	}
	for _, b := range out[0] {
		for _, c := range out[b] {
			want += to[c]
		}
	}
	mwOrder = []int{0, 1, 2}
	defer func() { mwOrder = nil }()
	mwtSame(t, s, map[string]SQLFrom{"g": {Records: r.ID}}, "SELECT count(*) FROM GRAPH_TABLE (g MATCH (a)-[x]->(b)-[y]->(c), (a)-[z]->(c) WHERE a._id = 0 COLUMNS (1 AS one))", 0, []string{fmt.Sprint([]any{want})})
	t.Logf("%d requests for the lists of %d vertices", net.gets.Load(), len(out[0]))
	if gets := net.gets.Load(); gets == 0 || gets > 45 || len(out[0]) < 200 {
		t.Errorf("%d requests for the lists of %d vertices", gets, len(out[0]))
	}
}

// Vertices of several labels, more than a batch of each; squares and circles of five whose parts are asked for again and again; edges that are nothing but their ends, many at one vertex.
func TestDF265Shapes(t *testing.T) {
	mwtTune(t)
	s := newTestStore(t)
	rnd := rand.New(rand.NewPCG(8, 265))
	for _, index := range []bool{false, true} {
		x := &GraphSchema{}
		mustOK(t, exactJSON([]byte(`{"vertex_properties":[],"labels":[{"name":"A"},{"name":"B"},{"name":"C"}],"edge_properties":[],"types":[{"name":"R","from":["A","B"],"to":["A","B","C"]},{"name":"S"}]}`), x))
		r, err := s.GraphCreate(x, "")
		mustOK(t, err)
		b := &GraphBatch{}
		const n = 60
		label := make([]string, n)
		for i := range n {
			label[i] = []string{"A", "A", "A", "B", "C"}[rnd.IntN(5)]
			if i > 30 && label[i] == "A" && rnd.IntN(3) > 0 {
				label[i] = "B"
			}
			v := uint64(i)
			b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v, Labels: &[]string{label[i]}}})
		}
		var w [n][n]int
		for range 420 {
			a, z := rnd.IntN(n), rnd.IntN(n)
			if label[a] == "C" {
				continue
			}
			w[a][z]++
			b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "R", From: GraphID(uint64(a)), To: GraphID(uint64(z))}})
		}
		_, err = s.GraphCommit(r.ID, b)
		mustOK(t, err)
		if index {
			_, err := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
			mustOK(t, err)
		}
		times := func(a, b *[n][n]int) *[n][n]int {
			var c [n][n]int
			for i := range n {
				for j := range n {
					for k := range n {
						c[i][k] += a[i][j] * b[j][k]
					}
				}
			}
			return &c
		}
		two := times(&w, &w)
		three := times(two, &w)
		square, five, out, in, pairs := 0, 0, 0, 0, 0
		for i := range n {
			d, e := 0, 0
			for j := range n {
				square += two[i][j] * two[i][j]
				five += two[i][j] * three[i][j]
				d, e = d+w[i][j], e+w[j][i]
				pairs += w[i][j] * w[j][i]
			}
			out, in = out+d*d, in+e*e
		}
		from := map[string]SQLFrom{"g": {Records: r.ID}}
		for _, batch := range []int{1, 2, 3, 7, 1024} {
			for _, memo := range []int{1, 8, 1 << 18} {
				mwForce, mwBatch, mwMemoMost, mwLotSize, mwAlone = 2, batch, memo, 1+rnd.IntN(4), int64(rnd.IntN(2)*1000)
				for q, want := range map[string]int{
					"(a)-[p IS R]->(b)-[q IS R]->(c), (a)-[r IS R]->(d)-[s IS R]->(c)":               square,
					"(a)-[p IS R]->(b)-[q IS R]->(c), (a)-[r IS R]->(d)-[s IS R]->(e)-[t IS R]->(c)": five,
					"(a)<-[p IS R]-(b), (a)<-[q IS R]-(c)":                                           in,
					"(a)-[p IS R]->(b), (a)-[q IS R]->(c)":                                           out,
					"(a)-[p IS R]->(b)-[q IS R]->(a)":                                                pairs,
				} {
					mwtSame(t, s, from, "SELECT count(*) FROM GRAPH_TABLE (g MATCH "+q+" COLUMNS (1 AS one))", 0, []string{fmt.Sprint([]any{want})})
				}
			}
		}
	}
	// Pairs are their keys: a place in the index is then the ends alone.
	id := df259New(t, s, `{"fields":[{"name":"a","type":"int32"},{"name":"b","type":"int32"}],"key":["a","b"]}`)
	var ops []string
	has := map[[2]int]bool{}
	for i := range 900 {
		for _, e := range [][2]int{{0, i}, {i, 0}, {i, i % 31}, {i % 17, i}} {
			if !has[e] && (e[0]+e[1])%5 > 0 {
				has[e] = true
				ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"a":%d,"b":%d}}`, e[0], e[1]))
			}
		}
	}
	df259Put(t, s, id, ops...)
	_, err := s.AdjCreate(AdjacencyDef{Source: id, From: IndexField{Path: "a"}, To: IndexField{Path: "b"}}, AdjRefreshOptions{})
	mustOK(t, err)
	n := 0
	for e := range has {
		for c := range 900 {
			n += b2i(has[[2]int{e[1], c}] && has[[2]int{e[0], c}])
		}
	}
	for _, long := range []int{8, 200, 1 << 15} {
		mwForce, mwBatch, mwLong, mwFarBatch = 2, 1024, long, 64
		mwtSame(t, s, map[string]SQLFrom{"e": {Records: id}}, "SELECT count(*) FROM e x JOIN e y ON y.a = x.b JOIN e z ON z.a = x.a AND z.b = y.b", 0, []string{fmt.Sprint([]any{n})})
	}
}
