package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBacklogShortlist560Synthetic(t *testing.T) {
	var buf [binary.MaxVarintLen64]byte
	for _, v := range []int64{math.MinInt64, -100000, -129, -128, -65, -64, -1, 0, 1, 63, 64, 127, 128, math.MaxInt64} {
		if binary.PutVarint(buf[:], v) != short560ILen(v) {
			t.Fatal("exact signed length", v)
		}
	}
	for _, v := range []uint64{0, 1, 127, 128, 16383, 16384, math.MaxUint64} {
		if binary.PutUvarint(buf[:], v) != short560ULen(v) {
			t.Fatal("exact unsigned length", v)
		}
	}
	g := &rgGraph{pc: &rgPlanCache{}}
	for i := 0; i < 128; i++ {
		g.nodes = append(g.nodes, &rgNode{sha: sha256.Sum256([]byte{byte(i)}), size: int64(i+1) * 65536})
	}
	r := rand.New(rand.NewPCG(560, 1234))
	for rep := 0; rep < 1000; rep++ {
		n := r.IntN(128)
		pool := make([][]int32, 4)
		for i := range pool {
			pool[i] = make([]int32, n)
			for j := range pool[i] {
				pool[i][j] = int32(r.IntN(129) - 64)
			}
		}
		var cs []rsCand
		for k := 0; k < r.IntN(127); k++ {
			sh := pool[r.IntN(len(pool))]
			switch r.IntN(5) {
			case 0:
				sh = slices.Clone(sh)
			case 1:
				sh = nil
			case 2:
				sh = sh[:len(sh)/2]
			}
			bits := make([]uint64, (n+63)/64)
			for i := range bits {
				bits[i] = r.Uint64()
			}
			cs = append(cs, rsCand{u: int32(k + 1), cov: int64(r.IntN(10000)), w: 32, lvl: 5, bits: bits, share: sh})
		}
		a := g.shortlistKey560Stock(0, cs)
		b, _ := g.shortlistKey560Stream(0, cs)
		if a != b {
			t.Fatal("exact hash reference", rep)
		}
	}
	a := []rsCand{{u: 1, share: []int32{0, 1}}}
	b := []rsCand{{u: 1, share: []int32{1, 1}}}
	ak, _ := g.shortlistKey560Stream(0, a)
	bk, _ := g.shortlistKey560Stream(0, b)
	if ak == bk || ak != g.shortlistKey560Stock(0, a) || bk != g.shortlistKey560Stock(0, b) {
		t.Fatal("zero/one exact encoding")
	}
}
