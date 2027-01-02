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
	"testing"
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

type degree5626 struct {
	total, distinct, maxMultiplicity int
	self                             bool
}

func degreeOf5626(a int, es []int) degree5626 {
	d := degree5626{total: len(es)}
	for i := 0; i < len(es); {
		j := i + 1
		for j < len(es) && es[j] == es[i] {
			j++
		}
		d.distinct++
		d.maxMultiplicity = max(d.maxMultiplicity, j-i)
		if es[i] == a {
			d.self = true
		}
		i = j
	}
	return d
}
func list5626(x *AdjReader, a int) ([]int, error) {
	if x.st.Form != adjNumbers || !x.st.Complete || len(x.runs) != 1 {
		return nil, fmt.Errorf("native base shape")
	}
	c := x.cursor(x.runs[0], 0)
	var p []int
	for c.seek(adjEnt{a: uint64(a)}, false); c.ok && c.a == uint64(a); c.next() {
		p = append(p, int(c.b))
	}
	slices.Sort(p)
	return p, c.err
}
func walk5626(x *AdjReader, n int, fn func(a int, p []int) error) error {
	if x.st.Form != adjNumbers || !x.st.Complete || len(x.runs) != 1 {
		return fmt.Errorf("native base shape")
	}
	c := x.cursor(x.runs[0], 0)
	a := 0
	var row []int
	for c.seek(adjEnt{}, false); c.ok; c.next() {
		if int(c.a) < a || int(c.a) >= n || c.b >= uint64(n) {
			return fmt.Errorf("native endpoint")
		}
		for a < int(c.a) {
			slices.Sort(row)
			if e := fn(a, row); e != nil {
				return e
			}
			a++
			row = row[:0]
		}
		row = append(row, int(c.b))
	}
	if c.err != nil {
		return c.err
	}
	for ; a < n; a++ {
		slices.Sort(row)
		if e := fn(a, row); e != nil {
			return e
		}
		row = row[:0]
	}
	return nil
}
func closed5626(x *AdjReader, a int) (uint64, error) {
	es, e := list5626(x, a)
	if e != nil {
		return 0, e
	}
	hit := map[int]bool{}
	for _, v := range es {
		hit[v] = true
	}
	var n uint64
	for i := 0; i < len(es); {
		b := es[i]
		j := i + 1
		for j < len(es) && es[j] == b {
			j++
		}
		if b != a {
			leaf, e := list5626(x, b)
			if e != nil {
				return 0, e
			}
			for _, c := range leaf {
				if c != a && c != b && hit[c] {
					n += uint64(j - i)
				}
			}
		}
		i = j
	}
	return n, nil
}
func TestNativeMotifEnvelope5626(t *testing.T) {
	for _, p := range []string{os.Getenv("ZS_CAIDA5626"), os.Getenv("ZS_EPINIONS5626")} {
		t.Run(filepath.Base(p), func(t *testing.T) {
			g := load(p)
			n := len(g.ids)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			dir := s.root
			oldBudget := adjCacheBytes
			adjCacheBytes = 2 << 20
			defer func() { adjCacheBytes = oldBudget }()
			schema := GraphSchema{}
			types := map[int]string{}
			for _, es := range g.g {
				for _, v := range es {
					types[v.typ] = fmt.Sprintf("rel%d", v.typ)
				}
			}
			var labels []int
			for k := range types {
				labels = append(labels, k)
			}
			slices.Sort(labels)
			for _, k := range labels {
				schema.Types = append(schema.Types, GraphType{Name: types[k]})
			}
			r, e := s.GraphCreate(&schema, "actual source motif sample")
			if e != nil {
				t.Fatal(e)
			}
			var vi, from, at int
			f := func() (*GraphItem, error) {
				if vi < n {
					v := uint64(vi)
					vi++
					return &GraphItem{Vertex: &GraphElement{ID: &v}}, nil
				}
				for from < n {
					if at == len(g.g[from]) {
						from++
						at = 0
						continue
					}
					v := g.g[from][at]
					at++
					return &GraphItem{Edge: &GraphElement{Type: types[v.typ], From: GraphID(uint64(from)), To: GraphID(uint64(v.to))}}, nil
				}
				return nil, nil
			}
			res, e := s.GraphLoad(t.Context(), r.ID, f, GraphLoadOptions{Expect: r.Gen, Memory: 128 << 20})
			if e != nil || !res.Committed || res.Vertices != uint64(n) || res.Edges != uint64(g.edges) {
				t.Fatal("native load", e)
			}
			r = res.Root
			proof, e := s.GraphCheck(r.ID, r.Gen)
			if e != nil || proof.Edges != uint64(g.edges) {
				t.Fatal("graph proof", e)
			}
			idx, e := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
			if e != nil {
				t.Fatal(e)
			}
			ip, e := s.AdjVerify(t.Context(), idx.ID, idx.Root.Gen)
			if e != nil || ip.Edges != int64(g.edges) {
				t.Fatal("index proof", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			x, e := s.AdjOpen(idx.ID, idx.Root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer x.Close()
			deg := make([]degree5626, n)
			bounds := make([]uint64, n)
			y := make([]uint64, n)
			st := time.Now()
			e = walk5626(x, n, func(a int, p []int) error {
				want := make([]int, len(g.g[a]))
				for i, v := range g.g[a] {
					want[i] = v.to
				}
				slices.Sort(want)
				if !slices.Equal(p, want) {
					return fmt.Errorf("source adjacency identity")
				}
				deg[a] = degreeOf5626(a, p)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			e = walk5626(x, n, func(a int, p []int) error {
				d := deg[a].distinct
				if deg[a].self {
					d--
				}
				var w uint64
				for _, b := range p {
					if b != a {
						if d < 1 {
							return fmt.Errorf("degree")
						}
						w += min(uint64(deg[b].total), uint64(d-1)*uint64(deg[b].maxMultiplicity))
					}
				}
				bounds[a] = w
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			buildNs := time.Since(st).Nanoseconds()
			bp, bbytes := x.Pages.Load(), x.Bytes.Load()
			var total, upper uint64
			for a := range y {
				z := brute(g, a, -1, -1, -1)
				y[a] = uint64(z.closed)
				if y[a] > bounds[a] {
					t.Fatal("bound", a, y[a], bounds[a])
				}
				total += y[a]
				upper += bounds[a]
			}
			ids := make([]int, n)
			for i := range ids {
				ids[i] = i
			}
			slices.SortFunc(ids, func(a, b int) int {
				if bounds[a] > bounds[b] {
					return -1
				}
				if bounds[a] < bounds[b] {
					return 1
				}
				return a - b
			})
			known := map[int]uint64{}
			var exact uint64
			st = time.Now()
			for _, a := range ids[:256] {
				z, e := closed5626(x, a)
				if e != nil || z != y[a] {
					t.Fatal("native certainty", a, e)
				}
				known[a] = z
				exact += z
			}
			var cdf []uint64
			var which []int
			var rest uint64
			for a, v := range bounds {
				if _, ok := known[a]; !ok && v > 0 {
					rest += v
					cdf = append(cdf, rest)
					which = append(which, a)
				}
			}
			rng := rand.New(rand.NewPCG(5626, 266))
			used := 0
			var sum, sq, est, half float64
			certified := false
			alpha := .05 / 4
			logterm := math.Log(4 / alpha)
			for _, want := range []int{256, 1024, 4096, 16384} {
				for used < want {
					ticket := rng.Uint64N(rest)
					j, _ := slices.BinarySearchFunc(cdf, ticket, func(x, k uint64) int {
						if x <= k {
							return -1
						}
						return 1
					})
					a := which[j]
					z, ok := known[a]
					if !ok {
						z, e = closed5626(x, a)
						if e != nil || z != y[a] {
							t.Fatal("native sampled source", a, e)
						}
						known[a] = z
					}
					u := float64(z) / float64(bounds[a])
					sum += u
					sq += u * u
					used++
				}
				f := float64(used)
				variance := max(0, (sq-sum*sum/f)/(f-1))
				est = float64(exact) + float64(rest)*sum/f
				half = float64(rest) * (math.Sqrt(2*variance*logterm/f) + 7*logterm/(3*(f-1)))
				if est > half && half <= .10*(est-half) {
					certified = true
					break
				}
			}
			t.Logf("actual vertices%d edges%d exactClosed%d upper%d censusNs%d censusPages%d censusBytes%d sampled%d distinct%d estimate%.3f half%.3f relativeError%.6f certified%t covered%t sampleNs%d sampleNewPages%d sampleBytes%d", n, g.edges, total, upper, buildNs, bp, bbytes, used, len(known), est, half, math.Abs(est-float64(total))/float64(total), certified, math.Abs(est-float64(total)) <= half, time.Since(st).Nanoseconds(), x.Pages.Load()-bp, x.Bytes.Load()-bbytes)
		})
	}
}
