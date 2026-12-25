package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBacklogMPPrefix1009HoldoutProof(t *testing.T) {
	words := []string{"", "a", "b", "/", "\x00", "\xff", "é", "雪"}
	seed := append([]string(nil), words...)
	for _, a := range seed {
		for _, b := range seed {
			words = append(words, a+b)
		}
	}
	for _, p := range words {
		for _, m := range words {
			excluded := p != "" && m > p && !strings.HasPrefix(m, p)
			for _, key := range words {
				if excluded && strings.HasPrefix(key, p) && afterMultipartMarker(key, "z", m, "a") {
					t.Fatal("invalid interval", p, m, key)
				}
			}
		}
	}
}

func TestBacklogMPPrefix1009Holdout(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"audit", "other"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	count := 8192
	if os.Getenv("ZEROS3_1009_SMALL") != "" {
		count = 96
	}
	ids := []string{}
	for i := 0; i < count; i++ {
		b := "audit"
		if i%5 == 0 {
			b = "other"
		}
		p := []string{"alpha/", "alpha0/", "beta/", "z/", "é/", "雪/"}[i%6]
		k := p + fmt.Sprintf("%05d", i/24)
		id, e := s.CreateMultipartUpload(b, k, "", nil)
		if e != nil {
			t.Fatal(e)
		}
		if b == "audit" && p == "alpha/" {
			ids = append(ids, id)
		}
	}
	// Include exact key and repeated-ID cases regardless of wide distribution.
	for i := 0; i < 7; i++ {
		id, e := s.CreateMultipartUpload("audit", "alpha/same", "", nil)
		if e != nil {
			t.Fatal(e)
		}
		ids = append(ids, id)
	}
	for _, b := range []string{"audit", "other", "absent"} {
		for _, p := range []string{"", "alpha/", "alpha0/", "beta/", "é/", "雪/", "none"} {
			for _, m := range []string{"", "a", "alpha", "alpha/", "alpha/same", "alpha/z", "alpha0", "alpha0/", "beta/", "z", "é/", "雪", "雪/zzz", "\xff"} {
				for _, del := range []string{"", "/", "0"} {
					for _, n := range []int{0, 1, 17, 1000} {
						for _, id := range []string{"", ids[len(ids)/2]} {
							a, ae := s.listMultipartUploadsStock1009(b, p, del, m, id, n)
							q, qe := s.ListMultipartUploads(b, p, del, m, id, n)
							if !errors.Is(ae, qe) || !reflect.DeepEqual(a, q) {
								t.Fatalf("exact stock differential %q %q %q %q %q %d: %v %v", b, p, del, m, id, n, ae, qe)
							}
						}
					}
				}
			}
		}
	}
	// Concurrent normal mutation of a single unrelated session with impossible
	// and ordinary cursor controls; each impossible query is empty regardless
	// of the interleaving. No equality assertion across different live moments.
	var wg sync.WaitGroup
	fail := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 32; i++ {
			id, e := s.CreateMultipartUpload("audit", "beta/concurrent", "", nil)
			if e == nil {
				e = s.AbortMultipartUpload("audit", "beta/concurrent", id)
			}
			if e != nil {
				fail <- e
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 300; i++ {
			q, e := s.ListMultipartUploads("audit", "alpha/", "/", "beta/", "", 17)
			if e != nil || q.truncated || len(q.uploads)+len(q.commonPrefixes) != 0 || q.nextKeyMarker != "" || q.nextUploadIDMarker != "" {
				fail <- fmt.Errorf("unexpected page %v %v", q, e)
				return
			}
		}
	}()
	wg.Wait()
	close(fail)
	for e := range fail {
		t.Fatal(e)
	}
	// Balanced same-process A/B on positive, negative and boundary cases.
	type case1009 struct {
		p, m string
		n    int
	}
	for _, q := range []case1009{{"alpha/", "beta/", 17}, {"alpha/", "alpha0", 17}, {"alpha/", "alpha/", 17}, {"alpha/", "a", 17}, {"", "z/", 17}, {"雪/", "\xff", 17}} {
		for trial := 0; trial < 4; trial++ {
			var times [2]int64
			var alloc [2]uint64
			for i := 0; i < 2; i++ {
				which := (trial + i) % 2
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for rep := 0; rep < 128; rep++ {
					var e error
					if which == 0 {
						_, e = s.listMultipartUploadsStock1009("audit", q.p, "", q.m, "", q.n)
					} else {
						_, e = s.ListMultipartUploads("audit", q.p, "", q.m, "", q.n)
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				times[which] = time.Since(at).Nanoseconds()
				runtime.ReadMemStats(&b)
				alloc[which] = b.TotalAlloc - a.TotalAlloc
			}
			t.Logf("mpprefix1009 count=%d prefix=%q marker=%q trial=%d stock_ns=%d candidate_ns=%d stock_alloc=%d candidate_alloc=%d", count, q.p, q.m, trial, times[0], times[1], alloc[0], alloc[1])
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
