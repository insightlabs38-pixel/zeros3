package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/bits"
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
func mul(a, b uint64) uint64 { hi, lo := bits.Mul64(a, b); return hi<<1 | lo>>63 }
func norm(x []uint64) {
	var n uint64
	for _, v := range x {
		if v > one-n {
			panic("mass overflow")
		}
		n += v
	}
	if n != one {
		panic(fmt.Sprint("mass ", n))
	}
}
func uniform(x []uint64, amount uint64) {
	q, r := amount/uint64(len(x)), amount%uint64(len(x))
	for i := range x {
		x[i] += q
		if uint64(i) < r {
			x[i]++
		}
	}
}
func cold(n int) []uint64 { x := make([]uint64, n); uniform(x, one); return x }
func project(old graph, prior []uint64, cur graph, policy int) ([]uint64, int) {
	norm(prior)
	x := make([]uint64, len(cur.ids))
	keep := make([]int, 0, len(cur.ids))
	var mass uint64
	for i, j := 0, 0; i < len(old.ids) && j < len(cur.ids); {
		if old.ids[i] < cur.ids[j] {
			i++
		} else if old.ids[i] > cur.ids[j] {
			j++
		} else {
			x[j] = prior[i]
			keep = append(keep, j)
			mass += prior[i]
			i++
			j++
		}
	}
	if len(keep) == 0 {
		return cold(len(x)), 0
	}
	if policy == 0 {
		uniform(x, one-mass)
	} else {
		// Reserve a uniform prior for newly observed vertices and rescale old
		// overlap to the remaining mass, with a deterministic integer remainder.
		newCount := len(x) - len(keep)
		each := one / uint64(len(x))
		target := one - uint64(newCount)*each
		if mass == 0 {
			return cold(len(x)), len(keep)
		}
		k := 0
		var sum uint64
		for j := range x {
			if k < len(keep) && keep[k] == j {
				hi, lo := bits.Mul64(x[j], target)
				q, _ := bits.Div64(hi, lo, mass)
				x[j] = q
				k++
			} else {
				x[j] = each
			}
			sum += x[j]
		}
		if sum > one {
			panic("scale")
		}
		left := one - sum
		if left > uint64(len(keep)) {
			panic("scale remainder")
		}
		for _, j := range keep[:int(left)] {
			x[j]++
		}
	}
	norm(x)
	return x, len(keep)
}
func up(hi, lo uint64) float64 {
	return math.Nextafter((float64(hi)*(1<<64)+float64(lo))/float64(one), math.Inf(1))
}
func l1(a, b []uint64) float64 {
	var hi, lo uint64
	for i, v := range a {
		var c uint64
		lo, c = bits.Add64(lo, max(v, b[i])-min(v, b[i]), 0)
		hi += c
	}
	return up(hi, lo)
}

type outcome struct {
	x             []uint64
	rounds        int
	bound, change float64
	ns            int64
}

func rank(g graph, x []uint64, tol, damp float64) outcome {
	norm(x)
	x = slices.Clone(x)
	y := make([]uint64, len(x))
	d := uint64(damp * float64(one))
	wrong := 2*uint64(len(g.edges)) + 4*uint64(len(g.ids))
	rest := 1 - damp
	st := time.Now()
	for it := 1; it <= 1000; it++ {
		clear(y)
		var in uint64
		for v, a := range x {
			n := g.off[v+1] - g.off[v]
			if n == 0 {
				continue
			}
			give := mul(a, d) / uint64(n)
			for _, to := range g.to[g.off[v]:g.off[v+1]] {
				y[to] += give
			}
			in += give * uint64(n)
		}
		if in > one {
			panic("step mass")
		}
		uniform(y, one-in)
		norm(y)
		diff := l1(x, y)
		bound := math.Nextafter((damp*diff+up(0, wrong))/rest, math.Inf(1)) * (1 + 0x1p-50)
		x, y = y, x
		if bound <= tol {
			return outcome{x, it, bound, diff, time.Since(st).Nanoseconds()}
		}
	}
	panic("tolerance")
}
func overlap(a, b []triple) int {
	n := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		c := cmpT(a[i], b[j])
		if c < 0 {
			i++
		} else if c > 0 {
			j++
		} else {
			n++
			i++
			j++
		}
	}
	return n
}

type deltaOut struct {
	o                                outcome
	visits, changed, skips, maxStale uint64
}

func deltaRank(g graph, start []uint64, tol, damp float64, approx bool) deltaOut {
	norm(start)
	x := slices.Clone(start)
	y := make([]uint64, len(x))
	sent := make([]uint64, len(x))
	incoming := make([]uint64, len(x))
	d := uint64(damp * float64(one))
	wrong := 2*uint64(len(g.edges)) + 4*uint64(len(g.ids))
	rest := 1 - damp
	var cut uint64
	if approx {
		cut = uint64(tol*rest*float64(one)/8) / uint64(len(x))
	}
	st := time.Now()
	var out deltaOut
	for it := 1; it <= 1000; it++ {
		var stale uint64
		for v, z := range x {
			n := g.off[v+1] - g.off[v]
			if n == 0 {
				continue
			}
			want := mul(z, d) / uint64(n)
			old := sent[v]
			if want == old {
				out.skips++
				continue
			}
			ad := max(want, old) - min(want, old)
			mass := ad * uint64(n)
			if mass <= cut {
				stale += mass
				out.skips++
				continue
			}
			for _, u := range g.to[g.off[v]:g.off[v+1]] {
				if want > old {
					if incoming[u] > one-ad {
						panic("incoming overflow")
					}
					incoming[u] += ad
				} else {
					if incoming[u] < ad {
						panic("incoming underflow")
					}
					incoming[u] -= ad
				}
			}
			sent[v] = want
			out.visits += uint64(n)
			out.changed++
		}
		out.maxStale = max(out.maxStale, stale)
		var total uint64
		for j, v := range incoming {
			if v > one-total {
				panic("total outgoing mass")
			}
			total += v
			y[j] = v
		}
		uniform(y, one-total)
		norm(y)
		diff := l1(x, y)
		// Each stale edge changes a recipient by at most its absolute stale
		// Q63 mass. Redistribution may change as much again. Add both to the
		// native standard rounding bound, then certify y by contraction.
		bound := math.Nextafter((damp*diff+up(0, wrong+2*stale))/rest, math.Inf(1)) * (1 + 0x1p-50)
		x, y = y, x
		if bound <= tol {
			out.o = outcome{x, it, bound, diff, time.Since(st).Nanoseconds()}
			return out
		}
	}
	panic("delta did not converge")
}
func main() {
	gs := load(os.Args[1])
	var prev []uint64
	for i, g := range gs {
		initial := cold(len(g.ids))
		if i > 0 {
			initial, _ = project(gs[i-1], prev, g, 1)
		}
		ordinary := rank(g, initial, 1e-6, .85)
		exact := deltaRank(g, initial, 1e-6, .85, false)
		approx := deltaRank(g, initial, 1e-6, .85, true)
		if ordinary.rounds != exact.o.rounds || !slices.Equal(ordinary.x, exact.o.x) {
			panic("exact delta bits/rounds")
		}
		if l1(ordinary.x, approx.o.x) > ordinary.bound+approx.o.bound+1e-15 {
			panic("approx certificate")
		}
		tight := false
		var dist float64
		if i%4 == 0 || i == len(gs)-1 {
			tight = true
			t := rank(g, cold(len(g.ids)), 1e-11, .85)
			dist = l1(t.x, approx.o.x)
			if dist > t.bound+approx.o.bound+1e-15 {
				panic("independent tight proof")
			}
		}
		fmt.Printf("i%d %s vertices%d edges%d ordinaryRounds%d exactRounds%d approxRounds%d ordinaryVisits%d exactVisits%d approxVisits%d exactChanged%d approxChanged%d approxSkipped%d maxStale%d ordinaryBound%.9g approxBound%.9g exactBitsyes ordinaryNs%d exactNs%d approxNs%d tight%t tightL1%.9g exactMassyes\n", i, g.name, len(g.ids), len(g.edges), ordinary.rounds, exact.o.rounds, approx.o.rounds, uint64(ordinary.rounds)*uint64(len(g.edges)), exact.visits, approx.visits, exact.changed, approx.changed, approx.skips, approx.maxStale, ordinary.bound, approx.o.bound, ordinary.ns, exact.o.ns, approx.o.ns, tight, dist)
		prev = ordinary.x
	}
}
