package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestLR48ShortExplicitBlockEquivalence(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	comparisons := 0
	for _, n := range []int{0, 1, 127, 8192, 65535} {
		body := lr48File(t, "shakespeare.full")[:n]
		for _, window := range []int{17, 20, 24} {
			for q := 5; q <= 9; q++ {
				for _, big := range []bool{false, true} {
					for _, flush := range [][]uint64{nil, {0, uint64(n / 3), uint64(n)}} {
						r := hcBrotliz3Recipe{Quality: q, LgWin: window, BigHint: big, Flushes: flush}
						want, e := r.Replay(body)
						if e != nil {
							t.Fatal(e)
						}
						for block := 16; block <= 24; block++ {
							r.LgBlock = block
							got, e := r.Replay(body)
							if e != nil || !bytes.Equal(want, got) {
								t.Fatalf("short replay %d/%d/%d/%d hint=%t markers=%v %v", n, window, q, block, big, flush, e)
							}
							comparisons++
						}
					}
				}
			}
		}
	}
	fmt.Println("exact explicit-block comparisons", comparisons)
}
func BenchmarkLR48LZ4(b *testing.B) {
	for _, fixture := range []string{"markdown8192.l256.lzb", "typescript65535.l1.lzb", "jquery32768.l10012.lzb"} {
		payload := lr48File(b, fixture)
		plain, seq, e := hcLz4z3Decode(payload, -1, hcLz4z3Limits{})
		if e != nil {
			b.Fatal(e)
		}
		for _, trial := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/trial=%t", fixture, trial), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if trial {
						lr48TrialLZ(plain, seq, true)
					} else {
						lr48StockLZ(plain, seq, true)
					}
				}
			})
		}
	}
}
