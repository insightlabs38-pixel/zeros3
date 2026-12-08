package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA654NativeVerificationScratch(t *testing.T) {
	useProductionLayout(t)
	reuseVerifyScratch654 = os.Getenv("MA654_REUSE") == "1"
	defer func() { reuseVerifyScratch654 = false }()
	for _, n := range []int{8, 24, 64} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			r := newDF22Remote(t)
			remoteDiskCacheBytes = 160 << 20
			root, bodies := df22Store(t, n, 1_200_000)
			s := df23Offload(t, root, r, "")
			defer s.Close()
			rs, e := remoteStoreFor(root)
			mustOK(t, e)
			item, e := s.computeReachabilityObserved(false, nil)
			mustOK(t, e)
			var first int64
			for i := range 5 {
				runtime.GC()
				var a, b runtime.MemStats
				before := rs.snapshot()
				runtime.ReadMemStats(&a)
				now := time.Now()
				result, proof := s.checkChunksProven(item.tbl, true)
				elapsed := time.Since(now)
				runtime.ReadMemStats(&b)
				after := rs.snapshot()
				traffic := after.GetBytes - before.GetBytes
				if len(result) != 0 || len(proof) != n || traffic <= 0 {
					t.Fatalf("native checked packs=%d/%d result=%v", len(proof), n, result)
				}
				for _, e := range proof {
					mustOK(t, e)
				}
				if i == 0 {
					first = traffic
				}
				if traffic != first {
					t.Fatalf("changing remote proof bytes %d vs %d", traffic, first)
				}
				t.Logf("MA654 packs=%d bytes=%d GET=%d reuse=%t allocated=%d objects=%d ns=%d inuse=%d exact=true", n, traffic, after.Gets-before.Gets, reuseVerifyScratch654, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed.Nanoseconds(), b.HeapInuse)
			}
			df22ReadAll(t, s, bodies)
		})
	}
}
