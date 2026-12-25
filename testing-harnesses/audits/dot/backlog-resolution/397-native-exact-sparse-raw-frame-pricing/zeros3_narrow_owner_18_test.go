package main

// Exact owner test helper declarations extracted from zeros3_df25_test.go.
import (
	"encoding/binary"
	"math/rand/v2"
	"slices"
)

func df25Reloc(seed uint64, n int) (base, target []byte) {
	r := rand.New(rand.NewPCG(seed, 25))
	ops := [][]byte{{0x48, 0x89, 0xe5}, {0x48, 0x83, 0xec, 0x20}, {0x31, 0xc0}, {0xc3}, {0x90}, {0x48, 0x8b, 0x45, 0xf8}}
	type ptr struct{ at, to int }
	var ptrs []ptr
	var b []byte
	for len(b) < n {
		for k := r.IntN(10) + 4; k > 0; k-- {
			b = append(b, ops[r.IntN(len(ops))]...)
		}
		b = append(b, 0xe8)
		ptrs = append(ptrs, ptr{len(b), r.IntN(n)})
		b = append(b, 0, 0, 0, 0)
	}
	ins := len(b) / 7
	shift := 37 + r.IntN(200)
	put := func(dst []byte, delta int) {
		for _, p := range ptrs {
			to := p.to
			if to >= ins {
				to += delta
			}
			binary.LittleEndian.PutUint32(dst[p.at:], uint32(to))
		}
	}
	base = slices.Clone(b)
	put(base, 0)
	put(b, shift)
	block := make([]byte, shift)
	for i := range block {
		block[i] = byte(r.IntN(256))
	}
	target = slices.Concat(b[:ins], block, b[ins:])
	return
}
