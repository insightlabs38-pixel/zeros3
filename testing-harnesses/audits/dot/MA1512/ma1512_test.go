package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

type ma1512Sample struct {
	at      int64
	ordinal int
}

func ma1512Starts(total int64, seed uint64) [rawSampleStrata]ma1512Sample {
	var out [rawSampleStrata]ma1512Sample
	rng := rand.New(rand.NewPCG(seed, uint64(total)))
	for i, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		out[i] = ma1512Sample{lo + rng.Int64N(max(1, hi-lo)), i}
	}
	return out
}
func ma1512Baseline(entries []packEntry, seed uint64) [rawSampleStrata]int {
	ends := make([]int64, len(entries))
	var total int64
	for i, e := range entries {
		total += int64(e.logical)
		ends[i] = total
	}
	var out [rawSampleStrata]int
	for i, x := range ma1512Starts(total, seed) {
		out[i], _ = slices.BinarySearch(ends, x.at+1)
	}
	return out
}
func ma1512Sweep(entries []packEntry, seed uint64) [rawSampleStrata]int {
	var total int64
	for _, e := range entries {
		total += int64(e.logical)
	}
	points := ma1512Starts(total, seed)
	slices.SortFunc(points[:], func(a, b ma1512Sample) int { return cmp.Compare(a.at, b.at) })
	var out [rawSampleStrata]int
	row := 0
	end := int64(entries[0].logical)
	for _, x := range points {
		for end <= x.at && row+1 < len(entries) {
			row++
			end += int64(entries[row].logical)
		}
		out[x.ordinal] = row
	}
	return out
}
func ma1512Fixture(n int, shape string) []packEntry {
	a := make([]packEntry, n)
	rng := rand.New(rand.NewPCG(81, 1512))
	for i := range a {
		size := 128 + rng.IntN(2048)
		if shape == "wide" {
			size = 32768 + rng.IntN(190000)
		}
		if shape == "alternating" && i%4 == 3 {
			size = 262144 - rng.IntN(3000)
		}
		a[i].logical = uint32(size)
	}
	return a
}
func TestMA1512ExactStratumOrdinals(t *testing.T) {
	for _, n := range []int{1, 17, 512, 8192, 131072} {
		for _, shape := range []string{"metadata", "wide", "alternating"} {
			a := ma1512Fixture(n, shape)
			for seed := uint64(0); seed < 64; seed++ {
				x, y := ma1512Baseline(a, seed), ma1512Sweep(a, seed)
				if x != y {
					t.Fatal("resolved sample order changed", n, shape, seed, x, y)
				}
			}
			t.Logf("MA1512 exact records=%d shape=%s selections=%d", n, shape, 64*rawSampleStrata)
		}
	}
}

var ma1512Sink [rawSampleStrata]int

func BenchmarkMA1512SampleProjection(b *testing.B) {
	for _, n := range []int{32, 512, 8192, 131072} {
		a := ma1512Fixture(n, "alternating")
		for _, mode := range []string{"binary", "sweep"} {
			fn := ma1512Baseline
			if mode == "sweep" {
				fn = ma1512Sweep
			}
			b.Run(fmt.Sprintf("n%d/%s", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				seed := uint64(123)
				for b.Loop() {
					ma1512Sink = fn(a, seed)
					seed++
				}
			})
		}
	}
}
