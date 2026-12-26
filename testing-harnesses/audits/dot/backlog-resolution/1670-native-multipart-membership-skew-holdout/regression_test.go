package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogUploadSkew1670(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, shape := range []string{"all-one-with-empty-buckets", "98pct-one"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			now := time.Now().UTC()
			names := make([]string, 8)
			for i := range names {
				names[i] = fmt.Sprintf("bucket-%02d", i)
				ok(s.CreateBucket(names[i]))
			}
			const total = 4096
			for i := 0; i < total; i++ {
				b := 0
				if shape == "98pct-one" && i >= 4014 {
					b = 1 + i%7
				}
				_, e := s.createMultipartUpload(names[b], fmt.Sprintf("paths/%02d/body-%d", i%128, i), "", nil, now)
				ok(e)
			}
			reset := func() { s.mu.Lock(); s.uploadBucketIndex = nil; s.mu.Unlock() }
			measure := func(f func()) (time.Duration, uint64) {
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				f()
				d := time.Since(start)
				runtime.ReadMemStats(&b)
				return d, b.TotalAlloc - a.TotalAlloc
			}
			for _, target := range []int{0, 7} {
				for n := 0; n < 3; n++ {
					reset()
					d, a := measure(func() { _, e := s.listMultipartUploadsStock1663(names[target], "paths/03/", "", "", "", 5); ok(e) })
					t.Logf("skew1670 shape=%s cold target=%d stock=true trial=%d ns=%d alloc=%d", shape, target, n, d.Nanoseconds(), a)
					reset()
					d, a = measure(func() { _, e := s.ListMultipartUploads(names[target], "paths/03/", "", "", "", 5); ok(e) })
					t.Logf("skew1670 shape=%s cold target=%d stock=false trial=%d ns=%d alloc=%d", shape, target, n, d.Nanoseconds(), a)
				}
			}
			for _, b := range names {
				for _, prefix := range []string{"", "paths/03/", "paths/"} {
					p, e := s.ListMultipartUploads(b, prefix, "/", "", "", 10)
					ok(e)
					q, e := s.listMultipartUploadsStock1663(b, prefix, "/", "", "", 10)
					ok(e)
					if !reflect.DeepEqual(p, q) {
						t.Fatal("exact native page", b, prefix)
					}
				}
			}
			for _, mix := range []string{"hot", "cold", "mixed"} {
				for trial, stock := range []bool{true, false, false, true, true, false} {
					d, a := measure(func() {
						for i := 0; i < 256; i++ {
							b := 0
							if mix == "cold" {
								b = 1 + i%7
							} else if mix == "mixed" && i%4 == 0 {
								b = 1 + i%7
							}
							var e error
							if stock {
								_, e = s.listMultipartUploadsStock1663(names[b], "paths/03/", "", "", "", 5)
							} else {
								_, e = s.ListMultipartUploads(names[b], "paths/03/", "", "", "", 5)
							}
							ok(e)
						}
					})
					t.Logf("skew1670 shape=%s mix=%s stock=%v trial=%d ns=%d alloc=%d", shape, mix, stock, trial, d.Nanoseconds(), a)
				}
			}
			// Same final engine, index disabled vs populated, isolate recurring
			// membership bookkeeping during the real journaled write path.
			for trial, indexed := range []bool{false, true, true, false, false, true} {
				reset()
				if indexed {
					_, e := s.ListMultipartUploads(names[7], "", "", "", "", 1)
					ok(e)
				}
				d, a := measure(func() {
					for i := 0; i < 512; i++ {
						b := names[i%8]
						k := fmt.Sprintf("transient/%d", i)
						id, e := s.createMultipartUpload(b, k, "", nil, now)
						ok(e)
						ok(s.AbortMultipartUpload(b, k, id))
					}
				})
				s.mu.Lock()
				if (s.uploadBucketIndex != nil) != indexed || len(s.uploads) != total {
					t.Fatal("bookkeeping geometry")
				}
				s.mu.Unlock()
				t.Logf("skew1670 shape=%s mutate indexed=%v trial=%d ns=%d alloc=%d", shape, indexed, trial, d.Nanoseconds(), a)
			}
			deep, e := s.Verify(true)
			ok(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
