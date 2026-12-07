package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func ma467Base(p []byte, i, w int) uint32 {
	var x uint32
	for j := 0; j < w; j++ {
		k := i*w + j
		x |= uint32((p[k/8]>>uint(k%8))&1) << uint(j)
	}
	return x
}

func TestMA467Unpack(t *testing.T) {
	rng := rand.New(rand.NewSource(467))
	for w := 0; w <= 32; w++ {
		for n := 1; n <= 72; n++ {
			p := make([]byte, (n*w+7)/8)
			rng.Read(p)
			for i := 0; i < n; i++ {
				if g, v := repPQunpack(p, i, w), ma467Base(p, i, w); g != v {
					t.Fatalf("w=%d n=%d i=%d got=%x oracle=%x", w, n, i, g, v)
				}
			}
		}
	}
}

var ma467Keep uint32

func BenchmarkMA467Unpack(b *testing.B) {
	for _, w := range []int{1, 2, 3, 4, 5, 7, 8, 12, 16, 24, 31, 32} {
		for _, n := range []int{64, 1024, 16384} {
			b.Run(fmt.Sprintf("w%d/n%d", w, n), func(b *testing.B) {
				p := make([]byte, (n*w+7)/8)
				rand.New(rand.NewSource(467)).Read(p)
				b.SetBytes(int64(len(p)))
				var sink uint32
				for b.Loop() {
					for i := 0; i < n; i++ {
						sink += repPQunpack(p, i, w)
					}
				}
				ma467Keep = sink
			})
		}
	}
}
