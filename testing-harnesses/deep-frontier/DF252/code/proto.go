//go:build ignore

// DF252 prototype: what a question reads, by architecture, before anything was written into the engine. Access traces over the incumbent's own
// graph (TestDF252Dump) and over clusters with boundary copies, same corpora, same questions; truth by brute force. Counts, no store.
//
//	go run proto.go IN SET QUERIES
package main

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	base, query [][]float32
	dim         int
	truth       [][]uint32
	sphere      bool // centres of unit length, for cosine
)

func read(p string) [][]float32 {
	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	all := make([]float32, n*d)
	for i := range all {
		all[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[8+4*i:]))
	}
	out := make([][]float32, n)
	for i := range out {
		out[i] = all[i*d : (i+1)*d]
	}
	return out
}

func unit(l [][]float32) {
	for _, v := range l {
		n := 0.0
		for _, x := range v {
			n += float64(x) * float64(x)
		}
		n = math.Sqrt(n)
		for i := range v {
			v[i] = float32(float64(v[i]) / n)
		}
	}
}

func l2(a, b []float32) float32 {
	var s0, s1, s2, s3 float32
	b = b[:len(a)]
	i := 0
	for ; i+4 <= len(a); i += 4 {
		d0, d1, d2, d3 := a[i]-b[i], a[i+1]-b[i+1], a[i+2]-b[i+2], a[i+3]-b[i+3]
		s0 += d0 * d0
		s1 += d1 * d1
		s2 += d2 * d2
		s3 += d3 * d3
	}
	for ; i < len(a); i++ {
		d := a[i] - b[i]
		s0 += d * d
	}
	return s0 + s1 + s2 + s3
}

func par(n int, fn func(i int)) {
	var at atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for {
				i := int(at.Add(1)) - 1
				if i >= n {
					return
				}
				fn(i)
			}
		})
	}
	wg.Wait()
}

type cand struct {
	d float32
	v uint32
}

func less(a, b cand) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.v, b.v)) }

// top keeps the k nearest, ascending.
func top(l []cand, k int, c cand) []cand {
	if len(l) == k && less(c, l[k-1]) >= 0 {
		return l
	}
	i, _ := slices.BinarySearchFunc(l, c, less)
	l = slices.Insert(l, i, c)
	return l[:min(k, len(l))]
}

func recall(got []uint32, q int) float64 {
	n := 0
	for _, t := range truth[q] {
		n += map[bool]int{true: 1}[slices.Contains(got, t)]
	}
	return float64(n) / float64(len(truth[q]))
}

func nearest(cs [][]float32, x []float32) (int, float32) {
	b, bd := 0, float32(math.Inf(1))
	for i, c := range cs {
		if d := l2(x, c); d < bd {
			b, bd = i, d
		}
	}
	return b, bd
}

func kmeans(ids []uint32, k, rounds int, r *rand.Rand) [][]float32 {
	if k >= len(ids) {
		var out [][]float32
		for _, i := range ids {
			out = append(out, base[i])
		}
		return out
	}
	cs := make([][]float32, k)
	for i, p := range r.Perm(len(ids))[:k] {
		cs[i] = slices.Clone(base[ids[p]])
	}
	for range rounds {
		sum, n := make([][]float64, k), make([]int, k)
		for i := range sum {
			sum[i] = make([]float64, dim)
		}
		for _, i := range ids {
			c, _ := nearest(cs, base[i])
			n[c]++
			for j, x := range base[i] {
				sum[c][j] += float64(x)
			}
		}
		for c := range cs {
			if n[c] == 0 {
				cs[c] = slices.Clone(base[ids[r.IntN(len(ids))]])
				continue
			}
			for j := range cs[c] {
				cs[c][j] = float32(sum[c][j] / float64(n[c]))
			}
			if sphere {
				unit(cs[c : c+1])
			}
		}
	}
	return cs
}

func cells(copies int, per int, far, turn float32) {
	t0 := time.Now()
	n := len(base)
	k := n / per
	r := rand.New(rand.NewPCG(1, 2))
	k1 := int(math.Sqrt(float64(k)))
	sample := make([]uint32, min(n, k1*64))
	for i, p := range r.Perm(n)[:len(sample)] {
		sample[i] = uint32(p)
	}
	coarse := kmeans(sample, k1, 8, r)
	in := make([][]uint32, k1)
	at := make([]int, n)
	par(n, func(i int) { at[i], _ = nearest(coarse, base[i]) })
	for i, c := range at {
		in[c] = append(in[c], uint32(i))
	}
	fine := make([][][]float32, k1)
	par(k1, func(c int) {
		if len(in[c]) > 0 {
			fine[c] = kmeans(in[c], max(1, (len(in[c])+per/2)/per), 8, rand.New(rand.NewPCG(3, uint64(c))))
		}
	})
	var cs [][]float32
	first := make([]int, k1+1)
	for c, f := range fine {
		first[c] = len(cs)
		cs = append(cs, f...)
	}
	first[k1] = len(cs)
	// Each row goes to its nearest cell, and to others that are nearly as near and lie in other directions.
	posts := make([][]uint32, len(cs))
	where := make([][]uint32, n)
	par(n, func(i int) {
		var cc []cand
		for c := range coarse {
			cc = top(cc, 12, cand{l2(base[i], coarse[c]), uint32(c)})
		}
		var l []cand
		for _, c := range cc {
			for j := first[c.v]; j < first[c.v+1]; j++ {
				l = top(l, 32, cand{l2(base[i], cs[j]), uint32(j)})
			}
		}
	next:
		for _, x := range l {
			if len(where[i]) == copies {
				break
			}
			if len(where[i]) > 0 && x.d > l[0].d*far {
				break
			}
			for _, h := range where[i] {
				if turn*l2(cs[h], cs[x.v]) < x.d {
					continue next
				}
			}
			where[i] = append(where[i], x.v)
		}
	})
	total := 0
	for i, w := range where {
		total += len(w)
		for _, c := range w {
			posts[c] = append(posts[c], uint32(i))
		}
	}
	row := dim + 8 + 9 + 1 // code, its range, key
	big := 0
	for _, p := range posts {
		big = max(big, len(p))
	}
	fmt.Printf("cells copies<=%d (within %.2f, turn %.1f) per=%d: %d cells, %.2f copies, biggest %d, postings %.1f MB, resident directory %.1f MB (code) , build %.1fs\n", copies, far, turn, per, len(cs), float64(total)/float64(n), big,
		float64(total*row)/1e6, float64(len(cs)*(dim+8+40))/1e6, time.Since(t0).Seconds())
	for _, x := range []struct {
		probe int
		stop  float32
	}{{16, 0}, {32, 0}, {64, 0}, {128, 0}, {256, 0}, {512, 0}, {128, 1.3}, {256, 1.3}, {256, 1.6}, {512, 1.6}} {
		probe := x.probe
		type res struct {
			r             float64
			bytes, met, p int
		}
		out := make([]res, len(query))
		par(len(query), func(q int) {
			var l []cand
			for c := range cs {
				l = top(l, probe, cand{l2(query[q], cs[c]), uint32(c)})
			}
			var best []cand
			seen := map[uint32]bool{}
			for _, c := range l {
				if x.stop > 0 && c.d > x.stop*l[0].d {
					break
				}
				out[q].p++
				out[q].bytes += len(posts[c.v]) * row
				for _, v := range posts[c.v] {
					if !seen[v] {
						seen[v] = true
						best = top(best, 10, cand{l2(query[q], base[v]), v})
					}
				}
			}
			out[q].met = len(seen)
			var got []uint32
			for _, c := range best {
				got = append(got, c.v)
			}
			out[q].r = recall(got, q)
		})
		var s res
		for _, x := range out {
			s.r, s.bytes, s.met, s.p = s.r+x.r, s.bytes+x.bytes, s.met+x.met, s.p+x.p
		}
		m := len(out)
		fmt.Printf("  cells %3d within %.1f: recall %.3f  cells read %d  KiB %d  compared %d+%d  rounds 1\n", probe, x.stop, s.r/float64(m), s.p/m, s.bytes/m>>10, len(cs), s.met/m)
	}
}

func graph(set, in string) {
	b, err := os.ReadFile(in + "/" + set + ".graph")
	if err != nil {
		fmt.Println("no graph", err)
		return
	}
	u := func() uint32 { x := binary.LittleEndian.Uint32(b); b = b[4:]; return x }
	n := int(u())
	row := make([]uint32, n)
	for i := range row {
		row[i] = u()
	}
	entries := make([]uint32, u())
	for i := range entries {
		entries[i] = u()
	}
	links := make([][]uint32, n)
	edges, lb := 0, 0
	for i := range links {
		links[i] = make([]uint32, u())
		for j := range links[i] {
			links[i][j] = u()
			g := links[i][j]
			if j > 0 {
				g -= links[i][j-1]
			} else {
				g = uint32(2 * max(int(g)-i, i-int(g)))
			}
			lb += len(binary.AppendUvarint(nil, uint64(g)))
		}
		edges += len(links[i])
	}
	code := dim + 8 + 9
	pv := 1
	for 2*pv*(dim+24) <= 16<<10 {
		pv *= 2
	}
	pl := 64
	node := code + lb/n + 2
	pn := max(1, 16<<10/node)           // code and links together
	px := max(1, 16<<10/(4*dim+lb/n+2)) // the exact vector and links together (DiskANN)
	front := len(entries) * code
	fmt.Printf("graph: %d rows, %.1f links, %d bytes of links a row; a page of codes %d rows, of links %d, of both %d, of vector and links %d\n", n, float64(edges)/float64(n), lb/n, pv, pl, pn, px)
	fmt.Printf("  resident: entries %.1f MB; codes of 32 bytes for all %.1f MB; codes of %d bytes %.1f MB; visited marks %.1f MB a walk\n", float64(front)/1e6, float64(32*n)/1e6, dim, float64(code*n)/1e6, float64(4*n)/1e6)
	for _, ef := range []int{80, 320} {
		for _, w := range []int{1, 16} {
			type res struct {
				r                                    float64
				cmp, steps                           int
				splitP, splitR, serial, linkP, linkR int
				nodeP, nodeR, exP                    int
				bytes                                int
			}
			out := make([]res, len(query))
			par(len(query), func(q int) {
				o := &out[q]
				seen, done := map[uint32]bool{}, map[uint32]bool{}
				lp, vp, np, xp := map[uint32]bool{}, map[uint32]bool{}, map[uint32]bool{}, map[uint32]bool{}
				var beam []cand
				for _, e := range entries {
					seen[e] = true
					beam = top(beam, ef, cand{l2(query[q], base[row[e]]), e})
				}
				for {
					var go1 []uint32
					for _, c := range beam {
						if !done[c.v] {
							done[c.v] = true
							if go1 = append(go1, c.v); len(go1) == w {
								break
							}
						}
					}
					if len(go1) == 0 {
						break
					}
					o.steps++
					newL, newV, newN := 0, 0, 0
					for _, v := range go1 {
						if p := v / uint32(pl); !lp[p] {
							lp[p] = true
							newL++
						}
						if p := v / uint32(pn); !np[p] {
							np[p] = true
							newN++
						}
						xp[v/uint32(px)] = true
					}
					for _, v := range go1 {
						for _, x := range links[v] {
							if seen[x] {
								continue
							}
							seen[x] = true
							o.cmp++
							if p := x / uint32(pv); !vp[p] {
								vp[p] = true
								newV++
							}
							if p := x / uint32(pn); !np[p] {
								np[p] = true
								newN++
							}
							beam = top(beam, ef, cand{l2(query[q], base[row[x]]), x})
						}
					}
					o.linkP += newL
					o.splitP += newL + newV
					o.serial += newL + newV
					o.splitR += min(newL, 1) + min(newV, 1)
					o.linkR += min(newL, 1)
					o.nodeP += newN
					o.nodeR += min(newN, 1)
				}
				o.exP = len(xp)
				var got []uint32
				for _, c := range beam[:10] {
					got = append(got, row[c.v])
				}
				o.r = recall(got, q)
			})
			var s res
			for _, x := range out {
				s.r += x.r
				s.cmp += x.cmp
				s.steps += x.steps
				s.splitP += x.splitP
				s.splitR += x.splitR
				s.linkP += x.linkP
				s.linkR += x.linkR
				s.nodeP += x.nodeP
				s.nodeR += x.nodeR
				s.exP += x.exP
			}
			m := len(out)
			lk := pl * (lb/n + 2)
			fmt.Printf("  ef %3d beam %2d: recall %.3f compared %d+%d | split: %d pages %d KiB in %d rounds (one by one: %d) | codes resident: %d pages %d KiB, %d rounds | code+links: %d pages %d KiB, %d rounds | vector+links, codes resident: %d pages %d KiB\n",
				ef, w, s.r/float64(m), len(entries), s.cmp/m, s.splitP/m, (s.linkP*lk+(s.splitP-s.linkP)*pv*code)/m>>10, s.splitR/m, s.splitP/m,
				s.linkP/m, s.linkP*lk/m>>10, s.linkR/m, s.nodeP/m, s.nodeP*16/m, s.nodeR/m, s.exP/m, s.exP*16/m)
		}
	}
}

func main() {
	in, set := os.Args[1], os.Args[2]
	nq, _ := strconv.Atoi(os.Args[3])
	base, query = read(in+"/"+set+".base"), read(in + "/" + set + ".query")[:nq]
	dim = len(base[0])
	if strings.HasPrefix(set, "glove") || strings.HasPrefix(set, "nyt") {
		unit(base)
		unit(query)
	}
	truth = make([][]uint32, nq)
	par(nq, func(q int) {
		var l []cand
		for i := range base {
			l = top(l, 10, cand{l2(query[q], base[i]), uint32(i)})
		}
		for _, c := range l {
			truth[q] = append(truth[q], c.v)
		}
	})
	fmt.Printf("== %s %d x %d, %d questions, recall at 10\n", set, len(base), dim, nq)
	if os.Getenv("QUICK") == "" {
		graph(set, in)
	}
	if os.Getenv("QUICK") == "" {
		cells(1, 64, 0, 1)
		cells(4, 64, 1.5, 1)
		cells(4, 64, 1.5, 2)
		cells(8, 64, 1.5, 1e9)
	}
	if strings.HasPrefix(set, "glove") || strings.HasPrefix(set, "nyt") {
		sphere = true
	}
	cells(1, 64, 0, 1)
	cells(2, 64, 1.5, 1)
	cells(3, 64, 1.3, 1)
	if sphere || len(base) < 300000 {
		cells(4, 64, 1.5, 1)
	}
}
