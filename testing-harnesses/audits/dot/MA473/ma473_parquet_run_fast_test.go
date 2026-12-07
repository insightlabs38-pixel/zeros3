package main

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func ma473Packed(groups, w int) []byte {
	p := binary.AppendUvarint(nil, uint64(2*groups+1))
	a := make([]byte, groups*w)
	rand.New(rand.NewSource(473 + int64(groups+w))).Read(a)
	return append(p, a...)
}

func TestMA473RunFast(t *testing.T) {
	for w := 0; w <= 32; w++ {
		for groups := 1; groups <= 96; groups++ {
			data := ma473Packed(groups, w)
			n := groups*8 - (groups % 8)
			vals, hdrs, pad, used, e := repPQhybridDecode(data, w, n)
			if e != nil || !slices.Equal(hdrs, []uint64{uint64(2*groups + 1)}) || len(vals) != n || used != len(data) {
				t.Fatalf("run shape w=%d g=%d: %v", w, groups, e)
			}
			_, h := binary.Uvarint(data)
			x := append(vals, pad...)
			expect := groups * 8
			if w == 0 {
				expect = n
			}
			if len(x) != expect {
				t.Fatalf("tail count width %d groups %d", w, groups)
			}
			for i, b := range x {
				var want uint32
				for j := 0; j < w; j++ {
					k := i*w + j
					want |= uint32((data[h+k/8]>>uint(k%8))&1) << uint(j)
				}
				if b != want {
					t.Fatalf("value %d width %d got %x want %x", i, w, b, want)
				}
			}
		}
	}
}

func BenchmarkMA473RunFast(b *testing.B) {
	for _, w := range []int{1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 16, 24, 31, 32} {
		for _, g := range []int{8, 128, 2048} {
			b.Run(fmt.Sprintf("w%d/n%d", w, 8*g), func(b *testing.B) {
				p := ma473Packed(g, w)
				b.SetBytes(int64(len(p)))
				for b.Loop() {
					if _, _, _, _, e := repPQhybridDecode(p, w, g*8); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
