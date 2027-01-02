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
func main() {
	es, n, L, skip := load(os.Args[1])
	if n != 3246 || L != 547 || len(es) != 66753 || skip != 910 {
		panic("source coverage")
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
	buckets := map[int]*bucket{}
	for v := range n {
		k := bits.Len64(sum(in[v]))*65 + bits.Len64(sum(out[v]))
		group[v] = k
		x := buckets[k]
		if x == nil {
			x = &bucket{in: freq{}, out: freq{}}
			buckets[k] = x
		}
		x.n++
		add(x.in, in[v])
		add(x.out, out[v])
	}
	var base []byte
	var keys []int
	for k := range buckets {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		x := buckets[k]
		base = binary.AppendUvarint(base, uint64(k))
		base = binary.AppendUvarint(base, x.n)
		base = frequencies(base, x.in)
		base = frequencies(base, x.out)
	}
	var z zipper
	var descriptorRaw, descriptorZip uint64
	descriptorRaw = uint64(len(base))
	packed := z.zip(base)
	if !bytes.Equal(unzip(packed), base) {
		panic("base compression")
	}
	descriptorZip = uint64(len(packed))
	var sizes [3]receipt
	var positive, checks uint64
	st := time.Now()
	for l, edges := range by {
		exact := make([]uint64, L*L)
		mids := map[pair]*mid{}
		for _, e := range edges {
			for a, x := range in[e.a] {
				for b, y := range out[e.b] {
					exact[a*L+b] += x * y
				}
			}
			k := pair{group[e.a], group[e.b]}
			v := mids[k]
			if v == nil {
				v = &mid{in: freq{}, out: freq{}}
				mids[k] = v
			}
			v.n++
			add(v.in, in[e.a])
			add(v.out, out[e.b])
		}
		var a []entry
		for k, v := range exact {
			if v != 0 {
				a = append(a, entry{k, v})
			}
		}
		positive += uint64(len(a))
		var ps []pair
		for k := range mids {
			ps = append(ps, k)
		}
		slices.SortFunc(ps, func(a, b pair) int {
			if a.a != b.a {
				return a.a - b.a
			}
			return a.b - b.b
		})
		var side []byte
		for _, k := range ps {
			x := mids[k]
			side = binary.AppendUvarint(side, uint64(k.a))
			side = binary.AppendUvarint(side, uint64(k.b))
			side = binary.AppendUvarint(side, x.n)
			side = frequencies(side, x.in)
			side = frequencies(side, x.out)
		}
		descriptorRaw += uint64(len(side) + 24)
		packed := z.zip(side)
		if !bytes.Equal(unzip(packed), side) {
			panic("conditional compression")
		}
		descriptorZip += uint64(len(packed) + 24)
		rng := rand.New(rand.NewPCG(uint64(l)+653, 0xf4bca1))
		qs := make([]int, 0, 128)
		for range 64 {
			qs = append(qs, rng.IntN(L*L))
		}
		for range 64 {
			if len(a) > 0 {
				qs = append(qs, a[rng.IntN(len(a))].k)
			}
		}
		for i, width := range []int{128, 512, 2048} {
			var frames []frame
			rec := &sizes[i]
			rec.meta += 24
			for off := 0; off < len(a); off += width {
				v := a[off:min(off+width, len(a))]
				raw := enc(v)
				p := z.zip(raw)
				if !slices.Equal(dec(raw, len(v)), v) || !slices.Equal(dec(unzip(p), len(v)), v) {
					panic("full exact frame decode")
				}
				frames = append(frames, frame{v[0].k, v[len(v)-1].k, len(v), raw, p})
				rec.raw += uint64(len(raw))
				rec.zip += uint64(len(p))
				rec.meta += 24
				rec.rows += uint64(len(v))
			}
			for _, k := range qs {
				at, _ := slices.BinarySearchFunc(frames, k, func(f frame, k int) int {
					if f.last < k {
						return -1
					}
					if f.first > k {
						return 1
					}
					return 0
				})
				rec.queries++
				if at >= len(frames) || frames[at].first > k || frames[at].last < k {
					rec.empty++
					if exact[k] != 0 {
						panic("missing directory entry")
					}
					continue
				}
				f := frames[at]
				v := dec(unzip(f.zip), f.n)
				j, ok := slices.BinarySearchFunc(v, k, func(e entry, k int) int { return e.k - k })
				var value uint64
				if ok {
					value = v[j].n
				}
				if value != exact[k] {
					panic("selected exact count")
				}
				rec.qRaw += uint64(len(f.raw))
				rec.qZip += uint64(len(f.zip))
				rec.qRows += uint64(f.n)
			}
		}
		// Independent exact dynamic path check per middle label (same source, separate formulation).
		x, y := make([]uint64, n), make([]uint64, n)
		u, v := rng.IntN(L), rng.IntN(L)
		for _, e := range by[u] {
			x[e.b]++
		}
		for _, e := range edges {
			y[e.b] += x[e.a]
		}
		var want uint64
		for _, e := range by[v] {
			want += y[e.a]
		}
		if want != exact[u*L+v] {
			panic("independent path check")
		}
		checks++
	}
	if positive != 6116704 || checks != 547 {
		panic("coverage")
	}
	fmt.Printf("actual labels%d vertices%d edges%d positive%d independentChecks%d conditionalRaw%d conditionalFlate%d wallNs%d\n", L, n, len(es), positive, checks, descriptorRaw+24, descriptorZip+24, time.Since(st).Nanoseconds())
	for i, w := range []int{128, 512, 2048} {
		r := sizes[i]
		fmt.Printf("width%d rows%d metadata%d rawTotal%d flateTotal%d selectedQueries%d noPayload%d selectedRawBytes%d selectedFlateBytes%d selectedDecodedRows%d exact\n", w, r.rows, r.meta, r.raw+r.meta, r.zip+r.meta, r.queries, r.empty, r.qRaw, r.qZip, r.qRows)
	}
}
