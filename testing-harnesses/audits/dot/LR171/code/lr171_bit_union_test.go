package main

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

func coverUnion171(n, w int, offsets []int32, mode int) ([]uint64, []bool, int) {
	left := n
	if mode == 0 {
		covered := make([]bool, n)
		for _, p := range offsets {
			for j := int(p); j < int(p)+w; j++ {
				if !covered[j] {
					covered[j] = true
					left--
				}
			}
		}
		return nil, covered, left
	}
	out := make([]uint64, (n+63)/64)
	if mode == 2 {
		changes := make([]int32, n+1)
		for _, p := range offsets {
			changes[p]++
			changes[int(p)+w]--
		}
		count := int32(0)
		for i := 0; i < n; i++ {
			count += changes[i]
			if count > 0 {
				out[i/64] |= 1 << uint(i%64)
				left--
			}
		}
		return out, nil, left
	}
	all := uint64(1<<uint(w)) - 1
	put := func(index int, m uint64) { delta := m &^ out[index]; out[index] |= m; left -= bits.OnesCount64(delta) }
	for _, p := range offsets {
		shift := uint(p) & 63
		put(int(p)>>6, all<<shift)
		if shift+uint(w) > 64 {
			put((int(p)>>6)+1, all>>(64-shift))
		}
	}
	return out, nil, left
}

func sameUnion171(n int, ws []uint64, flags []bool) bool {
	for i := 0; i < n; i++ {
		if (ws[i/64]&(1<<uint(i%64)) != 0) != flags[i] {
			return false
		}
	}
	return true
}

func TestLR171ExactIntervalUnion(t *testing.T) {
	rng := rand.New(rand.NewPCG(171, 858))
	for k := range 1600 {
		n := 1 + rng.IntN(568)
		w := 1 + rng.IntN(min(n, 16))
		off := make([]int32, rng.IntN(1600))
		for i := range off {
			off[i] = int32(rng.IntN(n - w + 1))
		}
		_, ref, un := coverUnion171(n, w, off, 0)
		for mode := 1; mode <= 2; mode++ {
			h, _, left := coverUnion171(n, w, off, mode)
			if left != un || !sameUnion171(n, h, ref) {
				t.Fatal("coverage", k, n, w, mode, left, un)
			}
		}
	}
	for _, n := range []int{1024, 8192, 65536, 262144} {
		for shape := 0; shape < 4; shape++ {
			var off []int32
			switch shape {
			case 0:
				for i := 0; i <= n-16; i++ {
					off = append(off, int32(i))
				}
			case 1:
				for i := 0; i <= n-16; i += 27 {
					off = append(off, int32(i))
				}
			case 2:
				for i := 0; i < n/7; i++ {
					v := int32(rng.IntN(n - 16 + 1))
					off = append(off, v, v, v)
				}
			case 3:
				for i := 0; i <= n-16; i += 16 {
					off = append(off, int32(i))
				}
			}
			_, h, left := coverUnion171(n, 16, off, 0)
			for r := range 6 {
				for v := range 4 {
					arm := (r + v) % 4
					mode := arm
					if arm == 3 {
						mode = 0
					}
					count := max(4, min(220, 100000/n))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var u []uint64
					var flags []bool
					for range count {
						var k int
						u, flags, k = coverUnion171(n, 16, off, mode)
						if k != left {
							t.Fatal("coverage count")
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if mode == 0 && !slices.Equal(flags, h) || mode != 0 && !sameUnion171(n, u, h) {
						t.Fatal("different exact cover")
					}
					fmt.Printf("LR171 %d %d %d %d %d %d %d\n", n, shape, r, arm, count, b.TotalAlloc-a.TotalAlloc, ns)
				}
			}
		}
	}
}
