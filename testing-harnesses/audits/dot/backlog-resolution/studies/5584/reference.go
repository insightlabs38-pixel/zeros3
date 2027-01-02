package main

import (
	"bufio"
	"compress/gzip"
	"container/heap"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type event struct {
	a, b int
	t    int64
	seq  int
}
type graph struct {
	events []event
	out    [][]int
	ids    []int
	lo, hi int64
}

const inf = int64(math.MaxInt64)

func read(p string) graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	s := bufio.NewScanner(z)
	m := map[int]bool{}
	var ev []event
	for s.Scan() {
		l := s.Text()
		if l == "" || l[0] == '#' {
			continue
		}
		v := strings.Fields(l)
		if len(v) != 3 {
			panic("source")
		}
		a, e := strconv.Atoi(v[0])
		b, e2 := strconv.Atoi(v[1])
		t, e3 := strconv.ParseInt(v[2], 10, 64)
		if e != nil || e2 != nil || e3 != nil {
			panic("event")
		}
		ev = append(ev, event{a, b, t, len(ev)})
		m[a], m[b] = true, true
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	var ids []int
	for i := range m {
		ids = append(ids, i)
	}
	slices.Sort(ids)
	at := map[int]int{}
	for i, v := range ids {
		at[v] = i
	}
	for i, e := range ev {
		ev[i].a, ev[i].b = at[e.a], at[e.b]
	}
	slices.SortFunc(ev, func(a, b event) int {
		if a.t < b.t {
			return -1
		}
		if a.t > b.t {
			return 1
		}
		return a.seq - b.seq
	})
	g := graph{ev, make([][]int, len(ids)), ids, ev[0].t, ev[len(ev)-1].t}
	for i, e := range ev {
		g.out[e.a] = append(g.out[e.a], i)
	}
	return g
}

type answer struct {
	dist                 []int64
	parent               []int
	scans, queue, groups int
}

func initAns(g graph, source int, start int64) answer {
	a := answer{dist: make([]int64, len(g.ids)), parent: make([]int, len(g.ids))}
	for i := range a.dist {
		a.dist[i] = inf
		a.parent[i] = -1
	}
	a.dist[source] = start
	return a
}
func first(g graph, t int64) int {
	i, _ := slices.BinarySearchFunc(g.events, t, func(a event, b int64) int {
		if a.t < b {
			return -1
		}
		return 1
	})
	return i
}
func earliestScan(g graph, s int, start, end int64, strict bool) answer {
	a := initAns(g, s, start)
	// One reusable sparse adjacency scratch for large equal-time groups.
	head := make([]int, len(g.ids))
	tail := make([]int, len(g.ids))
	for i := range head {
		head[i] = -1
	}
	var link, touched, q []int
	for i := first(g, start); i < len(g.events) && g.events[i].t < end; {
		ts := g.events[i].t
		j := i + 1
		for j < len(g.events) && g.events[j].t == ts {
			j++
		}
		a.groups++
		if strict || j == i+1 {
			for k := i; k < j; k++ {
				e := g.events[k]
				a.scans++
				ok := a.dist[e.a] < ts || (!strict || e.a == s) && a.dist[e.a] == ts
				if ok && a.dist[e.b] > ts {
					a.dist[e.b] = ts
					a.parent[e.b] = k
				}
			}
		} else if j-i <= 8 {
			// Small groups: no maps or heap. Repeat only while a new vertex is
			// reached, and each pass with a change discovers at least one.
			for changed := true; changed; {
				changed = false
				for k := i; k < j; k++ {
					e := g.events[k]
					a.scans++
					if a.dist[e.a] <= ts && a.dist[e.b] > ts {
						a.dist[e.b] = ts
						a.parent[e.b] = k
						changed = true
					}
				}
			}
		} else {
			if j-i > cap(link) {
				link = make([]int, j-i)
			} else {
				link = link[:j-i]
			}
			touched = touched[:0]
			q = q[:0]
			// Preserve within-group outgoing source order using integer chains.
			for k := i; k < j; k++ {
				e := g.events[k]
				a.scans++
				u := e.a
				at := k - i
				link[at] = -1
				if head[u] < 0 {
					head[u] = at
					touched = append(touched, u)
				} else {
					link[tail[u]] = at
				}
				tail[u] = at
			}
			for _, u := range touched {
				if a.dist[u] <= ts {
					q = append(q, u)
				}
			}
			for h := 0; h < len(q); h++ {
				u := q[h]
				for at := head[u]; at >= 0; at = link[at] {
					k := i + at
					a.scans++
					e := g.events[k]
					if a.dist[e.b] > ts {
						a.dist[e.b] = ts
						a.parent[e.b] = k
						if head[e.b] >= 0 {
							q = append(q, e.b)
						}
					}
				}
			}
			a.queue = max(a.queue, len(q))
			for _, u := range touched {
				head[u] = -1
			}
		}
		i = j
	}
	return a
}

type item struct {
	v int
	t int64
}
type pq []item

func (p pq) Len() int { return len(p) }
func (p pq) Less(i, j int) bool {
	if p[i].t != p[j].t {
		return p[i].t < p[j].t
	}
	return p[i].v < p[j].v
}
func (p pq) Swap(i, j int) { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(v any)   { *p = append(*p, v.(item)) }
func (p *pq) Pop() any     { a := *p; v := a[len(a)-1]; *p = a[:len(a)-1]; return v }
func earliestIndex(g graph, s int, start, end int64, strict bool) answer {
	a := initAns(g, s, start)
	q := pq{{s, start}}
	heap.Init(&q)
	for q.Len() > 0 {
		a.queue = max(a.queue, q.Len())
		u := heap.Pop(&q).(item)
		if u.t != a.dist[u.v] {
			continue
		}
		lo := u.t
		if strict && u.v != s {
			if lo == inf {
				continue
			}
			lo++
		}
		es := g.out[u.v]
		i, _ := slices.BinarySearchFunc(es, lo, func(k int, t int64) int {
			if g.events[k].t < t {
				return -1
			}
			return 1
		})
		for _, k := range es[i:] {
			e := g.events[k]
			if e.t >= end {
				break
			}
			a.scans++
			if e.t < a.dist[e.b] {
				a.dist[e.b] = e.t
				a.parent[e.b] = k
				heap.Push(&q, item{e.b, e.t})
			}
		}
	}
	return a
}
func verify(g graph, a answer, s int, start, end int64, strict bool) (int, int) {
	reachable, hops := 0, 0
	for v, t := range a.dist {
		if t == inf {
			if a.parent[v] != -1 {
				panic("unreachable parent")
			}
			continue
		}
		reachable++
		if v == s {
			if t != start || a.parent[v] != -1 {
				panic("root")
			}
			continue
		}
		seen := map[int]bool{}
		cur := v
		last := t
		first := true
		for cur != s {
			if seen[cur] {
				panic("cycle witness")
			}
			seen[cur] = true
			k := a.parent[cur]
			if k < 0 || k >= len(g.events) {
				panic("missing event")
			}
			e := g.events[k]
			if e.b != cur || e.t < start || e.t >= end || first && e.t != t || !first && (e.t > last || strict && e.t >= last) {
				panic("time witness")
			}
			first = false
			last = e.t
			cur = e.a
			hops++
		}
	}
	return reachable, hops
}
func main() {
	for _, file := range os.Args[1:] {
		g := read(file)
		rng := rand.New(rand.NewPCG(5583, 266))
		fmt.Printf("source%s vertices%d events%d span%d\n", filepath.Base(file), len(g.ids), len(g.events), g.hi-g.lo)
		for k := 0; k < 48; k++ {
			at := rng.IntN(len(g.events))
			start := g.events[at].t
			source := g.events[at].a
			if k%5 == 0 {
				source = rng.IntN(len(g.ids))
			}
			width := []int64{max(1, (g.hi-g.lo)/128), max(1, (g.hi-g.lo)/16), max(1, (g.hi-g.lo)/2)}[k%3]
			end := min(g.hi+1, start+width)
			var non, strictN int
			var nonDist, strictDist []int64
			for _, strict := range []bool{false, true} {
				st := time.Now()
				a := earliestScan(g, source, start, end, strict)
				an := time.Since(st).Nanoseconds()
				st = time.Now()
				b := earliestIndex(g, source, start, end, strict)
				bn := time.Since(st).Nanoseconds()
				if !slices.Equal(a.dist, b.dist) {
					panic("independent earliest entire vector mismatch")
				}
				n, h := verify(g, a, source, start, end, strict)
				n2, h2 := verify(g, b, source, start, end, strict)
				if n != n2 {
					panic("witness coverage")
				}
				if strict {
					strictN = n
					strictDist = a.dist
				} else {
					non = n
					nonDist = a.dist
				}
				fmt.Printf("source%s q%d strict%t windowClass%d actualWidth%d reachable%d scanVisits%d indexVisits%d scanWitnessHops%d indexWitnessHops%d scanNs%d indexNs%d groups%d exact=yes\n", filepath.Base(file), k, strict, k%3, end-start, n, a.scans, b.scans, h, h2, an, bn, a.groups)
			}
			diff := 0
			for i := range nonDist {
				if nonDist[i] > strictDist[i] {
					panic("strict subset")
				}
				if nonDist[i] < strictDist[i] {
					diff++
				}
			}
			fmt.Printf("source%s q%d strictReach%d nonStrictReach%d earlierNonStrict%d\n", filepath.Base(file), k, strictN, non, diff)
		}
	}
}
