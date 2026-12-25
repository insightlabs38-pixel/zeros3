package main

// Exact focused owner helper declarations, source blob 6d04d735d9716e02a4ab1e7d793e5759c43fc4a0
import (
	"math/rand/v2"
)

func b4Body(seed, n int) []byte {
	r := rand.New(rand.NewPCG(uint64(seed), 0xb4))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}
