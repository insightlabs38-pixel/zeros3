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

type stats struct {
	err, half, maxErr float64
	cover             int
	calls             int64
}

func main() {
	for _, p := range os.Args[1:] {
		g := load(p)
		n := len(g.ids)
		w, y := make([]uint64, n), make([]uint64, n)
		var allW, allY, maxW uint64
		st := time.Now()
		for a := range w {
			w[a] = weight5611(g, a)
			z := brute(g, a, -1, -1, -1)
			if uint64(z.wedges) != w[a] || z.closed < 0 || uint64(z.closed) > w[a] {
				panic("exact bound")
			}
			y[a] = uint64(z.closed)
			allW += w[a]
			allY += y[a]
			maxW = max(maxW, w[a])
		}
		if allY == 0 || allW == 0 {
			panic("empty population")
		}
		fmt.Printf("source%s vertices%d edges%d wedges%d closed%d maxBound%d exactNs%d\n", filepath.Base(p), n, g.edges, allW, allY, maxW, time.Since(st).Nanoseconds())
		perm := make([]int, n)
		for i := range perm {
			perm[i] = i
		}
		slices.SortFunc(perm, func(a, b int) int {
			if w[a] > w[b] {
				return -1
			}
			if w[a] < w[b] {
				return 1
			}
			return a - b
		})
		for _, cert := range []int{0, 32} {
			skip := make([]bool, n)
			var certain uint64
			for _, a := range perm[:min(cert, n)] {
				skip[a] = true
				certain += y[a]
			}
			var idx []int
			var cdf []uint64
			var sumW uint64
			var mx uint64
			for a, z := range w {
				if skip[a] {
					continue
				}
				idx = append(idx, a)
				sumW += z
				cdf = append(cdf, sumW)
				mx = max(mx, z)
			}
			for _, samples := range []int{256, 1024, 4096} {
				for mode := 0; mode < 2; mode++ {
					var z stats
					rng := rand.New(rand.NewPCG(5611, uint64(cert*100000+samples*10+mode)))
					for rep := 0; rep < 128; rep++ {
						var accum float64
						seen := map[int]bool{}
						scale := float64(mx) * float64(len(idx))
						if mode == 1 {
							scale = float64(sumW)
						}
						for range samples {
							a := 0
							if mode == 0 {
								a = idx[rng.IntN(len(idx))]
								accum += float64(y[a]) / float64(mx)
							} else {
								ticket := rng.Uint64N(sumW)
								at, _ := slices.BinarySearchFunc(cdf, ticket, func(x, k uint64) int {
									if x <= k {
										return -1
									}
									return 1
								})
								if at >= len(idx) {
									panic("cdf")
								}
								a = idx[at]
								if w[a] == 0 {
									panic("zero PPS")
								}
								accum += float64(y[a]) / float64(w[a])
							}
							seen[a] = true
						}
						est := float64(certain) + scale*accum/float64(samples)
						half := scale * math.Sqrt(math.Log(40)/(2*float64(samples)))
						e := math.Abs(est-float64(allY)) / float64(allY)
						z.err += e
						z.maxErr = max(z.maxErr, e)
						z.half += half / float64(allY)
						if math.Abs(est-float64(allY)) <= half {
							z.cover++
						}
						z.calls += int64(len(seen) + cert)
					}
					fmt.Printf("cert%d mode%d samples%d repeats128 meanRelativeErr%.6f maxRelativeErr%.6f relativeHalfBound%.6f cover%d uniqueCallsAvg%.2f exactOracle=yes\n", cert, mode, samples, z.err/128, z.maxErr, z.half/128, z.cover, float64(z.calls)/128)
				}
			}
		}
	}
}
