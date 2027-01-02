package main

import (
	"container/heap"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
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
func yen(g graph, s, t, k int, lower []int64, w *work) []path {
	p, ok := shortest(g, s, t, nil, nil, lower, w)
	if !ok {
		return nil
	}
	ans := []path{p}
	seen := map[string]bool{key(p.vs): true}
	q := pheap{}
	heap.Init(&q)
	for len(ans) < k {
		last := ans[len(ans)-1]
		prefixCost := int64(0)
		banV := map[int]bool{}
		for j := 0; j < len(last.vs)-1; j++ {
			u := last.vs[j]
			banE := map[[2]int]bool{}
			for _, p := range ans {
				if len(p.vs) > j+1 && slices.Equal(p.vs[:j+1], last.vs[:j+1]) {
					banE[[2]int{u, p.vs[j+1]}] = true
				}
			}
			s, ok := shortest(g, u, t, banV, banE, lower, w)
			if ok {
				v := append(slices.Clone(last.vs[:j]), s.vs...)
				id := key(v)
				if !seen[id] {
					seen[id] = true
					heap.Push(&q, path{prefixCost + s.cost, v})
					w.peak = max(w.peak, q.Len())
				}
			}
			banV[u] = true
			prefixCost += edgeCost(g, u, last.vs[j+1])
		}
		if q.Len() == 0 {
			break
		}
		ans = append(ans, heap.Pop(&q).(path))
	}
	return ans
}
func check(g graph, s, t int, ps []path) {
	unique := map[string]bool{}
	for i, p := range ps {
		if len(p.vs) == 0 || p.vs[0] != s || p.vs[len(p.vs)-1] != t || unique[key(p.vs)] || i > 0 && pathCmp(ps[i-1], p) > 0 {
			panic("path order/identity")
		}
		unique[key(p.vs)] = true
		seen := map[int]bool{}
		var c int64
		for j, v := range p.vs {
			if seen[v] {
				panic("non-simple")
			}
			seen[v] = true
			if j > 0 {
				c += edgeCost(g, p.vs[j-1], v)
			}
		}
		if c != p.cost {
			panic("path cost")
		}
	}
}
func main() {
	if len(os.Args) != 2 {
		panic("source")
	}
	g := load(os.Args[1])
	rng := rand.New(rand.NewPCG(5569, 262))
	pairs := [][2]int{{0, 0}, {0, 1}}
	for i := 0; i < 20; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	for i, p := range pairs {
		st := time.Now()
		d, n := revDist(g, p[1])
		rns := time.Since(st).Nanoseconds()
		var base, alt work
		alt.reverse = n
		st = time.Now()
		a := yen(g, p[0], p[1], 10, nil, &base)
		an := time.Since(st).Nanoseconds()
		st = time.Now()
		b := yen(g, p[0], p[1], 10, d, &alt)
		bn := time.Since(st).Nanoseconds()
		check(g, p[0], p[1], a)
		check(g, p[0], p[1], b)
		if len(a) != len(b) {
			panic("count")
		}
		for j := range a {
			if pathCmp(a[j], b[j]) != 0 {
				panic("path rank")
			}
		}
		costs := make([]int64, len(a))
		paths := make([][]int, len(a))
		for j, v := range a {
			costs[j] = v.cost
			paths[j] = make([]int, len(v.vs))
			for k, x := range v.vs {
				paths[j][k] = g.ids[x]
			}
		}
		out, _ := json.Marshal(struct {
			Query, Source, Target    int
			Costs                    []int64
			Paths                    [][]int
			Base, Alt                workRecord
			BaseNS, AltNS, ReverseNS int64
		}{i, g.ids[p[0]], g.ids[p[1]], costs, paths, record(base), record(alt), an, bn, rns})
		fmt.Println(string(out))
	}
}

type workRecord struct{ Calls, Scans, Labels, Peak, Heap, Reverse int }

func record(w work) workRecord {
	return workRecord{w.calls, w.scans, w.labels, w.peak, w.heap, w.reverse}
}
