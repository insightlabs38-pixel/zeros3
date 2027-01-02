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

type deg [4]uint64
type bucket struct {
	n       uint64
	in, out deg
}
type middle struct {
	n       uint64
	in, out deg
}
type statskey struct{ a, b, l int }
type estimate struct {
	errors                                     []float64
	under, zeroExact, falseZero, falsePositive int
}

func (e *estimate) add(w uint64, p float64) {
	if w == 0 {
		if p == 0 {
			e.zeroExact++
		} else {
			e.falsePositive++
		}
		return
	}
	if p == 0 {
		e.falseZero++
		p = 1
	}
	if p < float64(w) {
		e.under++
	}
	q := math.Max(float64(w)/math.Max(p, 1), p/float64(w))
	e.errors = append(e.errors, q)
}
func (e *estimate) report(n string) {
	slices.Sort(e.errors)
	fmt.Printf("%s count=%d q50=%.4f q95=%.4f worst=%.4f underestimate=%d exactZero=%d falseZero=%d falsePositive=%d\n", n, len(e.errors), e.errors[len(e.errors)/2], e.errors[len(e.errors)*95/100], e.errors[len(e.errors)-1], e.under, e.zeroExact, e.falseZero, e.falsePositive)
}
func main() {
	gs := load(os.Args[1])
	var all [2][4]estimate
	for j, g := range gs {
		n := len(g.ids)
		at := make(map[uint32]int, n)
		for i, id := range g.ids {
			at[id] = i
		}
		in, out := make([]deg, n), make([]deg, n)
		for _, e := range g.edges {
			l := int(e.typ) + 1
			out[at[e.a]][l]++
			in[at[e.b]][l]++
		}
		var exact2 [4][4]uint64
		var exact3 [4][4][4]uint64
		for v := range n {
			for a := range 4 {
				for b := range 4 {
					exact2[a][b] += in[v][a] * out[v][b]
				}
			}
		}
		for _, e := range g.edges {
			u, v, l := at[e.a], at[e.b], int(e.typ)+1
			for a := range 4 {
				for b := range 4 {
					exact3[a][l][b] += in[u][a] * out[v][b]
				}
			}
		}
		// Independent dynamic propagation over original ordered edge rows, with explicit end sums.
		for a := range 4 {
			x := make([]uint64, n)
			for _, e := range g.edges {
				if int(e.typ)+1 == a {
					x[at[e.b]]++
				}
			}
			for l := range 4 {
				y := make([]uint64, n)
				for _, e := range g.edges {
					if int(e.typ)+1 == l {
						y[at[e.b]] += x[at[e.a]]
					}
				}
				var total uint64
				for _, z := range y {
					total += z
				}
				if total != exact2[a][l] {
					panic("two-step oracle")
				}
				var last deg
				for _, e := range g.edges {
					last[int(e.typ)+1] += y[at[e.a]]
				}
				if last != exact3[a][l] {
					panic("three-step oracle")
				}
			}
		}
		for mode := range 4 {
			group := make([]int, n)
			buckets := map[int]bucket{}
			for v := range n {
				var d1, d2 uint64
				for k := range 4 {
					d1 += in[v][k]
					d2 += out[v][k]
				}
				k := 0
				if mode == 1 {
					k = bits.Len64(d1 + d2)
				} else if mode >= 2 {
					k = bits.Len64(d1)*65 + bits.Len64(d2)
				}
				group[v] = k
				b := buckets[k]
				b.n++
				for a := range 4 {
					b.in[a] += in[v][a]
					b.out[a] += out[v][a]
				}
				buckets[k] = b
			}
			m := map[statskey]middle{}
			for _, e := range g.edges {
				u, v, l := at[e.a], at[e.b], int(e.typ)+1
				k := statskey{group[u], group[v], l}
				z := m[k]
				z.n++
				for a := range 4 {
					z.in[a] += in[u][a]
					z.out[a] += out[v][a]
				}
				m[k] = z
			}
			var p2 [4][4]float64
			var p3 [4][4][4]float64
			for _, v := range buckets {
				for a := range 4 {
					for b := range 4 {
						p2[a][b] += float64(v.in[a]) * float64(v.out[b]) / float64(v.n)
					}
				}
			}
			for k, z := range m {
				for a := range 4 {
					for b := range 4 {
						if mode == 3 {
							p3[a][k.l][b] += float64(z.in[a]) * float64(z.out[b]) / float64(z.n)
						} else {
							u, v := buckets[k.a], buckets[k.b]
							p3[a][k.l][b] += float64(z.n) * float64(u.in[a]) / float64(u.n) * float64(v.out[b]) / float64(v.n)
						}
					}
				}
			}
			for a := range 4 {
				for b := range 4 {
					all[0][mode].add(exact2[a][b], p2[a][b])
					for l := range 4 {
						all[1][mode].add(exact3[a][l][b], p3[a][l][b])
					}
				}
			}
			// A simple fixed framing estimate: explicit key, count, 8 uint64 marginals; no compression claimed.
			fmt.Printf("window=%03d %s source=%x mode=%d vertices=%d edges=%d buckets=%d middle=%d fixedBytes=%d oracle=exact\n", j, g.name, g.sha, mode, n, len(g.edges), len(buckets), len(m), len(buckets)*76+len(m)*84)
		}
	}
	for i := range 2 {
		for j := range 4 {
			all[i][j].report(fmt.Sprintf("hops%d mode%d", i+2, j))
		}
	}
}
