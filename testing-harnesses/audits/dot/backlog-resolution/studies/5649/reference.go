package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"time"
)

type arc struct{ a, b, l int }
type freq map[int]uint64
type bucket struct {
	n       uint64
	in, out freq
}
type pair struct{ a, b int }
type mid struct {
	n       uint64
	in, out freq
}
type metric struct {
	q                               []float64
	zero, falsePos, falseNeg, under int
}

func (m *metric) add(a uint64, b float64) {
	if a == 0 {
		if b == 0 {
			m.zero++
		} else {
			m.falsePos++
		}
		return
	}
	if b == 0 {
		m.falseNeg++
	}
	if b < float64(a) {
		m.under++
	}
	m.q = append(m.q, math.Max(float64(a)/math.Max(1, b), math.Max(1, b)/float64(a)))
}
func (m *metric) report(name string) {
	slices.Sort(m.q)
	n := len(m.q)
	if n == 0 {
		panic("empty positive sample")
	}
	fmt.Printf("%s positive%d zero%d falsePositive%d falseNegative%d under%d q50%.4f q95%.4f worst%.4f\n", name, n, m.zero, m.falsePos, m.falseNeg, m.under, m.q[n/2], m.q[n*95/100], m.q[n-1])
}
func load(p string) ([]arc, int, int, int) {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = 9
	var ar []arc
	ids, ls := map[int]int{}, map[int]int{}
	seen := map[arc]bool{}
	skip := 0
	for {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		a, e1 := strconv.Atoi(v[3])
		b, e2 := strconv.Atoi(v[5])
		l, e3 := strconv.Atoi(v[1])
		h, e4 := strconv.Atoi(v[7])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || a == b || h != 0 {
			skip++
			continue
		}
		for _, v := range []int{a, b} {
			if _, ok := ids[v]; !ok {
				ids[v] = len(ids)
			}
		}
		if _, ok := ls[l]; !ok {
			ls[l] = len(ls)
		}
		x := arc{ids[a], ids[b], ls[l]}
		if seen[x] {
			panic("duplicate actual route typed tuple")
		}
		seen[x] = true
		ar = append(ar, x)
	}
	return ar, len(ids), len(ls), skip
}
func add(dst, src freq) {
	for k, v := range src {
		dst[k] += v
	}
}
func sum(f freq) (n uint64) {
	for _, v := range f {
		n += v
	}
	return
}

type entry struct {
	k int
	n uint64
}
type frame struct {
	first, last, n int
	raw, zip       []byte
}
type receipt struct{ raw, zip, meta, rows, qRaw, qZip, qRows, queries, empty uint64 }

func enc(a []entry) []byte {
	var b []byte
	last := -1
	for _, e := range a {
		if e.k <= last || e.n == 0 {
			panic("unique order")
		}
		b = binary.AppendUvarint(b, uint64(e.k-last))
		b = binary.AppendUvarint(b, e.n)
		last = e.k
	}
	return b
}
func dec(b []byte, n int) []entry {
	a := make([]entry, 0, n)
	last := -1
	for len(b) > 0 {
		x, k := binary.Uvarint(b)
		if k <= 0 || x == 0 || x > 1<<30 {
			panic("bad key")
		}
		b = b[k:]
		y, k := binary.Uvarint(b)
		if k <= 0 || y == 0 {
			panic("bad count")
		}
		b = b[k:]
		last += int(x)
		a = append(a, entry{last, y})
	}
	if len(a) != n {
		panic("bad cardinality")
	}
	return a
}

type zipper struct {
	b bytes.Buffer
	w *flate.Writer
}

func (z *zipper) zip(v []byte) []byte {
	z.b.Reset()
	if z.w == nil {
		w, e := flate.NewWriter(&z.b, flate.BestSpeed)
		if e != nil {
			panic(e)
		}
		z.w = w
	} else {
		z.w.Reset(&z.b)
	}
	if _, e := z.w.Write(v); e != nil {
		panic(e)
	}
	if e := z.w.Close(); e != nil {
		panic(e)
	}
	return slices.Clone(z.b.Bytes())
}
func unzip(v []byte) []byte {
	r := flate.NewReader(bytes.NewReader(v))
	b, e := io.ReadAll(r)
	if e != nil {
		panic(e)
	}
	if e = r.Close(); e != nil {
		panic(e)
	}
	return b
}
func frequencies(b []byte, f freq) []byte {
	ks := make([]int, 0, len(f))
	for k := range f {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	b = binary.AppendUvarint(b, uint64(len(ks)))
	last := -1
	for _, k := range ks {
		b = binary.AppendUvarint(b, uint64(k-last))
		b = binary.AppendUvarint(b, f[k])
		last = k
	}
	return b
}

type moments struct{ s, q uint64 }
type gm struct {
	n       uint64
	in, out map[int]moments
}

func mul(a, b uint64) uint64 {
	h, l := bits.Mul64(a, b)
	if h != 0 {
		panic("checked moment overflow")
	}
	return l
}
func plus(a, b uint64) uint64 {
	n, c := bits.Add64(a, b, 0)
	if c != 0 {
		panic("checked moment sum overflow")
	}
	return n
}
func cmp128(a, b, c, d uint64) int {
	if a < c {
		return -1
	}
	if a > c {
		return 1
	}
	if b < d {
		return -1
	}
	if b > d {
		return 1
	}
	return 0
}
func ceilSqrtProduct(a, b uint64) uint64 {
	if a == 0 || b == 0 {
		return 0
	}
	h, l := bits.Mul64(a, b)
	f := math.Sqrt(float64(a) * float64(b))
	if f >= float64(^uint64(0)) {
		panic("unrepresentable root")
	}
	s := uint64(f)
	for {
		hh, ll := bits.Mul64(s, s)
		if cmp128(hh, ll, h, l) >= 0 {
			break
		}
		s++
	}
	for s > 0 {
		hh, ll := bits.Mul64(s-1, s-1)
		if cmp128(hh, ll, h, l) < 0 {
			break
		}
		s--
	}
	return s
}
func accumulate(m map[int]moments, f freq) {
	for k, v := range f {
		x := m[k]
		x.s = plus(x.s, v)
		x.q = plus(x.q, mul(v, v))
		m[k] = x
	}
}
func varNumerator(n uint64, x moments) uint64 {
	a, b := mul(n, x.q), mul(x.s, x.s)
	if a < b {
		panic("negative variance")
	}
	return a - b
}
func interval(n uint64, x, y moments) (lo, hi uint64) {
	if n == 0 {
		panic("empty group")
	}
	p := mul(x.s, y.s)
	r := ceilSqrtProduct(varNumerator(n, x), varNumerator(n, y))
	if p > r {
		v := p - r
		lo = v / n
		if v%n != 0 {
			lo++
		}
	}
	hi = plus(p, r) / n
	return
}
func emit(b []byte, f map[int]moments) []byte {
	ks := make([]int, 0, len(f))
	for k := range f {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	b = binary.AppendUvarint(b, uint64(len(ks)))
	last := -1
	for _, k := range ks {
		x := f[k]
		b = binary.AppendUvarint(b, uint64(k-last))
		b = binary.AppendUvarint(b, x.s)
		b = binary.AppendUvarint(b, x.q)
		last = k
	}
	return b
}

type cov struct {
	total, positive, zeros, exact, zeroCert, positiveCert uint64
	ratio                                                 [4]uint64
	posRatio                                              [4]uint64
	maxWidth                                              uint64
}

func (c *cov) add(w, lo, hi uint64) {
	if lo > w || w > hi {
		panic(fmt.Sprintf("interval violation %d [%d,%d]", w, lo, hi))
	}
	c.total++
	if w > 0 {
		c.positive++
	} else {
		c.zeros++
	}
	if lo == hi {
		c.exact++
	}
	if hi == 0 {
		c.zeroCert++
	}
	if lo > 0 {
		c.positiveCert++
		for i, v := range [][2]uint64{{5, 4}, {2, 1}, {4, 1}, {8, 1}} {
			if mul(hi, v[1]) <= mul(lo, v[0]) {
				c.ratio[i]++
				if w > 0 {
					c.posRatio[i]++
				}
			}
		}
	}
	c.maxWidth = max(c.maxWidth, hi-lo)
}
func (c *cov) report(name string) {
	fmt.Printf("%s total%d positive%d zeros%d exact%d zeroCertified%d positiveCertified%d ratios%v positiveRatios%v maxWidth%d\n", name, c.total, c.positive, c.zeros, c.exact, c.zeroCert, c.positiveCert, c.ratio, c.posRatio, c.maxWidth)
}
func main() {
	es, n, L, skip := load(os.Args[1])
	if n != 3246 || L != 547 || len(es) != 66753 || skip != 910 {
		panic("source coverage")
	}
	// Exhaustively check small moment arrays including zero / perfect correlation and anti-correlation.
	for a := uint64(0); a < 5; a++ {
		for b := uint64(0); b < 5; b++ {
			for c := uint64(0); c < 5; c++ {
				for d := uint64(0); d < 5; d++ {
					x := moments{a + b, a*a + b*b}
					y := moments{c + d, c*c + d*d}
					lo, hi := interval(2, x, y)
					w := a*c + b*d
					if lo > w || w > hi {
						panic("small exact control")
					}
				}
			}
		}
	}
	in, out := make([]freq, n), make([]freq, n)
	for i := range n {
		in[i] = freq{}
		out[i] = freq{}
	}
	by := make([][]arc, L)
	for _, e := range es {
		in[e.b][e.l]++
		out[e.a][e.l]++
		by[e.l] = append(by[e.l], e)
	}
	group := make([]int, n)
	for v := range n {
		group[v] = bits.Len64(sum(in[v]))*65 + bits.Len64(sum(out[v]))
	}
	var z zipper
	var raw, zip uint64
	var covs [2]cov
	var checked int
	st := time.Now()
	for l, edges := range by {
		exact := make([]uint64, L*L)
		m := map[pair]*gm{}
		for _, e := range edges {
			for a, x := range in[e.a] {
				for b, y := range out[e.b] {
					exact[a*L+b] += x * y
				}
			}
			k := pair{group[e.a], group[e.b]}
			g := m[k]
			if g == nil {
				g = &gm{in: map[int]moments{}, out: map[int]moments{}}
				m[k] = g
			}
			g.n++
			accumulate(g.in, in[e.a])
			accumulate(g.out, out[e.b])
		}
		var ks []pair
		for k := range m {
			ks = append(ks, k)
		}
		slices.SortFunc(ks, func(a, b pair) int {
			if a.a != b.a {
				return a.a - b.a
			}
			return a.b - b.b
		})
		var desc []byte
		for _, k := range ks {
			g := m[k]
			desc = binary.AppendUvarint(desc, uint64(k.a))
			desc = binary.AppendUvarint(desc, uint64(k.b))
			desc = binary.AppendUvarint(desc, g.n)
			desc = emit(desc, g.in)
			desc = emit(desc, g.out)
		}
		p := z.zip(desc)
		if !bytes.Equal(unzip(p), desc) {
			panic("moment descriptor bytes")
		}
		raw += uint64(len(desc) + 24)
		zip += uint64(len(p) + 24)
		q := func(a, b, cohort int) {
			var lo, hi uint64
			for _, g := range m {
				u, v := interval(g.n, g.in[a], g.out[b])
				lo = plus(lo, u)
				hi = plus(hi, v)
			}
			covs[cohort].add(exact[a*L+b], lo, hi)
		}
		rng := rand.New(rand.NewPCG(uint64(l)+653, 0xf4bca1))
		for range 256 {
			q(rng.IntN(L), rng.IntN(L), 0)
		}
		for a := range L {
			for b := range L {
				if exact[a*L+b] > 0 && (uint64(a)*0x9e3779b185ebca87^uint64(b)*0xc2b2ae3d27d4eb4f^uint64(l)*0x165667b19e3779f9)&1023 == 0 {
					q(a, b, 1)
				}
			}
		}
		a, b := rng.IntN(L), rng.IntN(L)
		x, y := make([]uint64, n), make([]uint64, n)
		for _, e := range by[a] {
			x[e.b]++
		}
		for _, e := range edges {
			y[e.b] += x[e.a]
		}
		var w uint64
		for _, e := range by[b] {
			w += y[e.a]
		}
		if w != exact[a*L+b] {
			panic("independent path check")
		}
		checked++
	}
	fmt.Printf("actual sources one labels%d middleChecks%d smallChecks625 momentRaw%d momentFlate%d wallNs%d\n", L, checked, raw, zip, time.Since(st).Nanoseconds())
	covs[0].report("uniform")
	covs[1].report("positiveHash")
}
