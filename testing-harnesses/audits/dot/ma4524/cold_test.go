package main

import (
	"runtime"
	"testing"
	"time"
)

func TestMA4524ColdConstruction(t *testing.T) {
	defer func() { ma4524DisableIndex = false }()
	for _, n := range []int{128, 256, 1024, 8192} {
		x := offsetRep4522(n, true)
		wire, e := x.marshal()
		ok4494(t, e)
		for _, seeks := range []int{0, 1, 8, 32} {
			for trial := 0; trial < 7; trial++ {
				var ns, alloc [2]int64
				for _, arm := range []int{trial & 1, 1 - (trial & 1)} {
					runtime.GC()
					ma4524DisableIndex = arm == 0
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					z := false
					for j := 0; j < 64; j++ {
						r, e := unmarshalRep(wire, repProdLimits)
						ok4494(t, e)
						for k := 0; k < seeks; k++ {
							a := r.Size * int64((j*31+k*17)%97+2) / 100
							z = z != concatRangeSupported(r, a, a+64)
						}
					}
					ns[arm] = time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					alloc[arm] = int64(after.TotalAlloc - before.TotalAlloc)
					ma4522Sink = z
				}
				t.Logf("MA4524 members=%d searches=%d trial=%d no_index_ns=%d indexed_ns=%d no_index_alloc=%d indexed_alloc=%d", n, seeks, trial, ns[0], ns[1], alloc[0], alloc[1])
			}
		}
	}
}
