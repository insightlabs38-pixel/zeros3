package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func gmBatch(t *testing.T, ops ...string) *GraphBatch {
	t.Helper()
	b := &GraphBatch{}
	mustOK(t, json.Unmarshal([]byte(`{"ops":[`+strings.Join(ops, ",")+`]}`), b))
	return b
}

func gmRows(a *df259Answer) []string {
	out := []string{}
	for _, r := range a.rows {
		out = append(out, fmt.Sprint(r...))
	}
	slices.Sort(out)
	return out
}

const gmAppSchema = `{"vertex_properties":[{"name":"rev","type":"int64","optional":true}],"labels":[{"name":"App"},{"name":"Lib"}],"edge_properties":[{"name":"since","type":"int64","optional":true}],"types":[{"name":"USES","from":["App","Lib"],"to":["Lib"]}]}`

// An application: who uses what is a graph, what was released is a collection, and each release changes both, and the index of the edges, in one decision. Whoever asks sees one release, at any time; so does who asks for
// an old one. A release that breaks a rule of either changes nothing.
func TestDF263Workflow(t *testing.T) {
	s := newTestStore(t)
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(gmAppSchema), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	g := r.ID
	_, err = s.GraphCommit(g, gmBatch(t, `{"op":"insert","vertex":{"id":1,"key":"app","labels":["App"],"properties":{"rev":0}}}`, `{"op":"insert","vertex":{"id":2,"key":"lib0","labels":["Lib"],"properties":{"rev":0}}}`,
		`{"op":"insert","vertex":{"id":3,"key":"base","labels":["Lib"]}}`, `{"op":"insert","edge":{"id":1,"type":"USES","from":"app","to":"lib0"}}`, `{"op":"insert","edge":{"id":2,"type":"USES","from":"lib0","to":"base"}}`))
	mustOK(t, err)
	rel := df259New(t, s, `{"fields":[{"name":"name","type":"text"},{"name":"rev","type":"int64"}],"key":["name"]}`, `{"op":"insert","row":{"name":"app","rev":0}}`)
	ix, err := s.AdjCreate(AdjacencyDef{Source: g}, AdjRefreshOptions{})
	mustOK(t, err)
	adj := ix.Root.ID
	from := map[string]SQLFrom{"g": {Records: g}, "rel": {Records: rel}}
	const q = `SELECT t.rev, rel.rev, t.lib, t.n, t.way FROM GRAPH_TABLE (g%s MATCH p = ANY SHORTEST (a IS App WHERE a._key = 'app')-[e]->+(b IS Lib) COLUMNS (a._key AS name, a.rev AS rev, b._key AS lib, path_length(p) AS n, edges(p) AS way)) t JOIN rel%s ON rel.name = t.name`
	is := func(rows []string, rev int) bool {
		return slices.Equal(rows, []string{fmt.Sprintf("%d %d base 2 [%d,2]", rev, rev, 1+rev*10), fmt.Sprintf("%d %d lib0 1 [%d]", rev, rev, 1+rev*10)})
	}
	clean := func(a *df259Answer) []string { // fmt.Sprint puts spaces between what are no strings only
		var out []string
		for _, r := range a.rows {
			out = append(out, fmt.Sprintf("%v %v %v %v %v", r...))
		}
		slices.Sort(out)
		return out
	}
	const revs = 25
	stop := make(chan struct{})
	var wg sync.WaitGroup
	looks, seen := 0, map[string]bool{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: fmt.Sprintf(q, "", ""), From: from})
			if err != nil || len(a.rows) != 2 {
				t.Errorf("look %d: %v %v", looks, a.rows, err)
				return
			}
			rows := clean(a)
			rev := 0
			fmt.Sscan(rows[0], &rev)
			if looks++; !is(rows, rev) {
				t.Errorf("a mixed state: %q", rows)
				return
			}
			seen[rows[0]] = true
			select {
			case <-stop:
				return
			default:
			}
		}
	}()
	type at struct{ g, rel uint64 }
	gens := []at{}
	head := func() at {
		a, err := s.RecordsRootAt(g, 0)
		mustOK(t, err)
		b, err := s.RecordsRootAt(rel, 0)
		mustOK(t, err)
		return at{a.Gen, b.Gen}
	}
	gens = append(gens, head())
	release := func(rev int, more ...string) error {
		ops := append([]string{fmt.Sprintf(`{"op":"update","vertex":{"id":1,"properties":{"rev":%d}}}`, rev), fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, 1+(rev-1)*10), fmt.Sprintf(`{"op":"insert","edge":{"id":%d,"type":"USES","from":1,"to":2,"properties":{"since":%d}}}`, 1+rev*10, rev)}, more...)
		_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: g, Graph: gmBatch(t, ops...), Indexes: []string{adj}},
			{Records: rel, Typed: &TypedBatch{Raw: []json.RawMessage{json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"name":"app","rev":%d}}`, rev))}}}}})
		return err
	}
	for rev := 1; rev <= revs; rev++ {
		mustOK(t, release(rev))
		gens = append(gens, head())
		if rev == 10 {
			for _, bad := range []string{`{"op":"insert","edge":{"type":"USES","from":1,"to":99}}`, `{"op":"delete","vertex":{"id":3}}`, `{"op":"insert","edge":{"type":"USES","from":2,"to":1}}`} {
				if err := release(rev+1, bad); !errors.Is(err, errRecordsCheck) || head() != gens[rev] {
					t.Errorf("%s: %v", bad, err)
				}
			}
		}
	}
	close(stop)
	wg.Wait()
	if looks < 10 || len(seen) < 3 {
		t.Errorf("%d looks, %d releases seen", looks, len(seen))
	}
	for rev, y := range gens { // the past
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: fmt.Sprintf(q, fmt.Sprintf(" FOR SYSTEM_VERSION AS OF %d", y.g), fmt.Sprintf(" FOR SYSTEM_VERSION AS OF %d", y.rel)), From: from})
		if err != nil || !is(clean(a), rev) {
			t.Errorf("release %d: %v %v", rev, a.rows, err)
		}
	}
	// What an index that is gone, or lags, changes: nothing.
	ask := func(name string) string {
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: fmt.Sprintf(q, "", ""), From: map[string]SQLFrom{"g": {Records: name}, "rel": {Records: rel}}})
		mustOK(t, err)
		return strings.Join(clean(a), ";")
	}
	near := func(name string) string {
		o, err := s.GraphOpen(name, 0)
		mustOK(t, err)
		defer o.Close()
		n, err := s.gtNearOf(t.Context(), o)
		mustOK(t, err)
		defer n.Close()
		return n.way()
	}
	want := ask(g)
	f, err := s.GraphFork(g, 0, "")
	mustOK(t, err)
	if near(g) != "adjacency" || near(f.ID) != "adjacency" || ask(f.ID) != want {
		t.Errorf("with the index: %s, %s; %s, want %s", near(g), near(f.ID), ask(f.ID), want)
	}
	_, err = s.GraphCommit(f.ID, gmBatch(t, `{"op":"insert","vertex":{"key":"new","labels":["Lib"]}}`))
	mustOK(t, err)
	if near(f.ID) != "keys" || ask(f.ID) != want+";25 25 new 1 [x]" && ask(f.ID) != want {
		t.Errorf("an index that lags: %s, %s", near(f.ID), ask(f.ID))
	}
	m, err := s.GraphMerge(g, &GraphMergeRequest{From: RecordsAt{ID: f.ID}})
	if err != nil || m.Status != "merged" || m.Vertices.Inserted != 1 {
		t.Fatalf("%+v %v", m, err)
	}
	mustOK(t, s.RecordsDelete(adj))
	if near(g) != "keys" || ask(g) != want {
		t.Errorf("without the index: %s, %s", near(g), ask(g))
	}
	// A generation that is gone is an error, and not another one.
	mustOK(t, s.RecordsDeleteGeneration(g, gens[3].g))
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: fmt.Sprintf(q, fmt.Sprintf(" FOR SYSTEM_VERSION AS OF %d", gens[3].g), ""), From: from}); !errors.Is(err, errNoSuchRecords) {
		t.Errorf("a generation that is gone: %v", err)
	}
}

// What is refused, and where; and what a query may take.
func TestDF263Refused(t *testing.T) {
	s := newTestStore(t)
	a := df259New(t, s, `{"fields":[{"name":"id","type":"int64"},{"name":"x","type":"int64","nullable":true},{"name":"v","type":"float64"}],"key":["id"]}`, `{"op":"insert","row":{"id":1,"x":null,"v":1}}`, `{"op":"insert","row":{"id":2,"x":5,"v":2}}`)
	e := df259New(t, s, `{"fields":[{"name":"s","type":"int64"},{"name":"d","type":"int64"},{"name":"t","type":"text"}],"key":["s","d"]}`, `{"op":"insert","row":{"s":1,"d":2,"t":"a"}}`, `{"op":"insert","row":{"s":2,"d":1,"t":"b"}}`)
	end := func(f ...string) SQLGraphEnd { return SQLGraphEnd{"A", f} }
	graph := func(d SQLGraph) map[string]SQLFrom {
		return map[string]SQLFrom{"a": {Records: a}, "e": {Records: e}, "g": {Graph: &d}}
	}
	good := SQLGraph{Vertices: []SQLGraphVertices{{From: "a", Label: "A"}}, Edges: []SQLGraphEdges{{From: "e", Label: "E", Source: end("s"), Target: end("d")}}}
	from := graph(good)
	for _, x := range []struct {
		sql  string
		err  error
		want string
	}{
		{"(a)-[e]->*(b) COLUMNS (a.id)", errSQL, "without number"},
		{"(a)-[e]->{2,1}(b) COLUMNS (a.id)", errSQL, "from 2 to 1"},
		{"(a)-[e]->{1,2}(b) COLUMNS (e.t)", errSQLOffers, "ONE ROW PER STEP"},
		{"(a)-[e]->{1,2}(b) COLUMNS (element_id(e) AS x)", errSQLOffers, "ONE ROW PER STEP"},
		{"(a)-[e WHERE a.id = 1]->{1,2}(b) COLUMNS (b.id)", errSQLOffers, "another element"},
		{"(a IS B) COLUMNS (a.id)", errSQL, `label "B"`},
		{"(a)-[e IS A]->(b) COLUMNS (a.id)", errSQL, `label "A"`},
		{"(a)-[a]->(b) COLUMNS (b.id)", errSQL, "already"},
		{"(a) COLUMNS (id)", errSQL, `no column "id"`},
		{"(a) COLUMNS (b.id)", errSQL, `no column "b.id"`},
		{"(a) COLUMNS (a.nope)", errSQL, "nope"},
		{"(a) COLUMNS (a.id + 1)", errSQL, "needs a name"},
		{"(a), (b) COLUMNS (a.id, b.id)", errSQL, "two columns"},
		{"(a) COLUMNS (count(*) AS n)", errSQL, "aggregate"},
		{"(a) WHERE a.id IN (SELECT 1) COLUMNS (a.id)", errSQLOffers, ""},
		{"((a)-[e]->(b)) COLUMNS (a.id)", errSQLOffers, "parentheses"},
		{"(a)-[e]->?(b) COLUMNS (a.id)", errSQLOffers, "?"},
		{"SHORTEST 3 (a)-[e]->*(b) COLUMNS (a.id)", errSQLOffers, "more than one"},
		{"ANY SHORTEST (a)-[e]->(b)-[f]->*(c) COLUMNS (a.id)", errSQLOffers, "one edge pattern"},
		{"ANY SHORTEST TRAIL (a)-[e]->*(b) COLUMNS (a.id)", errSQLOffers, "TRAIL"},
		{"(a) COLUMNS (path_length(a) AS n)", errSQL, "of a path"},
		{"(a) COLUMNS (element_number(a) AS n)", errSQL, "ONE ROW PER"},
		{"(a) COLUMNS (matchnum() AS n)", errSQLOffers, "MATCHNUM"},
		{"(a) ONE ROW PER STEP (x, y, z) COLUMNS (x.id)", errSQL, "no steps"},
		{"(a)-[e]->(b) ONE ROW PER STEP (a, y, z) COLUMNS (y.t)", errSQL, "named twice"},
		{"(a)-[e]->(b) ONE ROW PER STEP (x, y) COLUMNS (x.id)", errSQL, "three"},
		{"(a)-[e]->(b), (b)-[f]->(c) ONE ROW PER VERTEX (x) COLUMNS (x.id)", errSQLOffers, "more than one path"},
		{"p = (a), p = (b) COLUMNS (a.id)", errSQL, "twice"},
		{"(a)-[e]-(b) KEEP ANY COLUMNS (a.id)", errSQLOffers, "KEEP"},
		{"(a", errSQL, "expected"},
	} {
		_, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "SELECT * FROM GRAPH_TABLE (g MATCH " + x.sql + ")", From: from})
		if !errors.Is(err, x.err) || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s: %v, want %v with %q", x.sql, err, x.err, x.want)
		}
	}
	for what, x := range map[string]struct {
		sql  string
		from map[string]SQLFrom
	}{
		"a graph as a table": {"SELECT * FROM g", from}, "a table as a graph": {"SELECT * FROM GRAPH_TABLE (a MATCH (x) COLUMNS (x.id))", from},
		"a version of a declaration": {"SELECT * FROM GRAPH_TABLE (g FOR SYSTEM_VERSION AS OF 1 MATCH (x) COLUMNS (x.id))", from},
		"no such source":             {"", graph(SQLGraph{Vertices: []SQLGraphVertices{{From: "zz"}}})},
		"no vertices":                {"", graph(SQLGraph{Edges: good.Edges})},
		"a label twice":              {"", graph(SQLGraph{Vertices: append(good.Vertices, good.Vertices...), Edges: good.Edges})},
		"ends of no label":           {"", graph(SQLGraph{Vertices: good.Vertices, Edges: []SQLGraphEdges{{From: "e", Source: SQLGraphEnd{"Z", []string{"s"}}, Target: end("d")}}})},
		"ends of another length":     {"", graph(SQLGraph{Vertices: good.Vertices, Edges: []SQLGraphEdges{{From: "e", Source: end("s", "d"), Target: end("d")}}})},
		"ends of another type":       {"", graph(SQLGraph{Vertices: good.Vertices, Edges: []SQLGraphEdges{{From: "e", Source: end("t"), Target: end("d")}}})},
		"a key of floats":            {"", graph(SQLGraph{Vertices: []SQLGraphVertices{{From: "a", Key: []string{"v"}}}})},
		"a graph of a graph":         {"", map[string]SQLFrom{"g": {Graph: &SQLGraph{Vertices: []SQLGraphVertices{{From: "g"}}}}}},
	} {
		if x.sql == "" {
			x.sql = "SELECT * FROM GRAPH_TABLE (g MATCH (x) COLUMNS (1 AS one))"
		}
		if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql, From: x.from}); !errors.Is(err, errSQL) && !(what == "a table as a graph" && errors.Is(err, errNoGraph)) {
			t.Errorf("%s: %v", what, err)
		}
	}
	// The declaration is a part of the cut.
	ask := func(d SQLGraph, cut string) (*df259Answer, error) {
		return df259Ask(t.Context(), s, &SQLRequest{SQL: "SELECT * FROM GRAPH_TABLE (g MATCH (x)-[e]->(y) COLUMNS (x.id AS x, y.id AS y)) ORDER BY 1", From: graph(d), Cut: cut})
	}
	x, err := ask(good, "")
	mustOK(t, err)
	back := good
	back.Edges = []SQLGraphEdges{{From: "e", Label: "E", Source: end("d"), Target: end("s")}}
	if y, err := ask(good, x.head.Cut); err != nil || y.text() != x.text() || x.head.Graphs["g"] == "" {
		t.Errorf("the same: %v", err)
	}
	if _, err := ask(back, x.head.Cut); !errors.Is(err, errSQLCut) {
		t.Errorf("another declaration under one cut: %v", err)
	}
	// Edges that do not fit the budget end the query, and give what they took back.
	var ops, verts []string
	for i := range 30000 {
		verts = append(verts, fmt.Sprintf(`{"op":"put","row":{"id":%d,"x":null,"v":0}}`, i))
		ops = append(ops, fmt.Sprintf(`{"op":"put","row":{"s":%d,"d":%d,"t":"x"}}`, i, i+1))
	}
	df259Put(t, s, a, verts...)
	df259Put(t, s, e, ops...)
	long := &SQLRequest{SQL: "SELECT count(*) FROM GRAPH_TABLE (g MATCH (x)-[e]->{1,3}(y) COLUMNS (x.id AS x))", From: from, Memory: 1 << 20}
	if _, err := df259Ask(t.Context(), s, long); !errors.Is(err, errBagMemory) {
		t.Errorf("a small budget: %v", err)
	}
	long.Memory = 0
	if y, err := df259Ask(t.Context(), s, long); err != nil || y.text() != "90001" { // a chain of 30,000 and an edge from 2 back to 1: 30,000 edges, 30,000 pairs, 30,001 of three
		t.Errorf("the same with memory: %v, %v", y.text(), err)
	}
}

// Over HTTP and by the command: owners, and everything once.
func TestDF263Serve(t *testing.T) {
	s := newTestStore(t)
	c := df145Serve(t, s)
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(c, "team"), df231At(c, "rival")
	post := func(c syncClientConfig, op string, q url.Values, body any, out any) error {
		b, _ := json.Marshal(body)
		if x, ok := body.(string); ok {
			b = []byte(x)
		}
		_, err := df239Call(c, http.MethodPost, zeros3RecordsPrefix+op, q, b, out)
		return err
	}
	var root, fork struct{ ID string }
	mustOK(t, post(team, "graph/create", nil, gmAppSchema, &root))
	id := url.Values{"id": {root.ID}}
	mustOK(t, post(team, "graph/batch", id, `{"ops":[{"op":"insert","vertex":{"key":"a","labels":["App"]}},{"op":"insert","vertex":{"key":"b","labels":["Lib"]}},{"op":"insert","edge":{"type":"USES","from":"a","to":"b"}}]}`, nil))
	mustOK(t, post(team, "adjacency/create", id, `{}`, nil))
	from := map[string]SQLFrom{"g": {Records: root.ID}}
	ask := func(c syncClientConfig, from map[string]SQLFrom) (rows []string, err error) {
		_, err = sqlRemote(t.Context(), c, &SQLRequest{Version: sqlVersion, SQL: "SELECT * FROM GRAPH_TABLE (g MATCH (a)-[e]->(b) COLUMNS (a._key AS a, b._key AS b))", From: from}, func(*SQLHead) error { return nil }, func(b []byte) error { rows = append(rows, string(b)); return nil })
		return rows, err
	}
	if rows, err := ask(team, from); err != nil || !slices.Equal(rows, []string{`["a","b"]`}) {
		t.Errorf("%q %v", rows, err)
	}
	if rows, err := ask(rival, from); err == nil {
		t.Errorf("another owner reads the graph: %q", rows)
	}
	mustOK(t, post(team, "graph/fork", id, "", &fork))
	mustOK(t, post(team, "graph/batch", url.Values{"id": {fork.ID}}, `{"ops":[{"op":"insert","vertex":{"key":"c","labels":["Lib"]}}]}`, nil))
	var m GraphMerged
	if err := post(rival, "graph/merge", id, GraphMergeRequest{From: RecordsAt{ID: fork.ID}}, &m); err == nil {
		t.Error("another owner merges")
	}
	var mine struct{ ID string }
	mustOK(t, post(rival, "graph/create", nil, gmAppSchema, &mine))
	for _, q := range []GraphMergeRequest{{From: RecordsAt{ID: fork.ID}}, {From: RecordsAt{ID: mine.ID}, Base: &RecordsAt{ID: root.ID, Generation: 1}}} {
		if err := post(rival, "graph/merge", url.Values{"id": {mine.ID}}, q, &m); err == nil {
			t.Error("another owner merges a graph of this one into its own")
		}
	}
	if err := post(team, "graph/merge", id, GraphMergeRequest{From: RecordsAt{ID: fork.ID}}, &m); err != nil || m.Status != "merged" || m.Vertices.Inserted != 1 {
		t.Errorf("%+v %v", m, err)
	}
	build := GraphBuildRequest{From: map[string]SQLFrom{"x": {Records: root.ID, Part: "vertices"}, "h": {Graph: &SQLGraph{Vertices: []SQLGraphVertices{{From: "x", Label: "X"}}}}}, Graph: "h"}
	if err := post(rival, "graph/build", nil, build, nil); err == nil {
		t.Error("another owner builds a graph of this one")
	}
	if _, err := df239Call(rival, http.MethodGet, zeros3RecordsPrefix+"graph/graphml", id, nil, nil); err == nil {
		t.Error("another owner exports")
	}
	doc, err := df239Call(team, http.MethodGet, zeros3RecordsPrefix+"graph/graphml", id, nil, nil)
	if err != nil || !bytes.Contains(doc, []byte(`<node id="1">`)) && !bytes.Contains(doc, []byte(`<node id="0">`)) || !bytes.HasSuffix(doc, []byte("</graphml>\n")) {
		t.Errorf("%s %v", doc, err)
	}
	var roots GraphArchived
	if _, err := df239Call(team, http.MethodGet, zeros3RecordsPrefix+"graph/roots", id, nil, &roots); err != nil || len(roots.Roots) != 1 || len(roots.LeftOut) != 1 {
		t.Errorf("%+v %v", roots, err)
	}
	// The command, on a directory.
	dir := s.root
	mustOK(t, s.Close())
	run := func(cmd string, args ...string) (string, error) {
		var out, errs bytes.Buffer
		ok, err := graphLife(cmd, append([]string{"-store", dir}, args...), &out, &errs)
		if !ok {
			t.Fatalf("%s is no command", cmd)
		}
		return out.String(), err
	}
	out, err := run("fork", root.ID, "-note", "n")
	mustOK(t, err)
	mustOK(t, json.Unmarshal([]byte(out), &fork))
	if out, err := run("merge", root.ID, fork.ID, "-plan"); err != nil || !strings.Contains(out, `"unchanged"`) {
		t.Errorf("%s %v", out, err)
	}
	spec := filepath.Join(t.TempDir(), "spec.json")
	b, _ := json.Marshal(GraphBuildRequest{From: map[string]SQLFrom{"p": {Records: df263Typed(t, dir)}, "h": {Graph: &SQLGraph{Vertices: []SQLGraphVertices{{From: "p", Label: "P"}}}}}, Graph: "h"})
	mustOK(t, os.WriteFile(spec, b, 0o600))
	if out, err := run("build", spec); err != nil || !strings.Contains(out, `"vertices_total": 2`) {
		t.Errorf("%s %v", out, err)
	}
	if out, err := run("graphml", root.ID); err != nil || !strings.HasSuffix(out, "</graphml>\n") {
		t.Errorf("%s %v", out, err)
	}
	if _, err := run("archive", root.ID); err == nil {
		t.Error("an archive without a name")
	}
	if _, err := run("merge", root.ID, fork.ID, "-prefer", "me"); !errors.Is(err, errGraph) {
		t.Errorf("%v", err)
	}
}

func df263Typed(t *testing.T, dir string) string {
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	return df259New(t, s, `{"fields":[{"name":"id","type":"int64"}],"key":["id"]}`, `{"op":"insert","row":{"id":1}}`, `{"op":"insert","row":{"id":2}}`)
}
