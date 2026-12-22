package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNamespaceCheck54(t *testing.T) {
	for _, cohort := range []struct{ n, buckets, depth, versions int }{{25000, 8, 2, 0}, {100000, 16, 8, 0}, {75000, 8, 12, 3}} {
		t.Run(fmt.Sprintf("%d-%d-%d", cohort.n, cohort.depth, cohort.versions), func(t *testing.T) {
			s, err := OpenStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			s.ns.auto = false
			for j := 0; j < cohort.buckets; j++ {
				if err := s.CreateBucket(fmt.Sprintf("bucket-%02d", j)); err != nil {
					t.Fatal(err)
				}
			}
			s.mu.Lock()
			for j := 0; j < cohort.buckets; j++ {
				bucket := fmt.Sprintf("bucket-%02d", j)
				for i := j; i < cohort.n; i += cohort.buckets {
					key := fmt.Sprintf("%s%02d/日本/%010d", strings.Repeat("shared-prefix/", cohort.depth), i%19, i)
					hash := sha256.Sum256([]byte(key))
					s.objSet(bucket, key, &objectEntry{manifestUUID: "018f4d2e-6b1a-7c3d-9e2f-1a2b3c4d5e6f", manifestSHA256: hash, etag: "0123456789abcdef0123456789abcdef", contentType: "text/plain", size: int64(i), seq: uint64(i + 1)}, false)
					if cohort.versions > 0 {
						list := make([]*historyVersionEntry, cohort.versions)
						for v := range list {
							list[v] = &historyVersionEntry{versionID: fmt.Sprintf("v%d", v), manifestUUID: "018f4d2e-6b1a-7c3d-9e2f-1a2b3c4d5e6f", manifestSHA256: hash, etag: "0123456789abcdef0123456789abcdef", contentType: "text/plain", size: int64(i), seq: uint64(v + 1), archivedAt: time.Unix(1700000000+int64(v), 0), reason: historyReasonOverwritten}
						}
						s.histSet(bucket, key, list)
					}
				}
			}
			s.mu.Unlock()
			if err := s.nsConsolidate(false); err != nil {
				t.Fatal(err)
			}
			g := s.ns.gen
			if g == nil {
				t.Fatal("no generation")
			}
			obj, hist := g.tables()
			if obj.dir.Rows != cohort.n {
				t.Fatalf("objects %d != %d", obj.dir.Rows, cohort.n)
			}
			if cohort.versions > 0 && hist.dir.Rows != cohort.n {
				t.Fatalf("history rows %d != %d", hist.dir.Rows, cohort.n)
			}
			cache := g.cache
			g.cache = nil
			defer func() { g.cache = cache }()
			fi, err := g.f.Stat()
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("rows=%d/%d pages=%d/%d bytes=%d", obj.dir.Rows, hist.dir.Rows, obj.pages(), hist.pages(), fi.Size())
			for i := 0; i < 6; i++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				err := g.check()
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("trial=%d elapsed=%s bytes=%d mallocs=%d", i, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		})
	}
}
