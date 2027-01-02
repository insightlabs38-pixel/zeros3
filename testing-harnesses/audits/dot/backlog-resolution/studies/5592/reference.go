package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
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

type out struct{ wedges, closed, open, checks, comparisons, lookups int64 }

func brute(g graph, a, l1, l2, anti int) out {
	// Wedge edges preserve original multiplicity; anti-existence ignores
	// duplicate closing edges. Distinct vertices are explicit.
	hit := map[int]bool{}
	for _, e := range g.g[a] {
		if anti < 0 || e.typ == anti {
			hit[e.to] = true
		}
	}
	var o out
	for _, ab := range g.g[a] {
		b := ab.to
		if b == a || l1 >= 0 && ab.typ != l1 {
			continue
		}
		for _, bc := range g.g[b] {
			o.checks++
			c := bc.to
			if c == a || c == b || l2 >= 0 && bc.typ != l2 {
				continue
			}
			o.wedges++
			o.lookups++
			if hit[c] {
				o.closed++
			}
		}
	}
	o.open = o.wedges - o.closed
	return o
}

type pair struct{ to, n int }

func pairs(a []arc, typ int) []pair {
	var out []pair
	for _, v := range a {
		if typ >= 0 && v.typ != typ {
			continue
		}
		if len(out) > 0 && out[len(out)-1].to == v.to {
			out[len(out)-1].n++
		} else {
			out = append(out, pair{v.to, 1})
		}
	}
	return out
}
func filteredDegree(a []arc, typ, exclude1, exclude2 int) int {
	n := 0
	for _, v := range a {
		if v.to != exclude1 && v.to != exclude2 && (typ < 0 || v.typ == typ) {
			n++
		}
	}
	return n
}
func intersection(a []pair, b []pair, x, y int, gallop bool, o *out) int64 {
	var n int64
	if gallop && len(a)*8 < len(b) {
		at := 0
		for _, v := range a {
			j, _ := slices.BinarySearchFunc(b[at:], v.to, func(p pair, k int) int { o.comparisons++; return p.to - k })
			at += j
			if at == len(b) {
				break
			}
			if b[at].to == v.to && v.to != x && v.to != y {
				n += int64(b[at].n)
			}
		}
		return n
	}
	if gallop && len(b)*8 < len(a) {
		at := 0
		for _, v := range b {
			j, _ := slices.BinarySearchFunc(a[at:], v.to, func(p pair, k int) int { o.comparisons++; return p.to - k })
			at += j
			if at == len(a) {
				break
			}
			if a[at].to == v.to && v.to != x && v.to != y {
				n += int64(v.n)
			}
		}
		return n
	}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		o.comparisons++
		if a[i].to < b[j].to {
			i++
		} else if a[i].to > b[j].to {
			j++
		} else {
			if a[i].to != x && a[i].to != y {
				n += int64(b[j].n)
			}
			i++
			j++
		}
	}
	return n
}
func fact(g graph, a, l1, l2, anti int, adaptive bool) out {
	one := pairs(g.g[a], l1)
	closing := pairs(g.g[a], anti)
	var o out
	// The first edge multiplicity multiplies the second leaf contribution;
	// the anti relation is a boolean set even when it has parallel edges.
	for _, v := range one {
		b := v.to
		if b == a {
			continue
		}
		two := pairs(g.g[b], l2)
		var deg int
		for _, e := range two {
			if e.to != a && e.to != b {
				deg += e.n
			}
		}
		o.wedges += int64(v.n) * int64(deg)
		o.closed += int64(v.n) * intersection(closing, two, a, b, adaptive, &o)
		o.checks += int64(len(two))
	}
	o.open = o.wedges - o.closed
	return o
}

type cachedList struct {
	p []pair
	n int
}
type cache map[int][]cachedList

func build(g graph, types []int) cache {
	c := cache{}
	for _, typ := range types {
		a := make([]cachedList, len(g.g))
		for v, es := range g.g {
			p := pairs(es, typ)
			n := 0
			for _, x := range p {
				n += x.n
			}
			a[v] = cachedList{p, n}
		}
		c[typ] = a
	}
	return c
}
func count(p []pair, v int, o *out) int {
	j, ok := slices.BinarySearchFunc(p, v, func(a pair, b int) int { o.comparisons++; return a.to - b })
	if ok {
		return p[j].n
	}
	return 0
}
func cached(g graph, c cache, a, l1, l2, anti int, mode int) out {
	one := c[l1][a].p
	closing := c[anti][a].p
	var o out
	var h map[int]bool
	if mode == 2 && len(closing) > 16 {
		h = make(map[int]bool, len(closing))
		for _, p := range closing {
			h[p.to] = true
		}
	}
	for _, v := range one {
		b := v.to
		if b == a {
			continue
		}
		two := c[l2][b]
		deg := two.n - count(two.p, a, &o) - count(two.p, b, &o)
		o.wedges += int64(v.n) * int64(deg)
		var match int64
		if mode == 2 && h != nil && len(two.p) <= 2*len(closing) {
			for _, p := range two.p {
				o.lookups++
				if p.to != a && p.to != b && h[p.to] {
					match += int64(p.n)
				}
			}
		} else {
			match = intersection(closing, two.p, a, b, mode != 0, &o)
		}
		o.closed += int64(v.n) * match
	}
	o.open = o.wedges - o.closed
	return o
}
func main() {
	for _, p := range os.Args[1:] {
		g := load(p)
		fmt.Printf("source%s vertices%d edges%d\n", filepath.Base(p), len(g.ids), g.edges)
		rnd := rand.New(rand.NewPCG(5591, 265))
		high := make([]int, len(g.ids))
		for i := range high {
			high[i] = i
		}
		slices.SortFunc(high, func(a, b int) int { return len(g.g[b]) - len(g.g[a]) })
		seeds := append([]int(nil), high[:min(32, len(high))]...)
		for i := 0; i < 96; i++ {
			seeds = append(seeds, rnd.IntN(len(g.ids)))
		}
		cases := [][3]int{{-1, -1, -1}}
		types := []int{-1}
		if !strings.HasSuffix(p, ".gz") {
			cases = append(cases, [3]int{1, 2, -1}, [3]int{-1, -1, 3}, [3]int{2, 2, 2})
			types = append(types, 1, 2, 3)
		}
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		st := time.Now()
		c := build(g, types)
		buildNs := time.Since(st).Nanoseconds()
		runtime.ReadMemStats(&m1)
		fmt.Printf("cache source%s types%d alloc%d prepNs%d\n", filepath.Base(p), len(types), m1.TotalAlloc-m0.TotalAlloc, buildNs)
		for j, k := range cases {
			for mode := 0; mode < 2; mode++ {
				ss := seeds[:32]
				if mode == 1 {
					ss = seeds[32:]
				}
				var t [4]out
				var ns [4]int64
				for _, a := range ss {
					var expected out
					for m := 0; m < 4; m++ {
						st := time.Now()
						var r out
						if m == 0 {
							r = brute(g, a, k[0], k[1], k[2])
							expected = r
						} else {
							r = cached(g, c, a, k[0], k[1], k[2], m-1)
						}
						ns[m] += time.Since(st).Nanoseconds()
						if r.wedges != expected.wedges || r.closed != expected.closed || r.open != expected.open {
							panic("per-source exact anti pattern")
						}
						t[m].wedges += r.wedges
						t[m].closed += r.closed
						t[m].open += r.open
						t[m].checks += r.checks
						t[m].comparisons += r.comparisons
						t[m].lookups += r.lookups
					}
				}
				for m, o := range t {
					fmt.Printf("source%s case%d mode%d algorithm%d wedges%d closed%d open%d checks%d comparisons%d lookups%d ns%d exact=yes\n", filepath.Base(p), j, mode, m, o.wedges, o.closed, o.open, o.checks, o.comparisons, o.lookups, ns[m])
				}
			}
		}
	}
}
