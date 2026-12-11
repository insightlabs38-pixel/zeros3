package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA1445SparseCover(t *testing.T) {
	for _, mix := range []bool{false, true} {
		src := ma1445Corpus(t, mix)
		for _, cap := range []int{8 << 10, 32 << 10, 96 << 10, 128 << 10, 192 << 10} {
			var recs [][]byte
			tot := 0
			for j := 0; tot < cap; j++ {
				r := src[(j*83)%len(src)]
				r = r[:min(len(r), 512, cap-tot)]
				tot += len(r)
				recs = append(recs, r)
			}
			for _, budget := range []int{16 << 10, 96 << 10} {
				name := fmt.Sprintf("%t-%d-%d", mix, cap, budget)
				want, got := coverPackDict(recs, budget), ma1445SparseCover(recs, budget)
				if !bytes.Equal(want, got) || (want == nil) != (got == nil) {
					t.Fatalf("dictionary mismatch %s (%d vs %d)", name, len(want), len(got))
				}
				t.Logf("MA1445 exact panel=%s rows=%d size=%d", name, len(recs), len(want))
				if testing.Short() || cap > 128<<10 {
					continue
				}
				for p := 0; p < 5; p++ {
					for j := 0; j < 2; j++ {
						arm := (j + p) % 2
						f := coverPackDict
						if arm == 1 {
							f = ma1445SparseCover
						}
						var pre, post runtime.MemStats
						runtime.ReadMemStats(&pre)
						start := time.Now()
						for range 2 {
							if !bytes.Equal(f(recs, budget), want) {
								t.Fatal("unstable results")
							}
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&post)
						t.Logf("MA1445 timed panel=%s pair=%d arm=%d ns=%d bytes=%d allocs=%d", name, p, arm, elapsed.Nanoseconds()/2, (post.TotalAlloc-pre.TotalAlloc)/2, (post.Mallocs-pre.Mallocs)/2)
					}
				}
			}
		}
	}
}
