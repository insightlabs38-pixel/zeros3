package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

type lr799Fn func([]uint32, []uint32, []int64, int) ([]uint32, []uint32, int64, int, int, bool)

func lr799Arms() []struct {
	name string
	fn   lr799Fn
} {
	return []struct {
		name string
		fn   lr799Fn
	}{{"slices", lr796Sparse}, {"flat", lr799Flat}, {"compact", lr799Compact}}
}
func TestLR799FlatPositionsProduceIdenticalSchedules(t *testing.T) {
	r := rand.New(rand.NewPCG(799, 3))
	for i := 0; i < 200; i++ {
		a, b := make([]uint32, 1+r.IntN(140)), make([]uint32, 1+r.IntN(140))
		sizes := make([]int64, 1+r.IntN(70))
		for j := range a {
			a[j] = uint32(r.IntN(len(sizes)))
		}
		for j := range b {
			b[j] = uint32(r.IntN(len(sizes)))
		}
		for j := range sizes {
			sizes[j] = 1 + int64(r.IntN(256000))
		}
		for _, cap := range []int{16, 1 << 17} {
			x, y, w, p, q, e := lr796Sparse(a, b, sizes, cap)
			for _, v := range lr799Arms()[1:] {
				k, l, z, m, n, f := v.fn(a, b, sizes, cap)
				if e != f || w != z || p != m || q != n || !slices.Equal(k, x) || !slices.Equal(l, y) {
					t.Fatal(i, cap, v.name, e, f, w, z, p, m, q, n)
				}
			}
		}
	}
}

var lr799Result int64

func BenchmarkLR799SparsePositions(b *testing.B) {
	for _, p := range []struct {
		n      int
		repeat bool
	}{{1500, false}, {6000, false}, {800, true}, {1500, true}} {
		input := lr796BenchmarkInput(p.n, p.repeat)
		for _, v := range lr799Arms() {
			b.Run(fmt.Sprintf("%d/%t/%s", p.n, p.repeat, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_, _, lr799Result, _, _, _ = v.fn(input.a, input.b, input.costs, 1<<17)
				}
			})
		}
	}
}
