package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type arc5565 struct {
	to   int
	cost int64
}
type ll5565 struct{ lat, lon float64 }
type graph5565 struct {
	g, rev [][]arc5565
	ids    []int
	edges  int
}

func csvRows5565(path string, fn func([]string)) {
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	for {
		v, e := r.Read()
		if e == io.EOF {
			return
		}
		if e != nil {
			panic(e)
		}
		fn(v)
	}
}
func load5565(dir string) graph5565 {
	coordinates := map[int]ll5565{}
	csvRows5565(filepath.Join(dir, "airports.dat"), func(r []string) {
		if len(r) < 8 {
			panic("airport")
		}
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e != nil || e2 != nil || e3 != nil || math.IsNaN(a) || math.IsNaN(b) || math.Abs(a) > 90 || math.Abs(b) > 180 {
			return
		}
		coordinates[i] = ll5565{a * math.Pi / 180, b * math.Pi / 180}
	})
	pairs := map[[2]int]bool{}
	idset := map[int]bool{}
	csvRows5565(filepath.Join(dir, "routes.dat"), func(r []string) {
		if len(r) != 9 {
			panic("route")
		}
		i, e := strconv.Atoi(r[3])
		j, e2 := strconv.Atoi(r[5])
		if e != nil || e2 != nil || r[7] != "0" || i == j {
			return
		}
		if _, ok := coordinates[i]; !ok {
			return
		}
		if _, ok := coordinates[j]; !ok {
			return
		}
		pairs[[2]int{i, j}] = true
		idset[i] = true
		idset[j] = true
	})
	var ids []int
	for i := range idset {
		ids = append(ids, i)
	}
	slices.Sort(ids)
	at := map[int]int{}
	for i, v := range ids {
		at[v] = i
	}
	g := graph5565{g: make([][]arc5565, len(ids)), rev: make([][]arc5565, len(ids)), ids: ids, edges: len(pairs)}
	for p := range pairs {
		a, b := coordinates[p[0]], coordinates[p[1]]
		x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
		w := int64(math.Round(12742000 * math.Asin(math.Sqrt(min(1, max(0, x))))))
		i, j := at[p[0]], at[p[1]]
		g.g[i] = append(g.g[i], arc5565{j, w})
		g.rev[j] = append(g.rev[j], arc5565{i, w})
	}
	for i := range g.g {
		slices.SortFunc(g.g[i], func(a, b arc5565) int { return a.to - b.to })
		slices.SortFunc(g.rev[i], func(a, b arc5565) int { return a.to - b.to })
	}
	return g
}

const inf5565 = int64(math.MaxInt64)

type answer5565 struct {
	cost                               int64
	hops, visits, labels, peak, pruned int
	path                               []int
	declined                           bool
}

func oracle5565(g graph5565, s, t, H int) answer5565 {
	a := answer5565{cost: inf5565, hops: -1}
	if s == t {
		a.cost = 0
		a.hops = 0
	}
	prev := make([]int64, len(g.g))
	for i := range prev {
		prev[i] = inf5565
	}
	prev[s] = 0
	for h := 1; h <= H; h++ {
		next := make([]int64, len(prev))
		for i := range next {
			next[i] = inf5565
		}
		for u, d := range prev {
			if d == inf5565 {
				continue
			}
			for _, e := range g.g[u] {
				a.visits++
				if d > inf5565-e.cost {
					panic("overflow")
				}
				if d+e.cost < next[e.to] {
					next[e.to] = d + e.cost
				}
			}
		}
		if next[t] < a.cost {
			a.cost = next[t]
			a.hops = h
		}
		prev = next
	}
	return a
}
func graph5565Build(t *testing.T, s *Store, g graph5565, kind string) *RecordsRoot {
	t.Helper()
	var schema GraphSchema
	if e := json.Unmarshal([]byte(fmt.Sprintf(`{"edge_properties":[{"name":"w","type":%q}],"types":[{"name":"route","unique":true}]}`, kind)), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.GraphCreate(&schema, "hop bounded exact graph")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for _, i := range g.ids {
		v := uint64(i)
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	x, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = x.Root
	b = &GraphBatch{Expect: r.Gen}
	for a, arcs := range g.g {
		for _, v := range arcs {
			b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "route", From: GraphID(uint64(g.ids[a])), To: GraphID(uint64(g.ids[v.to])), Properties: json.RawMessage(fmt.Sprintf(`{"w":%d}`, v.cost))}})
		}
	}
	x, e = s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	return x.Root
}

type row5565 struct {
	Vertices, Edges []uint64
	Length          int
	Cost            int64
	Against         []int
}

func ask5565(ctx context.Context, src TraverseSource, q TraverseRequest) ([]row5565, *TraverseEnd, error) {
	var rows []row5565
	e, err := TraverseOn(ctx, src, &q, nil, func(b []byte) error {
		var r row5565
		if e := json.Unmarshal(b, &r); e != nil {
			return e
		}
		rows = append(rows, r)
		return nil
	})
	return rows, e, err
}
func q5565(a, b int, cap *int) TraverseRequest {
	w := RelName("w")
	return TraverseRequest{Find: "path", From: []json.RawMessage{json.RawMessage(strconv.Itoa(a))}, To: []json.RawMessage{json.RawMessage(strconv.Itoa(b))}, Weight: &w, MaxDepth: cap, Memory: 64 << 20, Way: "one"}
}
func TestDF262BoundedWeight5565(t *testing.T) {
	g := load5565(os.Getenv("ZS_FLIGHT5565"))
	if len(g.g) != 3214 || g.edges != 36906 {
		t.Fatal("real source", len(g.g), g.edges)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r := graph5565Build(t, s, g, "int64")
	src, e := s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "graph", ID: r.ID, Generation: r.Gen}})
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	at := map[uint64]int{}
	for i, v := range g.ids {
		at[uint64(v)] = i
	}
	rng := rand.New(rand.NewPCG(5564, 262))
	pairs := make([][2]int, 0, 13)
	for i := 0; i < 12; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	pairs = append(pairs, [2]int{0, 0})
	var visits, ns int64
	for i, p := range pairs {
		for _, h := range []int{0, 1, 2, 4, 8, 16} {
			want := oracle5565(g, p[0], p[1], h)
			q := q5565(g.ids[p[0]], g.ids[p[1]], &h)
			start := time.Now()
			rows, end, e := ask5565(t.Context(), src, q)
			ns += time.Since(start).Nanoseconds()
			if e != nil {
				t.Fatal("native path", i, h, e)
			}
			visits += end.Stats.Edges
			if want.cost == inf5565 {
				if len(rows) != 0 || end.End == "found" {
					t.Fatal("unexpected route", i, h, rows, end)
				}
				continue
			}
			if len(rows) != 1 || end.End != "found" || end.Way != "one" {
				t.Fatal("missing route", i, h, rows, end)
			}
			x := rows[0]
			if x.Cost != want.cost || x.Length != want.hops || len(x.Vertices) != want.hops+1 || len(x.Edges) != want.hops || len(x.Against) != 0 || x.Vertices[0] != uint64(g.ids[p[0]]) || x.Vertices[len(x.Vertices)-1] != uint64(g.ids[p[1]]) {
				t.Fatal("differential", i, h, x, want)
			}
			var sum int64
			for j := 1; j < len(x.Vertices); j++ {
				a, ok := at[x.Vertices[j-1]]
				b, ok2 := at[x.Vertices[j]]
				if !ok || !ok2 {
					t.Fatal("vertex identity")
				}
				k, ok := slices.BinarySearchFunc(g.g[a], b, func(a arc5565, b int) int { return a.to - b })
				if !ok {
					t.Fatal("edge identity")
				}
				sum += g.g[a][k].cost
			}
			if sum != x.Cost {
				t.Fatal("native witness cost")
			}
		}
	}
	t.Logf("actual original flight directed graph %d/%d, 78 exact native requests, visits%d ns%d", len(g.g), g.edges, visits, ns)
	// Compare bounded with old native unlimited path for an ample nonrestrictive cap.
	for _, p := range pairs[:4] {
		big := 64
		q := q5565(g.ids[p[0]], g.ids[p[1]], &big)
		a, _, e := ask5565(t.Context(), src, q)
		if e != nil {
			t.Fatal(e)
		}
		q.MaxDepth = nil
		b, _, e := ask5565(t.Context(), src, q)
		if e != nil || len(a) != len(b) || len(a) == 1 && (a[0].Cost != b[0].Cost || !slices.Equal(a[0].Vertices, b[0].Vertices) || !slices.Equal(a[0].Edges, b[0].Edges)) {
			t.Fatal("old one-way parity", e, a, b)
		}
	}
}
func TestDF262BoundedWeightControls5565(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	g := graph5565{ids: []int{0, 1, 2, 3, 4, 5, 6}, g: [][]arc5565{{{1, 1}, {3, 8}, {5, 8}}, {{2, 1}}, {{3, 1}}, {{4, 1}}, nil, {{4, 1}}, nil}}
	root := graph5565Build(t, s, g, "int64")
	src, e := s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "graph", ID: root.ID, Generation: root.Gen}})
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	for _, h := range []int{0, 1, 2, 3, 4, 8} {
		want := oracle5565(g, 0, 4, h)
		q := q5565(0, 4, &h)
		a, end, e := ask5565(t.Context(), src, q)
		if e != nil {
			t.Fatal(e)
		}
		if want.cost == inf5565 {
			if len(a) != 0 {
				t.Fatal("unexpected path")
			}
		} else if len(a) != 1 || a[0].Cost != want.cost || a[0].Length != want.hops || end.End != "found" {
			t.Fatal("non-dominated state", h, a, want)
		}
		if h == 2 && !slices.Equal(a[0].Vertices, []uint64{0, 3, 4}) {
			t.Fatal("lex tie", a)
		}
	}
	h := 2
	q := q5565(0, 4, &h)
	q.MaxCost = json.RawMessage("8")
	a, end, e := ask5565(t.Context(), src, q)
	if e != nil || len(a) != 0 || end.End != "max_cost" {
		t.Fatal("max cost", a, end, e)
	}
	q = q5565(0, 4, &h)
	q.MaxEdges = 1
	a, _, e = ask5565(t.Context(), src, q)
	if !errors.Is(e, errTraverseBudget) || len(a) != 0 {
		t.Fatal("edge budget", a, e)
	}
	q = q5565(0, 4, &h)
	q.Memory = 1
	a, _, e = ask5565(t.Context(), src, q)
	if !errors.Is(e, errTraverseBudget) || len(a) != 0 {
		t.Fatal("memory budget", a, e)
	}
	q = q5565(0, 4, &h)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	a, _, e = ask5565(ctx, src, q)
	if e == nil || len(a) != 0 {
		t.Fatal("cancel", a, e)
	}
	q = q5565(0, 4, &h)
	q.Way = "both"
	if _, _, e = ask5565(t.Context(), src, q); e == nil {
		t.Fatal("unsupported bidirectional bounded")
	}
	q = q5565(0, 4, &h)
	q.Find = "reach"
	q.Way = ""
	q.To = nil
	if _, _, e = ask5565(t.Context(), src, q); e == nil {
		t.Fatal("weighted bounded reach is not offered")
	}
	q = q5565(4, 0, &h)
	q.Step = &TraverseStep{Direction: "in"}
	a, _, e = ask5565(t.Context(), src, q)
	if e != nil || len(a) != 1 || a[0].Cost != 9 || len(a[0].Against) != 2 {
		t.Fatal("reverse witness", a, e)
	}
}

func TestDF262BoundedWeightFloat5565(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema GraphSchema
	if e = json.Unmarshal([]byte(`{"edge_properties":[{"name":"w","type":"float64"}],"types":[{"name":"route"}]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.GraphCreate(&schema, "float shift")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for i := uint64(0); i < 7; i++ {
		v := i
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	res, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	b = &GraphBatch{Expect: r.Gen}
	for _, v := range []struct {
		a, b   uint64
		weight string
	}{{0, 1, "0.25"}, {0, 2, "0.125"}, {2, 1, "0.0625"}, {1, 3, "0.03125"}, {0, 4, "0.28125"}, {4, 3, "0"}, {5, 6, "-1"}} {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "route", From: GraphID(v.a), To: GraphID(v.b), Properties: json.RawMessage(`{"w":` + v.weight + `}`)}})
	}
	res, e = s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	src, e := s.TraverseOpen(TraverseGraph{Edges: RelFrom{Kind: "graph", ID: r.ID, Generation: r.Gen}})
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	for _, v := range []struct {
		h    int
		cost float64
		path []uint64
	}{{2, 0.28125, []uint64{0, 1, 3}}, {3, 0.21875, []uint64{0, 2, 1, 3}}} {
		q := q5565(0, 3, &v.h)
		var got struct {
			Cost     float64
			Vertices []uint64
		}
		end, e := TraverseOn(t.Context(), src, &q, nil, func(b []byte) error { return json.Unmarshal(b, &got) })
		if e != nil || end.Rows != 1 || got.Cost != v.cost || !slices.Equal(got.Vertices, v.path) {
			t.Fatal("float unit shift", v, got, end, e)
		}
		q.CheckWeights = true
		rows := 0
		if _, e = TraverseOn(t.Context(), src, &q, nil, func([]byte) error { rows++; return nil }); !errors.Is(e, errTraverseWeight) || rows != 0 {
			t.Fatal("all weights negative refusal", e, rows)
		}
	}
}
