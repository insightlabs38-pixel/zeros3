package main

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func scanUpload816(s *Store, k string) bool {
	for _, u := range s.uploads {
		if u.bucket == k {
			return true
		}
	}
	return false
}
func countUpload816(s *Store) map[string]int {
	m := map[string]int{}
	for _, u := range s.uploads {
		m[u.bucket]++
	}
	return m
}
func partUpload816(s *Store, k, id string) (string, error) {
	done := s.beginOp()
	defer done()
	body := []byte("native retained source body")
	tap := s.startMultipartHash("target", k, id, 1)
	ing, e := s.ingestStream(tap.wrap(bytes.NewReader(body)), true, ingestOptions{size: int64(len(body)), noObject: tap == nil})
	if e != nil {
		return "", e
	}
	tap.finish(&ing)
	return s.commitPart("target", k, id, 1, ing)
}
func TestBacklogUploadCount816(t *testing.T) {
	for _, n := range []int{8, 512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			for _, b := range []string{"target", "empty", "unrelated"} {
				if e = s.CreateBucket(b); e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < n; i++ {
				if _, e = s.CreateMultipartUpload("unrelated", fmt.Sprintf("key/%05d", i), "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			id, e := s.CreateMultipartUpload("target", "key", "application/octet-stream", nil)
			if e != nil {
				t.Fatal(e)
			}
			s.mu.Lock()
			at := time.Now()
			m := countUpload816(s)
			rebuild := time.Since(at)
			s.mu.Unlock()
			if m["target"] != 1 || m["unrelated"] != n {
				t.Fatal(m)
			}
			t.Logf("upload816 n=%d rebuild=%s distinct_buckets=%d", n, rebuild, len(m))
			for _, k := range []string{"empty", "target", "unrelated"} {
				for rep := 0; rep < 6; rep++ {
					for j := 0; j < 2; j++ {
						mode := (j + rep) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						hits := 0
						for i := 0; i < 1024; i++ {
							s.mu.Lock()
							var ok bool
							if mode == 0 {
								ok = scanUpload816(s, k)
							} else {
								ok = m[k] > 0
							}
							s.mu.Unlock()
							if ok {
								hits++
							}
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&b)
						if (k == "empty" && hits != 0) || (k != "empty" && hits != 1024) {
							t.Fatal("exact membership", k, hits)
						}
						t.Logf("upload816 n=%d key=%s mode=%d rep=%d calls=1024 elapsed=%s alloc=%d", n, k, mode, rep, elapsed, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Real independent durable operations; this checks stock lifecycle, not a proposed production counter.
			if e = s.DeleteBucket("empty"); e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("empty"); e != nil {
				t.Fatal(e)
			}
			if e = s.DeleteBucket("target"); !errors.Is(e, errBucketNotEmpty) {
				t.Fatal("active target", e)
			}
			if e = s.AbortMultipartUpload("target", "key", id); e != nil {
				t.Fatal(e)
			}
			m["target"]--
			if m["target"] != 0 {
				t.Fatal(m)
			}
			if e = s.DeleteBucket("target"); e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("target"); e != nil {
				t.Fatal(e)
			}
			id, e = s.CreateMultipartUpload("target", "key", "application/octet-stream", nil)
			if e != nil {
				t.Fatal(e)
			}
			m["target"]++
			et, e := partUpload816(s, "key", id)
			if e != nil {
				t.Fatal(e)
			}
			if _, _, e = s.CompleteMultipartUpload("target", "key", id, []completedPart{{PartNumber: 1, ETag: et}}); e != nil {
				t.Fatal(e)
			}
			m["target"]--
			if e = s.DeleteObject("target", "key"); e != nil {
				t.Fatal(e)
			}
			if e = s.DeleteBucket("target"); e != nil {
				t.Fatal(e)
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = nil
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			s.mu.Lock()
			again := countUpload816(s)
			s.mu.Unlock()
			if again["unrelated"] != n || again["target"] != m["target"] || again["empty"] != 0 {
				t.Fatal("exact count reopen", again, m)
			}
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal(e, q.Issues)
			}
			// Isolated repeated derived updates, not actual journal work; enough to price additional map overhead.
			for rep := 0; rep < 6; rep++ {
				at := time.Now()
				for i := 0; i < 100000; i++ {
					m["target"]++
					m["target"]--
					if m["target"] == 0 {
						delete(m, "target")
					}
				}
				t.Logf("upload816 n=%d updates=200000 rep=%d elapsed=%s", n, rep, time.Since(at))
			}
		})
	}
}
