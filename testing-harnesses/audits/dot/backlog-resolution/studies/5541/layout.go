package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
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

// Exact row-interleaved packed distance layout: one shared block table,
// independent finite base/width/absence code for every landmark.
type phead struct {
	Off          uint32
	Bits         uint16
	Missing      uint8
	Pad          uint8
	Base         [8]uint16
	Width, Shift [8]uint8
}
type packed struct {
	N, Block int
	Heads    []phead
	Words    []uint64
}

func packLand(land [][]uint16, block int) *packed {
	n := len(land[0])
	p := &packed{N: n, Block: block, Heads: make([]phead, 0, (n+block-1)/block)}
	for start := 0; start < n; start += block {
		end := min(start+block, n)
		h := phead{Off: uint32(len(p.Words))}
		for k, a := range land {
			lo, hi := uint16(math.MaxUint16), uint16(0)
			missing := false
			for _, v := range a[start:end] {
				if v == math.MaxUint16 {
					missing = true
					continue
				}
				lo = min(lo, v)
				hi = max(hi, v)
			}
			h.Base[k] = lo
			h.Shift[k] = uint8(h.Bits)
			if lo == math.MaxUint16 {
				continue
			}
			m := uint32(hi - lo)
			if missing {
				m++
				h.Missing |= 1 << k
			}
			h.Width[k] = uint8(bits.Len32(m))
			h.Bits += uint16(h.Width[k])
		}
		p.Heads = append(p.Heads, h)
		words := (int(h.Bits)*(end-start) + 63) / 64
		p.Words = append(p.Words, make([]uint64, words)...)
		for v := start; v < end; v++ {
			for k, a := range land {
				w := uint(h.Width[k])
				if w == 0 {
					continue
				}
				value := a[v]
				code := uint64(0)
				if value == math.MaxUint16 {
					code = (uint64(1) << w) - 1
				} else {
					code = uint64(value - h.Base[k])
				}
				pos := uint64(h.Off)*64 + uint64(v-start)*uint64(h.Bits) + uint64(h.Shift[k])
				idx, shift := pos/64, uint(pos%64)
				p.Words[idx] |= code << shift
				if shift+w > 64 {
					p.Words[idx+1] |= code >> (64 - shift)
				}
			}
		}
	}
	return p
}
func (p *packed) get(v uint32, k int) uint16 {
	x := int(v)
	h := &p.Heads[x/p.Block]
	w := uint(h.Width[k])
	base := h.Base[k]
	if w == 0 {
		return base
	}
	pos := uint64(h.Off)*64 + uint64(x%p.Block)*uint64(h.Bits) + uint64(h.Shift[k])
	idx, shift := pos/64, uint(pos%64)
	code := p.Words[idx] >> shift
	if shift+w > 64 {
		code |= p.Words[idx+1] << (64 - shift)
	}
	mask := (uint64(1) << w) - 1
	code &= mask
	if h.Missing&(1<<k) != 0 && code == mask {
		return math.MaxUint16
	}
	return base + uint16(code)
}
func (p *packed) wire() []byte {
	var b bytes.Buffer
	b.WriteString("PLM1")
	binary.Write(&b, binary.LittleEndian, uint32(p.N))
	binary.Write(&b, binary.LittleEndian, uint32(p.Block))
	binary.Write(&b, binary.LittleEndian, uint32(len(p.Heads)))
	binary.Write(&b, binary.LittleEndian, uint64(len(p.Words)))
	binary.Write(&b, binary.LittleEndian, p.Heads)
	binary.Write(&b, binary.LittleEndian, p.Words)
	h := sha256.Sum256(b.Bytes())
	b.Write(h[:])
	return b.Bytes()
}
func parsePacked(b []byte) *packed {
	if len(b) < 56 || string(b[:4]) != "PLM1" {
		panic("layout framing")
	}
	payload := b[:len(b)-32]
	h := sha256.Sum256(payload)
	if !bytes.Equal(h[:], b[len(b)-32:]) {
		panic("layout digest")
	}
	r := bytes.NewReader(payload[4:])
	var n, block, nh uint32
	var nw uint64
	for _, v := range []any{&n, &block, &nh, &nw} {
		if binary.Read(r, binary.LittleEndian, v) != nil {
			panic("header")
		}
	}
	if n == 0 || block == 0 || nh != (n+block-1)/block || nw > uint64(r.Len()/8) || uint64(r.Len()) != uint64(nh)*40+nw*8 {
		panic("layout size")
	}
	p := &packed{N: int(n), Block: int(block), Heads: make([]phead, nh), Words: make([]uint64, nw)}
	if binary.Read(r, binary.LittleEndian, p.Heads) != nil || binary.Read(r, binary.LittleEndian, p.Words) != nil || r.Len() != 0 {
		panic("layout payload")
	}
	var off uint64
	for i, h := range p.Heads {
		if uint64(h.Off) != off || h.Pad != 0 {
			panic("offset")
		}
		var sum uint16
		for k, w := range h.Width {
			if w > 16 || uint16(h.Shift[k]) != sum || w == 0 && h.Missing&(1<<k) != 0 {
				panic("width")
			}
			sum += uint16(w)
		}
		if sum != h.Bits {
			panic("stride")
		}
		off += (uint64(min(p.Block, p.N-i*p.Block))*uint64(h.Bits) + 63) / 64
	}
	if off != uint64(len(p.Words)) {
		panic("terminal")
	}
	return p
}
func altLayout(g graph, sc *scratch, s, t uint32, get func(uint32, int) uint16) work {
	start := time.Now()
	sc.reset()
	sc.set(s, 0, s)
	var w work
	w.dist = math.MaxUint32
	var vals [8]uint16
	for i := range vals {
		vals[i] = get(t, i)
	}
	heur := func(v uint32) uint32 {
		var h uint32
		for i, z := range vals {
			w.heur++
			u := get(v, i)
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

// One header and row position per bound; selected landmark mask preserves
// exact admissible maximum, while index identity and full packed bytes are unchanged.
func (p *packed) bound(v uint32, target [8]uint16, mask uint8) uint32 {
	x := int(v)
	h := &p.Heads[x/p.Block]
	basePos := uint64(h.Off)*64 + uint64(x%p.Block)*uint64(h.Bits)
	var best uint32
	for mask != 0 {
		k := bits.TrailingZeros8(mask)
		mask &= mask - 1
		w := uint(h.Width[k])
		value := h.Base[k]
		if w != 0 {
			pos := basePos + uint64(h.Shift[k])
			idx, shift := pos/64, uint(pos%64)
			code := p.Words[idx] >> shift
			if shift+w > 64 {
				code |= p.Words[idx+1] << (64 - shift)
			}
			ceiling := (uint64(1) << w) - 1
			code &= ceiling
			if h.Missing&(1<<k) != 0 && code == ceiling {
				value = math.MaxUint16
			} else {
				value += uint16(code)
			}
		}
		t := target[k]
		if value != math.MaxUint16 && t != math.MaxUint16 {
			best = max(best, uint32(max(value, t)-min(value, t)))
		}
	}
	return best
}
func altBound(g graph, sc *scratch, s, t uint32, bound func(uint32) uint32, lookups uint64) work {
	start := time.Now()
	sc.reset()
	sc.set(s, 0, s)
	var w work
	w.dist = math.MaxUint32
	heur := func(v uint32) uint32 { w.heur += lookups; return bound(v) }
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
		var land [][]uint16
		nearest := make([]uint16, len(g.active))
		for i := range nearest {
			nearest[i] = math.MaxUint16
		}
		next := component[0]
		for k := 0; k < 8; k++ {
			d, n, _ := full(g, next)
			if n != len(component) {
				panic("landmark component")
			}
			land = append(land, d)
			var far uint16
			for _, v := range component {
				nearest[v] = min(nearest[v], d[v])
				if nearest[v] > far {
					far = nearest[v]
					next = v
				}
			}
		}
		p := packLand(land, 256)
		wire := p.wire()
		p = parsePacked(wire)
		sc := fresh(len(g.active))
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
			ref := bfs(g, sc, s, t)
			var bb [4]byte
			binary.LittleEndian.PutUint32(bb[:], ref.dist)
			hash.Write(bb[:])
			var vals [8]uint16
			var order [8]int
			for k := range order {
				order[k] = k
				vals[k] = land[k][t]
			}
			slices.SortStableFunc(order[:], func(i, j int) int {
				a, b := land[i][s], land[j][s]
				x := int(max(a, vals[i]) - min(a, vals[i]))
				y := int(max(b, vals[j]) - min(b, vals[j]))
				return y - x
			})
			var m2, m4 uint8
			for k, i := range order[:4] {
				m4 |= 1 << i
				if k < 2 {
					m2 |= 1 << i
				}
			}
			// Same query source and destination, sampled exact bounds for every variant.
			for k := 0; k < 128; k++ {
				v := component[(k*15485863+i*104729)%len(component)]
				for _, mask := range []uint8{255, m4, m2} {
					var want uint32
					for j, d := range land {
						if mask&(1<<j) != 0 {
							u, z := d[v], vals[j]
							want = max(want, uint32(max(u, z)-min(u, z)))
						}
					}
					if p.bound(v, vals, mask) != want {
						panic("fast bound mismatch")
					}
				}
			}
			getters := func(v uint32, k int) uint16 { return p.get(v, k) }
			for rep := 0; rep < 3; rep++ {
				var all work
				seen := false
				for j := 0; j < 5; j++ {
					k := (i + rep + j) % 5
					var w work
					switch k {
					case 0:
						w = altLayout(g, sc, s, t, func(v uint32, k int) uint16 { return land[k][v] })
					case 1:
						w = altLayout(g, sc, s, t, getters)
					case 2:
						w = altBound(g, sc, s, t, func(v uint32) uint32 { return p.bound(v, vals, 255) }, 8)
					case 3:
						w = altBound(g, sc, s, t, func(v uint32) uint32 { return p.bound(v, vals, m4) }, 4)
					case 4:
						w = altBound(g, sc, s, t, func(v uint32) uint32 { return p.bound(v, vals, m2) }, 2)
					}
					if w.dist != ref.dist {
						panic("exact distance")
					}
					if k <= 2 {
						if !seen {
							all = w
							seen = true
						} else if w.nodes != all.nodes || w.edges != all.edges || w.heur != all.heur || w.heapMax != all.heapMax {
							panic("full mask traversal")
						}
					}
					fmt.Printf("CASE %s i%d cohort%s rep%d layout%d d%d nodes%d edges%d heur%d ns%d\n", path, i, cohort, rep, k, w.dist, w.nodes, w.edges, w.heur, w.ns)
				}
			}
		}
		fmt.Printf("RESULT %s distances %x\n", path, hash.Sum(nil))
	}
}
