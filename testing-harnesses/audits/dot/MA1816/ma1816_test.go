package main

import (
	"slices"
	"testing"
)

func ma1816OriginalPackBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	var cur []compactCandidate
	var curBytes int64
	for _, c := range cands {
		cur = append(cur, c)
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			batches = append(batches, cur)
			cur, curBytes = nil, 0
		}
	}
	switch {
	case len(cur) == 0:
	case curBytes >= min:
		batches = append(batches, cur)
	case len(batches) > 0:
		batches[len(batches)-1] = append(batches[len(batches)-1], cur...)
	default:
		deferred = cur
	}
	return batches, deferred
}

func TestMA1816BatchViewsIdentical(t *testing.T) {

	for _, n := range []int{0, 1, 8, 35, 2039} {
		c := make([]compactCandidate, n)
		for i := range c {
			c[i].size = int64(1 + (i*3803)%29613)
			c[i].sum = [32]byte{byte(i), byte(i >> 8)}
		}
		before := slices.Clone(c)
		for _, target := range []int64{1 << 10, 16 << 10, 128 << 10, 64 << 20} {
			for _, min := range []int64{0, target / 8, target} {

				a, ad := ma1816OriginalPackBatches(c, target, min)

				b, bd := planPackBatches(c, target, min)
				if !slices.EqualFunc(a, b, func(x, y []compactCandidate) bool { return slices.Equal(x, y) }) || !slices.Equal(ad, bd) || !slices.Equal(c, before) {
					t.Fatal("batch changed", n, target, min)
				}
				for _, x := range append(b, bd) {
					if cap(x) != len(x) {
						t.Fatal("uncapped alias")
					}
				}
			}
		}
	}
}
