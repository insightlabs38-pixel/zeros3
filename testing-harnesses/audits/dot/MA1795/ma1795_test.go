package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma1795Fixture(n, buckets int) []packUsage {
	us := make([]packUsage, n)
	r := rand.New(rand.NewPCG(uint64(n), 84))
	for i := range us {
		gain := int64(r.IntN(buckets)) * 257
		dead := int64(r.IntN(buckets)) * 257
		us[i] = packUsage{idx: int32((i * 7919) % 131071), ID: fmt.Sprintf("p%d", i), gain: gain, Reclaimable: dead}
	}
	return us
}

func TestMA1795StableRepackTop(t *testing.T) {
	for _, n := range []int{16, 127, 128, 256, 4096, 32768} {
		for _, buckets := range []int{1, 8, 2048} {
			base := ma1795Fixture(n, buckets)
			want := slices.Clone(base)
			slices.SortStableFunc(want, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
			for _, k := range []int{1, n / 16, n / 8, n / 2, n - 1} {
				got := ma1795Top(slices.Clone(base), k)
				if !slices.Equal(got, want[:k]) {
					t.Fatalf("repack tie/order differs n=%d buckets=%d k=%d", n, buckets, k)
				}
			}
		}
	}
}

func TestMA1795SparseTopWork(t *testing.T) {
	for _, shape := range [][2]int{{512, 8}, {8192, 16}, {32768, 32}, {32768, 4096}} {
		n, k := shape[0], shape[1]
		base := ma1795Fixture(n, 2048)
		want := slices.Clone(base)
		slices.SortStableFunc(want, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
		backing := make([]packUsage, n)
		for trial := range 5 {
			for step := range 2 {
				choice := (step + trial) % 2
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				var ns int64
				const rounds = 16
				for range rounds {
					copy(backing, base)
					start := time.Now()
					var got []packUsage
					if choice == 0 {
						slices.SortStableFunc(backing, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
						got = backing[:k]
					} else {
						got = ma1795Top(backing, k)
					}
					ns += time.Since(start).Nanoseconds()
					if !slices.Equal(got, want[:k]) {
						t.Fatal("order changed")
					}
				}
				runtime.ReadMemStats(&b)
				t.Logf("MA1795 row n=%d k=%d trial=%d arm=%d ns_op=%d alloc_op=%d malloc_op=%d", n, k, trial, choice, ns/rounds, (b.TotalAlloc-a.TotalAlloc)/rounds, (b.Mallocs-a.Mallocs)/rounds)
			}
		}
	}
}
