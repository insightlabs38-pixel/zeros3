package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"container/heap"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"

	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const one = uint64(1) << 63

type triple struct {
	a, b uint32
	typ  int8
}
type graph struct {
	name    string
	sha     [32]byte
	ids     []uint32
	edges   []triple
	off, to []uint32
}

func cmpT(a, b triple) int {
	if a.a != b.a {
		if a.a < b.a {
			return -1
		}
		return 1
	}
	if a.b != b.b {
		if a.b < b.b {
			return -1
		}
		return 1
	}
	return int(a.typ) - int(b.typ)
}
func parse(name string, raw []byte) graph {
	g := graph{name: name, sha: sha256.Sum256(raw)}
	ids := map[uint32]bool{}
	s := bufio.NewScanner(bytes.NewReader(raw))
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 3 {
			panic("source triple")
		}
		a, e := strconv.ParseUint(f[0], 10, 32)
		b, e2 := strconv.ParseUint(f[1], 10, 32)
		t, e3 := strconv.ParseInt(f[2], 10, 8)
		if e != nil || e2 != nil || e3 != nil || t < -1 || t > 2 {
			panic("source")
		}
		g.edges = append(g.edges, triple{uint32(a), uint32(b), int8(t)})
		ids[uint32(a)], ids[uint32(b)] = true, true
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	for i := range ids {
		g.ids = append(g.ids, i)
	}
	slices.Sort(g.ids)
	slices.SortFunc(g.edges, cmpT)
	at := map[uint32]uint32{}
	for i, v := range g.ids {
		at[v] = uint32(i)
	}
	g.off = make([]uint32, len(g.ids)+1)
	for _, e := range g.edges {
		g.off[at[e.a]+1]++
	}
	for i := 1; i < len(g.off); i++ {
		g.off[i] += g.off[i-1]
	}
	g.to = make([]uint32, len(g.edges))
	for i, e := range g.edges {
		g.to[i] = at[e.b]
	}
	return g
}
func load(p string) []graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	r := tar.NewReader(z)
	var gs []graph
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		n := filepath.Base(h.Name)
		if !strings.HasPrefix(n, "as-caida") || !strings.HasSuffix(n, ".txt") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil {
			panic(e)
		}
		gs = append(gs, parse(n, b))
	}
	slices.SortFunc(gs, func(a, b graph) int { return strings.Compare(a.name, b.name) })
	if len(gs) != 122 {
		panic(fmt.Sprint("actual windows ", len(gs)))
	}
	return gs
}

const inf = int64(math.MaxInt64)

type span struct {
	a, b   int
	typ    int8
	lo, hi int64
}
type group struct {
	b     int
	typ   int8
	spans []span
}
type temporal struct {
	ids   []uint32
	at    map[uint32]int
	times []int64
	gs    []graph
	flat  [][]span
	group [][]group
	spans int
}

func makeTemporal(gs []graph) temporal {
	ids := map[uint32]bool{}
	for _, g := range gs {
		for _, v := range g.ids {
			ids[v] = true
		}
	}
	var all []uint32
	for v := range ids {
		all = append(all, v)
	}
	slices.Sort(all)
	at := map[uint32]int{}
	for i, v := range all {
		at[v] = i
	}
	t := temporal{ids: all, at: at, gs: gs, flat: make([][]span, len(all)), group: make([][]group, len(all))}
	for _, g := range gs {
		v, e := time.Parse("20060102", strings.TrimSuffix(strings.TrimPrefix(g.name, "as-caida"), ".txt"))
		if e != nil {
			panic(e)
		}
		t.times = append(t.times, v.Unix())
	}
	active := map[triple]int64{}
	var prev []triple
	closeSpan := func(k triple, lo, hi int64) {
		if lo >= hi {
			panic("interval")
		}
		a, b := at[k.a], at[k.b]
		t.flat[a] = append(t.flat[a], span{a, b, k.typ, lo, hi})
		t.spans++
	}
	for i := 0; i < len(gs)-1; i++ {
		rows := slices.Compact(slices.Clone(gs[i].edges))
		ts := t.times[i]
		for a, b := 0, 0; a < len(prev) || b < len(rows); {
			if b >= len(rows) || (a < len(prev) && cmpT(prev[a], rows[b]) < 0) {
				k := prev[a]
				lo, ok := active[k]
				if !ok {
					panic("missing active edge")
				}
				closeSpan(k, lo, ts)
				delete(active, k)
				a++
			} else if a >= len(prev) || cmpT(prev[a], rows[b]) > 0 {
				k := rows[b]
				if _, ok := active[k]; ok {
					panic("duplicate active")
				}
				active[k] = ts
				b++
			} else {
				a++
				b++
			}
		}
		prev = rows
	}
	for k, lo := range active {
		closeSpan(k, lo, t.times[len(t.times)-1])
	}
	for a, ss := range t.flat {
		slices.SortFunc(ss, func(x, y span) int {
			if x.b != y.b {
				return x.b - y.b
			}
			if x.typ != y.typ {
				return int(x.typ) - int(y.typ)
			}
			if x.lo < y.lo {
				return -1
			}
			if x.lo > y.lo {
				return 1
			}
			return 0
		})
		for _, s := range ss {
			n := len(t.group[a])
			if n == 0 || t.group[a][n-1].b != s.b || t.group[a][n-1].typ != s.typ {
				t.group[a] = append(t.group[a], group{b: s.b, typ: s.typ})
				n++
			}
			g := &t.group[a][n-1]
			if len(g.spans) > 0 && g.spans[len(g.spans)-1].hi >= s.lo {
				panic("not maximal disjoint interval")
			}
			g.spans = append(g.spans, s)
		}
	}
	return t
}

type item struct {
	v int
	x int64
}
type pq []item

func (p pq) Len() int { return len(p) }
func (p pq) Less(i, j int) bool {
	if p[i].x != p[j].x {
		return p[i].x < p[j].x
	}
	return p[i].v < p[j].v
}
func (p pq) Swap(i, j int) { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)   { *p = append(*p, x.(item)) }
func (p *pq) Pop() any     { a := *p; x := a[len(a)-1]; *p = a[:len(a)-1]; return x }

type answer struct {
	d                    []int64
	via                  []span
	seen                 []bool
	depart               []int64
	visits, groups, heap int
}

func initA(n, s int, start int64) answer {
	a := answer{d: make([]int64, n), via: make([]span, n), seen: make([]bool, n), depart: make([]int64, n)}
	for i := range a.d {
		a.d[i] = inf
	}
	a.d[s] = start
	return a
}
func query(t temporal, s int, start, end, duration int64, grouped bool) answer {
	a := initA(len(t.ids), s, start)
	q := pq{{s, start}}
	heap.Init(&q)
	for q.Len() > 0 {
		a.heap = max(a.heap, q.Len())
		u := heap.Pop(&q).(item)
		if u.x != a.d[u.v] {
			continue
		}
		take := func(p span) bool {
			a.visits++
			dep := max(u.x, p.lo)
			if dep >= p.hi || dep >= end || dep+duration > p.hi || dep+duration >= end {
				return false
			}
			v := dep + duration
			if v < a.d[p.b] {
				a.d[p.b] = v
				a.via[p.b] = p
				a.depart[p.b] = dep
				a.seen[p.b] = true
				heap.Push(&q, item{p.b, v})
			}
			return true
		}
		if !grouped {
			for _, p := range t.flat[u.v] {
				take(p)
			}
		} else {
			for _, g := range t.group[u.v] {
				a.groups++
				i, _ := slices.BinarySearchFunc(g.spans, u.x, func(p span, d int64) int {
					if p.hi <= d {
						return -1
					}
					return 1
				})
				for _, p := range g.spans[i:] {
					if p.lo >= end {
						break
					}
					if take(p) {
						break
					}
				}
			}
		}
	}
	return a
}
func oracle(t temporal, s int, start, end, duration int64) ([]int64, int) {
	d := make([]int64, len(t.ids))
	for i := range d {
		d[i] = inf
	}
	d[s] = start
	vis := 0
	for i := 0; i < len(t.gs)-1; i++ {
		lo, hi := max(start, t.times[i]), min(end, t.times[i+1])
		if lo >= hi {
			continue
		}
		g := t.gs[i]
		mapLocal := make([]int, len(g.ids))
		for j, id := range g.ids {
			mapLocal[j] = t.at[id]
		}
		local := make([]int64, len(g.ids))
		for j := range local {
			local[j] = inf
		}
		var q []int
		for j, v := range mapLocal {
			if d[v] <= lo {
				local[j] = lo
				q = append(q, j)
			}
		}
		for j := 0; j < len(q); j++ {
			v := q[j]
			if local[v] >= hi {
				continue
			}
			arr := local[v] + duration
			if arr > hi || arr >= end {
				continue
			}
			for _, u := range g.to[g.off[v]:g.off[v+1]] {
				vis++
				if local[u] == inf {
					local[u] = arr
					q = append(q, int(u))
					if arr < d[mapLocal[u]] {
						d[mapLocal[u]] = arr
					}
				}
			}
		}
	}
	return d, vis
}
func verify(a answer, s int, start, end, duration int64) (int, int) {
	n, h := 0, 0
	for v, x := range a.d {
		if x == inf {
			continue
		}
		n++
		if v == s {
			if x != start {
				panic("source")
			}
			continue
		}
		seen := map[int]bool{}
		j := v
		for j != s {
			if seen[j] || !a.seen[j] {
				panic("witness cycle")
			}
			seen[j] = true
			p := a.via[j]
			d := a.depart[j]
			if p.b != j || d < start || d < a.d[p.a] || d < p.lo || d >= p.hi || d+duration != a.d[j] || d+duration > p.hi || d+duration >= end {
				panic("interval witness")
			}
			j = p.a
			h++
		}
	}
	return n, h
}

type block struct {
	lo, hi   int64
	from, to int
}
type byTime struct {
	spans  [][]span
	blocks [][]block
	width  int
	n      int
}

func build(t temporal, w int) byTime {
	out := byTime{spans: make([][]span, len(t.ids)), blocks: make([][]block, len(t.ids)), width: w}
	for v, a := range t.flat {
		b := slices.Clone(a)
		slices.SortFunc(b, func(a, b span) int {
			if a.lo < b.lo {
				return -1
			}
			if a.lo > b.lo {
				return 1
			}
			if a.hi < b.hi {
				return -1
			}
			if a.hi > b.hi {
				return 1
			}
			if a.b != b.b {
				return a.b - b.b
			}
			return int(a.typ) - int(b.typ)
		})
		out.spans[v] = b
		for i := 0; i < len(b); i += w {
			j := min(len(b), i+w)
			p := block{b[i].lo, b[i].hi, i, j}
			for _, s := range b[i:j] {
				p.hi = max(p.hi, s.hi)
			}
			out.blocks[v] = append(out.blocks[v], p)
			out.n++
		}
	}
	return out
}
func queryBlocks(t temporal, x byTime, s int, start, end, duration int64) answer {
	a := initA(len(t.ids), s, start)
	q := pq{{s, start}}
	heap.Init(&q)
	for q.Len() > 0 {
		a.heap = max(a.heap, q.Len())
		u := heap.Pop(&q).(item)
		if u.x != a.d[u.v] {
			continue
		}
		for _, b := range x.blocks[u.v] {
			a.groups++
			if b.lo >= end {
				break
			}
			if b.hi <= u.x {
				continue
			}
			for _, p := range x.spans[u.v][b.from:b.to] {
				if p.lo >= end {
					break
				}
				a.visits++
				dep := max(u.x, p.lo)
				if dep >= p.hi || dep+duration > p.hi || dep+duration >= end {
					continue
				}
				v := dep + duration
				if v < a.d[p.b] {
					a.d[p.b] = v
					a.via[p.b] = p
					a.depart[p.b] = dep
					a.seen[p.b] = true
					heap.Push(&q, item{p.b, v})
				}
			}
		}
	}
	return a
}
func main() {
	gs := load(os.Args[1])
	t := makeTemporal(gs)
	var idx []byTime
	for _, w := range []int{8, 32, 128} {
		st := time.Now()
		x := build(t, w)
		idx = append(idx, x)
		fmt.Printf("index width%d blocks%d spans%d blockMetadataB%d prepNs%d\n", w, x.n, t.spans, x.n*32, time.Since(st).Nanoseconds())
	}
	rng := rand.New(rand.NewPCG(5585, 266))
	for k := 0; k < 36; k++ {
		i := rng.IntN(len(gs) - 1)
		window := []int{1, 4, 16}[k%3]
		end := t.times[min(len(gs)-1, i+window)]
		start := t.times[i]
		if k%4 == 1 {
			start = min(end-1, t.times[i+1]-1)
		} else if k%4 == 2 {
			start = min(end-1, start+(t.times[i+1]-start)/2)
		}
		g := gs[i]
		s := t.at[g.ids[rng.IntN(len(g.ids))]]
		for _, dur := range []int64{0, 1} {
			want, _ := oracle(t, s, start, end, dur)
			st := time.Now()
			a := query(t, s, start, end, dur, false)
			an := time.Since(st).Nanoseconds()
			if !slices.Equal(a.d, want) {
				panic("base")
			}
			n, h := verify(a, s, start, end, dur)
			for _, x := range idx {
				st = time.Now()
				b := queryBlocks(t, x, s, start, end, dur)
				bn := time.Since(st).Nanoseconds()
				if !slices.Equal(b.d, want) {
					panic("block oracle")
				}
				n2, h2 := verify(b, s, start, end, dur)
				if n2 != n {
					panic("coverage")
				}
				fmt.Printf("q%d duration%d windowClass%d width%d reachable%d rawIntervals%d blockIntervals%d blockChecks%d rawHops%d blockHops%d rawNs%d blockNs%d exact=yes\n", k, dur, k%3, x.width, n, a.visits, b.visits, b.groups, h, h2, an, bn)
			}
		}
	}
}
