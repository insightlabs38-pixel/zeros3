package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A graph that is made of collections is what patterns see of its declaration: the same questions have the same answers, by both ways.
func TestDF263Build(t *testing.T) {
	for seed := range 2 {
		rnd := rand.New(rand.NewPCG(uint64(seed), 5))
		s := newTestStore(t)
		g, from := gmMake(t, s, rnd, 14, 18)
		r, err := s.GraphBuild(t.Context(), &GraphBuildRequest{From: from, Graph: "g"})
		mustOK(t, err)
		_, err = s.GraphCheck(r.Root.ID, 0)
		mustOK(t, err)
		whole := 0
		for _, e := range g.edges {
			whole += b2i(e.from >= 0 && e.to >= 0)
		}
		hang := int64(0)
		for _, n := range r.Hanging {
			hang += n
		}
		if int(r.Vertices) != len(g.verts) || int(r.Edges) != whole || int(hang) != len(g.edges)-whole || r.Cut == "" || len(r.From) != 7 {
			t.Fatalf("%+v, of %d vertices and %d edges, %d whole", r, len(g.verts), len(g.edges), whole)
		}
		both := map[string]SQLFrom{"g": from["g"], "h": {Records: r.Root.ID}}
		maps.Copy(both, from)
		some := 0
		for range 60 {
			p := g.patterns(rnd)[0]
			cols := "path_length(p) AS n"
			for i, e := range p.elems {
				if i == 0 || i == len(p.elems)-1 && e.name != p.elems[0].name {
					cols += fmt.Sprintf(", %s.w AS w%d, %s.name AS n%d, element_id(%s) AS i%d", e.name, i, e.name, i, e.name, i)
				}
			}
			ask := func(name, cols string) []string {
				a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: "SELECT * FROM GRAPH_TABLE (" + name + " MATCH " + p.text("p") + " COLUMNS (" + cols + "))", From: both})
				mustOK(t, err)
				var out []string
				for _, r := range a.rows {
					out = append(out, fmt.Sprint(r))
				}
				slices.Sort(out)
				return out
			}
			want := ask("g", cols)
			for i, e := range p.elems { // the native graph has names as keys
				cols = strings.ReplaceAll(cols, fmt.Sprintf("element_id(%s) AS i%d", e.name, i), fmt.Sprintf("%s._key AS i%d", e.name, i))
			}
			if got := ask("h", cols); !slices.Equal(got, want) {
				t.Fatalf("%s\n got %q\nwant %q", p.text("p"), got, want)
			}
			some += b2i(len(want) > 0)
		}
		if some < 12 {
			t.Errorf("%d of 60 patterns match", some)
		}
		if _, err := s.GraphBuild(t.Context(), &GraphBuildRequest{From: from, Graph: "a"}); !errors.Is(err, errGraph) {
			t.Error(err)
		}
		n, _ := s.Records()
		from["r"] = SQLFrom{Records: from["a"].Records} // vertices, which have no src
		if _, err := s.GraphBuild(t.Context(), &GraphBuildRequest{From: from, Graph: "g"}); err == nil {
			t.Error("edges that name no ends")
		}
		if m, _ := s.Records(); len(m) != len(n) {
			t.Error("a graph that failed is there")
		}
	}
}

// A graph goes out as GraphML and comes back with its IDs, keys, labels and values.
func TestDF263GraphML(t *testing.T) {
	s := newTestStore(t)
	x := &GraphSchema{}
	mustOK(t, exactJSON([]byte(`{"vertex_properties":[{"name":"t","type":"text","optional":true,"nullable":true},{"name":"f","type":"float64","optional":true},{"name":"b","type":"bool","optional":true}],"labels":[{"name":"A"},{"name":"B \"<"}],
		"edge_properties":[{"name":"n","type":"int64","optional":true}],"types":[{"name":"T"},{"name":"U","undirected":true}]}`), x))
	r, err := s.GraphCreate(x, "")
	mustOK(t, err)
	b := &GraphBatch{}
	mustOK(t, json.Unmarshal([]byte(`{"ops":[
		{"op":"insert","vertex":{"id":7,"key":"a&b","labels":["A","B \"<"],"properties":{"t":"<x>\n\"ä\" \t]]>","f":0.1,"b":true}}},
		{"op":"insert","vertex":{"id":9007199254740993,"properties":{"t":"","f":-1e300}}},
		{"op":"insert","vertex":{"id":8,"key":"8","labels":["A"]}},
		{"op":"insert","edge":{"id":3,"type":"T","from":7,"to":7,"key":"e","properties":{"n":9223372036854775807}}},
		{"op":"insert","edge":{"id":4,"type":"T","from":7,"to":7}},
		{"op":"insert","edge":{"id":5,"type":"U","from":9007199254740993,"to":7,"properties":{"n":-1}}}]}`), b))
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	write := func() (string, *GraphMLWritten, error) {
		g, err := s.GraphOpen(r.ID, 0)
		mustOK(t, err)
		defer g.Close()
		var w bytes.Buffer
		st, err := g.GraphML(t.Context(), &w)
		return w.String(), st, err
	}
	doc, st, err := write()
	mustOK(t, err)
	if st.Nodes != 3 || st.Edges != 3 || st.Nulls != 0 || st.AsText != nil {
		t.Errorf("%+v", st)
	}
	ml := GraphMLOptions{LabelKey: "labels", TypeKey: "type"}
	back, err := s.graphImportAs(t.Context(), newUUIDv7(), func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(doc)), nil }, graphFile{Format: "graphml", ML: ml})
	mustOK(t, err)
	want, got := gmTextOf(t, s, r.ID, 0), gmTextOf(t, s, back.Root.ID, 0)
	for _, e := range got { // a type that differs from the document's usual direction has that in its name
		e["_ends"] = strings.Replace(e["_ends"], "U (undirected)", "U", 1)
	}
	for _, m := range []gmText{want, got} {
		for k, e := range m {
			if e["_ends"] == "" {
				delete(e, "_ends")
			}
			m[k] = e
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v\n%s", got, want, doc)
	}
	b = &GraphBatch{}
	mustOK(t, json.Unmarshal([]byte(`{"ops":[{"op":"update","vertex":{"id":7,"properties":{"t":null}}}]}`), b))
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	if _, st, err := write(); err != nil || st.Nulls != 1 {
		t.Errorf("%+v %v", st, err)
	}
	b = &GraphBatch{}
	mustOK(t, json.Unmarshal([]byte(`{"ops":[{"op":"update","vertex":{"id":7,"properties":{"t":"\u0001"}}}]}`), b))
	_, err = s.GraphCommit(r.ID, b)
	mustOK(t, err)
	if _, _, err := write(); !errors.Is(err, errGraph) {
		t.Errorf("a text that XML cannot carry: %v", err)
	}
}

// An archive has the generations that were asked for and only those generations of indexes that answer for them. In another store all of it is what it was: names, answers of patterns, the past.
func TestDF263Archive(t *testing.T) {
	s := newTestStore(t)
	g, from := gmNative(t, s, rand.New(rand.NewPCG(3, 22)))
	_ = g
	id := from["g"].Records
	ix, err := s.IndexCreate(IndexDef{Source: id, Format: "graph.vertices", Fields: []IndexField{{Path: "w"}}}, IndexRefreshOptions{})
	mustOK(t, err)
	old, err := s.RecordsRootAt(id, 0)
	mustOK(t, err)
	gmChangeW := func() {
		b := &GraphBatch{}
		mustOK(t, json.Unmarshal([]byte(`{"ops":[{"op":"update","vertex":{"id":0,"properties":{"w":11}}}]}`), b))
		_, err := s.GraphCommit(id, b)
		mustOK(t, err)
	}
	gmChangeW()
	a, err := s.GraphArchive(t.Context(), id, 0, false)
	mustOK(t, err)
	if len(a.Roots) != 1 || len(a.Indexes) != 0 || len(a.LeftOut) != 1 || a.LeftOut[0].For != old.Gen {
		t.Fatalf("an index that lags: %+v", a)
	}
	a, err = s.GraphArchive(t.Context(), id, old.Gen, false)
	mustOK(t, err)
	if len(a.Roots) != 1 || len(a.Indexes) != 1 || a.Indexes[0].For != old.Gen || a.Indexes[0].ID != ix.Root.ID || len(a.LeftOut) != 0 {
		t.Fatalf("an index that answers: %+v", a)
	}
	_, err = s.IndexRefresh(ix.Root.ID, IndexRefreshOptions{})
	mustOK(t, err)
	a, err = s.GraphArchive(t.Context(), id, 0, true)
	mustOK(t, err)
	if len(a.Roots) != int(old.Gen)+1 || len(a.Indexes) != 2 {
		t.Fatalf("all: %+v", a)
	}
	dir := t.TempDir()
	dst := filepath.Join(dir, "b")
	root := s.root
	mustOK(t, s.Close())
	var out, errs bytes.Buffer
	if ok, err := graphLife("archive", []string{"-store", root, "-all", "-out", filepath.Join(dir, "a.tar"), id}, &out, &errs); !ok || err != nil {
		t.Fatal(ok, err, errs.String())
	}
	_, err = importArchiveFiles(dst, []string{filepath.Join(dir, "a.tar")}, nil)
	mustOK(t, err)
	s, err = OpenStoreShared(root)
	mustOK(t, err)
	defer s.Close()
	d, err := OpenStore(dst)
	mustOK(t, err)
	defer d.Close()
	for _, x := range a.Roots {
		y, err := d.RecordsRootAt(x.ID, x.Generation)
		if err != nil || fmt.Sprintf("%x", y.commit) != x.Commitment {
			t.Errorf("%v: %v", x, err)
		}
		_, err = d.GraphCheck(x.ID, x.Generation)
		mustOK(t, err)
		if !reflect.DeepEqual(gmTextOf(t, d, id, x.Generation), gmTextOf(t, s, id, x.Generation)) {
			t.Errorf("%v is another graph there", x)
		}
	}
	for _, x := range a.Indexes {
		r, err := d.RecordsRootAt(id, x.For)
		mustOK(t, err)
		y, err := d.gtIndexAt(t.Context(), x.Kind, x.ID, r)
		if err != nil || y == nil || y.Gen != x.Generation {
			t.Errorf("%+v does not answer there: %v", x, err)
		}
	}
	for _, sql := range []string{`SELECT element_id(a), element_id(b) FROM GRAPH_TABLE (g MATCH (a)-[e]->(b) COLUMNS (element_id(a) AS x, element_id(b) AS y))`} {
		sql = strings.Replace(sql, "element_id(a), element_id(b) FROM", "x, y FROM", 1)
		for _, v := range []string{"g", fmt.Sprintf("g FOR SYSTEM_VERSION AS OF %d", old.Gen)} {
			q := strings.Replace(sql, "(g MATCH", "("+v+" MATCH", 1)
			x, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q, From: from})
			mustOK(t, err)
			y, err := df259Ask(t.Context(), d, &SQLRequest{SQL: q, From: from})
			mustOK(t, err)
			if x.text() != y.text() || x.head.Cut != y.head.Cut || len(x.rows) == 0 {
				t.Errorf("%s: %s, %s", q, x.text(), y.text())
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "a.tar.part")); err == nil {
		t.Error("a part is left")
	}
	_ = context.Background
}
