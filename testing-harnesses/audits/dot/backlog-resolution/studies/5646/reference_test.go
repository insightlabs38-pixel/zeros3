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

type degree5639 struct {
	total, distinct, maxMultiplicity int
	self                             bool
}

func degreeOf5639(a int, es []int) degree5639 {
	d := degree5639{total: len(es)}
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
func list5639(x *AdjReader, a int) ([]int, error) {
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
func walk5639(x *AdjReader, n int, fn func(a int, p []int) error) error {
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
func closed5639(x *AdjReader, a int) (uint64, error) {
	es, e := list5639(x, a)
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
			leaf, e := list5639(x, b)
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
func TestNativeMotifEnvelope5646(t *testing.T) {
	for _, p := range []string{os.Getenv("ZS_CAIDA5639"), os.Getenv("ZS_EPINIONS5639")} {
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

			deg := make([]degree5639, n)
			bounds := make([]uint64, n)
			y := make([]uint64, n)
			st := time.Now()
			e = walk5639(x, n, func(a int, p []int) error {
				want := make([]int, len(g.g[a]))
				for i, v := range g.g[a] {
					want[i] = v.to
				}
				slices.Sort(want)
				if !slices.Equal(p, want) {
					return fmt.Errorf("source adjacency identity")
				}
				deg[a] = degreeOf5639(a, p)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			e = walk5639(x, n, func(a int, p []int) error {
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
			chosen := map[int]bool{}
			for _, a := range ids[:256] {
				chosen[a] = true
			}
			var cdf []uint64
			var which []int
			var rest uint64
			for a, v := range bounds {
				if !chosen[a] && v > 0 {
					rest += v
					cdf = append(cdf, rest)
					which = append(which, a)
				}
			}
			rng := rand.New(rand.NewPCG(5632, 266))
			draws := 1024
			if n < 30000 {
				draws = 256
			}
			for range draws {
				ticket := rng.Uint64N(rest)
				j, _ := slices.BinarySearchFunc(cdf, ticket, func(x, k uint64) int {
					if x <= k {
						return -1
					}
					return 1
				})
				chosen[which[j]] = true
			}
			var selected []int
			for a := range chosen {
				selected = append(selected, a)
			}
			slices.Sort(selected)
			x.Close()
			for arm, budget := range []int64{0, 64 << 10, 128 << 10, 256 << 10} {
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
				var bm, am runtime.MemStats
				runtime.ReadMemStats(&bm)
				start := time.Now()
				var got []uint64
				var estimate int64
				var groups, fallback int
				if arm == 0 {
					got = make([]uint64, len(selected))
					for i, a := range selected {
						got[i], e = closed5639(x, a)
						if e != nil {
							t.Fatal(e)
						}
					}
				} else {
					got, estimate, groups, fallback, e = budgeted5639(x, selected, deg, budget)
					if e != nil {
						t.Fatal(e)
					}
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&am)
				if arm == 1 && (fallback == 0 || groups == 0) {
					t.Fatal("forced oversized and grouped controls", fallback, groups)
				}
				for i, a := range selected {
					if got[i] != y[a] {
						t.Fatal("native selected exact", arm, i, got[i], y[a])
					}
				}
				t.Logf("actual vertices%d edges%d exactClosed%d upper%d censusNs%d censusPages%d censusBytes%d draws%d distinct%d arm%d pages%d bytes%d ns%d groupEstimate%d groups%d fallback%d budget%d totalAlloc%d exact", n, g.edges, total, upper, buildNs, bp, bbytes, draws, len(selected), arm, x.Pages.Load(), x.Bytes.Load(), elapsed, estimate, groups, fallback, budget, am.TotalAlloc-bm.TotalAlloc)
				x.Close()
			}

		})
	}
}

type source5639 struct{ i, mult int }

func grouped5639(x *AdjReader, selected []int) ([]uint64, int64, error) {
	closures := make([][]int, len(selected))
	by := map[int][]source5639{}
	var estimate int64
	for i, a := range selected {
		p, e := list5639(x, a)
		if e != nil {
			return nil, 0, e
		}
		closures[i] = p
		estimate += int64(8*cap(p) + 24)
		for j := 0; j < len(p); {
			b := p[j]
			k := j + 1
			for k < len(p) && p[k] == b {
				k++
			}
			if b != a {
				by[b] = append(by[b], source5639{i, k - j})
			}
			j = k
		}
	}
	bs := make([]int, 0, len(by))
	for b, r := range by {
		bs = append(bs, b)
		estimate += int64(16*cap(r) + 64)
	}
	slices.Sort(bs)
	count := make([]uint64, len(selected))
	for _, b := range bs {
		leaf, e := list5639(x, b)
		if e != nil {
			return nil, 0, e
		}
		for _, r := range by[b] {
			a := selected[r.i]
			close := closures[r.i]
			var n uint64
			for i, j := 0, 0; i < len(close) && j < len(leaf); {
				c := close[i]
				if c < leaf[j] {
					i++
					continue
				}
				if c > leaf[j] {
					j++
					continue
				}
				k := j + 1
				for k < len(leaf) && leaf[k] == c {
					k++
				}
				if c != a && c != b {
					n += uint64(k - j)
				}
				j = k
				for i < len(close) && close[i] == c {
					i++
				}
			}
			count[r.i] += uint64(r.mult) * n
		}
	}
	return count, estimate + int64(8*len(bs)+8*len(count)), nil
}

func budgeted5639(x *AdjReader, selected []int, deg []degree5639, budget int64) ([]uint64, int64, int, int, error) {
	var out []uint64
	var peak int64
	groups, fallback := 0, 0
	for i := 0; i < len(selected); {
		// Conservative estimated charge, leaving room for list growth and inverse-map
		// entries. This is a logical budget, not a Go heap/RSS assertion.
		cost := func(a int) int64 { return 128 + int64(deg[a].total)*192 }
		if cost(selected[i]) > budget {
			n, e := closed5639(x, selected[i])
			if e != nil {
				return nil, 0, 0, 0, e
			}
			out = append(out, n)
			i++
			fallback++
			continue
		}
		j := i
		var charge int64
		for j < len(selected) && charge+cost(selected[j]) <= budget {
			charge += cost(selected[j])
			j++
		}
		v, est, e := grouped5639(x, selected[i:j])
		if e != nil {
			return nil, 0, 0, 0, e
		}
		if est > budget || est > charge {
			return nil, 0, 0, 0, fmt.Errorf("group estimate exceeds admission")
		}
		peak = max(peak, est)
		groups++
		out = append(out, v...)
		i = j
	}
	return out, peak, groups, fallback, nil
}
