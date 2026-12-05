package main

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"testing"
)

type ma57Placement struct {
	g, filtered rgGraph
	e, f        rgEval
	rank        []int
	words       []uint64
	out         []int32
}

func newMA57Placement(n, density int) *ma57Placement {
	q := rand.New(rand.NewPCG(uint64(57), uint64(n+density)))
	p := &ma57Placement{}
	g := &p.g
	g.block = 4096
	g.layoutOrder = make([]int32, n)
	g.cpacked = make([]bool, n)
	g.clen = make([]int64, n)
	g.cprice = make([]int64, n)
	p.e.g, p.f.g = &p.g, &p.filtered
	p.e.meta, p.f.meta = 39840, 39840
	p.e.ref = make([]int32, n)
	p.f.ref = p.e.ref
	p.rank = make([]int, n)
	p.words = make([]uint64, (n+63)/64)
	for i := range n {
		g.layoutOrder[i] = int32(i)
		g.clen[i] = int64(128 + q.IntN(73728))
		g.cprice[i] = max(128, g.clen[i]/3)
		g.cpacked[i] = q.IntN(3) == 0
		if q.IntN(100) < density {
			p.e.ref[i] = 1 + int32(q.IntN(3))
		}
	}
	q.Shuffle(n, func(i, j int) { g.layoutOrder[i], g.layoutOrder[j] = g.layoutOrder[j], g.layoutOrder[i] })
	for j, c := range g.layoutOrder {
		p.rank[c] = j
		if p.e.ref[c] != 0 {
			p.words[j/64] |= uint64(1) << uint(j%64)
		}
	}
	p.filtered = *g
	p.out = make([]int32, 0, n)
	return p
}
func (p *ma57Placement) flip(i int) {
	p.e.ref[i] ^= 1
	k := p.rank[i]
	if p.e.ref[i] != 0 {
		p.words[k/64] |= uint64(1) << uint(k%64)
	} else {
		p.words[k/64] &^= uint64(1) << uint(k%64)
	}
	p.e.layoutValid, p.f.layoutValid = false, false
}
func (p *ma57Placement) stream(sparse bool) (int64, int64) {
	out := p.out[:0]
	if sparse {
		for wi, x := range p.words {
			for x != 0 {
				j := 64*wi + bits.TrailingZeros64(x)
				out = append(out, p.g.layoutOrder[j])
				x &= x - 1
			}
		}
	} else {
		for _, c := range p.g.layoutOrder {
			if p.e.ref[c] != 0 {
				out = append(out, c)
			}
		}
	}
	p.out = out
	p.filtered.layoutOrder = out
	return p.f.projectedPackBytes()
}
func TestMA57LayoutScreen(t *testing.T) {
	count := 0
	for _, n := range []int{3, 93, 8192, 131072} {
		for _, density := range []int{1, 10, 45, 80, 99} {
			p := newMA57Placement(n, density)
			for step := 0; step < 32; step++ {
				p.flip((step * 7883) % n)
				p.flip((step*919 + 3) % n)
				p.g.pol.PackSmall = step%2 == 1
				p.g.pol.MigrationWeight = float64(step%9) * 0.087
				p.filtered.pol = p.g.pol
				a, b := p.e.projectedPackBytes()
				c, d := p.stream(true)
				p.f.layoutValid = false
				e, f := p.stream(false)
				if a != c || b != d || a != e || b != f {
					t.Fatalf("projected bytes changed %d/%d/%d %d/%d %d/%d %d/%d", n, density, step, a, b, c, d, e, f)
				}
				count++
			}
		}
	}
	t.Logf("MA57LAYOUT %d physical and rewrite projection pairs exact; digest-order scans and transitions held constant", count)
}

var ma57LayoutA, ma57LayoutB int64

func BenchmarkMA57Layout(b *testing.B) {
	mode := os.Getenv("MA57_LAYOUT")
	for _, n := range []int{8192, 131072} {
		for _, density := range []int{1, 10, 75} {
			b.Run(fmt.Sprintf("%d/%d", n, density), func(b *testing.B) {
				p := newMA57Placement(n, density)
				var on, off []int
				for k, r := range p.e.ref {
					if r != 0 {
						on = append(on, k)
						p.e.ref[k] = 1
					} else {
						off = append(off, k)
					}
				}
				paired := min(len(on), len(off))
				ix := 0
				b.ReportAllocs()
				for b.Loop() {
					ix = (ix + 1) % paired
					i, j := on[ix], off[ix]
					switch mode {
					case "stock":
						p.e.ref[i] ^= 1
						p.e.ref[j] ^= 1
						p.e.layoutValid = false
						ma57LayoutA, ma57LayoutB = p.e.projectedPackBytes()
					case "rebuild":
						p.e.ref[i] ^= 1
						p.e.ref[j] ^= 1
						p.f.layoutValid = false
						ma57LayoutA, ma57LayoutB = p.stream(false)
					default:
						p.flip(i)
						p.flip(j)
						ma57LayoutA, ma57LayoutB = p.stream(true)
					}
				}
			})
		}
	}
}
