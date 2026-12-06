package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

var remotePageBytes int64 = 16 << 10
var escape80 [][2]int64

func TestLR80Cover(t *testing.T) {
	rng := rand.New(rand.NewPCG(8031, 180))
	for trial := 0; trial < 16384; trial++ {
		size := int64(1+rng.IntN(512))*remotePageBytes - int64(rng.IntN(2000))
		demand := make([][2]int64, 1+rng.IntN(44))
		for i := range demand {
			k := rng.Int64N(size)
			demand[i] = [2]int64{k, min(size, k+1+rng.Int64N(8*remotePageBytes))}
		}
		slices.SortFunc(demand, func(a, b [2]int64) int {
			if a[0] < b[0] {
				return -1
			}
			if a[0] > b[0] {
				return 1
			}
			return 0
		})
		for _, cap := range []int64{256 << 10, 8 << 20} {
			got := lr80Ranges(demand, size, 256<<10, cap)
			for _, x := range demand {
				ok := false
				for _, y := range got {
					if y[0] < 0 || y[1] > size || y[0] >= y[1] {
						t.Fatal("invalid output range", y)
					}
					if y[0] <= x[0] && y[1] >= x[1] {
						ok = true
						break
					}
				}
				if !ok {
					t.Fatal("lost demand", x, got)
				}
			}
		}
	}
}

func BenchmarkLR80Planner(b *testing.B) {
	for _, n := range []int{1, 2, 8, 16, 32, 64} {
		a := make([][2]int64, n)
		for i := range n {
			lo := int64(i)*7*remotePageBytes + 256
			a[i] = [2]int64{lo, lo + 2*remotePageBytes}
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				escape80 = lr80Ranges(a, 64<<20, 256<<10, 8<<20)
			}
		})
	}
}
