package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBacklogZip64Batch1583(t *testing.T) {
	mk := func(v []int64) []*zipJob {
		out := make([]*zipJob, len(v))
		for i, n := range v {
			out[i] = &zipJob{z: zipEntry{usize: n}}
		}
		return out
	}
	runs := func(j []*zipJob, wide bool) []int {
		var a []int
		for lo := 0; lo < len(j); {
			hi := lo
			if wide {
				hi = zipEntryBatchEnd(j, lo)
			} else {
				var batch int64
				for hi < len(j) && (hi == lo || batch+j[hi].z.usize < 64<<20 && hi-lo < 256) {
					batch += j[hi].z.usize
					hi++
				}
			}
			if hi <= lo {
				t.Fatal("batch progress")
			}
			a = append(a, hi)
			lo = hi
		}
		return a
	}
	rnd := rand.New(rand.NewPCG(1583, 195))
	for rep := 0; rep < 512; rep++ {
		v := make([]int64, 1+rnd.IntN(1024))
		for i := range v {
			v[i] = rnd.Int64N(80 << 20)
		}
		j := mk(v)
		if a, b := runs(j, true), runs(j, false); !slices.Equal(a, b) {
			t.Fatal("unchanged ordinary geometry", rep, a, b)
		}
	}
	for _, v := range [][]int64{{math.MaxInt64, 1, 2}, {1, math.MaxInt64, 4}, {math.MaxInt64, math.MaxInt64, 0}, {64 << 20, 0, 1}, {32 << 20, 32 << 20, 0}} {
		a := runs(mk(v), true)
		if len(a) == 0 || a[len(a)-1] != len(v) {
			t.Fatal("exact wide scheduling progress", v, a)
		}
		lo := 0
		for _, hi := range a {
			if hi-lo > 1 {
				var n int64
				for _, x := range v[lo:hi] {
					if x >= 64<<20-n {
						t.Fatal("ordinary bounded batch", v, a)
					}
					n += x
				}
			}
			lo = hi
		}
	}
	t.Log("512 exact ordinary batch geometries and valid nonnegative wide metadata dimensions")
}
