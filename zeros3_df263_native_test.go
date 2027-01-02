package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// gmNative makes a random graph of the store, whose vertices have several labels or none, and one of whose types has no direction.
func gmNative(t *testing.T, s *Store, rnd *rand.Rand) (*gmGraph, map[string]SQLFrom) {
	g := &gmGraph{labels: [][]string{{"A"}, {"B"}, {"A", "B"}, {"C"}, nil, nil}, types: [][]string{{"R"}, {"S"}, {"R", "S"}, {"T"}, {"T", "R"}, nil}}
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[{"name":"w","type":"int32","optional":true}],"labels":[{"name":"A"},{"name":"B"},{"name":"C"}],
		"edge_properties":[{"name":"w","type":"int32"}],"types":[{"name":"R","from":["A","B"],"to":["A"]},{"name":"S"},{"name":"T","undirected":true}]}`), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	b := &GraphBatch{}
	n := 5 + rnd.IntN(8)
	id := func(i int) *uint64 { y := uint64(i); return &y }
	at := map[int]int{}
	for i := range n {
		v := gmVert{id: fmt.Sprint(i * 100)}
		var l []string
		for _, y := range []string{"A", "B", "C"} {
			if rnd.IntN(2) == 0 {
				l = append(l, y)
			}
		}
		e := &GraphElement{ID: id(i * 100), Labels: &l}
		if w := rnd.IntN(12); w < 10 {
			v.w = &w
			e.Properties = []byte(fmt.Sprintf(`{"w":%d}`, w))
		}
		v.label = strings.Join(l, ":")
		at[i] = len(g.verts)
		g.verts = append(g.verts, v)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: e})
	}
	for i := range 12 + rnd.IntN(24) {
		from, to := rnd.IntN(n), rnd.IntN(n)
		y := gmEdge{label: []string{"R", "S", "S", "T"}[rnd.IntN(4)], id: fmt.Sprint(i * 37), rank: i, from: from, to: to, w: rnd.IntN(10)}
		if y.both = y.label == "T"; y.label == "R" && (strings.Trim(g.verts[from].label, "C:") == "" || !strings.Contains(g.verts[to].label, "A")) {
			continue
		}
		g.edges = append(g.edges, y)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{ID: id(i * 37), Type: y.label, From: GraphID(uint64(from * 100)), To: GraphID(uint64(to * 100)), Properties: []byte(fmt.Sprintf(`{"w":%d}`, y.w))}})
	}
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	if rnd.IntN(2) == 0 { // its edges by vertex, in pages of their own
		_, err := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
		mustOK(t, err)
	}
	return g, map[string]SQLFrom{"g": {Records: r.ID}}
}

func TestDF263Native(t *testing.T) { gmCheck(t, 22, gmNative) }

// Traversals of a graph of the store (section 16zz24) are those of the model, by the graph's own order and by an adjacency index, which a fork of the graph uses too, as long as its records are the same.
func TestDF263Traverse(t *testing.T) {
	ways := map[string]int{}
	for seed := range 6 {
		rnd := rand.New(rand.NewPCG(uint64(seed), 24))
		s := newTestStore(t)
		g, from := gmNative(t, s, rnd)
		for i := range g.edges { // here every edge counts as it was given
			g.edges[i].both = false
		}
		id := from["g"].Records
		if seed%3 == 0 {
			f, err := s.GraphFork(id, 0, "")
			mustOK(t, err)
			id = f.ID
		}
		ask := func(q string) (rows []string, way string) {
			r := &TraverseRequest{}
			mustOK(t, exactJSON([]byte(q), r))
			r.Graph = TraverseGraph{Edges: RelFrom{Kind: "graph", ID: id}}
			_, err := s.Traverse(t.Context(), r, func(h *TraverseHead) error { way = h.Out + " " + h.In; return nil }, func(b []byte) error { rows = append(rows, string(b)); return nil })
			mustOK(t, err)
			return rows, way
		}
		for v := range g.verts {
			for _, dir := range []string{"out", "in", "both"} {
				for _, types := range [][]string{nil, {"R"}, {"S", "T"}} {
					e := &gmElem{most: -1, labels: types, dir: map[string]int{"out": 1, "in": -1, "both": 0}[dir], min: 0, max: -1}
					want := map[string]int{}
					for _, p := range g.walks(v, e, "walk", "any") {
						want[g.verts[p.v[len(p.v)-1]].id] = len(p.e)
					}
					l, _ := json.Marshal(types)
					rows, way := ask(fmt.Sprintf(`{"find":"reach","from":[%s],"step":{"direction":%q,"labels":%s}}`, g.verts[v].id, dir, l))
					ways[way]++
					got := map[string]int{}
					for _, r := range rows {
						var x struct {
							Vertex json.Number
							Depth  int
						}
						mustOK(t, json.Unmarshal([]byte(r), &x))
						got[string(x.Vertex)] = x.Depth
					}
					if !maps.Equal(got, want) {
						t.Fatalf("seed %d: from %s %s %q: %v, want %v\n%q", seed, g.verts[v].id, dir, types, got, want, rows)
					}
				}
			}
		}
		// Conditions and properties, edge by edge.
		for v := range g.verts {
			var want []string
			for _, h := range g.hops(v, &gmElem{dir: 1, most: 5}) {
				if w := g.verts[h[1]].w; w != nil && *w >= 2 {
					want = append(want, fmt.Sprint(g.edges[h[0]].id, g.edges[h[0]].w, *w))
				}
			}
			rows, _ := ask(fmt.Sprintf(`{"find":"walks","from":[%s],"steps":[{"where":{"op":"le","args":[{"field":"w"},{"value":5}]},"vertex":{"op":"ge","args":[{"field":"w"},{"value":2}]}}],"edge_fields":["w"],"vertex_fields":["w"]}`, g.verts[v].id))
			if len(rows) != len(want) {
				t.Fatalf("walks from %s: %q, want %q", g.verts[v].id, rows, want)
			}
		}
	}
	s := newTestStore(t) // weights of all edges are looked at where that is asked for
	_, from := gmNative(t, s, rand.New(rand.NewPCG(1, 24)))
	for _, w := range []string{`{"field":"w"}`, `{"op":"-","args":[{"field":"w"},{"value":5}]}`} {
		q := &TraverseRequest{}
		mustOK(t, exactJSON([]byte(`{"find":"reach","from":[0],"weight":`+w+`,"check_weights":true}`), q))
		q.Graph = TraverseGraph{Edges: RelFrom{Kind: "graph", ID: from["g"].Records}}
		_, err := s.Traverse(t.Context(), q, func(*TraverseHead) error { return nil }, func([]byte) error { return nil })
		if (err == nil) != (w == `{"field":"w"}`) {
			t.Errorf("weights %s: %v", w, err)
		}
	}
	if len(ways) != 2 || ways["adjacency adjacency"] == 0 {
		t.Errorf("ways %v", ways)
	}
}

// Every mode of paths on small graphs with many circles: between all vertices, to some of them, and back to the first.
func TestDF263Modes(t *testing.T) {
	defer func() { gtForce = 0 }()
	s := newTestStore(t)
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[{"name":"w","type":"int32","optional":true}],"labels":[],"edge_properties":[{"name":"w","type":"int32"}],"types":[{"name":"R"},{"name":"S"}]}`), x))
	for seed := range 2 {
		rnd := rand.New(rand.NewPCG(uint64(seed), 77))
		r, err := s.GraphCreate(x, "")
		mustOK(t, err)
		g := &gmGraph{}
		var ops []string
		const n = 5
		for v := range n {
			w := v
			g.verts = append(g.verts, gmVert{id: fmt.Sprint(v), w: &w})
			ops = append(ops, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d,"properties":{"w":%d}}}`, v, v))
		}
		for i := range 8 + seed {
			e := gmEdge{label: []string{"R", "S"}[i%2], id: fmt.Sprint(i), rank: i, from: rnd.IntN(n), to: rnd.IntN(n)}
			g.edges = append(g.edges, e)
			ops = append(ops, fmt.Sprintf(`{"op":"insert","edge":{"id":%d,"type":%q,"from":%d,"to":%d,"properties":{"w":0}}}`, i, e.label, e.from, e.to))
		}
		_, err = s.GraphCommit(r.ID, gmBatch(t, ops...))
		mustOK(t, err)
		for _, mode := range []string{"walk", "trail", "acyclic", "simple", "any", "all"} {
			for dir := -1; dir <= 1; dir++ {
				for _, k := range [][2]int{{0, 2}, {1, 4}, {2, 3}, {0, -1}, {2, -1}} {
					if mode == "walk" && k[1] < 0 {
						continue
					}
					for most := -1; most < n; most += 2 { // where paths end: anywhere, or at 2 or 4 of the vertices
						p := &gmPattern{mode: mode, elems: []gmElem{{name: "a", most: -1}, {name: "e", most: -1, dir: dir, quant: true, min: k[0], max: k[1]}, {name: "b", most: most}}}
						if mode == "any" || mode == "all" {
							p.mode, p.pick = "walk", mode
						}
						var want []string
						g.match([]*gmPattern{p}, func(_ map[string]int, paths []gmPath) {
							want = append(want, g.ids(paths[0], false)+" "+g.ids(paths[0], true))
						})
						slices.Sort(want)
						for _, force := range []int{1, 2} {
							gtForce = force
							a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "SELECT * FROM GRAPH_TABLE (g MATCH " + p.text("p") + " COLUMNS (vertices(p) AS v, edges(p) AS e))", From: map[string]SQLFrom{"g": {Records: r.ID}}})
							mustOK(t, err)
							var got []string
							for _, r := range a.rows {
								got = append(got, fmt.Sprintf("%v %v", r...))
							}
							if slices.Sort(got); !slices.Equal(got, want) {
								t.Fatalf("%s, force %d: %d rows, want %d\n got %q\nwant %q", p.text("p"), force, len(got), len(want), got, want)
							}
						}
					}
				}
			}
		}
	}
}

// A join that looks up what its small side has gives the rows of one that reads both sides, whatever the kind of join, and of its keys.
func TestDF263Lookups(t *testing.T) {
	defer func() { gtForce = 0 }()
	s := newTestStore(t)
	var ops []string
	for i := range 6000 {
		k := "null"
		if i%10 > 0 {
			k = fmt.Sprint(i % 700)
		}
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"id":%d,"k":%s,"t":"t%d"}}`, i, k, i%900))
	}
	from := map[string]SQLFrom{"big": {Records: df259New(t, s, `{"fields":[{"name":"id","type":"int32"},{"name":"k","type":"int64","nullable":true},{"name":"t","type":"text"}],"key":["id"]}`, ops...)},
		"few": {Records: df259New(t, s, `{"fields":[{"name":"n","type":"int64"},{"name":"v","type":"int64","nullable":true},{"name":"s","type":"text"}],"key":["n"]}`, `{"op":"put","row":{"n":1,"v":5,"s":"t5"}}`, `{"op":"put","row":{"n":2,"v":5,"s":"t899"}}`,
			`{"op":"put","row":{"n":3,"v":null,"s":"none"}}`, `{"op":"put","row":{"n":4,"v":5999,"s":"t0"}}`, `{"op":"put","row":{"n":5,"v":5000000000,"s":"t7"}}`, `{"op":"put","row":{"n":6,"v":-1,"s":""}}`)},
		"none": {Records: df259New(t, s, `{"fields":[{"name":"n","type":"int64"}],"key":["n"]}`)}}
	for _, f := range []string{"k", "t"} {
		_, err := s.IndexCreate(IndexDef{Source: from["big"].Records, Fields: []IndexField{{Path: f}}}, IndexRefreshOptions{})
		mustOK(t, err)
	}
	for _, q := range []string{
		"SELECT few.n, big.id, big.t FROM few JOIN big ON big.id = few.v", "SELECT few.n, big.id FROM few LEFT JOIN big ON big.id = few.v", "SELECT count(*), count(few.n), sum(few.n) FROM big LEFT JOIN few ON big.id = few.v",
		"SELECT few.n, big.id FROM few JOIN big ON big.k = few.v", "SELECT few.n, big.id FROM big RIGHT JOIN few ON big.t = few.s", "SELECT count(*) FROM big WHERE EXISTS (SELECT 1 FROM few WHERE few.v = big.id)",
		"SELECT count(*) FROM big WHERE NOT EXISTS (SELECT 1 FROM few WHERE few.v = big.k)", "SELECT n FROM few WHERE NOT EXISTS (SELECT 1 FROM big WHERE few.v = big.id)", "SELECT n FROM few WHERE v IN (SELECT k FROM big)", "SELECT count(*) FROM big WHERE k NOT IN (SELECT v FROM few WHERE v IS NOT NULL)",
		"SELECT few.n, x.id FROM few JOIN (SELECT id, k FROM big WHERE id > 100 UNION ALL SELECT id, k FROM big WHERE id < 50) x ON x.k = few.v", "SELECT few.n, big.id FROM few JOIN big ON big.id = few.v AND big.t = few.s", "SELECT big.id FROM none JOIN big ON big.id = none.n",
		"SELECT few.n, big.id, c.id FROM few JOIN big ON big.t = few.s JOIN big c ON c.id = big.k WHERE few.n < 3",
	} {
		var want string
		read := [2]int64{}
		for i, force := range []int{16, 0} {
			gtForce = force
			a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from})
			if err != nil {
				t.Fatalf("%s: %v", q, err)
			}
			l := gmRows(a)
			if got := fmt.Sprint(l); i == 0 {
				want = got
			} else if got != want {
				t.Errorf("%s\n got %.600s\nwant %.600s", q, got, want)
			}
			var st struct {
				Scans []struct {
					Read int64 `json:"rows_read"`
				}
			}
			mustOK(t, json.Unmarshal(a.end.Stats, &st))
			for _, x := range st.Scans {
				read[i] += x.Read
			}
		}
		if strings.HasPrefix(q, "SELECT few.n, big.id, big.t") && read[1]*20 > read[0] {
			t.Errorf("%s: %d rows read, %d without lookups", q, read[1], read[0])
		}
	}
}

// Keys that change hands: two elements that swap them, and one that takes the key of another that goes.
func TestDF263MergeKeys(t *testing.T) {
	s := newTestStore(t)
	r, err := s.GraphCreate(gmSchema(t), "")
	mustOK(t, err)
	_, err = s.GraphCommit(r.ID, gmBatch(t, `{"op":"insert","vertex":{"id":1,"key":"a"}}`, `{"op":"insert","vertex":{"id":2,"key":"b"}}`, `{"op":"insert","vertex":{"id":3,"key":"c"}}`, `{"op":"insert","edge":{"id":1,"type":"T","from":1,"to":3}}`))
	mustOK(t, err)
	f, err := s.GraphFork(r.ID, 0, "")
	mustOK(t, err)
	b := gmBatch(t, `{"op":"update","vertex":{"id":1,"rename":""}}`, `{"op":"update","vertex":{"id":2,"rename":"a"}}`, `{"op":"update","vertex":{"id":1,"rename":"b"}}`, `{"op":"delete","vertex":{"id":3},"cascade":true}`, `{"op":"insert","again":true,"vertex":{"id":9,"key":"c"}}`,
		`{"op":"insert","again":true,"edge":{"id":1,"type":"T","from":9,"to":2}}`)
	_, err = s.GraphCommit(f.ID, b)
	mustOK(t, err)
	_, err = s.GraphCommit(r.ID, gmBatch(t, `{"op":"update","vertex":{"id":1,"properties":{"a":1}}}`))
	mustOK(t, err)
	m, err := s.GraphMerge(r.ID, &GraphMergeRequest{From: RecordsAt{ID: f.ID}})
	if err != nil || m.Status != "merged" {
		t.Fatalf("%+v %v", m, err)
	}
	got := gmTextOf(t, s, r.ID, 0)
	want := gmText{"v1": {"_key": "b", "a": "1"}, "v2": {"_key": "a"}, "v9": {"_key": "c"}, "e1": {"_ends": "T 9 2"}}
	if !maps.EqualFunc(got, want, func(a, b map[string]string) bool { return maps.Equal(a, b) }) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
