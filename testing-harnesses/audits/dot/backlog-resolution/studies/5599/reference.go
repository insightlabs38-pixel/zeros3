package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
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

type comm5599 struct{ raw, sparse, dense, adaptive, items, visits, localBytes int64 }

func run5599(g graph, workers int, mode int) (outcome, comm5599) {
	x := cold(len(g.ids))
	y := make([]uint64, len(x))
	oracle := make([]uint64, len(x))
	d := uint64(.85 * float64(one))
	wrong := 2*uint64(len(g.edges)) + 4*uint64(len(g.ids))
	rng := rand.New(rand.NewPCG(5599, uint64(workers*10+mode)))
	parts := make([][]uint64, workers)
	msg := make([][]byte, workers)
	counts := make([]int, workers)
	for i := range parts {
		parts[i] = make([]uint64, len(x))
	}
	var c comm5599
	st := time.Now()
	for round := 1; round < 1000; round++ {
		clear(y)
		clear(oracle)
		for i := range parts {
			clear(parts[i])
			msg[i] = msg[i][:0]
			counts[i] = 0
		}
		var oracleMass uint64
		for v, z := range x {
			n := g.off[v+1] - g.off[v]
			if n == 0 {
				continue
			}
			give := mul(z, d) / uint64(n)
			own := v * workers / len(x)
			if mode == 1 {
				own = int(g.ids[v] % uint32(workers))
			}
			for _, to := range g.to[g.off[v]:g.off[v+1]] {
				oracle[to] += give
				parts[own][to] += give
				c.visits++
			}
			oracleMass += give * uint64(n)
		}
		for p, part := range parts {
			var previous int
			for v, z := range part {
				if z != 0 {
					msg[p] = binary.AppendUvarint(msg[p], uint64(v-previous))
					msg[p] = binary.AppendUvarint(msg[p], z)
					previous = v
					counts[p]++
				}
			}
			c.items += int64(counts[p])
			c.sparse += int64(len(msg[p]))
			c.dense += int64(len(x) * 8)
			c.adaptive += int64(min(len(msg[p]), len(x)*8))
		}
		// Local immutable serialized rank messages arrive in a randomized permutation.
		// Decode bounded destinations and integer contributions, verify all parts exactly once.
		var in uint64
		order := rng.Perm(workers)
		for _, p := range order {
			b := msg[p]
			v := 0
			for i := 0; i < counts[p]; i++ {
				delta, n := binary.Uvarint(b)
				if n <= 0 || delta > uint64(len(x)-1-v) || i > 0 && delta == 0 {
					panic("rank message index")
				}
				b = b[n:]
				v += int(delta)
				z, n := binary.Uvarint(b)
				if n <= 0 || z == 0 || z > one-in || z > one-y[v] {
					panic("rank message mass")
				}
				b = b[n:]
				y[v] += z
				in += z
			}
			if len(b) != 0 {
				panic("message trailing")
			}
		}
		if in != oracleMass || !slices.Equal(y, oracle) {
			panic("exact integer reduction")
		}
		uniform(y, one-in)
		uniform(oracle, one-oracleMass)
		if !slices.Equal(y, oracle) {
			panic("exact mass redistribution")
		}
		norm(y)
		diff := l1(x, y)
		bound := math.Nextafter((.85*diff+up(0, wrong))/.15, math.Inf(1)) * (1 + 0x1p-50)
		x, y = y, x
		if bound <= 1e-7 {
			c.raw = c.visits * 12
			c.localBytes = int64(workers * len(x) * 8)
			return outcome{x, round, bound, diff, time.Since(st).Nanoseconds()}, c
		}
	}
	panic("tolerance")
}
func main() {
	gs := load(os.Args[1])
	for _, i := range []int{0, 19, 40, 61, 80, 101, 121} {
		g := gs[i]
		expected := rank(g, cold(len(g.ids)), 1e-7, .85)
		for _, p := range []int{2, 4, 8, 16} {
			for mode := 0; mode < 2; mode++ {
				r, c := run5599(g, p, mode)
				if !slices.Equal(r.x, expected.x) || r.rounds != expected.rounds || math.Abs(r.bound-expected.bound) > 1e-15 {
					panic("final rank")
				}
				fmt.Printf("source%s workers%d mode%d rounds%d visits%d raw%d items%d sparse%d dense%d adaptive%d localBytes%d ns%d bound%.10g exact=yes\n", g.name, p, mode, r.rounds, c.visits, c.raw, c.items, c.sparse, c.dense, c.adaptive, c.localBytes, r.ns, r.bound)
			}
		}
	}
}
