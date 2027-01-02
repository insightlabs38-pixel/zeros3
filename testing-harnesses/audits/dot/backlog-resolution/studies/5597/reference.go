package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"math/bits"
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

type out struct{ wedges, closed, open, checks, comparisons, lookups, words, bitmapUses int64 }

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

type block5597 struct {
	i     int
	words [4]uint64
}
type image5597 struct {
	blocks []block5597
	unit   bool
}
type bcache5597 struct {
	by                     map[[2]int]*image5597
	bytes, entries, builds int64
}

func (c *bcache5597) get(p []pair, typ, v int) *image5597 {
	key := [2]int{typ, v}
	if b, ok := c.by[key]; ok {
		return b
	}
	if len(p) < 32 {
		return nil
	}
	n := 0
	last := -1
	unit := true
	for _, x := range p {
		if x.n != 1 {
			unit = false
		}
		if x.to>>8 != last {
			last = x.to >> 8
			n++
		}
	}
	// 40 bytes per blocked word span; require enough local density to beat 16-byte pairs.
	if n*40 > len(p)*16 || c.bytes+int64(n*40+64) > 16<<20 {
		return nil
	}
	b := &image5597{blocks: make([]block5597, 0, n), unit: unit}
	for _, x := range p {
		g := x.to >> 8
		if len(b.blocks) == 0 || b.blocks[len(b.blocks)-1].i != g {
			b.blocks = append(b.blocks, block5597{i: g})
		}
		b.blocks[len(b.blocks)-1].words[(x.to>>6)&3] |= 1 << uint(x.to&63)
	}
	c.by[key] = b
	c.bytes += int64(n*40 + 64)
	c.entries++
	c.builds++
	return b
}
func pop5597(a, b *image5597, x, y int, o *out) int64 {
	var n int64
	for i, j := 0, 0; i < len(a.blocks) && j < len(b.blocks); {
		o.comparisons++
		u, v := a.blocks[i], b.blocks[j]
		if u.i < v.i {
			i++
			continue
		}
		if u.i > v.i {
			j++
			continue
		}
		for k := 0; k < 4; k++ {
			m := u.words[k] & v.words[k]
			for _, q := range []int{x, y} {
				if q>>8 == u.i && q>>6&3 == k {
					m &^= 1 << uint(q&63)
				}
			}
			n += int64(bits.OnesCount64(m))
			o.words++
		}
		i++
		j++
	}
	return n
}
func blocked5597(g graph, c cache, bc *bcache5597, a, l1, l2, anti int) out {
	one, closing := c[l1][a].p, c[anti][a].p
	var o out
	left := bc.get(closing, anti, a)
	for _, v := range one {
		b := v.to
		if b == a {
			continue
		}
		two := c[l2][b]
		deg := two.n - count(two.p, a, &o) - count(two.p, b, &o)
		o.wedges += int64(v.n) * int64(deg)
		var match int64
		if left != nil {
			right := bc.get(two.p, l2, b)
			if right != nil && right.unit {
				match = pop5597(left, right, a, b, &o)
				o.bitmapUses++
			} else {
				match = intersection(closing, two.p, a, b, true, &o)
			}
		} else {
			match = intersection(closing, two.p, a, b, true, &o)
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
				var t [5]out
				var ns [5]int64
				bc := &bcache5597{by: map[[2]int]*image5597{}}
				for _, a := range ss {
					var expected out
					for m := 0; m < 5; m++ {
						st := time.Now()
						var r out
						if m == 0 {
							r = brute(g, a, k[0], k[1], k[2])
							expected = r
						} else if m == 4 {
							r = blocked5597(g, c, bc, a, k[0], k[1], k[2])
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
						t[m].words += r.words
						t[m].bitmapUses += r.bitmapUses
					}
				}
				fmt.Printf("bitmap source%s case%d mode%d entries%d bytes%d builds%d\n", filepath.Base(p), j, mode, bc.entries, bc.bytes, bc.builds)
				for m, o := range t {
					fmt.Printf("source%s case%d mode%d algorithm%d wedges%d closed%d open%d checks%d comparisons%d lookups%d words%d bitmapUses%d ns%d exact=yes\n", filepath.Base(p), j, mode, m, o.wedges, o.closed, o.open, o.checks, o.comparisons, o.lookups, o.words, o.bitmapUses, ns[m])
				}
			}
		}
	}
}
