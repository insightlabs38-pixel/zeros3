package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"time"
)

type pair struct{ a, b uint32 }
type graph struct {
	off, edges []uint32
	active     []bool
	n, m       int
}

func load(path string) graph {
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	var p []pair
	high := uint32(0)
	for sc.Scan() {
		l := sc.Bytes()
		if len(l) == 0 || l[0] == '#' {
			continue
		}
		fields := bytes.Fields(l)
		if len(fields) != 2 {
			panic("edge shape")
		}
		a, e := strconv.ParseUint(string(fields[0]), 10, 32)
		if e != nil {
			panic(e)
		}
		b, e := strconv.ParseUint(string(fields[1]), 10, 32)
		if e != nil {
			panic(e)
		}
		p = append(p, pair{uint32(a), uint32(b)})
		high = max(high, uint32(a), uint32(b))
	}
	if sc.Err() != nil {
		panic(sc.Err())
	}
	g := graph{off: make([]uint32, int(high)+2), edges: make([]uint32, len(p)), active: make([]bool, int(high)+1), m: len(p)}
	for _, x := range p {
		g.off[x.a+1]++
		g.active[x.a], g.active[x.b] = true, true
	}
	for i := 1; i < len(g.off); i++ {
		g.off[i] += g.off[i-1]
	}
	cur := slices.Clone(g.off)
	for _, x := range p {
		g.edges[cur[x.a]] = x.b
		cur[x.a]++
	}
	for v, live := range g.active {
		if live {
			g.n++
		}
		slices.Sort(g.neigh(uint32(v)))
	}
	for v, live := range g.active {
		if !live {
			continue
		}
		last := uint32(math.MaxUint32)
		for _, w := range g.neigh(uint32(v)) {
			if w == last {
				panic("duplicate incidence")
			}
			last = w
			if _, ok := slices.BinarySearch(g.neigh(w), uint32(v)); !ok {
				panic("asymmetric edge")
			}
		}
	}
	return g
}
func (g graph) neigh(v uint32) []uint32 { return g.edges[g.off[v]:g.off[v+1]] }
func largest(g graph) []uint32 {
	seen := make([]bool, len(g.active))
	var best []uint32
	for v, live := range g.active {
		if !live || seen[v] {
			continue
		}
		q := []uint32{uint32(v)}
		seen[v] = true
		for k := 0; k < len(q); k++ {
			for _, w := range g.neigh(q[k]) {
				if !seen[w] {
					seen[w] = true
					q = append(q, w)
				}
			}
		}
		if len(q) > len(best) {
			best = q
		}
	}
	slices.Sort(best)
	return best
}
func full(g graph, s uint32) ([]uint16, int, uint64) {
	d := make([]uint16, len(g.active))
	for i := range d {
		d[i] = math.MaxUint16
	}
	q := make([]uint32, 1, g.n)
	q[0] = s
	d[s] = 0
	var edges uint64
	for k := 0; k < len(q); k++ {
		v := q[k]
		nd := d[v] + 1
		if nd == math.MaxUint16 {
			panic("landmark width refusal")
		}
		ns := g.neigh(v)
		edges += uint64(len(ns))
		for _, w := range ns {
			if d[w] == math.MaxUint16 {
				d[w] = nd
				q = append(q, w)
			}
		}
	}
	return d, len(q), edges
}

type work struct {
	dist               uint32
	nodes, edges, heur uint64
	ns                 int64
	heapMax            int
}
type scratch struct {
	d, p, seen []uint32
	epoch      uint32
}

func fresh(n int) *scratch {
	return &scratch{d: make([]uint32, n), p: make([]uint32, n), seen: make([]uint32, n)}
}
func (s *scratch) reset() {
	s.epoch++
	if s.epoch == 0 {
		panic("epoch")
	}
}
func (s *scratch) get(v uint32) uint32 {
	if s.seen[v] != s.epoch {
		return math.MaxUint32
	}
	return s.d[v]
}
func (s *scratch) set(v, d, p uint32) { s.seen[v] = s.epoch; s.d[v] = d; s.p[v] = p }
func (s *scratch) check(g graph, from, to, d uint32) {
	v := to
	for j := uint32(0); j < d; j++ {
		p := s.p[v]
		if s.get(p) != s.get(v)-1 {
			panic("path length")
		}
		if _, ok := slices.BinarySearch(g.neigh(p), v); !ok {
			panic("invalid witness")
		}
		v = p
	}
	if v != from {
		panic("witness start")
	}
}
func bfs(g graph, sc *scratch, s, t uint32) work {
	start := time.Now()
	sc.reset()
	sc.set(s, 0, s)
	q := []uint32{s}
	w := work{dist: math.MaxUint32}
	for k := 0; k < len(q); k++ {
		v := q[k]
		w.nodes++
		if v == t {
			w.dist = sc.get(v)
			break
		}
		ns := g.neigh(v)
		w.edges += uint64(len(ns))
		for _, x := range ns {
			if sc.get(x) == math.MaxUint32 {
				sc.set(x, sc.get(v)+1, v)
				q = append(q, x)
			}
		}
	}
	w.ns = time.Since(start).Nanoseconds()
	if w.dist != math.MaxUint32 {
		sc.check(g, s, t, w.dist)
	}
	return w
}
func bi(g graph, a, b *scratch, s, t uint32) work {
	start := time.Now()
	a.reset()
	b.reset()
	a.set(s, 0, s)
	b.set(t, 0, t)
	if s == t {
		return work{dist: 0}
	}
	q, r := []uint32{s}, []uint32{t}
	d, e := uint32(0), uint32(0)
	w := work{dist: math.MaxUint32}
	for len(q) > 0 && len(r) > 0 {
		if w.dist != math.MaxUint32 && d+e >= w.dist {
			break
		}
		if len(q) > len(r) {
			q, r = r, q
			a, b = b, a
			d, e = e, d
		}
		n := make([]uint32, 0, len(q))
		for _, v := range q {
			w.nodes++
			ns := g.neigh(v)
			w.edges += uint64(len(ns))
			for _, x := range ns {
				if a.get(x) == math.MaxUint32 {
					a.set(x, d+1, v)
					n = append(n, x)
				}
				if bx := b.get(x); bx != math.MaxUint32 {
					w.dist = min(w.dist, a.get(x)+bx)
				}
			}
		}
		q = n
		d++
	}
	w.ns = time.Since(start).Nanoseconds()
	return w
}

type node struct{ v, g, f uint32 }
type heap []node

func less(a, b node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	if a.g != b.g {
		return a.g > b.g
	}
	return a.v < b.v
}
func (h *heap) push(x node) {
	*h = append(*h, x)
	a := *h
	i := len(a) - 1
	for i > 0 {
		p := (i - 1) / 2
		if !less(a[i], a[p]) {
			break
		}
		a[i], a[p] = a[p], a[i]
		i = p
	}
}
func (h *heap) pop() node {
	a := *h
	x := a[0]
	last := a[len(a)-1]
	a = a[:len(a)-1]
	*h = a
	if len(a) == 0 {
		return x
	}
	a[0] = last
	for i := 0; ; {
		l := i*2 + 1
		if l >= len(a) {
			break
		}
		r := l + 1
		if r < len(a) && less(a[r], a[l]) {
			l = r
		}
		if !less(a[l], a[i]) {
			break
		}
		a[i], a[l] = a[l], a[i]
		i = l
	}
	return x
}
func alt(g graph, sc *scratch, s, t uint32, land [][]uint16) work {
	start := time.Now()
	sc.reset()
	sc.set(s, 0, s)
	var w work
	w.dist = math.MaxUint32
	vals := make([]uint16, len(land))
	for i, x := range land {
		vals[i] = x[t]
	}
	heur := func(v uint32) uint32 {
		var h uint32
		for i, x := range land {
			w.heur++
			u, z := x[v], vals[i]
			if u == math.MaxUint16 || z == math.MaxUint16 {
				continue
			}
			h = max(h, uint32(max(u, z)-min(u, z)))
		}
		return h
	}
	var q heap
	q.push(node{s, 0, heur(s)})
	for len(q) > 0 {
		w.heapMax = max(w.heapMax, len(q))
		x := q.pop()
		if sc.get(x.v) != x.g {
			continue
		}
		w.nodes++
		if x.v == t {
			w.dist = x.g
			break
		}
		ns := g.neigh(x.v)
		w.edges += uint64(len(ns))
		for _, v := range ns {
			n := x.g + 1
			if n < sc.get(v) {
				sc.set(v, n, x.v)
				q.push(node{v, n, n + heur(v)})
			}
		}
	}
	w.ns = time.Since(start).Nanoseconds()
	if w.dist != math.MaxUint32 {
		sc.check(g, s, t, w.dist)
	}
	return w
}
func main() {
	for _, path := range os.Args[1:] {
		g := load(path)
		component := largest(g)
		if len(component) < 1000000 {
			panic("largest component")
		}
		fmt.Printf("GRAPH %s nodes%d incidence%d largest%d slots%d\n", path, g.n, g.m, len(component), len(g.active))
		if (g.n != 1965206 || g.m != 5533214 || len(component) != 1957027) && (g.n != 1088092 || g.m != 3083796 || len(component) != 1087562) {
			panic("source count")
		}
		var land [][]uint16
		nearest := make([]uint16, len(g.active))
		for i := range nearest {
			nearest[i] = math.MaxUint16
		}
		next := component[0]
		var prepEdges uint64
		start := time.Now()
		for k := 0; k < 8; k++ {
			d, n, e := full(g, next)
			if n != len(component) {
				panic("landmark component")
			}
			land = append(land, d)
			prepEdges += e
			var far uint16
			for _, v := range component {
				nearest[v] = min(nearest[v], d[v])
				if nearest[v] > far {
					far = nearest[v]
					next = v
				}
			}
			fmt.Printf("LAND count%d prepEdges%d bytes%d ns%d maxNearest%d\n", k+1, prepEdges, 2*len(g.active)*(k+1), time.Since(start).Nanoseconds(), far)
		}
		a, b := fresh(len(g.active)), fresh(len(g.active))
		rng := rand.New(rand.NewPCG(5538, 262))
		hash := sha256.New()
		for i := 0; i < 32; i++ {
			s := component[rng.IntN(len(component))]
			t := component[rng.IntN(len(component))]
			cohort := "global"
			if i < 16 {
				steps := 8
				if i >= 8 {
					steps = 128
					cohort = "medium"
				} else {
					cohort = "local"
				}
				t = s
				for j := 0; j < steps; j++ {
					ns := g.neigh(t)
					t = ns[rng.IntN(len(ns))]
				}
			}
			x := bfs(g, a, s, t)
			if x.dist == math.MaxUint32 {
				panic("unexpected absence")
			}
			var bb [4]byte
			binary.LittleEndian.PutUint32(bb[:], x.dist)
			hash.Write(bb[:])
			y := bi(g, a, b, s, t)
			if y.dist != x.dist {
				panic(fmt.Sprintf("bidirectional %d %d", x.dist, y.dist))
			}
			fmt.Printf("CASE %s i%d cohort%s modebfs d%d nodes%d edges%d heur%d heap%d ns%d\n", path, i, cohort, x.dist, x.nodes, x.edges, x.heur, x.heapMax, x.ns)
			fmt.Printf("CASE %s i%d cohort%s modebi d%d nodes%d edges%d heur%d heap%d ns%d\n", path, i, cohort, y.dist, y.nodes, y.edges, y.heur, y.heapMax, y.ns)
			for _, n := range []int{2, 4, 8} {
				z := alt(g, a, s, t, land[:n])
				if z.dist != x.dist {
					panic("ALT exact distance")
				}
				fmt.Printf("CASE %s i%d cohort%s modealt%d d%d nodes%d edges%d heur%d heap%d ns%d\n", path, i, cohort, n, z.dist, z.nodes, z.edges, z.heur, z.heapMax, z.ns)
			}
		}
		fmt.Printf("RESULT %s distances %x\n", path, hash.Sum(nil))
	}
}
