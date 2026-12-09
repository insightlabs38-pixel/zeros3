package main

import (
	"math/rand"
	"slices"
	"testing"
)

// TestDF63GroupLocRecs checks groupLocRecs against a comparison sort on
// uniform digests, many copies of few chunks, digests sharing long prefixes
// (up to all 64 leading bits) and every small size.
func TestDF63GroupLocRecs(t *testing.T) {
	rng := rand.New(rand.NewSource(63))
	gen := func(n int, mode int) []locRec {
		recs := make([]locRec, n)
		for i := range recs {
			r := &recs[i]
			rng.Read(r.sum[:])
			switch mode {
			case 1: // copies of a few chunks across packs
				r.sum = [32]byte{byte(rng.Intn(3)), 7}
			case 2: // a shared prefix of 0..64 bits, then random
				keep := rng.Intn(9)
				for b := range keep {
					r.sum[b] = 0xA5
				}
			case 3: // all 64 leading bits equal, distinct tails
				for b := range 8 {
					r.sum[b] = 0x5A
				}
			}
			r.pack = uint32(rng.Intn(4))<<packIdxBits | uint32(rng.Intn(50))
			r.offLo, r.offHi = rng.Uint32(), uint32(rng.Intn(2))
			r.stored, r.lc = rng.Uint32(), rng.Uint32()
		}
		return recs
	}
	for _, n := range []int{0, 1, 2, 3, 15, 16, 17, 33, 100, 1000, 5000, 70000} {
		for mode := range 4 {
			recs := gen(n, mode)
			want := slices.Clone(recs)
			slices.SortStableFunc(want, func(a, b locRec) int { return cmpLocRec(&a, &b) })
			for _, nb := range []int{0, 1, 4, locGroupBits} {
				got := slices.Clone(recs)
				groupLocRecs(got, nb)
				for i := range got {
					if cmpLocRec(&got[i], &want[i]) != 0 {
						t.Fatalf("n=%d mode=%d nb=%d: record %d out of order", n, mode, nb, i)
					}
				}
			}
		}
	}
}
