package main

import (
	"testing"
)

func TestLR61RankSortPreservesWidths(t *testing.T) {
	for _, n := range []int{37, 4095, 4096, 18000, 65536} {
		ids := make([]repIXIdentity, n)
		var x uint64 = 42
		for i := range ids {
			for j := range ids[i] {
				x ^= x << 13
				x ^= x >> 7
				x ^= x << 17
				ids[i][j] = byte(x)
			}
			if i%7 == 2 {
				ids[i] = ids[i-1]
			}
			if i%7 == 3 {
				ids[i][0] = 0
			}
		}
		for k := 1; k <= 4; k++ {
			a, b := repIXNewPrefixIndex(ids, k), repDXreplayRadixPrefix(ids, k)
			if a.Collisions() != b.Collisions() {
				t.Fatal(n, k)
			}
			for i, w := range a.widths {
				if b.widths[i] != w {
					t.Fatal(n, k, i, w, b.widths[i])
				}
				if w > 32 {
					continue
				}
				v, r, e := b.Get(ids[i][:w])
				if e != nil || len(r) != 0 || int(v) != i {
					t.Fatal(n, k, i, v, e)
				}
			}
		}
	}
}
