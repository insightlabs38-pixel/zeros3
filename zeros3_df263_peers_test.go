package main

// Tests that DF261 wrote for what DF263 took: adjacency indexes of graphs (16zz22), and behind traversals (16zz24).
import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func df261Reach(t *testing.T, src TraverseSource, from uint64, step TraverseStep, weight *RelExpr, most int) (out []string, took time.Duration) {
	t.Helper()
	at := time.Now()
	op := df245Must(TraverseReach(t.Context(), src, [][]TypedValue{{TypedUint(from)}}, step, weight, most, 0))(t)
	defer op.Close()
	for {
		b := df245Must(op.Next(t.Context()))(t)
		if b == nil {
			return out, time.Since(at)
		}
		for _, r := range b.Places() {
			line := ""
			for i, f := range op.Fields() {
				v := b.Cols[i].Value(f.Type, r)
				line += fmt.Sprintf("%x ", TypedAppendOrder(nil, f.Type, &v))
			}
			out = append(out, line)
		}
	}
}

// What vertices lead to, by steps and by cost, over labels and a condition on an included field, is the same by the index and by the records.
func TestDF261Traverse(t *testing.T) {
	for _, key := range []string{`["id"]`, `["from","to","id"]`} {
		s := df245Must(OpenStore(t.TempDir()))(t)
		defer s.Close()
		x := df244Schema(t, `{"fields":[{"id":1,"name":"from","type":"uint64"},{"id":2,"name":"to","type":"uint64"},{"id":3,"name":"id","type":"uint64"},{"id":4,"name":"label","type":"text"},{"id":5,"name":"w","type":"int64"}],"key":`+key+`}`)
		id := df245Must(s.TypedCreate(x, ""))(t).ID
		r := rand.New(rand.NewPCG(261, 12))
		b := &TypedBatch{}
		for i := range 4000 {
			k := []TypedValue{TypedUint(uint64(i))}
			set := []TypedCell{{4, TypedBytes([]string{"a", "b", "c"}[r.IntN(3)])}, {5, TypedInt(r.Int64N(9))}}
			from, to := TypedUint(uint64(r.IntN(900))), TypedUint(uint64(r.IntN(900)))
			if key == `["id"]` {
				set = append(set, TypedCell{1, from}, TypedCell{2, to})
			} else {
				k = []TypedValue{from, to, k[0]}
			}
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: k, Set: set})
		}
		df245Must(s.TypedCommit(id, b))(t)
		open := func() TraverseSource {
			return df245Must(s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "records", ID: id}, Source: []string{"from"}, Target: []string{"to"}, Label: "label"}))(t)
		}
		plain := open() // before there is an index
		defer plain.Close()
		df245Must(s.AdjCreate(AdjacencyDef{Source: id, From: IndexField{Path: "from"}, To: IndexField{Path: "to"}, Label: &IndexField{Path: "label"}, Include: []IndexField{{Path: "w"}}}, AdjRefreshOptions{}))(t)
		adj := open()
		defer adj.Close()
		if plain.Access(true) != "load" || adj.Access(true) != "adjacency" {
			t.Fatal(plain.Access(true), adj.Access(true))
		}
		where, weight := RelOf("gt", RelName("w"), RelLit("2")), RelName("w")
		met := 0
		for i := range 60 {
			step := TraverseStep{Direction: []string{"out", "in", "both"}[i%3]}
			if i%2 == 0 {
				step.Labels = []json.RawMessage{json.RawMessage(`"a"`), json.RawMessage(`"zz"`)}
			}
			if i%4 > 1 {
				step.Where = &where
			}
			w := &weight
			if i%5 > 1 {
				w = nil
			}
			a, _ := df261Reach(t, plain, uint64(i), step, w, 1+i%6)
			c, _ := df261Reach(t, adj, uint64(i), step, w, 1+i%6)
			if met += len(a); !slices.Equal(a, c) {
				t.Fatalf("%d: %d vertices, want %d", i, len(c), len(a))
			}
		}
		if met < 1000 {
			t.Fatal(met)
		}
	}
}

// df261Graphs compares every list of an index with what the graph itself says, in both directions.
func df261Graphs(t *testing.T, s *Store, graph, index string) (edges int) {
	t.Helper()
	g := df245Must(s.GraphOpen(graph, 0))(t)
	defer g.Close()
	x := df245Must(s.AdjFor(t.Context(), index, g.rd.root, 0))(t)
	defer x.Close()
	mustOK(t, g.Vertices(GraphScan{}, func(v *GraphVertex) error {
		n, known, err := x.Vertex(IndexInt(false, v.ID))
		mustOK(t, err)
		for part, in := range map[string]bool{gphPartEdge: false, gphPartIn: true} { // the rows of one direction as they are
			var want, have []string
			mustOK(t, g.each(string(gphAppendID([]byte(part), v.ID)), string(gphAppendID([]byte(part), v.ID))+"\xff", func(k string, _ []byte) error {
				l, err := gphLinkOf(k)
				far := l.to
				if in {
					far = l.from
				}
				want = append(want, fmt.Sprint(l.typ, far, l.id))
				return err
			}))
			it := x.Iter(in)
			for it.Seek(n, nil); known && it.Next(); {
				k := df245Must(it.Edge())(t)
				id := df245Must(GraphElementOf("graph.edges", k))(t)
				label := df245Must(x.Label(it.Label()))(t)
				typ, _ := adjOwn(label)
				far, _ := adjOwn(df245Must(x.Name(it.Neighbor()))(t))
				have = append(have, fmt.Sprint(typ, far, id))
			}
			mustOK(t, it.Err())
			slices.Sort(want)
			slices.Sort(have)
			if !slices.Equal(want, have) {
				t.Fatalf("vertex %d in %v: %q, want %q", v.ID, in, have, want)
			}
			edges += len(have)
		}
		return nil
	}))
	return edges
}

// The index of a graph follows batches of vertices and edges, by refreshes and in the graph's own transactions.
func TestDF261Graph(t *testing.T) {
	s := df245Must(OpenStore(t.TempDir()))(t)
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 9))
	id := df245Must(s.GraphCreate(df260Schema(t, df260SchemaText), ""))(t).ID
	for i := range 40 {
		df260Do(t, s, id, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d,"labels":["A","B"],"properties":{"f":1}}}`, i*i*i))
	}
	edge := func() string {
		a, b := r.IntN(40), r.IntN(40)
		return fmt.Sprintf(`{"op":"insert","edge":{"type":%q,"from":%d,"to":%d,"properties":{"w":%d,"body":"b"}}}`, []string{"any", "und", "req"}[r.IntN(3)], a*a*a, b*b*b, r.IntN(9))
	}
	var l []string
	for range 300 {
		l = append(l, edge())
	}
	df260Do(t, s, id, l...)
	index := df245Must(s.AdjCreate(AdjacencyDef{Source: id, Format: "graph.edges", Include: []IndexField{{Path: "w"}}}, AdjRefreshOptions{}))(t).ID
	total := 0
	for round := range 12 {
		l = l[:0]
		for range 1 + r.IntN(20) {
			if e := r.IntN(300 + 5*round); r.IntN(3) > 0 {
				l = append(l, edge())
			} else {
				l = append(l, fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, e))
			}
		}
		l = append(l, fmt.Sprintf(`{"op":"update","vertex":{"id":8,"properties":{"f":%d}}}`, round)) // no edge: the index only says for which generation it is
		df260Do(t, s, id, l...)
		res := df245Must(s.AdjRefresh(index, AdjRefreshOptions{}))(t)
		df245Must(s.AdjVerify(t.Context(), index, 0))(t)
		total += df261Graphs(t, s, id, index)
		if res.How != "refreshed" {
			t.Fatalf("%+v", res)
		}
	}
	if total < 2000 {
		t.Fatalf("%d edges compared", total)
	}
	n := 0
	where := RelOf("ge", RelName("w"), RelLit("4"))
	for v := range 40 {
		df245Must(s.AdjSelect(t.Context(), index, 0, AdjQuery{Vertex: IndexInt(false, uint64(v*v*v)), Where: &where, Values: true}, func(e AdjEdge) error { n++; return nil }))(t)
	}
	if n == 0 {
		t.Fatal("no edges by property")
	}
}
