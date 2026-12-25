package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
)

func df194Collection(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 194))
	common := make([][]byte, 60)
	for i := range common {
		common[i] = b5Text(seed*31+uint64(i), 300+r.IntN(500))
	}
	blocks := make([][]byte, 90)
	for i := range blocks {
		for len(blocks[i]) < 4500 {
			blocks[i] = append(append(blocks[i], common[r.IntN(len(common))]...), b5Text(r.Uint64(), 300+r.IntN(500))...)
		}
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for range 2 + r.IntN(5) {
			b = append(append(b, b5Text(r.Uint64(), 80+r.IntN(600))...), blocks[r.IntN(len(blocks))]...)
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	return objs
}

func b5Text(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 0xb5))
	vocab := make([]string, 4096)
	for i := range vocab {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		vocab[i] = string(w)
	}
	var b bytes.Buffer
	for b.Len() < n {
		for k := r.IntN(10) + 2; k > 0; k-- {
			b.WriteString(vocab[int(r.ExpFloat64()*300)%len(vocab)])
			b.WriteByte(' ')
		}
		b.WriteString("= ")
		b.WriteString(vocab[r.IntN(len(vocab))])
		b.WriteString(";\n")
	}
	return b.Bytes()[:n]
}
