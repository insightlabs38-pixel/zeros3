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

type posting struct {
	v int
	n uint64
}
type adjacency struct {
	rows   []arc
	bounds map[int][2]int
}

func makeAdj(rows []arc, reverse bool) adjacency {
	v := slices.Clone(rows)
	key := func(e arc) int {
		if reverse {
			return e.b
		}
		return e.a
	}
	other := func(e arc) int {
		if reverse {
			return e.a
		}
		return e.b
	}
	slices.SortFunc(v, func(a, b arc) int {
		if key(a) != key(b) {
			return key(a) - key(b)
		}
		return other(a) - other(b)
	})
	m := map[int][2]int{}
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && key(v[j]) == key(v[i]) {
			j++
		}
		m[key(v[i])] = [2]int{i, j}
		i = j
	}
	return adjacency{v, m}
}
func edgeBytes(a adjacency, reverse bool) []byte {
	var b []byte
	lastK, lastV := -1, -1
	for _, e := range a.rows {
		k, v := e.a, e.b
		if reverse {
			k, v = v, k
		}
		if k != lastK {
			b = binary.AppendUvarint(b, uint64(k-lastK))
			lastK, lastV = k, -1
		} else {
			b = append(b, 0)
		}
		b = binary.AppendUvarint(b, uint64(v-lastV))
		lastV = v
	}
	return b
}
func verifyEdges(raw []byte, a adjacency, reverse bool) {
	k, v := -1, -1
	for _, e := range a.rows {
		x, n := binary.Uvarint(raw)
		if n <= 0 {
			panic("edge delta")
		}
		raw = raw[n:]
		if x != 0 {
			k += int(x)
			v = -1
		}
		y, n := binary.Uvarint(raw)
		if n <= 0 || y == 0 {
			panic("neighbor delta")
		}
		raw = raw[n:]
		v += int(y)
		if reverse {
			if k != e.b || v != e.a {
				panic("reverse edge")
			}
		} else if k != e.a || v != e.b {
			panic("forward edge")
		}
	}
	if len(raw) != 0 {
		panic("trailing")
	}
}

type work struct {
	scan, probes, edges, queries, forward, reverse uint64
	nsScan, nsPolicy                               int64
}

func main() {
	es, n, L, skip := load(os.Args[1])
	if n != 3246 || L != 547 || len(es) != 66753 || skip != 910 {
		panic("actual source")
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
	ip, op := make([][]posting, L), make([][]posting, L)
	for v := range n {
		for k, x := range in[v] {
			ip[k] = append(ip[k], posting{v, x})
		}
		for k, x := range out[v] {
			op[k] = append(op[k], posting{v, x})
		}
	}
	var z zipper
	var degreeRaw, degreeZip uint64
	for _, ps := range [][][]posting{ip, op} {
		for _, p := range ps {
			var raw []byte
			last := -1
			for _, x := range p {
				raw = binary.AppendUvarint(raw, uint64(x.v-last))
				raw = binary.AppendUvarint(raw, x.n)
				last = x.v
			}
			zip := z.zip(raw)
			if !bytes.Equal(unzip(zip), raw) {
				panic("degree bytes")
			}
			degreeRaw += uint64(len(raw) + 24)
			degreeZip += uint64(len(zip) + 24)
		}
	}
	var forwardRaw, forwardZip, reverseRaw, reverseZip uint64
	var w [2]work
	for l, edges := range by {
		exact := make([]uint64, L*L)
		for _, e := range edges {
			for a, x := range in[e.a] {
				for b, y := range out[e.b] {
					exact[a*L+b] += x * y
				}
			}
		}
		a, b := makeAdj(edges, false), makeAdj(edges, true)
		r := edgeBytes(a, false)
		p := z.zip(r)
		verifyEdges(unzip(p), a, false)
		forwardRaw += uint64(len(r) + 24)
		forwardZip += uint64(len(p) + 24)
		r = edgeBytes(b, true)
		p = z.zip(r)
		verifyEdges(unzip(p), b, true)
		reverseRaw += uint64(len(r) + 24)
		reverseZip += uint64(len(p) + 24)
		q := func(i, j, cohort int) {
			m := &w[cohort]
			want := exact[i*L+j]
			var direct, policy uint64
			m.queries++
			t := time.Now()
			for _, e := range edges {
				direct += in[e.a][i] * out[e.b][j]
			}
			m.nsScan += time.Since(t).Nanoseconds()
			m.scan += uint64(len(edges))
			t = time.Now()
			if len(ip[i]) < len(edges)/4 && len(ip[i]) <= len(op[j]) {
				m.forward++
				for _, v := range ip[i] {
					m.probes++
					x, ok := a.bounds[v.v]
					if !ok {
						continue
					}
					for _, e := range a.rows[x[0]:x[1]] {
						policy += v.n * out[e.b][j]
						m.edges++
					}
				}
			} else if len(op[j]) < len(edges)/4 {
				m.reverse++
				for _, v := range op[j] {
					m.probes++
					x, ok := b.bounds[v.v]
					if !ok {
						continue
					}
					for _, e := range b.rows[x[0]:x[1]] {
						policy += in[e.a][i] * v.n
						m.edges++
					}
				}
			} else {
				for _, e := range edges {
					policy += in[e.a][i] * out[e.b][j]
					m.edges++
				}
			}
			m.nsPolicy += time.Since(t).Nanoseconds()
			if direct != want || policy != want {
				panic("exact count")
			}
		}
		rng := rand.New(rand.NewPCG(uint64(l)+653, 0xf4bca1))
		for range 256 {
			q(rng.IntN(L), rng.IntN(L), 0)
		}
		for i := range L {
			for j := range L {
				if exact[i*L+j] > 0 && (uint64(i)*0x9e3779b185ebca87^uint64(j)*0xc2b2ae3d27d4eb4f^uint64(l)*0x165667b19e3779f9)&1023 == 0 {
					q(i, j, 1)
				}
			}
		}
	}
	fmt.Printf("actual labels%d degreeRaw%d degreeZip%d forwardRaw%d forwardZip%d reverseRaw%d reverseZip%d fullZip%d\n", L, degreeRaw, degreeZip, forwardRaw, forwardZip, reverseRaw, reverseZip, degreeZip+forwardZip+reverseZip)
	for i, m := range w {
		fmt.Printf("cohort%d queries%d directEdges%d policyProbes%d policyEdges%d forwardQueries%d reverseQueries%d directNs%d policyNs%d exact\n", i, m.queries, m.scan, m.probes, m.edges, m.forward, m.reverse, m.nsScan, m.nsPolicy)
	}
}
