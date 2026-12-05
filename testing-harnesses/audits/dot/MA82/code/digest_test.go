package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestMA82FragmentedXXH32(t *testing.T) {
	r := rand.New(rand.NewSource(222))
	n := 0
	for _, size := range []int{0, 1, 2, 15, 16, 17, 31, 32, 33, 47, 256, 65537, 1 << 20} {
		p := make([]byte, size)
		_, _ = r.Read(p)
		for _, maxWrite := range []int{1, 3, 4, 7, 15, 16, 17, 23, 41, 65536} {
			for _, seed := range []uint32{0, 1, 0xf5d49539} {
				d := hcLz4z3_newDigest32(seed)
				d.write(nil)
				for k := 0; k < len(p); {
					m := min(k+1+r.Intn(maxWrite), len(p))
					d.write(p[k:m])
					k = m
				}
				want := hcLz4z3XXH32(p, seed)
				if got := d.sum(); got != want || d.sum() != want {
					t.Fatalf("size %d splits %d seed %x got %x want %x", size, maxWrite, seed, got, want)
				}
				n++
			}
		}
	}
	fmt.Printf("xxh32 all seed/split profiles=%d\n", n)
}
