package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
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

type desc5547 struct {
	Off uint64
	N   uint32
	SHA [32]byte
}
type pages5547 struct {
	n, block, kind       int
	source               [32]byte
	desc                 []desc5547
	root                 [32]byte
	metaBytes, dataBytes int64
	path, manifest       string
}

func writePages(root string, source [32]byte, land [][]uint16, p *packed, kind int) pages5547 {
	out := pages5547{n: len(land[0]), block: 256, kind: kind, source: source, path: filepath.Join(root, fmt.Sprintf("data%d", kind)), manifest: filepath.Join(root, fmt.Sprintf("manifest%d", kind))}
	f, e := os.Create(out.path)
	if e != nil {
		panic(e)
	}
	for start := 0; start < out.n; start += out.block {
		end := min(start+out.block, out.n)
		var b bytes.Buffer
		if kind == 0 {
			for v := start; v < end; v++ {
				for _, d := range land {
					binary.Write(&b, binary.LittleEndian, d[v])
				}
			}
		} else {
			h := p.Heads[start/out.block]
			off := int(h.Off)
			words := (int(h.Bits)*(end-start) + 63) / 64
			h.Off = 0
			binary.Write(&b, binary.LittleEndian, h)
			binary.Write(&b, binary.LittleEndian, p.Words[off:off+words])
		}
		raw := b.Bytes()
		if _, e = f.Write(raw); e != nil {
			panic(e)
		}
		out.desc = append(out.desc, desc5547{uint64(out.dataBytes), uint32(len(raw)), sha256.Sum256(raw)})
		out.dataBytes += int64(len(raw))
	}
	if e = f.Close(); e != nil {
		panic(e)
	}
	var m bytes.Buffer
	m.WriteString("ALP1")
	m.Write(source[:])
	for _, v := range []any{uint32(out.n), uint32(out.block), uint32(kind), uint32(len(out.desc)), uint64(out.dataBytes)} {
		binary.Write(&m, binary.LittleEndian, v)
	}
	binary.Write(&m, binary.LittleEndian, out.desc)
	out.root = sha256.Sum256(m.Bytes())
	out.metaBytes = int64(m.Len())
	if e = os.WriteFile(out.manifest, m.Bytes(), 0600); e != nil {
		panic(e)
	}
	return out
}

type cached5547 struct {
	i    int
	raw  []byte
	h    phead
	cost int64
}
type cache5547 struct {
	shape              pages5547
	f                  *os.File
	max, cost, peak    int64
	list               *list.List
	mapx               map[int]*list.Element
	reads, bytes, hits uint64
}

func openPages(shape pages5547, expected [32]byte, source [32]byte, budget int64) (*cache5547, error) {
	raw, e := os.ReadFile(shape.manifest)
	if e != nil {
		return nil, e
	}
	if len(raw) < 60 || sha256.Sum256(raw) != expected || string(raw[:4]) != "ALP1" || !bytes.Equal(raw[4:36], source[:]) {
		return nil, fmt.Errorf("manifest/source identity")
	}
	r := bytes.NewReader(raw[36:])
	var n, block, kind, count uint32
	var data uint64
	for _, v := range []any{&n, &block, &kind, &count, &data} {
		if e = binary.Read(r, binary.LittleEndian, v); e != nil {
			return nil, e
		}
	}
	if n == 0 || block != 256 || kind > 1 || uint64(count) != (uint64(n)+255)/256 || uint64(r.Len()) != 44*uint64(count) {
		return nil, fmt.Errorf("manifest shape")
	}
	ds := make([]desc5547, count)
	if e = binary.Read(r, binary.LittleEndian, ds); e != nil {
		return nil, e
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("manifest end")
	}
	var off uint64
	for i, d := range ds {
		rows := min(int(block), int(n)-i*int(block))
		if d.Off != off || d.N == 0 || kind == 0 && d.N != uint32(rows*16) || kind == 1 && (d.N < 40 || d.N > uint32(40+rows*16+8)) {
			return nil, fmt.Errorf("extent")
		}
		off += uint64(d.N)
	}
	if off != data {
		return nil, fmt.Errorf("manifest terminal")
	}
	f, e := os.Open(shape.path)
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil || uint64(st.Size()) != data {
		f.Close()
		return nil, fmt.Errorf("carrier size")
	}
	shape.n, shape.block, shape.kind, shape.desc = int(n), int(block), int(kind), ds
	shape.metaBytes = int64(len(raw))
	shape.dataBytes = int64(data)
	return &cache5547{shape: shape, f: f, max: budget, list: list.New(), mapx: map[int]*list.Element{}}, nil
}
func (c *cache5547) get(i int) (*cached5547, error) {
	if e := c.mapx[i]; e != nil {
		c.hits++
		c.list.MoveToBack(e)
		return e.Value.(*cached5547), nil
	}
	if i < 0 || i >= len(c.shape.desc) {
		return nil, fmt.Errorf("page index")
	}
	d := c.shape.desc[i]
	raw := make([]byte, d.N)
	n, e := c.f.ReadAt(raw, int64(d.Off))
	c.reads++
	c.bytes += uint64(n)
	if e != nil || n != len(raw) || sha256.Sum256(raw) != d.SHA {
		return nil, fmt.Errorf("page verify")
	}
	p := &cached5547{i: i, raw: raw, cost: int64(len(raw)) + 128}
	if c.shape.kind == 1 {
		if e = binary.Read(bytes.NewReader(raw[:40]), binary.LittleEndian, &p.h); e != nil {
			return nil, e
		}
		h := p.h
		rows := min(c.shape.block, c.shape.n-i*c.shape.block)
		var sum uint16
		if h.Off != 0 || h.Pad != 0 {
			return nil, fmt.Errorf("page offset")
		}
		for k, w := range h.Width {
			if w > 16 || uint16(h.Shift[k]) != sum || w == 0 && h.Missing&(1<<k) != 0 {
				return nil, fmt.Errorf("width")
			}
			sum += uint16(w)
		}
		if sum != h.Bits || len(raw) != 40+8*((int(sum)*rows+63)/64) {
			return nil, fmt.Errorf("page geometry")
		}
	}
	if p.cost <= c.max {
		for c.cost+p.cost > c.max {
			e := c.list.Front()
			v := e.Value.(*cached5547)
			c.cost -= v.cost
			delete(c.mapx, v.i)
			c.list.Remove(e)
		}
		c.mapx[i] = c.list.PushBack(p)
		c.cost += p.cost
		c.peak = max(c.peak, c.cost)
	}
	return p, nil
}
func (c *cache5547) row(v uint32) [8]uint16 {
	var out [8]uint16
	x := int(v)
	if x < 0 || x >= c.shape.n {
		panic("row")
	}
	p, e := c.get(x / c.shape.block)
	if e != nil {
		panic(e)
	}
	at := x % c.shape.block
	if c.shape.kind == 0 {
		for k := range out {
			out[k] = binary.LittleEndian.Uint16(p.raw[at*16+k*2:])
		}
		return out
	}
	h := p.h
	base := uint64(at) * uint64(h.Bits)
	data := p.raw[40:]
	for k, w0 := range h.Width {
		out[k] = h.Base[k]
		w := uint(w0)
		if w == 0 {
			continue
		}
		pos := base + uint64(h.Shift[k])
		idx, shift := pos/64, uint(pos%64)
		code := binary.LittleEndian.Uint64(data[idx*8:]) >> shift
		if shift+w > 64 {
			code |= binary.LittleEndian.Uint64(data[(idx+1)*8:]) << (64 - shift)
		}
		mask := (uint64(1) << w) - 1
		code &= mask
		if h.Missing&(1<<k) != 0 && code == mask {
			out[k] = math.MaxUint16
		} else {
			out[k] += uint16(code)
		}
	}
	return out
}
func main() {
	root := os.Args[1]
	for _, path := range os.Args[2:] {
		g := load(path)
		component := largest(g)
		f, e := os.Open(path)
		if e != nil {
			panic(e)
		}
		h := sha256.New()
		if _, e = io.Copy(h, f); e != nil {
			panic(e)
		}
		f.Close()
		var src [32]byte
		copy(src[:], h.Sum(nil))
		var land [][]uint16
		nearest := make([]uint16, len(g.active))
		for i := range nearest {
			nearest[i] = math.MaxUint16
		}
		next := component[0]
		for k := 0; k < 8; k++ {
			d, n, _ := full(g, next)
			if n != len(component) {
				panic("component")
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
		packed := packLand(land, 256)
		dir, e := os.MkdirTemp(root, "pages-")
		if e != nil {
			panic(e)
		}
		shapes := []pages5547{writePages(dir, src, land, packed, 0), writePages(dir, src, land, packed, 1)}
		type query struct {
			s, t uint32
			id   int
			dist uint32
		}
		var queries []query
		rng := rand.New(rand.NewPCG(5538, 262))
		sc := fresh(len(g.active))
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
			if i == 0 || i == 8 || i == 16 || i == 17 || i == 20 {
				queries = append(queries, query{s, t, i, bfs(g, sc, s, t).dist})
			}
		}
		// Separate exact cold reader for row checks and source binding refusal.
		for _, shape := range shapes {
			fmt.Printf("CARRIER %s kind%d meta%d data%d root%x\n", path, shape.kind, shape.metaBytes, shape.dataBytes, shape.root)
			wrong := src
			wrong[0] ^= 1
			if q, e := openPages(shape, shape.root, wrong, 256<<10); e == nil {
				q.f.Close()
				panic("foreign source")
			}
			c, e := openPages(shape, shape.root, src, 256<<10)
			if e != nil {
				panic(e)
			}
			for k := 0; k < 4096; k++ {
				v := uint32((k * 15485863) % len(g.active))
				row := c.row(v)
				for j, d := range land {
					if row[j] != d[v] {
						panic("page row")
					}
				}
			}
			c.f.Close()
			// Refuse altered private page before interpreting it; restore identical file.
			z, e := os.OpenFile(shape.path, os.O_RDWR, 0600)
			if e != nil {
				panic(e)
			}
			var b [1]byte
			if _, e = z.ReadAt(b[:], 0); e != nil {
				panic(e)
			}
			old := b
			b[0] ^= 1
			if _, e = z.WriteAt(b[:], 0); e != nil {
				panic(e)
			}
			cc, e := openPages(shape, shape.root, src, 256<<10)
			if e != nil {
				panic(e)
			}
			if _, e = cc.get(0); e == nil {
				panic("corrupt page accepted")
			}
			cc.f.Close()
			if _, e = z.WriteAt(old[:], 0); e != nil {
				panic(e)
			}
			z.Close()
		}
		for _, budget := range []int64{256 << 10, 1 << 20} {
			var cs []*cache5547
			for _, shape := range shapes {
				c, e := openPages(shape, shape.root, src, budget)
				if e != nil {
					panic(e)
				}
				cs = append(cs, c)
			}
			for phase := 0; phase < 2; phase++ {
				for i, q := range queries {
					var first work
					for j := 0; j < 2; j++ {
						k := (i + phase + j) % 2
						c := cs[k]
						rd, by, hit := c.reads, c.bytes, c.hits
						target := c.row(q.t)
						bound := func(v uint32) uint32 {
							row := c.row(v)
							var h uint32
							for k, u := range row {
								t := target[k]
								if u != math.MaxUint16 && t != math.MaxUint16 {
									h = max(h, uint32(max(u, t)-min(u, t)))
								}
							}
							return h
						}
						w := altBound(g, sc, q.s, q.t, bound, 8)
						if w.dist != q.dist || c.peak > budget {
							panic("query identity or budget")
						}
						if j == 0 {
							first = w
						} else if w.nodes != first.nodes || w.edges != first.edges || w.heur != first.heur {
							panic("page traversal identity")
						}
						fmt.Printf("CASE %s budget%d phase%d i%d kind%d d%d nodes%d edges%d reads%d bytes%d hits%d peak%d ns%d\n", path, budget, phase, q.id, k, q.dist, w.nodes, w.edges, c.reads-rd, c.bytes-by, c.hits-hit, c.peak, w.ns)
					}
				}
			}
			for _, c := range cs {
				c.f.Close()
			}
		}
		if e = os.RemoveAll(dir); e != nil {
			panic(e)
		}
	}
}
