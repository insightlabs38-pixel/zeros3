package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestMA898ExactPredictorRejection(t *testing.T) {
	rng := rand.New(rand.NewSource(60317))
	for _, n := range []int{0, 1, 14, 15, 16, 17, 33, 63, 64, 511, 512, 1023, 1024, 4096, 8192, 16384, 65535, 65536} {
		for shape := range 4 {
			b := make([]byte, n)
			for i := range b {
				switch shape {
				case 0:
					b[i] = 9
				case 1:
					b[i] = byte(i % 31)
				case 2:
					b[i] = byte(rng.Intn(16))
				case 3:
					b[i] = byte(rng.Intn(256))
				}
			}
			want := [][]byte{repSNEncodeRef(b), repSNEncodeCPP(b), repSNEncodeCPP15(b)}
			for _, ref := range want {
				got := [][]byte{repSNencodeRefExpected(b, ref), repSNencodeCPPExpected(b, ref, 14), repSNencodeCPPExpected(b, ref, 15)}
				for p := range got {
					if bytes.Equal(got[p], ref) != bytes.Equal(want[p], ref) {
						t.Fatalf("exact comparator differs: %d/%d/%d", n, shape, p)
					}
				}
			}
		}
	}
}
