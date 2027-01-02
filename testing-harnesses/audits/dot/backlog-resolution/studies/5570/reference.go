package main

import (
	"container/heap"
	"encoding/binary"
	"encoding/csv"

	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

type arc struct {
	to   int
	cost int64
}
type ll struct{ lat, lon float64 }
type graph struct {
	g, rev [][]arc
	ids    []int
	edges  int
}

func csvRows(path string, fn func([]string)) {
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
func load(dir string) graph {
	coordinates := map[int]ll{}
	csvRows(filepath.Join(dir, "airports.dat"), func(r []string) {
		if len(r) < 8 {
			panic("airport")
		}
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e != nil || e2 != nil || e3 != nil || math.IsNaN(a) || math.IsNaN(b) || math.Abs(a) > 90 || math.Abs(b) > 180 {
			return
		}
		coordinates[i] = ll{a * math.Pi / 180, b * math.Pi / 180}
	})
	pairs := map[[2]int]bool{}
	idset := map[int]bool{}
	csvRows(filepath.Join(dir, "routes.dat"), func(r []string) {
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
	g := graph{g: make([][]arc, len(ids)), rev: make([][]arc, len(ids)), ids: ids, edges: len(pairs)}
	for p := range pairs {
		a, b := coordinates[p[0]], coordinates[p[1]]
		x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
		w := int64(math.Round(12742000 * math.Asin(math.Sqrt(min(1, max(0, x))))))
		i, j := at[p[0]], at[p[1]]
		g.g[i] = append(g.g[i], arc{j, w})
		g.rev[j] = append(g.rev[j], arc{i, w})
	}
	for i := range g.g {
		slices.SortFunc(g.g[i], func(a, b arc) int { return a.to - b.to })
		slices.SortFunc(g.rev[i], func(a, b arc) int { return a.to - b.to })
	}
	return g
}

const inf = int64(math.MaxInt64)

type path struct {
	cost int64
	vs   []int
}

func pathCmp(a, b path) int {
	if a.cost < b.cost {
		return -1
	}
	if a.cost > b.cost {
		return 1
	}
	if len(a.vs) < len(b.vs) {
		return -1
	}
	if len(a.vs) > len(b.vs) {
		return 1
	}
	return slices.Compare(a.vs, b.vs)
}

type item struct {
	cost, f int64
	v       int
	vs      []int
}
type qheap []*item

func (q qheap) Len() int { return len(q) }
func (q qheap) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.f != b.f {
		return a.f < b.f
	}
	return pathCmp(path{a.cost, a.vs}, path{b.cost, b.vs}) < 0
}
func (q qheap) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *qheap) Push(v any)   { *q = append(*q, v.(*item)) }
func (q *qheap) Pop() any     { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type pheap []path

func (q pheap) Len() int           { return len(q) }
func (q pheap) Less(i, j int) bool { return pathCmp(q[i], q[j]) < 0 }
func (q pheap) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pheap) Push(v any)        { *q = append(*q, v.(path)) }
func (q *pheap) Pop() any          { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type work struct{ calls, scans, labels, peak, heap, reverse int }

func revDist(g graph, t int) ([]int64, int) {
	d := make([]int64, len(g.g))
	for i := range d {
		d[i] = inf
	}
	d[t] = 0
	q := qheap{&item{v: t}}
	heap.Init(&q)
	scans := 0
	for q.Len() > 0 {
		v := heap.Pop(&q).(*item)
		if v.cost != d[v.v] {
			continue
		}
		for _, e := range g.rev[v.v] {
			scans++
			c := v.cost + e.cost
			if c < d[e.to] {
				d[e.to] = c
				heap.Push(&q, &item{v: e.to, cost: c, f: c})
			}
		}
	}
	return d, scans
}
func shortest(g graph, s, t int, banV map[int]bool, banE map[[2]int]bool, lower []int64, w *work) (path, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower[s] == inf {
		return path{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower[v]
	}
	best := make([]*item, len(g.g))
	v := &item{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap{v}
	heap.Init(&q)
	w.labels++
	var found *item
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp(path{a.cost, a.vs}, path{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp(path{c, vs}, path{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path{}, false
	}
	return path{found.cost, found.vs}, true
}
func key(v []int) string {
	b := make([]byte, 0, 4*len(v))
	for _, a := range v {
		b = binary.LittleEndian.AppendUint32(b, uint32(a))
	}
	return string(b)
}
func edgeCost(g graph, a, b int) int64 {
	j, ok := slices.BinarySearchFunc(g.g[a], b, func(v arc, u int) int { return v.to - u })
	if !ok {
		panic("witness arc")
	}
	return g.g[a][j].cost
}
func shortestLazy(g graph, s, t int, banV map[int]bool, banE map[[2]int]bool, lower func(int) int64, w *work) (path, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower(s) == inf {
		return path{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower(v)
	}
	best := make([]*item, len(g.g))
	v := &item{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap{v}
	heap.Init(&q)
	w.labels++
	var found *item
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp(path{a.cost, a.vs}, path{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp(path{c, vs}, path{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path{}, false
	}
	return path{found.cost, found.vs}, true
}

type land struct {
	v        int
	from, to []int64
}

func landmarks(g graph, n int) ([]land, int) {
	var a []land
	vis := 0
	choice := 0
	for i := range g.g {
		if len(g.g[i])+len(g.rev[i]) > len(g.g[choice])+len(g.rev[choice]) {
			choice = i
		}
	}
	near := make([]int64, len(g.g))
	for i := range near {
		near[i] = inf
	}
	selected := map[int]bool{}
	for len(a) < n {
		selected[choice] = true
		to, v := revDist(g, choice)
		vis += v
		rev := graph{g: g.rev, rev: g.g}
		from, v := revDist(rev, choice)
		vis += v
		a = append(a, land{choice, from, to})
		far := int64(-1)
		next := -1
		for i := range near {
			if from[i] == inf || to[i] == inf {
				near[i] = -1
				continue
			}
			if near[i] < 0 {
				continue
			}
			near[i] = min(near[i], max(from[i], to[i]))
			if !selected[i] && near[i] > far {
				far = near[i]
				next = i
			}
		}
		if next < 0 {
			break
		}
		choice = next
	}
	return a, vis
}
func lb(a []land, v, t int) int64 {
	var h int64
	for _, l := range a {
		lv, lt := l.from[v], l.from[t]
		vl, tl := l.to[v], l.to[t]
		// If v can be reached from a landmark but t cannot, v cannot reach t.
		// If t reaches the landmark but v cannot, the same direction is impossible.
		if lv != inf && lt == inf || vl == inf && tl != inf {
			return inf
		}
		if lv != inf && lt != inf {
			h = max(h, lt-lv)
		}
		if vl != inf && tl != inf {
			h = max(h, vl-tl)
		}
	}
	return h
}
func coords(dir string, ids []int) []ll {
	coords := map[int]ll{}
	csvRows(filepath.Join(dir, "airports.dat"), func(r []string) {
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e == nil && e2 == nil && e3 == nil && math.Abs(a) <= 90 && math.Abs(b) <= 180 {
			coords[i] = ll{a * math.Pi / 180, b * math.Pi / 180}
		}
	})
	out := make([]ll, len(ids))
	for i, id := range ids {
		v, ok := coords[id]
		if !ok {
			panic("source coord")
		}
		out[i] = v
	}
	return out
}
func geom(a, b ll, n int) int64 {
	x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
	// Every edge was rounded to the nearest metre, and a nonnegative optimal
	// minimum-hop path is simple. Subtract n metres, more than its worst total
	// rounding error, to keep the spherical triangle lower bound conservative.
	return max(0, int64(math.Floor(12742000*math.Asin(math.Sqrt(min(1, max(0, x))))))-int64(n))
}
func main() {
	if len(os.Args) != 2 {
		panic("source")
	}
	g := load(os.Args[1])
	c := coords(os.Args[1], g.ids)
	st := time.Now()
	ls, vis := landmarks(g, 16)
	if len(ls) != 16 {
		panic("landmark count")
	}
	prep := time.Since(st).Nanoseconds()
	fmt.Printf("source vertices%d arcs%d landmarks%d prepEdges%d prepNs%d bytes%d\n", len(g.g), g.edges, len(ls), vis, prep, 16*2*8*len(g.g))
	rng := rand.New(rand.NewPCG(5570, 262))
	pairs := [][2]int{{0, 0}, {0, 1}}
	for i := 0; i < 96; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	for i, p := range pairs {
		st := time.Now()
		d, rev := revDist(g, p[1])
		revNs := time.Since(st).Nanoseconds()
		var base work
		st = time.Now()
		want, ok := shortest(g, p[0], p[1], nil, nil, nil, &base)
		baseNs := time.Since(st).Nanoseconds()
		if ok != (d[p[0]] != inf) || ok && want.cost != d[p[0]] {
			panic("independent reverse oracle")
		}
		for mode := 0; mode < 7; mode++ {
			var h func(int) int64
			var n int
			switch mode {
			case 0:
				h = func(int) int64 { return 0 }
			case 1:
				h = func(v int) int64 { return geom(c[v], c[p[1]], len(c)) }
			case 2, 3, 4, 5:
				n = []int{2, 4, 8, 16}[mode-2]
				h = func(v int) int64 { return lb(ls[:n], v, p[1]) }
			case 6:
				h = func(v int) int64 { return max(lb(ls, v, p[1]), geom(c[v], c[p[1]], len(c))) }
			}
			for v := range g.g {
				if h(v) > d[v] {
					panic(fmt.Sprintf("inadmissible mode%d v%d", mode, v))
				}
			}
			// Lazy per-query evaluation: precomputed tables are immutable; only the
			// target and requested landmark mask change. Cache is not persisted.
			cache := make([]int64, len(g.g))
			for j := range cache {
				cache[j] = -1
			}
			eval := 0
			lazy := func(v int) int64 {
				if cache[v] < 0 {
					cache[v] = h(v)
					eval++
				}
				return cache[v]
			}
			var w work
			st = time.Now()
			got, have := shortestLazy(g, p[0], p[1], nil, nil, lazy, &w)
			ns := time.Since(st).Nanoseconds()
			if have != ok || ok && pathCmp(got, want) != 0 {
				panic(fmt.Sprintf("path exact mode%d query%d", mode, i))
			}
			cost := inf
			hops := -1
			if have {
				cost = got.cost
				hops = len(got.vs) - 1
				seen := map[int]bool{}
				var sum int64
				for j, v := range got.vs {
					if seen[v] {
						panic("cycle")
					}
					seen[v] = true
					if j > 0 {
						sum += edgeCost(g, got.vs[j-1], v)
					}
				}
				if sum != cost {
					panic("witness")
				}
			}
			fmt.Printf("query%d mode%d cost%d hops%d baseEdges%d baseNs%d edges%d labels%d eval%d ns%d reverseEdges%d reverseNs%d exact=yes\n", i, mode, cost, hops, base.scans, baseNs, w.scans, w.labels, eval, ns, rev, revNs)
		}
	}
}
