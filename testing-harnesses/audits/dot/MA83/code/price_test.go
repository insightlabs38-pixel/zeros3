package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA83ExactWirePrices(t *testing.T) {
	n := 0
	for _, acc := range []int{1, 127, 128, 32768, 65537} {
		for _, count := range []int{1, 2, 7, 127, 128, 256} {
			for _, v := range []int{0, 1, 4, 127, 128, 255, 4096, 65535} {
				seq := make([]hcLz4z3Seq, count)
				for k := range seq {
					seq[k].Lit = v
					if k+1 < count {
						seq[k].Match = 4 + v
						seq[k].Off = 1 + v%65535
					}
				}
				for _, kind := range []int{hcLz4z3KindExplicit, hcLz4z3KindPredicted, hcLz4z3KindHybrid} {
					r := hcLz4z3Recipe{Kind: kind, Pred: hcLz4z3PredLinkExt, Accel: acc, Prefix: count / 2, Seqs: seq}
					want := r.Marshal()
					prefix := []byte{4, 2, 5, 7}
					with := r.appendTo(append([]byte(nil), prefix...))
					if len(want) != r.wirePrice() || !bytes.Equal(with[:len(prefix)], prefix) || !bytes.Equal(with[len(prefix):], want) {
						t.Fatalf("wire price or exact bytes: %d,%d,%d,%d", acc, count, v, kind)
					}
					n++
				}
			}
		}
	}
	fmt.Printf("exact varint/recipe price and reused append checks=%d\n", n)
}
