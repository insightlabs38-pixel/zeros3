package main

import (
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
func main() {
	es, n, L, skip := load(os.Args[1])
	if n != 3246 || L != 547 || len(es) != 66753 || skip != 910 {
		panic("exact source coverage")
	}
	fmt.Printf("real source vertices%d labels%d edges%d omitted%d\n", n, L, len(es), skip)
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
	var group [3][]int
	var buckets [3]map[int]*bucket
	var sizes [4]uint64
	for mode := range 3 {
		group[mode] = make([]int, n)
		buckets[mode] = map[int]*bucket{}
		for v := range n {
			a, b := sum(in[v]), sum(out[v])
			k := 0
			if mode == 1 {
				k = bits.Len64(a + b)
			} else if mode == 2 {
				k = bits.Len64(a)*65 + bits.Len64(b)
			}
			group[mode][v] = k
			x := buckets[mode][k]
			if x == nil {
				x = &bucket{in: freq{}, out: freq{}}
				buckets[mode][k] = x
			}
			x.n++
			add(x.in, in[v])
			add(x.out, out[v])
		}
		for _, x := range buckets[mode] {
			sizes[mode] += uint64(12 + 10*(len(x.in)+len(x.out)))
		}
	}
	sizes[3] = sizes[2]
	exact2 := make([]uint64, L*L)
	for v := range n {
		for a, x := range in[v] {
			for b, y := range out[v] {
				exact2[a*L+b] += x * y
			}
		}
	}
	nz2 := 0
	for _, v := range exact2 {
		if v > 0 {
			nz2++
		}
	}
	var results [4][2]metric
	var positives, work uint64
	var checks int
	st := time.Now()
	for l, edges := range by {
		exact := make([]uint64, L*L)
		for _, e := range edges {
			for a, x := range in[e.a] {
				for b, y := range out[e.b] {
					exact[a*L+b] += x * y
					work++
				}
			}
		}
		var mids [3]map[pair]*mid
		for mode := range 3 {
			mids[mode] = map[pair]*mid{}
			for _, e := range edges {
				k := pair{group[mode][e.a], group[mode][e.b]}
				z := mids[mode][k]
				if z == nil {
					z = &mid{in: freq{}, out: freq{}}
					mids[mode][k] = z
				}
				z.n++
				if mode == 2 {
					add(z.in, in[e.a])
					add(z.out, out[e.b])
				}
			}
			sizes[mode] += uint64(18 * len(mids[mode]))
		}
		for _, z := range mids[2] {
			sizes[3] += uint64(18 + 10*(len(z.in)+len(z.out)))
		}
		q := func(a, b, cohort int) {
			want := exact[a*L+b]
			for mode := range 4 {
				var p float64
				m := mode
				if m == 3 {
					m = 2
				}
				for k, z := range mids[m] {
					if mode == 3 {
						p += float64(z.in[a]) * float64(z.out[b]) / float64(z.n)
					} else {
						u, v := buckets[m][k.a], buckets[m][k.b]
						p += float64(z.n) * float64(u.in[a]) / float64(u.n) * float64(v.out[b]) / float64(v.n)
					}
				}
				results[mode][cohort].add(want, p)
			}
		}
		rng := rand.New(rand.NewPCG(uint64(l)+653, 0xf4bca1))
		for i := 0; i < 256; i++ {
			q(rng.IntN(L), rng.IntN(L), 0)
		}
		for a := range L {
			for b := range L {
				v := exact[a*L+b]
				if v > 0 {
					positives++
					if (uint64(a)*0x9e3779b185ebca87^uint64(b)*0xc2b2ae3d27d4eb4f^uint64(l)*0x165667b19e3779f9)&1023 == 0 {
						q(a, b, 1)
					}
				}
			}
		}
		// Independent two intermediate propagation vectors, exact representative query per middle type.
		a, b := rng.IntN(L), rng.IntN(L)
		x, y := make([]uint64, n), make([]uint64, n)
		for _, e := range by[a] {
			x[e.b]++
		}
		for _, e := range edges {
			y[e.b] += x[e.a]
		}
		var want uint64
		for _, e := range by[b] {
			want += y[e.a]
		}
		if want != exact[a*L+b] {
			panic("independent exact oracle")
		}
		checks++
		// Every nonzero counts oracle: sum over all final label counts via edge propagation on untyped ends.
		var total, independent uint64
		for _, v := range exact {
			total += v
		}
		for _, e := range edges {
			independent += sum(in[e.a]) * sum(out[e.b])
		}
		if total != independent {
			panic("all-label aggregate oracle")
		}
	}
	fmt.Printf("exact2 nonzero%d fixed12B%d exact3 nonzero%d fixed14B%d dense3B%d work%d independentChecks%d wallNs%d\n", nz2, nz2*12, positives, positives*14, uint64(L)*uint64(L)*uint64(L)*8, work, checks, time.Since(st).Nanoseconds())
	for mode := range 4 {
		fmt.Printf("descriptor mode%d fixedBytes%d\n", mode, sizes[mode])
		for cohort := range 2 {
			results[mode][cohort].report(fmt.Sprintf("mode%d cohort%d", mode, cohort))
		}
	}
}
