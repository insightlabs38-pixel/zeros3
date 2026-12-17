package ma5026

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func inventory(n, pct int, seed uint64) map[[2]string]*retireEnt {
	r := rand.New(rand.NewPCG(seed, 25))
	m := make(map[[2]string]*retireEnt, n)
	for i := 0; len(m) < n; i++ {
		var k [2]string
		k[0] = [...]string{"hot", "warm", "cold"}[r.IntN(3)]
		k[1] = fmt.Sprintf("%016x%016x%016x%016x", r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64())
		m[k] = &retireEnt{swapped: r.IntN(100) < pct, size: int64(i), path: "/" + k[0] + "/" + k[1]}
	}
	return m
}

func TestRetireOrderAndFailurePrefixes(t *testing.T) {
	n := 0
	for _, count := range []int{0, 1, 4, 16, 257, 4096} {
		for _, ready := range []int{0, 1, 10, 50, 99, 100} {
			for seed := uint64(0); seed < 7; seed++ {
				m := inventory(count, ready, seed)
				gold := stock(m)
				for _, fn := range []func(map[[2]string]*retireEnt) [][2]string{tuple, filter, both} {
					got := fn(m)
					if !slices.Equal(gold, got) {
						t.Fatalf("unlink order changed count=%d ready=%d seed=%d", count, ready, seed)
					}
					// An unlink reports progress for only the prefix before an error.
					for i := 0; i <= len(gold); i += max(1, len(gold)/5) {
						var a, b int64
						for _, k := range gold[:i] {
							a += m[k].size
						}
						for _, k := range got[:i] {
							b += m[k].size
						}
						if a != b {
							t.Fatal("failure-prefix accounting differed")
						}
					}
				}
				n++
			}
		}
	}
	t.Logf("%d valid synthetic key geometries; exact unlink order and failure prefixes", n)
}

var ordered [][2]string

func BenchmarkRetireOrder(b *testing.B) {
	for _, n := range []int{8, 256, 4096} {
		for _, pct := range []int{0, 1, 50, 100} {
			m := inventory(n, pct, uint64(n))
			for _, x := range []struct {
				name string
				f    func(map[[2]string]*retireEnt) [][2]string
			}{
				{"stock", stock}, {"tuple", tuple}, {"filter", filter}, {"both", both},
			} {
				b.Run(fmt.Sprintf("N%d_Ready%d/%s", n, pct, x.name), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						ordered = x.f(m)
					}
				})
			}
		}
	}
}
