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

type agg struct {
	count, sum, min, max, visits int64
	have                         bool
}
type term struct{ to, n int }
type leaf struct {
	count, sum int64
	min, max   [2]term
	nmin, nmax int
}

func add(a *agg, n, v int64) {
	if n == 0 {
		return
	}
	a.count += n
	a.sum += n * v
	if !a.have || v < a.min {
		a.min = v
	}
	if !a.have || v > a.max {
		a.max = v
	}
	a.have = true
}
func semantic(a, b agg) bool {
	return a.count == b.count && a.sum == b.sum && a.min == b.min && a.max == b.max && a.have == b.have
}
func pairs5610(a []arc, typ int) []term {
	var p []term
	for _, v := range a {
		if typ >= 0 && v.typ != typ {
			continue
		}
		if len(p) > 0 && p[len(p)-1].to == v.to {
			p[len(p)-1].n++
		} else {
			p = append(p, term{v.to, 1})
		}
	}
	return p
}
func build5610(g graph, b, typ int) leaf {
	var l leaf
	previous := -1
	insert := func(p term, arr *[2]term, n *int, reverse bool) {
		less := func(a, b term) bool {
			va, vb := len(g.g[a.to]), len(g.g[b.to])
			if va != vb {
				if reverse {
					return va > vb
				}
				return va < vb
			}
			return a.to < b.to
		}
		if *n == 0 {
			arr[0] = p
			*n = 1
			return
		}
		if less(p, arr[0]) {
			arr[1] = arr[0]
			arr[0] = p
			*n = 2
			return
		}
		if *n == 1 || less(p, arr[1]) {
			arr[1] = p
			*n = 2
		}
	}
	for _, p := range g.g[b] {
		if p.to == b || typ >= 0 && p.typ != typ {
			continue
		}
		l.count++
		l.sum += int64(len(g.g[p.to]))
		if p.to == previous {
			continue
		}
		previous = p.to
		insert(term{p.to, 1}, &l.min, &l.nmin, false)
		insert(term{p.to, 1}, &l.max, &l.nmax, true)
	}
	return l
}

type qctx struct {
	cached           map[[2]int]leaf
	built, buildRows int64
}

func lookup5610(g graph, b, a, typ int) int {
	// Native sorted adjacency here; count exact parallel occurrences of excluded source.
	es := g.g[b]
	i, _ := slices.BinarySearchFunc(es, a, func(x arc, k int) int { return x.to - k })
	n := 0
	for i < len(es) && es[i].to == a {
		if typ < 0 || es[i].typ == typ {
			n++
		}
		i++
	}
	return n
}
func direct5610(g graph, a, l1, l2 int) agg {
	var out agg
	for _, ab := range g.g[a] {
		b := ab.to
		if b == a || l1 >= 0 && ab.typ != l1 {
			continue
		}
		for _, bc := range g.g[b] {
			out.visits++
			if bc.to == a || bc.to == b || l2 >= 0 && bc.typ != l2 {
				continue
			}
			add(&out, 1, int64(len(g.g[bc.to])))
		}
	}
	return out
}
func factor5610(g graph, c *qctx, a, l1, l2 int) agg {
	var out agg
	for i := 0; i < len(g.g[a]); {
		b := g.g[a][i].to
		n1 := 0
		for i < len(g.g[a]) && g.g[a][i].to == b {
			if l1 < 0 || g.g[a][i].typ == l1 {
				n1++
			}
			i++
		}
		if n1 == 0 {
			continue
		}
		if b == a {
			continue
		}
		k := [2]int{b, l2}
		l, ok := c.cached[k]
		if !ok {
			l = build5610(g, b, l2)
			c.cached[k] = l
			c.built++
			c.buildRows += int64(len(g.g[b]))
		}
		n := lookup5610(g, b, a, l2)
		cnt := l.count - int64(n)
		sum := l.sum - int64(n)*int64(len(g.g[a]))
		if cnt == 0 {
			continue
		}
		if cnt < 0 || sum < 0 {
			panic("factor count")
		}
		lo, hi := -1, -1
		for _, v := range l.min[:l.nmin] {
			if v.to != a {
				lo = len(g.g[v.to])
				break
			}
		}
		for _, v := range l.max[:l.nmax] {
			if v.to != a {
				hi = len(g.g[v.to])
				break
			}
		}
		if lo < 0 || hi < 0 {
			panic("factor extreme")
		}
		out.visits++
		out.count += int64(n1) * cnt
		out.sum += int64(n1) * sum
		if !out.have || int64(lo) < out.min {
			out.min = int64(lo)
		}
		if !out.have || int64(hi) > out.max {
			out.max = int64(hi)
		}
		out.have = true
	}
	return out
}
func main() {
	for _, p := range os.Args[1:] {
		g := load(p)
		fmt.Printf("source%s vertices%d edges%d\n", filepath.Base(p), len(g.ids), g.edges)
		rng := rand.New(rand.NewPCG(5610, 265))
		high := make([]int, len(g.ids))
		for i := range high {
			high[i] = i
		}
		slices.SortFunc(high, func(a, b int) int { return len(g.g[b]) - len(g.g[a]) })
		seeds := append([]int(nil), high[:min(32, len(high))]...)
		for range 1024 {
			seeds = append(seeds, rng.IntN(len(g.ids)))
		}
		cases := [][2]int{{-1, -1}}
		if !strings.HasSuffix(p, ".gz") {
			cases = append(cases, [2]int{1, 2}, [2]int{2, 2}, [2]int{-1, 3})
		}
		for ci, k := range cases {
			for si, ss := range [][]int{seeds[:32], seeds[32:128], seeds[128:]} {
				c := &qctx{cached: map[[2]int]leaf{}}
				var d, f, dc, fc int64
				var total, sum int64
				var stored []agg
				for _, a := range ss {
					st := time.Now()
					x := direct5610(g, a, k[0], k[1])
					d += time.Since(st).Nanoseconds()
					st = time.Now()
					y := factor5610(g, c, a, k[0], k[1])
					f += time.Since(st).Nanoseconds()
					if !semantic(x, y) {
						panic(fmt.Sprint("factor parity ", x, y))
					}
					dc += x.visits
					fc += y.visits
					stored = append(stored, x)
					total += x.count
					sum += x.sum
				}
				var warmNs int64
				built := c.built
				for i, a := range ss {
					st := time.Now()
					y := factor5610(g, c, a, k[0], k[1])
					warmNs += time.Since(st).Nanoseconds()
					if !semantic(stored[i], y) {
						panic("warm exact")
					}
				}
				if built != c.built {
					panic("warm rebuilt")
				}
				fmt.Printf("case%d seeds%d sourceMode%d count%d sum%d bruteVisits%d factorVisits%d prepRows%d groups%d bruteNs%d factorNs%d warmNs%d exact=yes\n", ci, len(ss), si, total, sum, dc, fc, c.buildRows, c.built, d, f, warmNs)
			}
		}
	}
}
