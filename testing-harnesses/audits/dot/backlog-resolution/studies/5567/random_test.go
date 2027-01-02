package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

type line5567 struct {
	a, b     int
	cost     int64
	id       uint64
	key, typ string
}
type best5567 struct {
	cost            int64
	vertices, edges []uint64
	against         []int
}

func brute5567(edges []line5567, from, to []int, allow []bool, cap int, dir string, filter bool, onlyRoute bool, maxCost int64) best5567 {
	best := best5567{cost: math.MaxInt64}
	var visit func(int, int, int64, []uint64, []uint64, []int)
	visit = func(v, h int, c int64, vertices, ids []uint64, against []int) {
		if c > maxCost {
			return
		}
		if slices.Contains(to, v) {
			if c < best.cost || c == best.cost && (len(best.edges) > len(ids) || len(best.edges) == len(ids) && (vertices[0] < best.vertices[0] || vertices[0] == best.vertices[0] && slices.Compare(ids, best.edges) < 0)) {
				best = best5567{c, slices.Clone(vertices), slices.Clone(ids), slices.Clone(against)}
			}
			return
		}
		if h == cap {
			return
		}
		for _, e := range edges {
			if onlyRoute && e.typ != "route" {
				continue
			}
			goTo := func(u int, back bool) {
				if filter && !allow[u] {
					return
				}
				aa := against
				if back {
					aa = append(slices.Clone(against), h)
				}
				visit(u, h+1, c+e.cost, append(slices.Clone(vertices), uint64(u)), append(slices.Clone(ids), e.id), aa)
			}
			if dir != "in" && e.a == v {
				goTo(e.b, false)
			}
			if dir != "out" && e.b == v && (dir == "in" || e.a != e.b) {
				goTo(e.a, true)
			}
		}
	}
	for _, s := range from {
		visit(s, 0, 0, []uint64{uint64(s)}, nil, nil)
	}
	return best
}
func TestDF262BoundedWeightRandom5567(t *testing.T) {
	rng := rand.New(rand.NewPCG(5567, 262))
	var cases int
	for seed := 0; seed < 12; seed++ {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var schema GraphSchema
			if e = json.Unmarshal([]byte(`{"vertex_properties":[{"name":"allow","type":"bool"}],"edge_properties":[{"name":"w","type":"int64"}],"types":[{"name":"route"},{"name":"other"}]}`), &schema); e != nil {
				t.Fatal(e)
			}
			r, e := s.GraphCreate(&schema, "random weighted hop constraints")
			if e != nil {
				t.Fatal(e)
			}
			b := &GraphBatch{Expect: r.Gen}
			allow := make([]bool, 7)
			for i := range allow {
				v := uint64(i)
				allow[i] = rng.IntN(3) != 0
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v, Properties: json.RawMessage(fmt.Sprintf(`{"allow":%t}`, allow[i]))}})
			}
			res, e := s.GraphCommit(r.ID, b)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			b = &GraphBatch{Expect: r.Gen}
			var edges []line5567
			for i := 0; i < 18; i++ {
				v := line5567{a: rng.IntN(7), b: rng.IntN(7), cost: int64(rng.IntN(6)), key: fmt.Sprintf("e%02d", i), typ: "route"}
				if i%3 == 0 {
					v.typ = "other"
				}
				edges = append(edges, v)
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: v.typ, Key: v.key, From: GraphID(uint64(v.a)), To: GraphID(uint64(v.b)), Properties: json.RawMessage(fmt.Sprintf(`{"w":%d}`, v.cost))}})
			}
			res, e = s.GraphCommit(r.ID, b)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			g, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			for i := range edges {
				id, ok, e := g.EdgeByKey(edges[i].key)
				if e != nil || !ok {
					t.Fatal("edge identity", e)
				}
				edges[i].id = id
			}
			g.Close()
			src, e := s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "graph", ID: r.ID, Generation: r.Gen}})
			if e != nil {
				t.Fatal(e)
			}
			defer src.Close()
			raw := func(xs []int) []json.RawMessage {
				a := make([]json.RawMessage, len(xs))
				for i, v := range xs {
					a[i] = json.RawMessage(strconv.Itoa(v))
				}
				return a
			}
			for k := 0; k < 6; k++ {
				from := []int{rng.IntN(7), rng.IntN(7)}
				to := []int{rng.IntN(7), rng.IntN(7)}
				if k == 0 {
					from = []int{0, 1}
					to = []int{5, 6}
				}
				for _, h := range []int{0, 1, 2, 4} {
					for _, d := range []string{"out", "in", "both"} {
						filter, route := k%2 == 0, k%3 == 0
						limit := int64(math.MaxInt64)
						if k%3 == 1 {
							limit = 4
						}
						want := brute5567(edges, from, to, allow, h, d, filter, route, limit)
						q := q5565(from[0], to[0], &h)
						q.From, q.To = raw(from), raw(to)
						q.Step = &TraverseStep{Direction: d}
						if filter {
							expr := RelName("allow")
							q.Step.Vertex = &expr
						}
						if route {
							q.Step.Labels = []json.RawMessage{json.RawMessage(`"route"`)}
						}
						if limit != math.MaxInt64 {
							q.MaxCost = json.RawMessage(strconv.FormatInt(limit, 10))
						}
						a, end, e := ask5565(t.Context(), src, q)
						if e != nil {
							t.Fatal("native random", seed, k, h, d, e)
						}
						cases++
						if want.cost == math.MaxInt64 {
							if len(a) != 0 || end.End == "found" {
								t.Fatal("absent mismatch", seed, k, h, d, a, want)
							}
							continue
						}
						if len(a) != 1 {
							t.Fatal("missing random answer", seed, k, h, d, a, want)
						}
						x := a[0]
						if x.Cost != want.cost || !slices.Equal(x.Vertices, want.vertices) || !slices.Equal(x.Edges, want.edges) || !slices.Equal(x.Against, want.against) {
							t.Fatal("random exact cost-hop-lex witness", seed, k, h, d, x, want)
						}
					}
				}
			}
		})
	}
	t.Logf("random independent exhaustive walk oracle %d exact requests", cases)
}
