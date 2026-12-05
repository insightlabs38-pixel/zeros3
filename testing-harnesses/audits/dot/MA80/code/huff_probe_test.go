package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func ma80Lens(r *rand.Rand, count int, short bool) []uint8 {
	maxLen := uint8(15)
	if short {
		maxLen = 8
	}
	v := []uint8{0}
	for len(v) < count {
		k := r.Intn(len(v))
		if v[k] >= maxLen {
			continue
		}
		v[k]++
		v = append(v, v[k])
	}
	out := make([]uint8, len(v)*2)
	perm := r.Perm(len(out))
	for k, x := range v {
		out[perm[k]] = x
	}
	return out
}
func TestMA80HuffCanonical(t *testing.T) {
	r := rand.New(rand.NewSource(226))
	n := 0
	for _, short := range []bool{false, true} {
		for k := 0; k < 400; k++ {
			lens := ma80Lens(r, 2+r.Intn(64), short)
			var a, b hcBrotliz3_huff
			if !a.build(lens) || !b.ma80ShortBuild(lens) || a.root != b.root || a.count != b.count || a.single != b.single {
				t.Fatalf("table %d", k)
			}
			for x := 0; x < 64; x++ {
				p := []byte{byte(r.Intn(256)), byte(r.Intn(256))}
				ar, br := hcBrotliz3_bitReader{b: p}, hcBrotliz3_bitReader{b: p}
				ca, cb := a.decode(&ar), b.decode(&br)
				if ca != cb || ar.nacc != br.nacc || ar.bad != br.bad {
					t.Fatal("code decode")
				}
			}
			n++
		}
	}
	fmt.Printf("canonical trees=%d; symbol stream comparisons=%d\n", n, n*64)
}
func BenchmarkMA80HuffBuild(b *testing.B) {
	for _, n := range []int{18, 64, 144} {
		lens := ma80Lens(rand.New(rand.NewSource(15)), n, true)
		for _, direct := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/direct=%t", n, direct), func(b *testing.B) {
				b.ReportAllocs()
				for k := 0; k < b.N; k++ {
					var h hcBrotliz3_huff
					if direct {
						h.ma80ShortBuild(lens)
					} else {
						h.build(lens)
					}
				}
			})
		}
	}
}
