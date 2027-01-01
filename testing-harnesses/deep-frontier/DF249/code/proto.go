//go:build ignore

// Prototype of DF249: alternatives of entry, order, degree and construction on real vectors. Not the engine.
package main

import (
	"cmp"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type G struct {
	n, dim, R, M int // R kept by a prune, M the bound
	code         []byte
	wide         []uint16
	twin         []int32
	twins        map[uint32][]uint32
	lo, sc       []float64
	sum          []float64
	nrm          []float64
	aug          []float64
	adj          [][]uint32
	entry        []uint32
	up           *G // upper graph over entry (hierarchy)
	alpha        float64
}

func load(p string) ([][]float32, int) {
	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	out := make([][]float32, n)
	for i := range out {
		v := make([]float32, d)
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(b[8+4*(i*d+j):]))
		}
		out[i] = v
	}
	return out, d
}

func dot8(a, b []byte) uint32 {
	var s0, s1, s2, s3 uint32
	b = b[:len(a)]
	for len(a) >= 8 && len(b) >= 8 {
		s0 += uint32(a[0])*uint32(b[0]) + uint32(a[4])*uint32(b[4])
		s1 += uint32(a[1])*uint32(b[1]) + uint32(a[5])*uint32(b[5])
		s2 += uint32(a[2])*uint32(b[2]) + uint32(a[6])*uint32(b[6])
		s3 += uint32(a[3])*uint32(b[3]) + uint32(a[7])*uint32(b[7])
		a, b = a[8:], b[8:]
	}
	for i := range a {
		s0 += uint32(a[i]) * uint32(b[i])
	}
	return s0 + s1 + s2 + s3
}

func (g *G) c(i uint32) []byte { return g.code[int(i)*g.dim : (int(i)+1)*g.dim : (int(i)+1)*g.dim] }

func dot16(a, b []uint16) uint64 {
	var s0, s1, s2, s3 uint64
	b = b[:len(a)]
	for len(a) >= 4 && len(b) >= 4 {
		s0 += uint64(uint32(a[0]) * uint32(b[0]))
		s1 += uint64(uint32(a[1]) * uint32(b[1]))
		s2 += uint64(uint32(a[2]) * uint32(b[2]))
		s3 += uint64(uint32(a[3]) * uint32(b[3]))
		a, b = a[4:], b[4:]
	}
	for i := range a {
		s0 += uint64(uint32(a[i]) * uint32(b[i]))
	}
	return s0 + s1 + s2 + s3
}

func (g *G) w(i uint32) []uint16 { return g.wide[int(i)*g.dim : (int(i)+1)*g.dim : (int(i)+1)*g.dim] }

func (g *G) dot(i uint32, h *G, j uint32) float64 {
	if g.wide != nil {
		return float64(dot16(g.w(i), h.w(j)))
	}
	return float64(dot8(g.c(i), h.c(j)))
}

func (g *G) set(i int, v []float32) {
	lo, hi := float64(v[0]), float64(v[0])
	for _, x := range v {
		lo, hi = min(lo, float64(x)), max(hi, float64(x))
	}
	if wide {
		sc := (hi - lo) / 65535
		c := g.w(uint32(i))
		var sum float64
		for j, x := range v {
			if sc > 0 {
				c[j] = uint16(math.Floor((float64(x)-lo)/sc + .5))
			}
			sum += float64(c[j])
		}
		g.lo[i], g.sc[i], g.sum[i] = lo, sc, sum
		g.nrm[i] = float64(g.dim)*lo*lo + 2*lo*sc*sum + sc*sc*float64(dot16(c, c))
		return
	}
	sc := (hi - lo) / 255
	c := g.c(uint32(i))
	if sc > 0 {
		for j, x := range v {
			c[j] = byte(math.Floor((float64(x)-lo)/sc + .5))
		}
	}
	var sum float64
	for _, x := range c {
		sum += float64(x)
	}
	g.lo[i], g.sc[i], g.sum[i] = lo, sc, sum
	g.nrm[i] = float64(g.dim)*lo*lo + 2*lo*sc*sum + sc*sc*float64(dot8(c, c))
}

func (g *G) d(i, j uint32) float64 {
	dot := g.lo[i]*(float64(g.dim)*g.lo[j]+g.sc[j]*g.sum[j]) + g.sc[i]*(g.lo[j]*g.sum[i]+g.sc[j]*g.dot(i, g, j))
	x := g.nrm[i] + g.nrm[j] - 2*dot
	if g.aug != nil {
		a := g.aug[i] - g.aug[j]
		x += a * a
	}
	return x
}

var wide, twins bool

type cand struct {
	id  uint32
	d   float64
	exp bool
}

type scratch struct {
	seen  []uint32
	epoch uint32
	beam  []cand
	all   []cand
	dist  int
	pages map[uint32]bool
	apg   map[uint32]bool
}

func less(a, b cand) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.id, b.id)) }

func (g *G) search(df func(uint32) float64, ef int, s *scratch, keep bool) {
	s.epoch++
	s.beam, s.all = s.beam[:0], s.all[:0]
	try := func(id uint32) {
		if s.seen[id] == s.epoch {
			return
		}
		s.seen[id] = s.epoch
		s.dist++
		if s.pages != nil {
			s.pages[id/16] = true
		}
		c := cand{id: id, d: df(id)}
		if len(s.beam) == ef && less(c, s.beam[ef-1]) >= 0 {
			return
		}
		i, _ := slices.BinarySearchFunc(s.beam, c, less)
		if len(s.beam) == ef {
			copy(s.beam[i+1:], s.beam[i:ef-1])
			s.beam[i] = c
		} else {
			s.beam = slices.Insert(s.beam, i, c)
		}
	}
	if g.up != nil {
		us := &scratch{seen: make([]uint32, g.up.n)}
		g.up.search(func(i uint32) float64 { return df(g.entry[i]) }, 1, us, false)
		s.dist += us.dist
		try(g.entry[us.beam[0].id])
	} else {
		for _, e := range g.entry {
			try(e)
		}
	}
	for i := 0; i < len(s.beam); {
		if s.beam[i].exp {
			i++
			continue
		}
		s.beam[i].exp = true
		c := s.beam[i]
		if keep {
			s.all = append(s.all, c)
		}
		if s.apg != nil {
			s.apg[c.id/64] = true
		}
		low := i
		for _, nb := range g.adj[c.id] {
			before := len(s.beam)
			_ = before
			try(nb)
		}
		for i = 0; i < low && s.beam[i].exp; i++ {
		}
	}
}

func (g *G) prune(p uint32, c []cand) []uint32 {
	slices.SortFunc(c, less)
	out := make([]uint32, 0, g.R)
	var last uint32 = math.MaxUint32
	for _, x := range c {
		if x.id == p || x.id == last {
			continue
		}
		last = x.id
		ok := true
		for _, k := range out {
			if g.alpha*g.d(x.id, k) <= x.d {
				ok = false
				break
			}
		}
		if ok {
			if out = append(out, x.id); len(out) == g.R {
				break
			}
		}
	}
	return out
}

func par(n int, fn func(w, i int)) {
	var at atomic.Int64
	var wg sync.WaitGroup
	for w := range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(at.Add(16)) - 16
				if i >= n {
					return
				}
				for j := i; j < min(n, i+16); j++ {
					fn(w, j)
				}
			}
		}()
	}
	wg.Wait()
}

func hash(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

func (g *G) build(ef int, capf float64) {
	g.adj = make([][]uint32, g.n)
	ord := make([]uint32, g.n)
	for i := range ord {
		ord[i] = uint32(i)
	}
	slices.SortFunc(ord, func(a, b uint32) int { return cmp.Compare(hash(uint64(a)), hash(uint64(b))) })
	// entries first
	in := map[uint32]bool{}
	var l []uint32
	for _, e := range g.entry {
		in[e] = true
		l = append(l, e)
	}
	for _, x := range ord {
		if !in[x] {
			l = append(l, x)
		}
	}
	ord = l
	if twins {
		g.twins = map[uint32][]uint32{}
		by := map[string]uint32{}
		keep := ord[:0]
		for _, x := range ord {
			k := ""
			if wide {
				k = fmt.Sprint(g.w(x), g.lo[x], g.sc[x])
			} else {
				k = fmt.Sprint(string(g.c(x)), g.lo[x], g.sc[x])
			}
			if c, ok := by[k]; ok {
				g.twins[c] = append(g.twins[c], x)
				if i := slices.Index(g.entry, x); i >= 0 {
					g.entry = slices.Delete(slices.Clone(g.entry), i, i+1)
				}
				continue
			}
			by[k] = x
			keep = append(keep, x)
		}
		ord = keep
	}
	ss := make([]*scratch, runtime.GOMAXPROCS(0))
	for i := range ss {
		ss[i] = &scratch{seen: make([]uint32, g.n)}
	}
	all := g.entry
	up := g.up
	g.up = nil
	for at := 0; at < len(ord); {
		b := ord[at:min(len(ord), at+max(1, min(at, int(capf*float64(at))+1, 1<<14)))]
		g.entry, g.up = all, up
		if at < len(all) {
			g.entry, g.up = all[:max(at, 1)], nil
		}
		at += len(b)
		par(len(b), func(w, i int) {
			s := ss[w]
			p := b[i]
			g.search(func(j uint32) float64 { return g.d(p, j) }, ef, s, true)
			c := s.all
			for _, x := range s.beam {
				c = append(c, x)
			}
			g.adj[p] = g.prune(p, c)
		})
		type edge struct{ to, from uint32 }
		var es []edge
		for _, p := range b {
			for _, q := range g.adj[p] {
				es = append(es, edge{q, p})
			}
		}
		slices.SortFunc(es, func(x, y edge) int { return cmp.Or(cmp.Compare(x.to, y.to), cmp.Compare(x.from, y.from)) })
		var at2 []int
		for i := range es {
			if i == 0 || es[i].to != es[i-1].to {
				at2 = append(at2, i)
			}
		}
		at2 = append(at2, len(es))
		par(len(at2)-1, func(_, k int) {
			to := es[at2[k]].to
			l := slices.Clone(g.adj[to])
			for _, e := range es[at2[k]:at2[k+1]] {
				if !slices.Contains(l, e.from) {
					l = append(l, e.from)
				}
			}
			if len(l) > g.M {
				c := make([]cand, len(l))
				for i, x := range l {
					c[i] = cand{id: x, d: g.d(to, x)}
				}
				l = g.prune(to, c)
			}
			g.adj[to] = l
		})
	}
	g.entry, g.up = all, up
	g.repair(ss[0], ef)
}

// repair links every vertex that no walk from the entries reaches to the nearest reached one that has room.
func (g *G) repair(s *scratch, ef int) {
	seen := make([]bool, g.n)
	var st []uint32
	walk := func() {
		for len(st) > 0 {
			x := st[len(st)-1]
			st = st[:len(st)-1]
			for _, y := range g.adj[x] {
				if !seen[y] {
					seen[y] = true
					st = append(st, y)
				}
			}
		}
	}
	for _, e := range g.entry {
		seen[e] = true
		st = append(st, e)
	}
	walk()
	for p := range uint32(g.n) {
		if seen[p] || g.twins != nil && g.adj[p] == nil {
			continue
		}
		g.search(func(j uint32) float64 { return g.d(p, j) }, ef, s, true)
		slices.SortFunc(s.all, less)
		ok := false
		for _, c := range s.all {
			if seen[c.id] && len(g.adj[c.id]) < g.M+8 {
				g.adj[c.id] = append(g.adj[c.id], p)
				ok = true
				break
			}
		}
		if !ok {
			full++
			continue
		}
		fixed++
		seen[p] = true
		st = append(st, p)
		walk()
	}
}

var fixed, full int

func (g *G) unreached() int {
	seen := make([]bool, g.n)
	st := slices.Clone(g.entry)
	for _, e := range st {
		seen[e] = true
	}
	n := len(st)
	for len(st) > 0 {
		x := st[len(st)-1]
		st = st[:len(st)-1]
		for _, y := range g.adj[x] {
			if !seen[y] {
				seen[y] = true
				n++
				st = append(st, y)
			}
		}
	}
	for _, l := range g.twins {
		n += len(l)
	}
	return g.n - n
}

func (g *G) adjBytes() (delta, flat int) {
	for _, l := range g.adj {
		l = slices.Clone(l)
		slices.Sort(l)
		delta++
		prev := uint32(0)
		for _, x := range l {
			delta += len(binary.AppendUvarint(nil, uint64(x-prev)))
			prev = x
		}
		flat += 1 + 4*len(l)
	}
	return
}

func newG(vs [][]float32, aug []float64, R int, slack, alpha float64) *G {
	n, d := len(vs), len(vs[0])
	g := &G{n: n, dim: d, R: R, M: int(float64(R) * slack), alpha: alpha, code: make([]byte, n*d), lo: make([]float64, n), sc: make([]float64, n), sum: make([]float64, n), nrm: make([]float64, n), aug: aug}
	if wide {
		g.code, g.wide = nil, make([]uint16, n*d)
	}
	par(n, func(_, i int) { g.set(i, vs[i]) })
	return g
}

func main() {
	name := flag.String("d", "", "data prefix")
	metric := flag.String("m", "l2", "l2 cos dot")
	n := flag.Int("n", 0, "")
	R := flag.Int("R", 32, "")
	slack := flag.Float64("slack", 1.3, "")
	alpha := flag.Float64("a", 1.44, "on squared distance")
	efb := flag.Int("efb", 100, "")
	capf := flag.Float64("cap", 0.02, "")
	order := flag.String("order", "key", "key cluster")
	entry := flag.String("entry", "sqrt", "one sqrt levels")
	flag.BoolVar(&wide, "wide", false, "")
	flag.BoolVar(&twins, "twins", true, "")
	far := flag.Bool("far", false, "")
	flag.Parse()
	vs, d := load(*name + ".base")
	qs, _ := load(*name + ".query")
	if *n > 0 && *n < len(vs) {
		vs = vs[:*n]
	}
	if *metric == "cos" {
		for _, l := range [][][]float32{vs, qs} {
			for _, v := range l {
				var s float64
				for _, x := range v {
					s += float64(x) * float64(x)
				}
				if s = math.Sqrt(s); s > 0 {
					for j := range v {
						v[j] = float32(float64(v[j]) / s)
					}
				}
			}
		}
	}
	var aug []float64
	var top float64
	if *metric == "dot" {
		nn := make([]float64, len(vs))
		for i, v := range vs {
			for _, x := range v {
				nn[i] += float64(x) * float64(x)
			}
			top = max(top, nn[i])
		}
		aug = make([]float64, len(vs))
		for i := range aug {
			aug[i] = math.Sqrt(top - nn[i])
		}
	}
	// exact
	const K = 10
	truth := make([][]cand, len(qs))
	exact := func(q []float32, v []float32) float64 {
		var s0, s1, s2, s3 float32
		if *metric == "dot" {
			for j := range q {
				s0 -= q[j] * v[j]
			}
			return float64(s0)
		}
		j := 0
		for ; j+4 <= len(q); j += 4 {
			a, b, c, e := q[j]-v[j], q[j+1]-v[j+1], q[j+2]-v[j+2], q[j+3]-v[j+3]
			s0 += a * a
			s1 += b * b
			s2 += c * c
			s3 += e * e
		}
		for ; j < len(q); j++ {
			s0 += (q[j] - v[j]) * (q[j] - v[j])
		}
		return float64(s0 + s1 + s2 + s3)
	}
	t0 := time.Now()
	par(len(qs), func(_, i int) {
		var l []cand
		for j, v := range vs {
			c := cand{id: uint32(j), d: exact(qs[i], v)}
			if len(l) == K && less(c, l[K-1]) >= 0 {
				continue
			}
			at, _ := slices.BinarySearchFunc(l, c, less)
			if l = slices.Insert(l, at, c); len(l) > K {
				l = l[:K]
			}
		}
		truth[i] = l
	})
	scan := time.Since(t0) * time.Duration(runtime.GOMAXPROCS(0)) / time.Duration(len(qs))
	g := newG(vs, aug, *R, *slack, *alpha)
	// pivots
	np := int(math.Sqrt(float64(g.n)))
	ids := make([]uint32, g.n)
	for i := range ids {
		ids[i] = uint32(i)
	}
	slices.SortFunc(ids, func(a, b uint32) int { return cmp.Compare(hash(uint64(a)^77), hash(uint64(b)^77)) })
	t0 = time.Now()
	if *order == "cluster" {
		pv := slices.Clone(ids[:np])
		if *far {
			h := np / 2
			best := make([]float64, g.n)
			par(g.n, func(_, i int) {
				best[i] = math.Inf(1)
				for _, p := range pv[:h] {
					best[i] = min(best[i], g.d(p, uint32(i)))
				}
			})
			for k := h; k < np; k++ {
				at := 0
				for i, x := range best {
					if x > best[at] {
						at = i
					}
				}
				pv[k] = uint32(at)
				par(g.n, func(_, i int) { best[i] = min(best[i], g.d(uint32(at), uint32(i))) })
			}
			slices.Sort(pv)
			pv = slices.Compact(pv)
			np = len(pv)
			in := map[uint32]bool{}
			for _, p := range pv {
				in[p] = true
			}
			l := slices.Clone(pv)
			for _, x := range ids {
				if !in[x] {
					l = append(l, x)
				}
			}
			ids = l
		}
		// order of the pivots: a greedy chain of nearest ones
		for i := 1; i < len(pv); i++ {
			bd, bj := math.Inf(1), i
			for j := i; j < len(pv); j++ {
				if x := g.d(pv[i-1], pv[j]); x < bd {
					bd, bj = x, j
				}
			}
			pv[i], pv[bj] = pv[bj], pv[i]
		}
		type pl struct {
			p int
			d float64
			i uint32
		}
		at := make([]pl, g.n)
		par(g.n, func(_, i int) {
			x := pl{0, math.Inf(1), uint32(i)}
			for k, p := range pv {
				if e := g.d(p, uint32(i)); e < x.d {
					x.p, x.d = k, e
				}
			}
			at[i] = x
		})
		slices.SortFunc(at, func(a, b pl) int { return cmp.Or(cmp.Compare(a.p, b.p), cmp.Compare(a.d, b.d), cmp.Compare(a.i, b.i)) })
		nv := make([][]float32, g.n)
		na := make([]float64, g.n)
		back := make([]uint32, g.n)
		for i, x := range at {
			nv[i] = vs[x.i]
			if aug != nil {
				na[i] = aug[x.i]
			}
			back[x.i] = uint32(i)
		}
		for _, l := range truth {
			for i := range l {
				l[i].id = back[l[i].id]
			}
		}
		for i := range ids {
			ids[i] = back[ids[i]]
		}
		if aug != nil {
			aug = na
		}
		vs = nv
		g = newG(vs, aug, *R, *slack, *alpha)
	}
	tl := time.Since(t0)
	t0 = time.Now()
	switch *entry {
	case "one":
		g.entry = ids[:1]
	case "sqrt":
		g.entry = ids[:np]
	case "levels":
		var mk func(g *G, ids []uint32)
		mk = func(g *G, ids []uint32) {
			k := len(ids) / 32
			if k < 32 {
				g.entry = ids[:min(len(ids), 32)]
				return
			}
			g.entry = ids[:k]
			sub := make([][]float32, k)
			var sa []float64
			for i, x := range g.entry {
				sub[i] = nil
				_ = x
			}
			u := &G{n: k, dim: g.dim, R: g.R, M: g.M, alpha: g.alpha, code: make([]byte, k*g.dim), lo: make([]float64, k), sc: make([]float64, k), sum: make([]float64, k), nrm: make([]float64, k)}
			for i, x := range g.entry {
				copy(u.c(uint32(i)), g.c(x))
				u.lo[i], u.sc[i], u.sum[i], u.nrm[i] = g.lo[x], g.sc[x], g.sum[x], g.nrm[x]
				if g.aug != nil {
					sa = append(sa, g.aug[x])
				}
			}
			u.aug = sa
			uid := make([]uint32, k)
			for i := range uid {
				uid[i] = uint32(i)
			}
			mk(u, uid)
			u.build(*efb, *capf)
			g.up = u
		}
		mk(g, ids)
	}
	g.build(*efb, *capf)
	tb := time.Since(t0)
	edges := 0
	for _, l := range g.adj {
		edges += len(l)
	}
	dl, fl := g.adjBytes()
	fmt.Printf("%s n=%d d=%d %s R=%d a=%.2f efb=%d cap=%g order=%s entry=%s | layout %.1fs build %.1fs deg %.1f unreached %d (fixed %d full %d) adj B/vertex delta %.1f flat %.1f | scan %.2fms\n", *name, g.n, d, *metric, *R, *alpha, *efb, *capf, *order, *entry, tl.Seconds(), tb.Seconds(), float64(edges)/float64(g.n), g.unreached(), fixed, full, float64(dl)/float64(g.n), float64(fl)/float64(g.n), scan.Seconds()*1e3)
	// queries are coded as vertices are, in an extra slot each
	qg := newG(qs, nil, 1, 1, 1)
	for _, ef := range []int{10, 20, 40, 80, 160, 320} {
		s := &scratch{seen: make([]uint32, g.n), pages: map[uint32]bool{}, apg: map[uint32]bool{}}
		hit, raw, pg, ap, pq := 0, 0, 0, 0, 0
		lat := make([]time.Duration, len(qs))
		for pass := range 2 {
			if pass == 1 {
				s.pages, s.apg = nil, nil
			}
			for i, q := range qs {
				if pass == 0 {
					clear(s.pages)
					clear(s.apg)
				}
				t := time.Now()
				qi := uint32(i)
				df := func(j uint32) float64 {
					dot := qg.lo[qi]*(float64(g.dim)*g.lo[j]+g.sc[j]*g.sum[j]) + qg.sc[qi]*(g.lo[j]*qg.sum[qi]+g.sc[j]*qg.dot(qi, g, j))
					if g.aug != nil {
						return -dot
					}
					return g.nrm[j] - 2*dot
				}
				g.search(df, ef, s, false)
				lat[i] = time.Since(t)
				if pass == 1 {
					for r, c := range s.beam {
						if r < K && slices.ContainsFunc(truth[i], func(x cand) bool { return x.id == c.id }) {
							raw++
						}
					}
					re := make([]cand, 0, ef)
					for _, c := range s.beam {
						for _, t := range g.twins[c.id] {
							if len(re) < ef {
								re = append(re, cand{id: t, d: exact(q, vs[t])})
							}
						}
						re = append(re, cand{id: c.id, d: exact(q, vs[c.id])})
					}
					slices.SortFunc(re, less)
					for _, c := range re[:min(K, len(re))] {
						if c.d <= truth[i][K-1].d {
							hit++
						}
					}
				} else {
					pg += len(s.pages)
					ap += len(s.apg)
					pq++
				}
			}
		}
		slices.Sort(lat)
		fmt.Printf("  ef %3d recall@10 %.4f (codes alone %.4f) dist %.0f p50 %.0fus p95 %.0fus code pages/16 %.0f adj pages/64 %.0f\n", ef, float64(hit)/float64(K*len(qs)), float64(raw)/float64(K*len(qs)), float64(s.dist)/float64(2*len(qs)),
			float64(lat[len(lat)/2].Nanoseconds())/1e3, float64(lat[len(lat)*95/100].Nanoseconds())/1e3, float64(pg)/float64(pq), float64(ap)/float64(pq))
	}
}
