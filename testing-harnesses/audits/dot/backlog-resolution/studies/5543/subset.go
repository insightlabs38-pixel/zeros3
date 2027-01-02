package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

func main() {
	for _, path := range os.Args[2:] {
		g := load(path)
		comp := largest(g)
		seen := make([]bool, len(g.active))
		q := []uint32{comp[0]}
		seen[q[0]] = true
		for i := 0; i < len(q) && len(q) < 4096; i++ {
			for _, v := range g.neigh(q[i]) {
				if !seen[v] {
					seen[v] = true
					q = append(q, v)
					if len(q) == 4096 {
						break
					}
				}
			}
		}
		if len(q) != 4096 {
			panic("subset")
		}
		slices.Sort(q)
		f, e := os.Create(filepath.Join(os.Args[1], filepath.Base(path)+".subset"))
		if e != nil {
			panic(e)
		}
		w := bufio.NewWriter(f)
		for _, v := range q {
			fmt.Fprintln(w, "v", v)
		}
		edges := 0
		for _, u := range q {
			for _, v := range g.neigh(u) {
				if u < v && seen[v] {
					fmt.Fprintln(w, "e", u, v)
					edges++
				}
			}
		}
		if e = w.Flush(); e != nil {
			panic(e)
		}
		if e = f.Close(); e != nil {
			panic(e)
		}
		fmt.Println(filepath.Base(path), len(q), edges)
	}
}
