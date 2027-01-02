package main

import (
	"container/heap"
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

type answer struct {
	cost                               int64
	hops, visits, labels, peak, pruned int
	path                               []int
	declined                           bool
}

func oracle(g graph, s, t, H int) answer {
	a := answer{cost: inf, hops: -1}
	if s == t {
		a.cost = 0
		a.hops = 0
	}
	prev := make([]int64, len(g.g))
	for i := range prev {
		prev[i] = inf
	}
	prev[s] = 0
	for h := 1; h <= H; h++ {
		next := make([]int64, len(prev))
		for i := range next {
			next[i] = inf
		}
		for u, d := range prev {
			if d == inf {
				continue
			}
			for _, e := range g.g[u] {
				a.visits++
				if d > inf-e.cost {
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
func reverseHops(g graph, t int) ([]int, int) {
	d := make([]int, len(g.g))
	for i := range d {
		d[i] = -1
	}
	d[t] = 0
	q := []int{t}
	vis := 0
	for j := 0; j < len(q); j++ {
		v := q[j]
		for _, e := range g.rev[v] {
			vis++
			if d[e.to] < 0 {
				d[e.to] = d[v] + 1
				q = append(q, e.to)
			}
		}
	}
	return d, vis
}

type label struct {
	v, h, parent int
	cost         int64
	dead         bool
}
type item struct {
	idx, h int
	cost   int64
}
type pq []item

func (p pq) Len() int { return len(p) }
func (p pq) Less(i, j int) bool {
	a, b := p[i], p[j]
	if a.cost != b.cost {
		return a.cost < b.cost
	}
	if a.h != b.h {
		return a.h < b.h
	}
	return a.idx < b.idx
}
func (p pq) Swap(i, j int) { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(a any)   { *p = append(*p, a.(item)) }
func (p *pq) Pop() any     { a := *p; v := a[len(a)-1]; *p = a[:len(a)-1]; return v }
func pareto(g graph, s, t, H, maxLabels int, lower []int, dominate bool) answer {
	a := answer{cost: inf, hops: -1}
	if lower != nil && (lower[s] < 0 || lower[s] > H) {
		return a
	}
	labels := []label{{v: s, parent: -1}}
	by := make([][]int, len(g.g))
	by[s] = []int{0}
	q := pq{{idx: 0}}
	heap.Init(&q)
	a.labels = 1
	for q.Len() > 0 {
		a.peak = max(a.peak, q.Len())
		x := heap.Pop(&q).(item)
		v := labels[x.idx]
		if v.dead {
			continue
		}
		if v.v == t {
			a.cost = v.cost
			a.hops = v.h
			for i := x.idx; i >= 0; i = labels[i].parent {
				a.path = append(a.path, labels[i].v)
			}
			slices.Reverse(a.path)
			return a
		}
		if v.h == H {
			continue
		}
		for _, e := range g.g[v.v] {
			a.visits++
			h := v.h + 1
			if lower != nil && (lower[e.to] < 0 || h+lower[e.to] > H) {
				a.pruned++
				continue
			}
			if v.cost > inf-e.cost {
				panic("overflow")
			}
			c := v.cost + e.cost
			list := by[e.to]
			skip := false
			for _, j := range list {
				old := labels[j]
				if !old.dead && (old.h == h || dominate && old.h <= h) && old.cost <= c {
					skip = true
					break
				}
			}
			if skip {
				a.pruned++
				continue
			}
			if len(labels) >= maxLabels {
				a.declined = true
				a.cost = inf
				a.hops = -1
				return a
			}
			keep := list[:0]
			for _, j := range list {
				old := labels[j]
				if (old.h == h || dominate && old.h >= h) && old.cost >= c {
					labels[j].dead = true
				} else {
					keep = append(keep, j)
				}
			}
			j := len(labels)
			labels = append(labels, label{v: e.to, h: h, parent: x.idx, cost: c})
			by[e.to] = append(keep, j)
			heap.Push(&q, item{idx: j, h: h, cost: c})
			a.labels++
		}
	}
	return a
}
func check(g graph, s, t, H int, x, w answer) {
	if x.declined || x.cost != w.cost || x.hops != w.hops {
		panic(fmt.Sprintf("differential %+v %+v", x, w))
	}
	if x.cost == inf {
		if len(x.path) != 0 {
			panic("absent path")
		}
		return
	}
	if len(x.path) != x.hops+1 || x.hops > H || x.path[0] != s || x.path[len(x.path)-1] != t {
		panic("witness bounds")
	}
	var c int64
	for i := 1; i < len(x.path); i++ {
		u, v := x.path[i-1], x.path[i]
		j, ok := slices.BinarySearchFunc(g.g[u], v, func(a arc, b int) int { return a.to - b })
		if !ok {
			panic("witness arc")
		}
		c += g.g[u][j].cost
	}
	if c != x.cost {
		panic("witness sum")
	}
}
func main() {
	if len(os.Args) != 2 {
		panic("source directory")
	}
	g := load(os.Args[1])
	fmt.Printf("OpenFlights vertices%d directedUniqueDirectArcs%d\n", len(g.g), g.edges)
	rng := rand.New(rand.NewPCG(5564, 262))
	pairs := make([][2]int, 0, 48)
	for i := 0; i < 32; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	for i := 0; i < 12; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	pairs = append(pairs, [2]int{0, 0}, [2]int{1, 1})
	for pi, p := range pairs {
		lo, start := []int(nil), time.Now()
		lo, rev := reverseHops(g, p[1])
		revNS := time.Since(start).Nanoseconds()
		for _, h := range []int{0, 1, 2, 4, 8, 16} {
			st := time.Now()
			w := oracle(g, p[0], p[1], h)
			oracleNs := time.Since(st).Nanoseconds()
			for mode := 0; mode < 3; mode++ {
				var lower []int
				if mode == 2 {
					lower = lo
				}
				st = time.Now()
				x := pareto(g, p[0], p[1], h, 500000, lower, mode != 0)
				ns := time.Since(st).Nanoseconds()
				check(g, p[0], p[1], h, x, w)
				fmt.Printf("q%d cap%d mode%d cost%d hops%d oracleEdges%d oracleNs%d edges%d labels%d heap%d pruned%d ns%d reverseEdges%d reverseNs%d exact=yes\n", pi, h, mode, x.cost, x.hops, w.visits, oracleNs, x.visits, x.labels, x.peak, x.pruned, ns, rev, revNS)
			}
		}
	}
	// Direct resource-budget control: one label can produce no answer unless source==target or lower bound rejects.
	found := false
	for p := range g.g {
		if len(g.g[p]) > 0 {
			q := g.g[p][0].to
			x := pareto(g, p, q, 1, 1, nil, true)
			if !x.declined || x.cost != inf || len(x.path) != 0 {
				panic("budget refusal")
			}
			found = true
			break
		}
	}
	if !found {
		panic("no budget test")
	}
}
