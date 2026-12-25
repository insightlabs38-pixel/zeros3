package main

import (
	"math/rand/v2"
	"testing"
)

func stock548(score map[xdBlockKey]int, nb int64) (best int, bk xdBlockKey) {
	for k := range score {
		for _, s := range []int64{k.blk, k.blk - nb + 1} {
			if s < 0 {
				continue
			}
			sum := 0
			for j := s; j < s+nb; j++ {
				sum += score[xdBlockKey{k.base, j}]
			}
			c := xdBlockKey{k.base, s}
			if sum > best || sum == best && sum > 0 && (c.base < bk.base || c.base == bk.base && c.blk < bk.blk) {
				best, bk = sum, c
			}
		}
	}
	return
}
func TestBacklogWindow548Exact(t *testing.T) {
	r := rand.New(rand.NewPCG(548, 1234))
	for rep := 0; rep < 4000; rep++ {
		m := map[xdBlockKey]int{}
		for i, n := 0, r.IntN(500); i < n; i++ {
			m[xdBlockKey{r.IntN(4), int64(r.IntN(20000))}] = r.IntN(17)
		}
		nb := int64(1 + r.IntN(128))
		a, k := stock548(m, nb)
		b, l := window554Score(m, nb)
		if a != b || k != l {
			t.Fatalf("tie or score mismatch %d/%v vs %d/%v", a, k, b, l)
		}
	}
	for _, n := range []int{0, 1, 2, 16, 256, 4096, 65536} {
		for _, dense := range []bool{false, true} {
			m := map[xdBlockKey]int{}
			for i := range n {
				k := int64(i / 4)
				if !dense {
					k *= 17
				}
				m[xdBlockKey{i % 4, k}] = i%13 + 1
			}
			a, k := stock548(m, 32)
			b, l := window554Score(m, 32)
			if a != b || k != l {
				t.Fatal("dense/sparse exact", n, dense)
			}
		}
	}
}

func window554Score(m map[xdBlockKey]int, nb int64) (int, xdBlockKey) {
	rows := make([]xdWindowScore, 0, len(m))
	for k, v := range m {
		rows = append(rows, xdWindowScore{k, v})
	}
	return xdBestDictionaryWindow(rows, nb)
}
