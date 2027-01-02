package main

import (
	"bufio"
	"container/heap"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type road5543 struct {
	ids   []uint64
	at    map[uint64]int
	edges [][2]int
	adj   [][]int
}

func load5543(t *testing.T, path string) road5543 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	r := road5543{at: map[uint64]int{}}
	for sc.Scan() {
		var a, b uint64
		var typ string
		n, e := fmt.Sscan(sc.Text(), &typ, &a, &b)
		if typ == "v" && n == 2 {
			if _, ok := r.at[a]; ok {
				t.Fatal("duplicate vertex")
			}
			r.at[a] = len(r.ids)
			r.ids = append(r.ids, a)
			r.adj = append(r.adj, nil)
		} else if typ == "e" && n == 3 && e == nil {
			x, ok := r.at[a]
			y, ok2 := r.at[b]
			if !ok || !ok2 || a >= b {
				t.Fatal("source edge")
			}
			r.edges = append(r.edges, [2]int{x, y})
			r.adj[x] = append(r.adj[x], y)
			r.adj[y] = append(r.adj[y], x)
		} else {
			t.Fatal("source line", sc.Text(), n, e)
		}
	}
	if sc.Err() != nil || len(r.ids) != 4096 {
		t.Fatal("source fixture", sc.Err(), len(r.ids))
	}
	for _, a := range r.adj {
		slices.Sort(a)
	}
	return r
}
func dist5543(adj [][]int, s int) []uint16 {
	d := make([]uint16, len(adj))
	for i := range d {
		d[i] = math.MaxUint16
	}
	d[s] = 0
	q := []int{s}
	for i := 0; i < len(q); i++ {
		v := q[i]
		for _, u := range adj[v] {
			if d[u] == math.MaxUint16 {
				d[u] = d[v] + 1
				q = append(q, u)
			}
		}
	}
	return d
}

type binding5543 struct {
	id     string
	gen    uint64
	commit [32]byte
	ids    []uint64
	land   [][]uint16
}

func (b *binding5543) check(g *GraphReader) bool {
	r := g.Root()
	return r.ID == b.id && r.Gen == b.gen && r.Commitment() == b.commit && g.Types() == 1 && g.Undirected(1)
}
func make5543(t *testing.T, g *GraphReader, r road5543) *binding5543 {
	t.Helper()
	var ids []uint64
	err := g.Vertices(GraphScan{Fields: []string{}}, func(v *GraphVertex) error { ids = append(ids, v.ID); return nil })
	if err != nil || !slices.Equal(ids, r.ids) {
		t.Fatal("exact vertex source", err, len(ids))
	}
	seen := map[[2]int]bool{}
	adj := make([][]int, len(ids))
	err = g.Edges(GraphScan{Bare: true}, func(e *GraphEdge) error {
		a, ok := r.at[e.From]
		b, ok2 := r.at[e.To]
		if !ok || !ok2 || e.Type != 1 || a == b {
			return fmt.Errorf("edge shape")
		}
		k := [2]int{min(a, b), max(a, b)}
		if seen[k] {
			return fmt.Errorf("duplicate edge")
		}
		seen[k] = true
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
		return nil
	})
	if err != nil || len(seen) != len(r.edges) {
		t.Fatal("native source edges", err, len(seen), len(r.edges))
	}
	for _, k := range r.edges {
		if !seen[k] {
			t.Fatal("source edge missing")
		}
	}
	for i, a := range adj {
		slices.Sort(a)
		if !slices.Equal(a, r.adj[i]) {
			t.Fatal("source adjacency")
		}
	}
	root := g.Root()
	b := &binding5543{id: root.ID, gen: root.Gen, commit: root.Commitment(), ids: slices.Clone(ids)}
	nearest := make([]uint16, len(ids))
	for i := range nearest {
		nearest[i] = math.MaxUint16
	}
	next := 0
	for k := 0; k < 8; k++ {
		d := dist5543(adj, next)
		b.land = append(b.land, d)
		var far uint16
		for i, v := range d {
			if v == math.MaxUint16 {
				t.Fatal("disconnected subset")
			}
			nearest[i] = min(nearest[i], v)
			if nearest[i] > far {
				far = nearest[i]
				next = i
			}
		}
	}
	return b
}

type item5543 struct{ v, d, f int }
type heap5543 []item5543

func (h heap5543) Len() int { return len(h) }
func (h heap5543) Less(i, j int) bool {
	a, b := h[i], h[j]
	if a.f != b.f {
		return a.f < b.f
	}
	if a.d != b.d {
		return a.d > b.d
	}
	return a.v < b.v
}
func (h heap5543) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *heap5543) Push(x any)   { *h = append(*h, x.(item5543)) }
func (h *heap5543) Pop() any     { a := *h; k := len(a) - 1; x := a[k]; *h = a[:k]; return x }

type work5543 struct {
	d, n, edges int
	ns          int64
}

func native5543(ctx context.Context, g *GraphReader, n *gtNear, r road5543, index *binding5543, s, t int) (work5543, error) {
	if index != nil && !index.check(g) {
		return work5543{}, fmt.Errorf("stale landmark binding")
	}
	start := time.Now()
	var w work5543
	w.d = -1
	neighbor := func(v int) ([]int, error) {
		var ls []int
		e := n.each(ctx, []uint64{r.ids[v]}, GraphBoth, []uint32{1}, false, func(id uint64, l gphLink, _ []byte) error {
			if id != r.ids[v] || l.typ != 1 {
				return fmt.Errorf("native selector")
			}
			u := l.to
			if u == id {
				u = l.from
			}
			x, ok := r.at[u]
			if !ok || x == v {
				return fmt.Errorf("native endpoint")
			}
			ls = append(ls, x)
			return nil
		})
		if e != nil {
			return nil, e
		}
		slices.Sort(ls)
		if !slices.Equal(ls, r.adj[v]) {
			return nil, fmt.Errorf("native adjacency mismatch")
		}
		return ls, nil
	}
	d := make([]int, len(r.ids))
	p := make([]int, len(r.ids))
	for i := range d {
		d[i] = -1
	}
	d[s] = 0
	p[s] = s
	heur := func(v int) int {
		if index == nil {
			return 0
		}
		h := uint16(0)
		for _, l := range index.land {
			a, b := l[v], l[t]
			h = max(h, max(a, b)-min(a, b))
		}
		return int(h)
	}
	q := &heap5543{{s, 0, heur(s)}}
	heap.Init(q)
	for q.Len() > 0 {
		x := heap.Pop(q).(item5543)
		if d[x.v] != x.d {
			continue
		}
		w.n++
		if x.v == t {
			w.d = x.d
			break
		}
		ls, e := neighbor(x.v)
		if e != nil {
			return w, e
		}
		w.edges += len(ls)
		for _, u := range ls {
			if d[u] < 0 || x.d+1 < d[u] {
				d[u] = x.d + 1
				p[u] = x.v
				heap.Push(q, item5543{u, d[u], d[u] + heur(u)})
			}
		}
	}
	w.ns = time.Since(start).Nanoseconds()
	if w.d >= 0 {
		v := t
		for i := 0; i < w.d; i++ {
			u := p[v]
			if d[u] != d[v]-1 {
				return w, fmt.Errorf("witness distance")
			}
			if _, ok := slices.BinarySearch(r.adj[u], v); !ok {
				return w, fmt.Errorf("witness edge")
			}
			v = u
		}
		if v != s {
			return w, fmt.Errorf("witness start")
		}
	}
	return w, nil
}
func TestNativeRootLandmarks5543(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_ROAD5543"), "*.subset"))
	if e != nil || len(paths) != 2 {
		t.Fatal("fixtures", len(paths), e)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source := load5543(t, path)
			ctx := context.Background()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var schema GraphSchema
			if e = json.Unmarshal([]byte(`{"edge_properties":[{"id":2,"name":"stamp","type":"int64"}],"types":[{"name":"road","undirected":true,"unique":true,"no_loops":true}]}`), &schema); e != nil {
				t.Fatal(e)
			}
			r, e := s.GraphCreate(&schema, "actual connected road subset")
			if e != nil {
				t.Fatal(e)
			}
			batch := &GraphBatch{Expect: r.Gen}
			for _, id := range source.ids {
				x := id
				batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &x}})
			}
			res, e := s.GraphCommit(r.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			batch = &GraphBatch{Expect: r.Gen}
			key := func(a, b int) string { return fmt.Sprintf("%d:%d", source.ids[min(a, b)], source.ids[max(a, b)]) }
			for _, p := range source.edges {
				batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Key: key(p[0], p[1]), Type: "road", From: GraphID(source.ids[p[0]]), To: GraphID(source.ids[p[1]])}})
			}
			res, e = s.GraphCommit(r.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			if _, e = s.GraphCheck(r.ID, r.Gen); e != nil {
				t.Fatal(e)
			}
			if _, e = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{}); e != nil {
				t.Fatal(e)
			}
			g, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			b := make5543(t, g, source)
			n, e := s.gtNearOf(ctx, g)
			if e != nil || n.ix == nil {
				t.Fatal("native exact adjacency", e)
			}
			rng := rand.New(rand.NewPCG(5543, 262))
			var baseline, land int
			for i := 0; i < 12; i++ {
				a, z := rng.IntN(len(source.ids)), rng.IntN(len(source.ids))
				want := int(dist5543(source.adj, a)[z])
				x, e := native5543(ctx, g, n, source, nil, a, z)
				if e != nil || x.d != want {
					t.Fatal("native baseline", e, x.d, want)
				}
				y, e := native5543(ctx, g, n, source, b, a, z)
				if e != nil || y.d != want {
					t.Fatal("native ALT", e, y.d, want)
				}
				baseline += x.edges
				land += y.edges
				t.Logf("source%s query%d dist%d ordinaryEdges%d landEdges%d ordinaryNs%d landNs%d", filepath.Base(path), i, want, x.edges, y.edges, x.ns, y.ns)
			}
			if e = n.Close(); e != nil {
				t.Fatal(e)
			}
			g.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			g, e = s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if !b.check(g) {
				t.Fatal("reopen stale")
			}
			n, e = s.gtNearOf(ctx, g)
			if e != nil || n.ix == nil {
				t.Fatal("reopen adjacency", e)
			}
			old, e := native5543(ctx, g, n, source, b, 0, len(source.ids)-1)
			if e != nil || old.d != int(dist5543(source.adj, 0)[len(source.ids)-1]) {
				t.Fatal("old query", e)
			}
			n.Close()
			g.Close()
			// Property-only change conservatively refuses old landmark binding even
			// though distance labels happen to remain true.
			first := source.edges[0]
			res, e = s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{Key: key(first[0], first[1]), Properties: json.RawMessage(`{"stamp":17}`)}}}})
			if e != nil {
				t.Fatal(e)
			}
			p := res.Root
			g, e = s.GraphOpen(p.ID, p.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if b.check(g) {
				t.Fatal("property root accepted")
			}
			if _, e = native5543(ctx, g, nil, source, b, 0, 1); e == nil {
				t.Fatal("stale read")
			}
			pIndex := make5543(t, g, source)
			for i := range b.land {
				if !slices.Equal(b.land[i], pIndex.land[i]) {
					t.Fatal("property-only labels")
				}
			}
			g.Close()
			// Add actual shortcut between distant verified source vertices.
			dd := dist5543(source.adj, 0)
			far := 0
			for i, v := range dd {
				if v > dd[far] {
					far = i
				}
			}
			if dd[far] <= 1 {
				t.Fatal("nontrivial shortcut")
			}
			res, e = s.GraphCommit(p.ID, &GraphBatch{Expect: p.Gen, Ops: []GraphOp{{Op: "insert", Edge: &GraphElement{Key: "new-shortcut", Type: "road", From: GraphID(source.ids[0]), To: GraphID(source.ids[far])}}}})
			if e != nil {
				t.Fatal(e)
			}
			newRoot := res.Root
			g, e = s.GraphOpen(newRoot.ID, newRoot.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if b.check(g) || pIndex.check(g) {
				t.Fatal("topology root accepted")
			}
			source.edges = append(source.edges, [2]int{0, far})
			source.adj[0] = append(source.adj[0], far)
			source.adj[far] = append(source.adj[far], 0)
			slices.Sort(source.adj[0])
			slices.Sort(source.adj[far])
			newIndex := make5543(t, g, source)
			n, e = s.gtNearOf(ctx, g)
			if e != nil {
				t.Fatal(e)
			}
			got, e := native5543(ctx, g, n, source, newIndex, 0, far)
			if e != nil || got.d != 1 {
				t.Fatal("shortcut exact", e, got.d)
			}
			n.Close()
			g.Close()
			if _, e = s.GraphCheck(newRoot.ID, newRoot.Gen); e != nil {
				t.Fatal(e)
			}
			foreign, e := s.GraphFork(newRoot.ID, newRoot.Gen, "binding refusal")
			if e != nil {
				t.Fatal(e)
			}
			g, e = s.GraphOpen(foreign.ID, foreign.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if newIndex.check(g) {
				t.Fatal("foreign root accepted")
			}
			g.Close()
			t.Logf("rootNative %s vertices%d originalEdges%d baselineQueryEdges%d landmarkQueryEdges%d oldDist%d shortcutDist%d landmarkBytes%d", filepath.Base(path), len(source.ids), len(source.edges)-1, baseline, land, dd[far], got.d, 8*2*len(source.ids))
		})
	}
}
