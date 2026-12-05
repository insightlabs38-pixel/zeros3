package main

import (
	"math/rand"
	"slices"
	"testing"
)

func TestMA55SortedSuffixOracle(t *testing.T) {
	r := rand.New(rand.NewSource(55128))
	for i := 0; i < 3072; i++ {
		a, b := make([]uint32, r.Intn(129)), make([]uint32, r.Intn(129))
		for _, x := range [][]uint32{a, b} {
			for j := range x {
				x[j] = 1 + uint32(r.Intn(173))
			}
			slices.Sort(x)
		}
		a, b = slices.Compact(a), slices.Compact(b)
		limit := r.Intn(129)
		src := append(slices.Clone(a), b...)
		slices.Sort(src)
		src = slices.Compact(src)
		want := src[max(0, len(src)-limit):]
		dst := make([]uint32, limit)
		got := mergeAuthPostingSuffix(dst, a, b)
		if !slices.Equal(got, want) {
			t.Fatalf("case=%d limit=%d got=%v want=%v", i, limit, got, want)
		}
	}
	t.Log("MA55UNION cases=3072 ordered bounded suffixes")
}
