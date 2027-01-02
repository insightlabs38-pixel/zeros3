package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type dataset5664 struct {
	Scope string              `json:"scope"`
	Input string              `json:"input_sha256"`
	Quads [][]json.RawMessage `json:"quads"`
}
type node5664 struct {
	key, label string
	payload    []byte
}
type edge5664 struct{ from, to, role string }
type graph5664 struct {
	ns map[string]node5664
	es []edge5664
}

func digest5664(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func json5664(x any) []byte {
	b, e := json.Marshal(x)
	if e != nil {
		panic(e)
	}
	return b
}
func canon5664(b []byte) []byte {
	var v any
	if e := json.Unmarshal(b, &v); e != nil {
		panic(e)
	}
	return json5664(v)
}
func (g *graph5664) add(label string, b []byte) string {
	k := label + ":" + digest5664(b)
	if n, ok := g.ns[k]; ok && !bytes.Equal(n.payload, b) {
		panic("digest collision")
	}
	g.ns[k] = node5664{k, label, bytes.Clone(b)}
	return k
}
func parse5664(b []byte) (string, []json.RawMessage, error) {
	var a []json.RawMessage
	if e := json.Unmarshal(b, &a); e != nil || len(a) < 1 {
		return "", nil, fmt.Errorf("term syntax")
	}
	var k string
	if e := json.Unmarshal(a[0], &k); e != nil {
		return "", nil, e
	}
	return k, a[1:], nil
}
func (g *graph5664) term(b []byte, scope string) (string, error) {
	k, a, e := parse5664(b)
	if e != nil {
		return "", e
	}
	switch k {
	case "I", "L", "B":
		n := 1
		if k == "L" {
			n = 4
		}
		if len(a) != n {
			return "", fmt.Errorf("term arity")
		}
		label := map[string]string{"I": "iri", "L": "literal", "B": "blank"}[k]
		if k == "B" {
			return g.add(label, json5664([]any{scope, json.RawMessage(canon5664(b))})), nil
		}
		return g.add(label, canon5664(b)), nil
	case "T":
		if len(a) != 3 {
			return "", fmt.Errorf("triple term shape")
		}
		var refs []string
		for _, x := range a {
			v, e := g.term(x, scope)
			if e != nil {
				return "", e
			}
			refs = append(refs, v)
		}
		key := g.add("triple", json5664(refs))
		for i, role := range []string{"term_subject", "term_predicate", "term_object"} {
			g.es = append(g.es, edge5664{key, refs[i], role})
		}
		return key, nil
	}
	return "", fmt.Errorf("unknown kind")
}
func make5664(ds []dataset5664, dag bool) (*graph5664, error) {
	g := &graph5664{ns: map[string]node5664{}}
	for _, d := range ds {
		dk := g.add("dataset", json5664([]any{d.Scope, d.Input, len(d.Quads)}))
		for _, q := range d.Quads {
			if len(q) != 4 {
				return nil, fmt.Errorf("quad shape")
			}
			var key string
			if !dag {
				key = g.add("assertion", json5664([]any{d.Scope, json.RawMessage(canon5664(json5664(q)))}))
			}
			if dag {
				refs := make([]string, 4)
				for i, x := range q {
					if bytes.Equal(x, []byte("null")) {
						if i != 3 {
							return nil, fmt.Errorf("null term")
						}
						continue
					}
					v, e := g.term(x, d.Scope)
					if e != nil {
						return nil, e
					}
					refs[i] = v
				}
				key = g.add("assertion", json5664([]any{d.Scope, refs}))
				for i, role := range []string{"subject", "predicate", "object", "graph"} {
					if refs[i] != "" {
						g.es = append(g.es, edge5664{key, refs[i], role})
					}
				}
			}
			g.es = append(g.es, edge5664{key, dk, "source"})
		}
	}
	slices.SortFunc(g.es, func(a, b edge5664) int {
		if a.from != b.from {
			return bytes.Compare([]byte(a.from), []byte(b.from))
		}
		if a.role != b.role {
			return bytes.Compare([]byte(a.role), []byte(b.role))
		}
		return bytes.Compare([]byte(a.to), []byte(b.to))
	})
	g.es = slices.Compact(g.es)
	return g, nil
}
func schema5664(dag bool) *GraphSchema {
	s := &GraphSchema{VertexProperties: []typedFieldJSON{{Name: "payload", Type: TypedType{Kind: TypedBinary}}}}
	labels := []string{"dataset", "assertion"}
	if dag {
		labels = append(labels, "iri", "blank", "literal", "triple")
	}
	for _, l := range labels {
		s.Labels = append(s.Labels, GraphLabel{Name: l, Requires: []string{"payload"}})
	}
	typ := func(n, from string, to ...string) {
		s.Types = append(s.Types, GraphType{Name: n, From: []string{from}, To: to, Unique: true, NoLoops: true})
	}
	typ("source", "assertion", "dataset")
	if dag {
		typ("subject", "assertion", "iri", "blank")
		typ("predicate", "assertion", "iri")
		typ("object", "assertion", "iri", "blank", "literal", "triple")
		typ("graph", "assertion", "iri", "blank")
		typ("term_subject", "triple", "iri", "blank")
		typ("term_predicate", "triple", "iri")
		typ("term_object", "triple", "iri", "blank", "literal", "triple")
	}
	return s
}
func store5664(t *testing.T, s *Store, g *graph5664, dag bool) (*RecordsRoot, *GraphResult) {
	t.Helper()
	r, e := s.GraphCreate(schema5664(dag), "test-only native RDF1.2 role-separated carrier")
	if e != nil {
		t.Fatal(e)
	}
	gr, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, _ := gr.def.property(gphVertices)("payload")
	gr.Close()
	var keys []string
	for k := range g.ns {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	ids := map[string]uint64{}
	for i, k := range keys {
		ids[k] = uint64(i + 1)
	}
	vi, ei := 0, 0
	res, e := s.GraphLoad(t.Context(), r.ID, func() (*GraphItem, error) {
		if vi < len(keys) {
			n := g.ns[keys[vi]]
			id := ids[n.key]
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id, Key: n.key, Labels: &[]string{n.label}, Set: []TypedCell{{f, TypedBytes(n.payload)}}}}, nil
		}
		if ei == len(g.es) {
			return nil, nil
		}
		x := g.es[ei]
		ei++
		return &GraphItem{Edge: &GraphElement{Type: x.role, From: GraphID(ids[x.from]), To: GraphID(ids[x.to])}}, nil
	}, GraphLoadOptions{Expect: r.Gen, Memory: 64 << 20})
	if e != nil || !res.Committed || res.Vertices != uint64(len(keys)) || res.Edges != uint64(len(g.es)) {
		t.Fatal("native carrier", dag, e, res)
	}
	return res.Root, res
}
func read5664(t *testing.T, s *Store, r *RecordsRoot) (*graph5664, map[string]map[string]string) {
	t.Helper()
	p, e := s.GraphCheck(r.ID, r.Gen)
	if e != nil {
		t.Fatal("native proof", e)
	}
	gr, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer gr.Close()
	g := &graph5664{ns: map[string]node5664{}}
	ids := map[uint64]string{}
	roles := map[string]map[string]string{}
	e = gr.Vertices(GraphScan{}, func(v *GraphVertex) error {
		n := gr.LabelNames(v.Labels)
		if len(n) != 1 || len(v.Values) != 1 || v.Values[0].State != TypedPresent || v.Key != n[0]+":"+digest5664(v.Values[0].B) {
			return fmt.Errorf("native node identity")
		}
		ids[v.ID] = v.Key
		g.ns[v.Key] = node5664{v.Key, n[0], bytes.Clone(v.Values[0].B)}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	types := map[uint32]string{}
	for _, x := range []string{"source", "subject", "predicate", "object", "graph", "term_subject", "term_predicate", "term_object"} {
		if i, ok := gr.Type(x); ok {
			types[i] = x
		}
	}
	e = gr.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		a, b, role := ids[x.From], ids[x.To], types[x.Type]
		if a == "" || b == "" || role == "" {
			return fmt.Errorf("native edge identity")
		}
		m := roles[a]
		if m == nil {
			m = map[string]string{}
			roles[a] = m
		}
		if _, ok := m[role]; ok {
			return fmt.Errorf("nonfunctional role")
		}
		m[role] = b
		g.es = append(g.es, edge5664{a, b, role})
		return nil
	})
	if e != nil || p.Vertices != uint64(len(g.ns)) || p.Edges != uint64(len(g.es)) {
		t.Fatal("native graph read", e)
	}
	return g, roles
}
func decode5664(g *graph5664, roles map[string]map[string]string, k, scope string, stack map[string]bool) (json.RawMessage, error) {
	n, ok := g.ns[k]
	if !ok || stack[k] || len(stack) > 128 {
		return nil, fmt.Errorf("term closure")
	}
	stack[k] = true
	defer delete(stack, k)
	switch n.label {
	case "iri", "literal":
		if len(roles[k]) != 0 {
			return nil, fmt.Errorf("leaf edges")
		}
		return n.payload, nil
	case "blank":
		var a []json.RawMessage
		if e := json.Unmarshal(n.payload, &a); e != nil || len(a) != 2 || string(a[0]) != string(json5664(scope)) || len(roles[k]) != 0 {
			return nil, fmt.Errorf("blank scope")
		}
		return a[1], nil
	case "triple":
		var refs []string
		if e := json.Unmarshal(n.payload, &refs); e != nil || len(refs) != 3 || len(roles[k]) != 3 {
			return nil, fmt.Errorf("triple term")
		}
		a := []json.RawMessage{json.RawMessage(`"T"`)}
		for i, role := range []string{"term_subject", "term_predicate", "term_object"} {
			if roles[k][role] != refs[i] {
				return nil, fmt.Errorf("term role")
			}
			x, e := decode5664(g, roles, refs[i], scope, stack)
			if e != nil {
				return nil, e
			}
			a = append(a, x)
		}
		return json5664(a), nil
	default:
		return nil, fmt.Errorf("not a term")
	}
}
func verify5664(t *testing.T, ds []dataset5664, g *graph5664, roles map[string]map[string]string, dag bool) {
	t.Helper()
	want := map[string]map[string]bool{}
	actual := map[string]map[string]bool{}
	datasetKeys := map[string]string{}
	used := map[string]bool{}
	for _, d := range ds {
		m := map[string]bool{}
		for _, q := range d.Quads {
			m[string(canon5664(json5664(q)))] = true
		}
		want[d.Scope] = m
		actual[d.Scope] = map[string]bool{}
		dk := "dataset:" + digest5664(json5664([]any{d.Scope, d.Input, len(d.Quads)}))
		datasetKeys[d.Scope] = dk
		if _, ok := g.ns[dk]; !ok || len(roles[dk]) != 0 {
			t.Fatal("dataset manifest")
		}
		used[dk] = true
	}
	var closure func(string)
	closure = func(k string) {
		if used[k] {
			return
		}
		used[k] = true
		for _, v := range roles[k] {
			closure(v)
		}
	}
	for k, n := range g.ns {
		if n.label != "assertion" {
			continue
		}
		var raw []json.RawMessage
		if e := json.Unmarshal(n.payload, &raw); e != nil || len(raw) != 2 {
			t.Fatal("assertion shape")
		}
		var scope string
		if e := json.Unmarshal(raw[0], &scope); e != nil || datasetKeys[scope] != roles[k]["source"] {
			t.Fatal("assertion source")
		}
		q := raw[1]
		if dag {
			var refs []string
			if e := json.Unmarshal(q, &refs); e != nil || len(refs) != 4 {
				t.Fatal("assertion refs")
			}
			a := make([]json.RawMessage, 4)
			nroles := 1
			for i, role := range []string{"subject", "predicate", "object", "graph"} {
				if refs[i] == "" {
					if i != 3 || roles[k][role] != "" {
						t.Fatal("missing role")
					}
					a[i] = json.RawMessage("null")
					continue
				}
				nroles++
				if refs[i] != roles[k][role] {
					t.Fatal("assertion edge binding")
				}
				v, e := decode5664(g, roles, refs[i], scope, map[string]bool{})
				if e != nil {
					t.Fatal(e)
				}
				a[i] = v
			}
			if len(roles[k]) != nroles {
				t.Fatal("unexpected assertion role")
			}
			q = json5664(a)
		} else if len(roles[k]) != 1 {
			t.Fatal("flat assertion roles")
		}
		v := string(canon5664(q))
		if !want[scope][v] || actual[scope][v] {
			t.Fatal("asserted set mismatch")
		}
		actual[scope][v] = true
		closure(k)
	}
	for k, v := range want {
		if len(actual[k]) != len(v) {
			t.Fatal("assertion loss", k, len(actual[k]), len(v))
		}
	}
	if len(used) != len(g.ns) {
		t.Fatal("unreachable native structure", len(used), len(g.ns))
	}
}
func TestNativeRDFCarrier5664(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZS_RDF5664"))
	if e != nil {
		t.Fatal(e)
	}
	var ds []dataset5664
	if e = json.Unmarshal(b, &ds); e != nil || len(ds) != 59 {
		t.Fatal("oracle", e, len(ds))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	groups := [][]dataset5664{ds[:55], ds[55:56], ds[56:57], ds[57:58], ds[58:]}
	for i, group := range groups {
		for _, dag := range []bool{false, true} {
			graph, e := make5664(group, dag)
			if e != nil {
				t.Fatal(e)
			}
			now := time.Now()
			r, res := store5664(t, s, graph, dag)
			elapsed := time.Since(now)
			g, roles := read5664(t, s, r)
			verify5664(t, group, g, roles, dag)
			t.Logf("group=%d cases=%d dag=%t vertices=%d edges=%d nativeNodeBytes=%d nativeChunkBytes=%d rootValueBytes=%d load=%s exact", i, len(group), dag, res.Vertices, res.Edges, res.NodeBytes, res.ChunkBytes, r.ValueBytes, elapsed)
		}
	}
}
