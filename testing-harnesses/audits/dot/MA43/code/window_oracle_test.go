package main

import (
	"math/rand"
	"slices"
	"testing"
)

func ma43NaiveWindow(x *xdDictIndex, need []uint64) []xdDictSeg {
	type cell struct {
		b   int
		off int64
	}
	counts := map[cell]int{}
	for _, g := range need {
		occupied := map[cell]bool{}
		for _, v := range x.pos[g] {
			occupied[cell{int(v >> 28), int64(v&((1<<28)-1)) >> 10}] = true
		}
		for c := range occupied {
			counts[c]++
		}
	}
	hits := 0
	best := cell{-1, -1}
	span := int64(xdDictMax >> 10)
	for c := range counts {
		for _, l := range []int64{c.off, c.off - span + 1} {
			if l < 0 {
				continue
			}
			var sum int
			for v, n := range counts {
				if v.b == c.b && v.off >= l && v.off < l+span {
					sum += n
				}
			}
			if sum > hits || sum == hits && sum > 0 && (c.b < best.b || c.b == best.b && l < best.off) {
				hits, best = sum, cell{c.b, l}
			}
		}
	}
	if hits == 0 {
		return nil
	}
	start := best.off << 10
	if n := min(int64(xdDictMax), int64(len(x.srcs[best.b]))-start); n > 0 {
		return []xdDictSeg{{best.b, start, n}}
	}
	return nil
}
func TestMA43WindowOracle(t *testing.T) {
	r := rand.New(rand.NewSource(430047))
	srcs := [][]byte{make([]byte, 1<<16), make([]byte, (1<<17)+123), make([]byte, (1<<20)-2)}
	for i := 0; i < 500; i++ {
		x := &xdDictIndex{srcs: srcs, pos: map[uint64][]uint32{}}
		var need []uint64
		for j := 0; j < i%31; j++ {
			k := uint64(j)
			need = append(need, k)
			for b, s := range srcs {
				for n := 0; n < r.Intn(11); n++ {
					of := r.Intn(len(s))
					if i%4 == 0 {
						of = r.Intn(16 << 10)
					} // dense ties and repeated locations
					x.pos[k] = append(x.pos[k], uint32(b)<<28|uint32(of))
					if i%3 == 0 {
						x.pos[k] = append(x.pos[k], uint32(b)<<28|uint32(of))
					}
				}
			}
			slices.Sort(x.pos[k])
		}
		if got, want := x.window(need), ma43NaiveWindow(x, need); !slices.Equal(got, want) {
			t.Fatalf("trial %d got=%+v want=%+v", i, got, want)
		}
	}
}
