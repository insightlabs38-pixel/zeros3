package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

func TestBacklogMPPrefix1009Controls(t *testing.T) {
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
	for i := 0; i < 8192; i++ {
		b := "audit"
		if i%5 == 0 {
			b = "other"
		}
		p := []string{"alpha/", "alpha0/", "beta/", "z/", "é/", "雪/"}[i%6]
		if _, e = s.CreateMultipartUpload(b, p+fmt.Sprintf("%05d", i/24), "", nil); e != nil {
			t.Fatal(e)
		}
	}
	rng := rand.New(rand.NewPCG(1009, 101))
	for _, q := range []struct{ p, m string }{{"alpha/", "alpha/"}, {"alpha/", "a"}, {"", "z/"}} {
		for trial := 0; trial < 24; trial++ {
			aa := trial%2 == 1
			reverse := rng.IntN(2)
			var ns [2]int64
			for i := 0; i < 2; i++ {
				arm := (i + reverse) % 2
				runtime.GC()
				at := time.Now()
				for j := 0; j < 64; j++ {
					if aa || arm == 0 {
						_, e = s.listMultipartUploadsStock1009("audit", q.p, "", q.m, "", 17)
					} else {
						_, e = s.ListMultipartUploads("audit", q.p, "", q.m, "", 17)
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				ns[arm] = time.Since(at).Nanoseconds()
			}
			t.Logf("mpprefix1009_control prefix=%q marker=%q trial=%d aa=%t first_ns=%d other_ns=%d", q.p, q.m, trial, aa, ns[0], ns[1])
		}
	}
}
