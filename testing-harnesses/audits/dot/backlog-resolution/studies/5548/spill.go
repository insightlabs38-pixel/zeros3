package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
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

type rec5546 struct{ v, p uint32 }
type level5546 struct {
	off int64
	n   int
}
type cost5546 struct {
	dist, levels, maxFront, maxBuffer, maxRuns, maxFan           int
	edges, spoolRead, spoolWrite, tempRead, tempWrite, allocPeak uint64
	ns                                                           int64
}

func lessRec(a, b rec5546) int {
	if a.v != b.v {
		if a.v < b.v {
			return -1
		}
		return 1
	}
	if a.p < b.p {
		return -1
	}
	if a.p > b.p {
		return 1
	}
	return 0
}
func sortedUnique(a []rec5546) []rec5546 {
	slices.SortFunc(a, lessRec)
	n := 0
	for _, r := range a {
		if n == 0 || a[n-1].v != r.v {
			a[n] = r
			n++
		}
	}
	return a[:n]
}
func putRec(w io.Writer, r rec5546) error {
	var b [8]byte
	binary.LittleEndian.PutUint32(b[:], r.v)
	binary.LittleEndian.PutUint32(b[4:], r.p)
	_, e := w.Write(b[:])
	return e
}

type cursor5546 struct {
	r      *bufio.Reader
	left   int
	cur    rec5546
	ok     bool
	charge *uint64
}

func cursor(r io.Reader, n int, charge *uint64) *cursor5546 {
	c := &cursor5546{r: bufio.NewReaderSize(r, 4096), left: n, charge: charge}
	c.next()
	return c
}
func (c *cursor5546) next() {
	if c.left == 0 {
		c.ok = false
		return
	}
	var b [8]byte
	if _, e := io.ReadFull(c.r, b[:]); e != nil {
		panic(e)
	}
	*c.charge += 8
	c.cur = rec5546{binary.LittleEndian.Uint32(b[:]), binary.LittleEndian.Uint32(b[4:])}
	c.left--
	c.ok = true
}
func (c *cursor5546) contains(v uint32) bool {
	for c.ok && c.cur.v < v {
		c.next()
	}
	return c.ok && c.cur.v == v
}

type run5546 struct {
	path string
	n    int
}

func writeRun(dir string, a []rec5546, c *cost5546) run5546 {
	a = sortedUnique(a)
	f, e := os.CreateTemp(dir, "run-")
	if e != nil {
		panic(e)
	}
	w := bufio.NewWriterSize(f, 4096)
	for _, r := range a {
		if e = putRec(w, r); e != nil {
			panic(e)
		}
	}
	if e = w.Flush(); e != nil {
		panic(e)
	}
	if e = f.Close(); e != nil {
		panic(e)
	}
	c.tempWrite += uint64(8 * len(a))
	return run5546{f.Name(), len(a)}
}
func mergeRuns(rs []run5546, c *cost5546, emit func(rec5546)) {
	var cs []*cursor5546
	var fs []*os.File
	c.maxFan = max(c.maxFan, len(rs))
	for _, r := range rs {
		f, e := os.Open(r.path)
		if e != nil {
			panic(e)
		}
		fs = append(fs, f)
		cs = append(cs, cursor(f, r.n, &c.tempRead))
	}
	defer func() {
		for _, f := range fs {
			f.Close()
		}
	}()
	var last uint32
	have := false
	for {
		best := -1
		for i, q := range cs {
			if q.ok && (best < 0 || lessRec(q.cur, cs[best].cur) < 0) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		r := cs[best].cur
		cs[best].next()
		if !have || r.v != last {
			emit(r)
			last = r.v
			have = true
		}
	}
}
func allocated(dir string) uint64 {
	var n uint64
	fs, e := os.ReadDir(dir)
	if e != nil {
		panic(e)
	}
	for _, f := range fs {
		info, e := f.Info()
		if e != nil {
			panic(e)
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			n += uint64(st.Blocks) * 512
		} else {
			panic("allocated stat unavailable")
		}
	}
	return n
}
func spill(g graph, s, t uint32, capBytes int, root string) cost5546 {
	start := time.Now()
	dir, e := os.MkdirTemp(root, "spill-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(dir)
	f, e := os.Create(filepath.Join(dir, "witness"))
	if e != nil {
		panic(e)
	}
	defer f.Close()
	var c cost5546
	c.dist = -1
	if e = putRec(f, rec5546{s, s}); e != nil {
		panic(e)
	}
	c.spoolWrite = 8
	levels := []level5546{{0, 1}}
	pos := int64(8)
	if s == t {
		c.dist = 0
		c.levels = 1
		c.maxFront = 1
		c.allocPeak = allocated(dir)
		c.ns = time.Since(start).Nanoseconds()
		return c
	}
	buf := make([]rec5546, 0, capBytes/8)
	for d := 0; d < len(levels); d++ {
		curr := levels[d]
		c.maxFront = max(c.maxFront, curr.n)
		var runs []run5546
		buf = buf[:0]
		expand := cursor(io.NewSectionReader(f, curr.off, int64(curr.n*8)), curr.n, &c.spoolRead)
		for expand.ok {
			v := expand.cur.v
			expand.next()
			ns := g.neigh(v)
			c.edges += uint64(len(ns))
			for _, u := range ns {
				if len(buf) == cap(buf) {
					runs = append(runs, writeRun(dir, buf, &c))
					buf = buf[:0]
				}
				buf = append(buf, rec5546{u, v})
				c.maxBuffer = max(c.maxBuffer, len(buf)*8)
			}
		}
		c.maxRuns = max(c.maxRuns, len(runs))
		if len(runs) > 0 && len(buf) > 0 {
			runs = append(runs, writeRun(dir, buf, &c))
			buf = buf[:0]
		}
		c.allocPeak = max(c.allocPeak, allocated(dir))
		for len(runs) > 16 {
			var next []run5546
			for i := 0; i < len(runs); i += 16 {
				group := runs[i:min(i+16, len(runs))]
				out, e := os.CreateTemp(dir, "merge-")
				if e != nil {
					panic(e)
				}
				bw := bufio.NewWriterSize(out, 4096)
				n := 0
				mergeRuns(group, &c, func(r rec5546) {
					if e := putRec(bw, r); e != nil {
						panic(e)
					}
					n++
				})
				if e = bw.Flush(); e != nil {
					panic(e)
				}
				out.Close()
				c.tempWrite += uint64(n * 8)
				c.allocPeak = max(c.allocPeak, allocated(dir))
				next = append(next, run5546{out.Name(), n})
				for _, r := range group {
					os.Remove(r.path)
				}
			}
			runs = next
		}
		prev := level5546{}
		if d > 0 {
			prev = levels[d-1]
		}
		old := cursor(io.NewSectionReader(f, prev.off, int64(prev.n*8)), prev.n, &c.spoolRead)
		now := cursor(io.NewSectionReader(f, curr.off, int64(curr.n*8)), curr.n, &c.spoolRead)
		if _, e = f.Seek(pos, io.SeekStart); e != nil {
			panic(e)
		}
		out := bufio.NewWriterSize(f, 4096)
		next := level5546{off: pos}
		found := false
		emit := func(x rec5546) {
			if old.contains(x.v) || now.contains(x.v) {
				return
			}
			if e := putRec(out, x); e != nil {
				panic(e)
			}
			next.n++
			if x.v == t {
				found = true
			}
		}
		if len(runs) > 0 {
			mergeRuns(runs, &c, emit)
		} else {
			for _, x := range sortedUnique(buf) {
				emit(x)
			}
		}
		if e = out.Flush(); e != nil {
			panic(e)
		}
		c.spoolWrite += uint64(next.n * 8)
		pos += int64(next.n * 8)
		c.allocPeak = max(c.allocPeak, allocated(dir))
		for _, r := range runs {
			os.Remove(r.path)
		}
		if next.n == 0 {
			break
		}
		levels = append(levels, next)
		if found {
			c.dist = d + 1
			break
		}
	}
	c.levels = len(levels)
	if len(levels) > 0 {
		c.maxFront = max(c.maxFront, levels[len(levels)-1].n)
	}
	if c.dist >= 0 {
		v := t
		for d := c.dist; d > 0; d-- {
			l := levels[d]
			lo, hi := 0, l.n
			var b [8]byte
			for lo < hi {
				m := (lo + hi) / 2
				if _, e := f.ReadAt(b[:], l.off+int64(m*8)); e != nil {
					panic(e)
				}
				c.spoolRead += 8
				if binary.LittleEndian.Uint32(b[:]) < v {
					lo = m + 1
				} else {
					hi = m
				}
			}
			if lo >= l.n {
				panic("witness missing")
			}
			if _, e := f.ReadAt(b[:], l.off+int64(lo*8)); e != nil {
				panic(e)
			}
			c.spoolRead += 8
			if binary.LittleEndian.Uint32(b[:]) != v {
				panic("witness key")
			}
			p := binary.LittleEndian.Uint32(b[4:])
			if _, ok := slices.BinarySearch(g.neigh(p), v); !ok {
				panic("witness edge")
			}
			v = p
		}
		if v != s {
			panic("witness endpoint")
		}
	}
	c.ns = time.Since(start).Nanoseconds()
	return c
}
func main() {
	root := os.Args[1]
	path := os.Args[2]
	g := load(path)
	component := largest(g)
	sc := fresh(len(g.active))
	rng := rand.New(rand.NewPCG(5538, 262))
	for i := 0; i < 32; i++ {
		s := component[rng.IntN(len(component))]
		t := component[rng.IntN(len(component))]
		if i < 16 {
			steps := 8
			if i >= 8 {
				steps = 128
			}
			t = s
			for j := 0; j < steps; j++ {
				ns := g.neigh(t)
				t = ns[rng.IntN(len(ns))]
			}
		}
		if i != 17 {
			continue
		}
		ref := bfs(g, sc, s, t)
		for _, capBytes := range []int{1 << 10, 4 << 10} {
			z := spill(g, s, t, capBytes, root)
			if z.dist != int(ref.dist) || z.maxBuffer > capBytes || z.maxFan > 16 || z.maxRuns <= 16 {
				panic("multipass identity/bound")
			}
			fmt.Printf("MULTIPASS cap%d dist%d levels%d ordinaryEdges%d spillEdges%d maxFront%d maxBuffer%d maxRuns%d maxFan%d spoolRead%d spoolWrite%d tempRead%d tempWrite%d peakAllocated%d ns%d\n", capBytes, z.dist, z.levels, ref.edges, z.edges, z.maxFront, z.maxBuffer, z.maxRuns, z.maxFan, z.spoolRead, z.spoolWrite, z.tempRead, z.tempWrite, z.allocPeak, z.ns)
		}
	}
	// Real disconnected component against the verified largest component.
	var isolated uint32 = math.MaxUint32
	for v, live := range g.active {
		if live {
			if _, ok := slices.BinarySearch(component, uint32(v)); !ok {
				isolated = uint32(v)
				break
			}
		}
	}
	if isolated == math.MaxUint32 {
		panic("no disconnected component")
	}
	ref := bfs(g, sc, isolated, component[0])
	got := spill(g, isolated, component[0], 1024, root)
	if ref.dist != math.MaxUint32 || got.dist != -1 {
		panic("absence")
	}
	same := spill(g, isolated, isolated, 1024, root)
	if same.dist != 0 || same.spoolWrite != 8 {
		panic("same vertex")
	}
	fmt.Printf("ABSENT exact nodes%d edgeVisits%d levels%d spool%d sameDistance%d\n", ref.nodes, got.edges, got.levels, got.spoolWrite, same.dist)
}
