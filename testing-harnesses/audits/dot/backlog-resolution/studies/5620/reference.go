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
func main() {
	for _, p := range os.Args[1:] {
		g := load(p)
		n := len(g.g)
		rng := rand.New(rand.NewPCG(5620, 265))
		upper := make([]uint64, n)
		for a, es := range g.g {
			for _, b := range es {
				upper[a] += uint64(len(g.g[b.to]))
			}
		}
		high := make([]int, n)
		for i := range high {
			high[i] = i
		}
		slices.SortFunc(high, func(a, b int) int { return len(g.g[b]) - len(g.g[a]) })
		fmt.Printf("source%s vertices%d edges%d\n", filepath.Base(p), n, g.edges)
		cases := [][2]int{{-1, -1}}
		if !strings.HasSuffix(p, ".gz") {
			cases = append(cases, [2]int{1, 2}, [2]int{-1, 3})
		}
		for cap := 2; cap <= 3; cap++ {
			var seeds []int
			var skipped int
			for _, a := range high[:32] {
				if work5620(g, a, cap, upper) > 5000000 {
					skipped++
					continue
				}
				seeds = append(seeds, a)
			}
			nh := len(seeds)
			for range 128 {
				a := rng.IntN(n)
				if work5620(g, a, cap, upper) > 5000000 {
					skipped++
					continue
				}
				seeds = append(seeds, a)
			}
			for ci, k := range cases {
				for sm, ss := range [][]int{seeds[:nh], seeds[nh:]} {
					var ds [3]outcome5620
					var ns [3]int64
					for _, a := range ss {
						var want [3]uint64
						for arm, fn := range []func(graph, int, int, int, int) outcome5620{direct5620, frontier5620, anchored5620} {
							st := time.Now()
							r := fn(g, a, k[0], k[1], cap)
							ns[arm] += time.Since(st).Nanoseconds()
							if arm == 0 {
								want = r.counts
							} else if want != r.counts {
								panic("exact quantified join")
							}
							ds[arm].visits += r.visits
							ds[arm].lists += r.lists
							for i, v := range r.counts {
								ds[arm].counts[i] += v
							}
						}
					}
					for a, x := range ds {
						fmt.Printf("cap%d case%d seedMode%d accepted%d skippedAcrossModes%d arm%d counts%v visits%d lists%d ns%d exact=yes\n", cap, ci, sm, len(ss), skipped, a, x.counts, x.visits, x.lists, ns[a])
					}
				}
			}
		}
	}
}
