package main

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

func ma404Matrix(n, features, flavor int) (*rsIndex, []int32, []int32) {
	r := rand.New(rand.NewPCG(404, 305))
	f := make([][]rsFeat, n)
	levels := make([]uint8, n)
	for i := range n {
		levels[i] = 7 + uint8(i%4)
	}
	for j := range features {
		h := r.Uint64()
		f[0] = append(f[0], rsFeat{h: h, lvl: 14})
		holders := 1
		switch flavor {
		case 0:
			holders = 5
		case 1:
			if j%32 == 0 {
				holders = 32
			}
		case 2:
			if j%3 == 0 {
				holders = 64
			} else {
				holders = 1 + j%12
			}
		}
		for k := range min(n-1, holders) {
			u := 1 + (j*179+k*79)%(n-1)
			f[u] = append(f[u], rsFeat{h: h, lvl: 14})
		}
	}
	share := make([]int32, features)
	for i := range share {
		share[i] = int32(i % 6)
	}
	return newRSIndex(rsDefaultParams(), f, levels), []int32{0, 1, int32(min(n-1, 3)), 1, int32(min(n-1, 2))}, share
}
func TestMA404ExactRank(t *testing.T) {
	for _, n := range []int{2, 40, 1009} {
		for flavor := range 3 {
			x, extra, share := ma404Matrix(n, 130, flavor)
			for _, bad := range []int{0, 2, 5, 17} {
				for _, target := range []int32{0, 1, int32(n - 1)} {
					for _, w := range [][]int32{nil, share} {
						if len(w) > 0 && target != 0 {
							continue
						}
						ok := func(v int32) bool { return bad == 0 || int(v)%bad != 0 }
						a := x.ma404Reference(target, 128<<10, ok, extra, w)
						b := x.rank(target, 128<<10, ok, extra, w)
						if !reflect.DeepEqual(a, b) {
							t.Fatalf("rank differs: n=%d flavor=%d target=%d reject=%d", n, flavor, target, bad)
						}
					}
				}
			}
		}
	}
}

var ma404Sink []rsCand

func BenchmarkMA404Rank(b *testing.B) {
	for _, flavor := range []int{0, 1, 2} {
		n := 10007
		t, ex, sh := ma404Matrix(n, 4096, flavor)
		ok := func(v int32) bool { return v%7 != 0 }
		for _, lane := range []struct {
			name string
			run  func(int32, int64, func(int32) bool, []int32, []int32) []rsCand
		}{{"old", t.ma404Reference}, {"bounded", t.rank}} {
			b.Run(fmt.Sprintf("shape%d/%s", flavor, lane.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma404Sink = lane.run(0, 2<<20, ok, ex, sh)
				}
				ma404Sink = nil
			})
		}
	}
}
