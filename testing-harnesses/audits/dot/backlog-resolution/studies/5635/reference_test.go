package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type arc struct {
	to  int
	typ int
}
type graph struct {
	g     [][]arc
	out   [][]int
	ids   []int
	edges int
}
type triple struct{ a, b, l int }

func load(p string) graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	var s *bufio.Scanner
	if strings.HasSuffix(p, ".gz") {
		z, e := gzip.NewReader(f)
		if e != nil {
			panic(e)
		}
		defer z.Close()
		s = bufio.NewScanner(z)
	} else {
		s = bufio.NewScanner(f)
	}
	m := map[int]bool{}
	var es []triple
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		a := strings.Fields(v)
		if len(a) < 2 || len(a) > 3 {
			panic(v)
		}
		u, e := strconv.Atoi(a[0])
		w, e2 := strconv.Atoi(a[1])
		l := 0
		if len(a) == 3 {
			q, e := strconv.Atoi(a[2])
			if e != nil {
				panic(e)
			}
			l = q + 2
		}
		if e != nil || e2 != nil {
			panic("source")
		}
		m[u], m[w] = true, true
		es = append(es, triple{u, w, l})
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	var ids []int
	for v := range m {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	at := map[int]int{}
	for i, v := range ids {
		at[v] = i
	}
	g := graph{g: make([][]arc, len(ids)), out: make([][]int, len(ids)), ids: ids, edges: len(es)}
	for _, e := range es {
		a, b := at[e.a], at[e.b]
		g.g[a] = append(g.g[a], arc{b, e.l})
	}
	for i, a := range g.g {
		slices.SortFunc(a, func(x, y arc) int {
			if x.to != y.to {
				return x.to - y.to
			}
			return x.typ - y.typ
		})
		for _, e := range a {
			if len(g.out[i]) == 0 || g.out[i][len(g.out[i])-1] != e.to {
				g.out[i] = append(g.out[i], e.to)
			}
		}
	}
	return g
}

type outcome5620 struct {
	counts        [3]uint64
	visits, lists uint64
}
type pairs5620 struct{ pos, mult int }

func list5620(a []arc, typ int) []pairs5620 {
	var out []pairs5620
	for _, e := range a {
		if typ >= 0 && e.typ != typ {
			continue
		}
		if len(out) > 0 && out[len(out)-1].pos == e.to {
			out[len(out)-1].mult++
		} else {
			out = append(out, pairs5620{e.to, 1})
		}
	}
	return out
}
func target5620(g graph, a, typ int) map[int]uint64 {
	m := map[int]uint64{}
	for _, e := range g.g[a] {
		if typ < 0 || e.typ == typ {
			m[e.to]++
		}
	}
	return m
}
func direct5620(g graph, a, pathType, joinType, cap int) outcome5620 {
	close := target5620(g, a, joinType)
	var o outcome5620
	var walk func(int, int)
	walk = func(v, d int) {
		if d == cap {
			return
		}
		o.lists++
		for _, e := range g.g[v] {
			o.visits++
			if pathType >= 0 && e.typ != pathType {
				continue
			}
			o.counts[d] += close[e.to]
			walk(e.to, d+1)
		}
	}
	walk(a, 0)
	return o
}
func frontier5620(g graph, a, pathType, joinType, cap int) outcome5620 {
	close := target5620(g, a, joinType)
	var o outcome5620
	prev := map[int]uint64{a: 1}
	for d := 0; d < cap; d++ {
		next := map[int]uint64{}
		for v, n := range prev {
			o.lists++
			for _, e := range g.g[v] {
				o.visits++
				if pathType >= 0 && e.typ != pathType {
					continue
				}
				next[e.to] += n
			}
		}
		for v, n := range next {
			o.counts[d] += n * close[v]
		}
		prev = next
	}
	return o
}
func anchored5620(g graph, a, pathType, joinType, cap int) outcome5620 {
	close := target5620(g, a, joinType)
	var o outcome5620
	list := map[int][]pairs5620{}
	get := func(v int) []pairs5620 {
		if x, ok := list[v]; ok {
			return x
		}
		x := list5620(g.g[v], pathType)
		list[v] = x
		o.lists++
		o.visits += uint64(len(g.g[v]))
		return x
	}
	tail := map[int]uint64{}
	hits := func(v int) uint64 {
		if x, ok := tail[v]; ok {
			return x
		}
		var n uint64
		for _, p := range get(v) {
			n += uint64(p.mult) * close[p.pos]
		}
		tail[v] = n
		return n
	}
	for _, b := range get(a) {
		m := uint64(b.mult)
		o.counts[0] += m * close[b.pos]
		if cap >= 2 {
			o.counts[1] += m * hits(b.pos)
		}
		if cap >= 3 {
			for _, c := range get(b.pos) {
				o.counts[2] += m * uint64(c.mult) * hits(c.pos)
			}
		}
	}
	return o
}
func work5620(g graph, a, cap int, upper []uint64) uint64 {
	var n uint64
	for _, b := range g.g[a] {
		n++
		if cap >= 2 {
			n += uint64(len(g.g[b.to]))
		}
		if cap >= 3 {
			n += upper[b.to]
		}
	}
	return n
}
func TestNativeQuantifiedJoin5635(t *testing.T) {
	g := load(os.Getenv("ZS_CAIDA5635"))
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{}
	for typ := 1; typ <= 4; typ++ {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", typ)})
	}
	r, e := s.GraphCreate(&schema, "actual graph quantified join")
	if e != nil {
		t.Fatal(e)
	}
	var vi, a, at int
	src := func() (*GraphItem, error) {
		if vi < len(g.ids) {
			id := uint64(vi)
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		for a < len(g.g) {
			if at == len(g.g[a]) {
				a++
				at = 0
				continue
			}
			v := g.g[a][at]
			at++
			return &GraphItem{Edge: &GraphElement{Type: fmt.Sprintf("rel%d", v.typ), From: GraphID(uint64(a)), To: GraphID(uint64(v.to))}}, nil
		}
		return nil, nil
	}
	res, e := s.GraphLoad(t.Context(), r.ID, src, GraphLoadOptions{Expect: r.Gen, Memory: 128 << 20})
	if e != nil || !res.Committed || res.Edges != uint64(g.edges) {
		t.Fatal("graph", e)
	}
	r = res.Root
	c, e := s.GraphCheck(r.ID, r.Gen)
	if e != nil || c.Edges != uint64(g.edges) {
		t.Fatal("native source proof", e)
	}
	ix, e := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.AdjVerify(t.Context(), ix.ID, ix.Root.Gen)
	if e != nil || p.Edges != int64(g.edges) {
		t.Fatal("native index proof", e)
	}
	upper := make([]uint64, len(g.g))
	for a, es := range g.g {
		for _, b := range es {
			upper[a] += uint64(len(g.g[b.to]))
		}
	}
	x, e := s.AdjOpen(ix.ID, ix.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer x.Close()
	var candidates []int
	for a := range g.g {
		if w := work5620(g, a, 3, upper); w >= 128 && w <= 30000 {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) < 12 {
		t.Fatal("genuine source workload geometry")
	}
	slices.SortFunc(candidates, func(a, b int) int {
		v, w := work5620(g, a, 3, upper), work5620(g, b, 3, upper)
		if v < w {
			return -1
		}
		if v > w {
			return 1
		}
		return a - b
	})
	rng := rand.New(rand.NewPCG(5635, 265))
	seeds := []int{candidates[0], candidates[len(candidates)-1], candidates[len(candidates)/2]}
	for range 9 {
		seeds = append(seeds, candidates[rng.IntN(len(candidates))])
	}
	for i, a := range seeds {
		for _, cap := range []int{2, 3} {
			want := direct5620(g, a, -1, -1, cap)
			sql := fmt.Sprintf("SELECT n, COUNT(*) AS cnt FROM GRAPH_TABLE (g MATCH p = WALK (a)-[e]->{1,%d}(b), (a)-[f]->(b) WHERE a._id = %d COLUMNS (path_length(p) AS n)) GROUP BY n ORDER BY n", cap, a)
			q := &SQLRequest{Version: 1, SQL: sql, From: map[string]SQLFrom{"g": {Records: r.ID, Generation: r.Gen}}, Memory: 128 << 20}
			var got [3]uint64
			var seen [3]bool
			st := time.Now()
			end, e := s.SQL(t.Context(), q, func(*SQLHead) error { return nil }, func(b []byte) error {
				var v []uint64
				if e := json.Unmarshal(b, &v); e != nil {
					return e
				}
				if len(v) != 2 || v[0] < 1 || v[0] > uint64(cap) || seen[v[0]-1] {
					return fmt.Errorf("row identity")
				}
				got[v[0]-1] = v[1]
				seen[v[0]-1] = true
				return nil
			})
			elapsed := time.Since(st).Nanoseconds()
			if e != nil {
				t.Fatal("native quantified SQL", i, cap, e)
			}
			if got != want.counts {
				t.Fatal("native count", i, cap, got, want.counts)
			}
			st = time.Now()
			ref, vis, lists, e := grouped5635(x, a, cap)
			refNs := time.Since(st).Nanoseconds()
			if e != nil || ref != got {
				t.Fatal("native grouped count", i, cap, ref, got, e)
			}
			t.Logf("sourceOrdinal%d cap%d counts%v independentVisits%d returnedGroups%d ns%d groupedVisits%d groupedLists%d groupedNs%d exact", i, cap, got, want.visits, end.Rows, elapsed, vis, lists, refNs)
		}
	}
}

func grouped5635(x *AdjReader, a, depth int) ([3]uint64, int64, int64, error) {
	var out [3]uint64
	var visits, lists int64
	if x.st.Form != adjNumbers || !x.st.Complete || len(x.runs) != 1 {
		return out, 0, 0, fmt.Errorf("root shape")
	}
	get := func(a int) ([]int, error) {
		c := x.cursor(x.runs[0], 0)
		var v []int
		lists++
		for c.seek(adjEnt{a: uint64(a)}, false); c.ok && c.a == uint64(a); c.next() {
			v = append(v, int(c.b))
			visits++
		}
		return v, c.err
	}
	p, e := get(a)
	if e != nil {
		return out, 0, 0, e
	}
	close := map[int]uint64{}
	for _, v := range p {
		close[v]++
	}
	prev := map[int]uint64{a: 1}
	for d := 0; d < depth; d++ {
		next := map[int]uint64{}
		for v, m := range prev {
			p, e := get(v)
			if e != nil {
				return out, 0, 0, e
			}
			for _, u := range p {
				if m > math.MaxUint64-next[u] {
					return out, 0, 0, fmt.Errorf("walk count")
				}
				next[u] += m
			}
		}
		for v, m := range next {
			h, l := bits.Mul64(m, close[v])
			if h != 0 || l > math.MaxUint64-out[d] {
				return out, 0, 0, fmt.Errorf("joined count")
			}
			out[d] += l
		}
		prev = next
	}
	return out, visits, lists, nil
}
