package main

import (
	"bytes"
	"math"
	"testing"
)

func TestMA90Reciprocal(t *testing.T) {
	x := uint32(0x8b379cfa)
	for _, d := range []uint64{1, 2, 3, 4, 17, 511, 6144, 8192, 65535, 65536, 100003, 1 << 31, 1<<32 - 1, 1 << 32, 1 << 45, math.MaxUint64} {
		r := (uint64(1) << 32) / d
		test := func(n uint32) {
			if got := repPQcutDivisible(n, d, r); got != (uint64(n)%d == 0) {
				t.Fatalf("divider %d value %d", d, n)
			}
		}
		for _, n := range []uint32{0, 1, math.MaxUint32 - 1, math.MaxUint32} {
			test(n)
		}
		for i := 0; i < 8192; i++ {
			x ^= x << 13
			x ^= x >> 17
			x ^= x << 5
			test(x)
			if d <= uint64(x) {
				n := uint64(x) / d * d
				test(uint32(n))
				if n > 0 {
					test(uint32(n - 1))
				}
				if n < math.MaxUint32 {
					test(uint32(n + 1))
				}
			}
		}
	}
}
func TestMA90CutterState(t *testing.T) {
	b := bytes.Repeat([]byte("exact/text/record/gear/membership/order\n"), 512)
	for _, tgt := range []int{1, 7, 31, 501, 8192, 29979} {
		o := repPQOptions{Cut: repPQCutContent, Target: tgt}
		o.norm()
		c := repPQnewCutter(&o)
		var h, n uint64
		for p := 0; p < len(b); {
			k := min(1+(p*9)%151, len(b)-p)
			record := b[p : p+k]
			p += k
			old := false
			for _, x := range record {
				h = h<<1 + repPQgear[x]
				n++
				if n >= c.min && uint64(uint32(h>>32))%c.p == 0 {
					old = true
				}
			}
			old = old || n >= c.max
			if old {
				n = 0
			}
			if a := c.feed(record); a != old || c.h != h || c.cur != n {
				t.Fatal("chunk boundary or hash differs", tgt, p)
			}
		}
	}
}
