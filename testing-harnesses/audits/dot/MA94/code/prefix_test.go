package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestMA94PrefixPredictor(t *testing.T) {
	r := rand.New(rand.NewSource(4490))
	for w := 0; w <= 32; w++ {
		for _, k := range []int{0, 1, 6, 7, 8, 9, 10, 15, 16, 17, 31, 32, 127, 128, 129, 10000} {
			for _, tail := range []int{0, 1, 6, 7, 8, 9, 63, 64, 65, 257} {
				x := ma94bits(r, k+tail, w)
				first := ma94bits(r, 1, w)[0]
				for i := 0; i < k; i++ {
					x[i] = first
				}
				e := repPQnewRLEEnc(w)
				for _, u := range x {
					e.put(u)
				}
				expected := e.finish()
				got := repPQhybridEncodeStd(x, w)
				if !bytes.Equal(expected, got) {
					t.Fatal(w, k, tail, len(expected), len(got))
				}
			}
		}
	}
}
