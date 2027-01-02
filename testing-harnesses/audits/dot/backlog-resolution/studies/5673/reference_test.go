package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type dataset5673 struct {
	Scope string              `json:"scope"`
	Input string              `json:"input_sha256"`
	Quads [][]json.RawMessage `json:"quads"`
}
type node5673 struct {
	key, label string
	payload    []byte
}
type edge5673 struct{ from, to, role string }
type graph5673 struct {
	ns map[string]node5673
	es []edge5673
}

func digest5673(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func json5673(x any) []byte {
	b, e := json.Marshal(x)
	if e != nil {
		panic(e)
	}
	return b
}
func canon5673(b []byte) []byte {
	var v any
	if e := json.Unmarshal(b, &v); e != nil {
		panic(e)
	}
	return json5673(v)
}
func (g *graph5673) add(label string, b []byte) string {
	k := label + ":" + digest5673(b)
	if n, ok := g.ns[k]; ok && !bytes.Equal(n.payload, b) {
		panic("digest collision")
	}
	g.ns[k] = node5673{k, label, bytes.Clone(b)}
	return k
}
func parse5673(b []byte) (string, []json.RawMessage, error) {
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
func (g *graph5673) term(b []byte, scope string) (string, error) {
	k, a, e := parse5673(b)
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
			return g.add(label, json5673([]any{scope, json.RawMessage(canon5673(b))})), nil
		}
		return g.add(label, canon5673(b)), nil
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
		key := g.add("triple", json5673(refs))
		for i, role := range []string{"term_subject", "term_predicate", "term_object"} {
			g.es = append(g.es, edge5673{key, refs[i], role})
		}
		return key, nil
	}
	return "", fmt.Errorf("unknown kind")
}
func make5673(ds []dataset5673, dag bool) (*graph5673, error) {
	g := &graph5673{ns: map[string]node5673{}}
	for _, d := range ds {
		dk := g.add("dataset", json5673([]any{d.Scope, d.Input, len(d.Quads)}))
		for _, q := range d.Quads {
			if len(q) != 4 {
				return nil, fmt.Errorf("quad shape")
			}
			var key string
			if !dag {
				key = g.add("assertion", json5673([]any{d.Scope, json.RawMessage(canon5673(json5673(q)))}))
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
				key = g.add("assertion", json5673([]any{d.Scope, refs}))
				for i, role := range []string{"subject", "predicate", "object", "graph"} {
					if refs[i] != "" {
						g.es = append(g.es, edge5673{key, refs[i], role})
					}
				}
			}
			g.es = append(g.es, edge5673{key, dk, "source"})
		}
	}
	slices.SortFunc(g.es, func(a, b edge5673) int {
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
func schema5673(dag bool) *GraphSchema {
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
func store5673(t *testing.T, s *Store, g *graph5673, dag bool) (*RecordsRoot, *GraphResult) {
	t.Helper()
	r, e := s.GraphCreate(schema5673(dag), "test-only native RDF1.2 role-separated carrier")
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
func read5673(t *testing.T, s *Store, r *RecordsRoot) (*graph5673, map[string]map[string]string) {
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
	g := &graph5673{ns: map[string]node5673{}}
	ids := map[uint64]string{}
	roles := map[string]map[string]string{}
	e = gr.Vertices(GraphScan{}, func(v *GraphVertex) error {
		n := gr.LabelNames(v.Labels)
		if len(n) != 1 || len(v.Values) != 1 || v.Values[0].State != TypedPresent || v.Key != n[0]+":"+digest5673(v.Values[0].B) {
			return fmt.Errorf("native node identity")
		}
		ids[v.ID] = v.Key
		g.ns[v.Key] = node5673{v.Key, n[0], bytes.Clone(v.Values[0].B)}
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
		g.es = append(g.es, edge5673{a, b, role})
		return nil
	})
	if e != nil || p.Vertices != uint64(len(g.ns)) || p.Edges != uint64(len(g.es)) {
		t.Fatal("native graph read", e)
	}
	return g, roles
}
func decode5673(g *graph5673, roles map[string]map[string]string, k, scope string, stack map[string]bool) (json.RawMessage, error) {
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
		if e := json.Unmarshal(n.payload, &a); e != nil || len(a) != 2 || string(a[0]) != string(json5673(scope)) || len(roles[k]) != 0 {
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
			x, e := decode5673(g, roles, refs[i], scope, stack)
			if e != nil {
				return nil, e
			}
			a = append(a, x)
		}
		return json5673(a), nil
	default:
		return nil, fmt.Errorf("not a term")
	}
}
func verify5673(t *testing.T, ds []dataset5673, g *graph5673, roles map[string]map[string]string, dag bool) {
	t.Helper()
	want := map[string]map[string]bool{}
	actual := map[string]map[string]bool{}
	datasetKeys := map[string]string{}
	used := map[string]bool{}
	for _, d := range ds {
		m := map[string]bool{}
		for _, q := range d.Quads {
			m[string(canon5673(json5673(q)))] = true
		}
		want[d.Scope] = m
		actual[d.Scope] = map[string]bool{}
		dk := "dataset:" + digest5673(json5673([]any{d.Scope, d.Input, len(d.Quads)}))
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
				v, e := decode5673(g, roles, refs[i], scope, map[string]bool{})
				if e != nil {
					t.Fatal(e)
				}
				a[i] = v
			}
			if len(roles[k]) != nroles {
				t.Fatal("unexpected assertion role")
			}
			q = json5673(a)
		} else if len(roles[k]) != 1 {
			t.Fatal("flat assertion roles")
		}
		v := string(canon5673(q))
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
func TestNativeRDFCarrier5673(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZS_RDF5673"))
	if e != nil {
		t.Fatal(e)
	}
	var ds []dataset5673
	if e = json.Unmarshal(b, &ds); e != nil || len(ds) != 59 {
		t.Fatal("oracle", e, len(ds))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	groups := [][]dataset5673{ds[:55], ds[55:56], ds[56:57], ds[57:58], ds[58:]}
	for i, group := range groups {
		for _, dag := range []bool{false, true} {
			graph, e := make5673(group, dag)
			if e != nil {
				t.Fatal(e)
			}
			now := time.Now()
			r, res := store5673(t, s, graph, dag)
			elapsed := time.Since(now)
			g, roles := read5673(t, s, r)
			verify5673(t, group, g, roles, dag)
			t.Logf("group=%d cases=%d dag=%t vertices=%d edges=%d nativeNodeBytes=%d nativeChunkBytes=%d rootValueBytes=%d load=%s exact", i, len(group), dag, res.Vertices, res.Edges, res.NodeBytes, res.ChunkBytes, r.ValueBytes, elapsed)
		}
	}
}
func code5673(k string) []byte {
	if k == "" {
		return make([]byte, 33)
	}
	p, h, ok := strings.Cut(k, ":")
	if !ok {
		panic("key")
	}
	kind := map[string]byte{"dataset": 'D', "assertion": 'Q', "iri": 'I', "blank": 'B', "literal": 'L', "triple": 'T'}[p]
	x, e := hex.DecodeString(h)
	if kind == 0 || e != nil || len(x) != 32 {
		panic("digest key")
	}
	return append([]byte{kind}, x...)
}
func key5673(b []byte) (string, error) {
	if len(b) != 33 {
		return "", fmt.Errorf("ref length")
	}
	if b[0] == 0 {
		if !bytes.Equal(b, make([]byte, 33)) {
			return "", fmt.Errorf("null ref")
		}
		return "", nil
	}
	p := map[byte]string{'D': "dataset", 'Q': "assertion", 'I': "iri", 'B': "blank", 'L': "literal", 'T': "triple"}[b[0]]
	if p == "" {
		return "", fmt.Errorf("ref tag")
	}
	return p + ":" + hex.EncodeToString(b[1:]), nil
}
func compact5673(g *graph5673, dag bool) map[string][]byte {
	out := map[string][]byte{}
	ds := map[string]string{}
	for k, n := range g.ns {
		if n.label == "dataset" {
			var a []json.RawMessage
			if e := json.Unmarshal(n.payload, &a); e != nil {
				panic(e)
			}
			ds[string(a[0])] = k
		}
	}
	for k, n := range g.ns {
		v := n.payload
		if dag && n.label == "triple" {
			var refs []string
			if e := json.Unmarshal(n.payload, &refs); e != nil {
				panic(e)
			}
			v = nil
			for _, r := range refs {
				v = append(v, code5673(r)...)
			}
		}
		if dag && n.label == "assertion" {
			var a []json.RawMessage
			if e := json.Unmarshal(n.payload, &a); e != nil {
				panic(e)
			}
			var refs []string
			if e := json.Unmarshal(a[1], &refs); e != nil {
				panic(e)
			}
			v = code5673(ds[string(a[0])])
			for _, r := range refs {
				v = append(v, code5673(r)...)
			}
		}
		out[string(code5673(k))] = v
	}
	return out
}
func restore5673(t *testing.T, d map[string][]byte, dag bool) (*graph5673, map[string]map[string]string) {
	t.Helper()
	g := &graph5673{ns: map[string]node5673{}}
	roles := map[string]map[string]string{}
	dsByKey := map[string]json.RawMessage{}
	dsByScope := map[string]string{}
	for raw, v := range d {
		k, e := key5673([]byte(raw))
		if e != nil || k == "" {
			t.Fatal("native binary key", e)
		}
		if strings.HasPrefix(k, "dataset:") {
			var a []json.RawMessage
			if e = json.Unmarshal(v, &a); e != nil || len(a) != 3 {
				t.Fatal("dataset descriptor")
			}
			dsByKey[k] = a[0]
			dsByScope[string(a[0])] = k
		}
	}
	for raw, v := range d {
		k, e := key5673([]byte(raw))
		if e != nil || k == "" {
			t.Fatal(e)
		}
		label, _, _ := strings.Cut(k, ":")
		p := v
		role := map[string]string{}
		if dag && label == "triple" {
			if len(v) != 99 {
				t.Fatal("triple compact")
			}
			refs := []string{}
			for i, n := range []string{"term_subject", "term_predicate", "term_object"} {
				r, e := key5673(v[33*i : 33*(i+1)])
				if e != nil || r == "" {
					t.Fatal("term ref", e)
				}
				refs = append(refs, r)
				role[n] = r
			}
			p = json5673(refs)
		}
		if label == "assertion" {
			if dag {
				if len(v) != 165 {
					t.Fatal("assertion compact")
				}
				dk, e := key5673(v[:33])
				if e != nil || dsByKey[dk] == nil {
					t.Fatal("source ref", e)
				}
				role["source"] = dk
				refs := []string{}
				for i, n := range []string{"subject", "predicate", "object", "graph"} {
					r, e := key5673(v[33*(i+1) : 33*(i+2)])
					if e != nil || r == "" && i != 3 {
						t.Fatal("quad term ref", e)
					}
					refs = append(refs, r)
					if r != "" {
						role[n] = r
					}
				}
				p = json5673([]any{dsByKey[dk], refs})
			} else {
				var a []json.RawMessage
				if e := json.Unmarshal(v, &a); e != nil || len(a) != 2 {
					t.Fatal("flat assertion")
				}
				dk := dsByScope[string(a[0])]
				if dk == "" {
					t.Fatal("flat scope")
				}
				role["source"] = dk
			}
		}
		if k != label+":"+digest5673(p) {
			t.Fatal("reconstructed term digest", label)
		}
		g.ns[k] = node5673{k, label, p}
		if len(role) > 0 {
			roles[k] = role
		}
	}
	return g, roles
}
func TestNativeRDFRecordCarrier5673(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZS_RDF5673"))
	if e != nil {
		t.Fatal(e)
	}
	var ds []dataset5673
	if e = json.Unmarshal(b, &ds); e != nil || len(ds) != 59 {
		t.Fatal("oracle", e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	groups := [][]dataset5673{ds[:55], ds[55:56], ds[56:57], ds[57:58], ds[58:]}
	type receipt struct {
		root   *RecordsRoot
		group  []dataset5673
		dag    bool
		expect map[string][]byte
	}
	var receipts []receipt
	for i, group := range groups {
		for _, dag := range []bool{false, true} {
			graph, e := make5673(group, dag)
			if e != nil {
				t.Fatal(e)
			}
			d := compact5673(graph, dag)
			root, e := s.RecordsCreate("RDF1.2 test-only binary term directory")
			if e != nil {
				t.Fatal(e)
			}
			var keys []string
			for k := range d {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			batch := &RecordBatch{Expect: root.Gen}
			for _, k := range keys {
				batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: d[k]})
			}
			st := time.Now()
			r, e := s.RecordsCommit(root.ID, batch)
			if e != nil || !r.Committed {
				t.Fatal("native records", e)
			}
			t.Logf("group%d actualCases%d dag%t records%d keyBytes%d valueBytes%d nodeBytes%d chunkBytes%d load%s", i, len(group), dag, r.Root.Records, r.Root.KeyBytes, r.Root.ValueBytes, r.NodeBytes, r.ChunkBytes, time.Since(st))
			receipts = append(receipts, receipt{r.Root, group, dag, d})
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range receipts {
		rd, e := s.RecordsOpen(r.root.ID, r.root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		actual := map[string][]byte{}
		if r.root.Records != int64(len(r.expect)) {
			t.Fatal("record count")
		}
		for k, v := range r.expect {
			b, ok, e := rd.Get(k)
			if e != nil || !ok || !bytes.Equal(b, v) {
				t.Fatal("native term directory", e)
			}
			actual[k] = b
		}
		rd.Close()
		g, roles := restore5673(t, actual, r.dag)
		verify5673(t, r.group, g, roles, r.dag)

	}
}
