package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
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
		if !strings.HasSuffix(p, ".gz") {
			cases = append(cases, [3]int{1, 2, -1}, [3]int{-1, -1, 3}, [3]int{2, 2, 2})
		}
		for j, k := range cases {
			for mode := 0; mode < 2; mode++ {
				ss := seeds[:32]
				if mode == 1 {
					ss = seeds[32:]
				}
				var t [3]out
				var ns [3]int64
				for _, a := range ss {
					for m := 0; m < 3; m++ {
						st := time.Now()
						var r out
						if m == 0 {
							r = brute(g, a, k[0], k[1], k[2])
						} else {
							r = fact(g, a, k[0], k[1], k[2], m == 2)
						}
						ns[m] += time.Since(st).Nanoseconds()
						if m > 0 && r.wedges != brute(g, a, k[0], k[1], k[2]).wedges {
							panic("wedge identity")
						}
						// Accumulate all independent results; compare all semantic counters below.
						t[m].wedges += r.wedges
						t[m].closed += r.closed
						t[m].open += r.open
						t[m].checks += r.checks
						t[m].comparisons += r.comparisons
						t[m].lookups += r.lookups
					}
				}
				for m := 1; m < 3; m++ {
					if t[m].wedges != t[0].wedges || t[m].open != t[0].open || t[m].closed != t[0].closed {
						panic("anti-pattern exact")
					}
				}
				for m, o := range t {
					fmt.Printf("source%s case%d mode%d algorithm%d wedges%d closed%d open%d checks%d comparisons%d lookups%d ns%d exact=yes\n", filepath.Base(p), j, mode, m, o.wedges, o.closed, o.open, o.checks, o.comparisons, o.lookups, ns[m])
				}
			}
		}
	}
}
