package main

import (
	"bufio"
	"compress/gzip"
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

func weight5611(g graph, a int) uint64 {
	var n uint64
	for _, ab := range g.g[a] {
		b := ab.to
		if b == a {
			continue
		}
		es := g.g[b]
		cnt := len(es)
		for _, v := range []int{a, b} {
			i, _ := slices.BinarySearchFunc(es, v, func(x arc, k int) int { return x.to - k })
			for i < len(es) && es[i].to == v {
				cnt--
				i++
			}
		}
		if cnt < 0 {
			panic("weight")
		}
		n += uint64(cnt)
	}
	return n
}

type row5613 struct {
	err, half        float64
	covered, stopped int
	unique, samples  int64
}

func main() {
	for _, p := range os.Args[1:] {
		g := load(p)
		n := len(g.ids)
		w, y := make([]uint64, n), make([]uint64, n)
		var W, Y uint64
		for a := range w {
			w[a] = weight5611(g, a)
			z := brute(g, a, -1, -1, -1)
			if uint64(z.wedges) != w[a] || uint64(z.closed) > w[a] {
				panic("weight bound")
			}
			y[a] = uint64(z.closed)
			W += w[a]
			Y += y[a]
		}
		fmt.Printf("source%s vertices%d edges%d wedges%d closed%d\n", filepath.Base(p), n, g.edges, W, Y)
		ids := make([]int, n)
		for i := range ids {
			ids[i] = i
		}
		slices.SortFunc(ids, func(a, b int) int {
			if w[a] > w[b] {
				return -1
			}
			if w[a] < w[b] {
				return 1
			}
			return a - b
		})
		// Four predeclared looks, union-bound per-look alpha=.05/4; choose no
		// data-dependent alternative bound without another alpha allocation.
		checkpoints := []int{256, 1024, 4096, 16384}
		alpha := .05 / float64(len(checkpoints))
		logterm := math.Log(4 / alpha)
		for _, cert := range []int{0, 32, 256} {
			skip := make([]bool, n)
			var exact uint64
			for _, a := range ids[:min(cert, n)] {
				skip[a] = true
				exact += y[a]
			}
			var rest uint64
			var cdf []uint64
			var which []int
			for a, v := range w {
				if !skip[a] && v > 0 {
					rest += v
					cdf = append(cdf, rest)
					which = append(which, a)
				}
			}
			if rest == 0 {
				panic("empty rest")
			}
			var z row5613
			for rep := 0; rep < 128; rep++ {
				rng := rand.New(rand.NewPCG(5613, uint64(cert*1000+rep)))
				var sum, sq float64
				var mean, half float64
				seen := map[int]bool{}
				used := 0
				for _, want := range checkpoints {
					for used < want {
						ticket := rng.Uint64N(rest)
						at, _ := slices.BinarySearchFunc(cdf, ticket, func(x, k uint64) int {
							if x <= k {
								return -1
							}
							return 1
						})
						if at >= len(which) {
							panic("CDF")
						}
						v := which[at]
						u := float64(y[v]) / float64(w[v])
						if u < 0 || u > 1 {
							panic("bounded sample")
						}
						sum += u
						sq += u * u
						used++
						seen[v] = true
					}
					f := float64(used)
					variance := max(0, (sq-sum*sum/f)/(f-1))
					mean = float64(exact) + float64(rest)*sum/f
					// Maurer-Pontil Theorem 4, applied in both directions at alpha/2.
					half = float64(rest) * (math.Sqrt(2*variance*logterm/f) + 7*logterm/(3*(f-1)))
					// Only claim <=10% relative accuracy if the bound fits the lower endpoint.
					if mean > half && half <= .10*(mean-half) {
						z.stopped++
						break
					}
				}
				z.samples += int64(used)
				z.unique += int64(len(seen) + cert)
				z.err += math.Abs(mean-float64(Y)) / float64(Y)
				z.half += half / float64(Y)
				if math.Abs(mean-float64(Y)) <= half {
					z.covered++
				}
			}
			fmt.Printf("certainty%d rep128 targetRelative0.1 stopped%d coverage%d samplesAvg%.1f uniqueAvg%.1f meanRelativeError%.6f meanRelativeHalf%.6f exactOracle=yes\n", cert, z.stopped, z.covered, float64(z.samples)/128, float64(z.unique)/128, z.err/128, z.half/128)
		}
	}
}
