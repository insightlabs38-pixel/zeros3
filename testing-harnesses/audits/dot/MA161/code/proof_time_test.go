package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA161WholeProof(t *testing.T) {
	for _, shape := range []struct {
		name    string
		n, k, h int
	}{{"one", 60000, 1, 0}, {"mix", 60000, 96, 5}, {"small-buckets", 16000, 16000, 0}, {"hist", 12000, 37, 18}} {
		g, _, f, body := genFixture159(t, shape.n, shape.k, shape.h)
		for rep := range 20 {
			use := (rep+rep/2)%2 != 0
			rowsMode161.Store(use)
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			now := time.Now()
			e := scanParallel159(g, f, body, 64<<10, true)
			ns := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&b)
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("MA161PROOF %s %d %t %d %d %d\n", shape.name, rep, use, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
}
