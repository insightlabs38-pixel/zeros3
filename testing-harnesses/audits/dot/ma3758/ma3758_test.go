package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMA3758Stable(t *testing.T) {
	for _, n := range []int{128, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			names := make([]*repRoot, n)
			ids := make([]repFileSignature, n)
			for i := range n {
				names[i] = &repRoot{ManifestUUID: fmt.Sprintf("archive-root-%08x", i)}
				ids[i] = repFileSignature{ino: uint64(i + 1), mtime: int64(i), size: 123}
			}
			runtime.GC()
			var before, filled runtime.MemStats
			runtime.ReadMemStats(&before)
			c := newRepReadCache(96 << 20)
			for i, r := range names {
				c.putRoot(r, 123, ids[i])
			}
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&filled)
			if len(c.roots) != n || c.cost != int64(n)*(512+6*123) || len(c.order) != n {
				t.Fatal("stable roster or charge changed")
			}
			t.Logf("MA3758 footprint case=%d retained=%d entry=%d key=%d", n, int64(filled.HeapAlloc)-int64(before.HeapAlloc), unsafe.Sizeof(repCacheRoot{}), unsafe.Sizeof(repCacheKey{}))
			for _, cluster := range []bool{false, true} {
				span := n
				if cluster {
					span = min(n, 64)
				}
				const N = 131072
				perm := make([]int, N)
				for i := range perm {
					perm[i] = (i*7919 + (i>>8)*104729) % span
				}
				for sample := 0; sample < 5; sample++ {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for _, i := range perm {
						if c.getRoot(names[i].ManifestUUID, ids[i]) != names[i] {
							t.Fatal("warm root identity differs")
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA3758 price case=%d cluster=%t sample=%d lookups=%d ns=%d alloc=%d", n, cluster, sample, N, ns, b.TotalAlloc-a.TotalAlloc)
				}
			}
			if c.hits.Load() != 1310720 {
				t.Fatal("expected warm hits did not all execute")
			}
			runtime.KeepAlive(c)
		})
	}
	t.Log("MA3758 exact: stable admissions, identities and cache charge")
}
