package main

import (
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

//go:noinline
func trialStock2731(ops []xdOp, t []byte, demote bool) []xdOp {
	if q := xdDemote(ops, t, 0); demote && q != nil {
		return q
	}
	return nil
}

//go:noinline
func trialGuard2731(ops []xdOp, t []byte, demote bool) []xdOp {
	if demote {
		if q := xdDemote(ops, t, 0); q != nil {
			return q
		}
	}
	return nil
}
func TestBacklogDemoteCost2731(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	current, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	old, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-df70-source/zeros3.go")
	must(e)
	recent, e := os.ReadFile("/tmp/zs-base231/zeros3.go")
	must(e)
	const n = 512 << 10
	for _, p := range []struct {
		name string
		base []byte
	}{{"older", old[:n]}, {"recent", recent[:n]}} {
		target := current[:n]
		for _, loc := range []int{0, 64} {
			x, e := dwDcoreBuildIndex([][]byte{p.base}, dwDcoreLocalParams([]int{loc}))
			must(e)
			ops := xdFromDw(x.MatchLocal(target, loc))
			if !reflect.DeepEqual(trialStock2731(ops, target, true), trialGuard2731(ops, target, true)) {
				t.Fatal("exact enabled output")
			}
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 100; i++ {
						var q []xdOp
						if arm == 0 {
							q = trialStock2731(ops, target, false)
						} else {
							q = trialGuard2731(ops, target, false)
						}
						if q != nil {
							t.Fatal("disabled trial result")
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("actual family=%s loc=%d ops=%d rep=%d arm=%d 100 disabled trials wall=%s alloc=%d", p.name, loc, len(ops), rep, arm, wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
