package main

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA61NativeSolverTiming(t *testing.T) {
	from, fam := os.Getenv("MA61_FIXTURES"), os.Getenv("MA61_FAMILY")
	if from == "" || fam == "" {
		t.Skip("explicit native fixture")
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(from, fam))))
	l.open()
	defer l.close()
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "edmonds", Discovery: "region"})
	g := df24Graph(t, l.s, df24NoCache(p))
	defer g.close()
	g.partition()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	const loops = 32
	var e *rgEval
	start := time.Now()
	for range loops {
		e, _ = g.solve("edmonds", 0)
	}
	ns := time.Since(start).Nanoseconds() / loops
	runtime.ReadMemStats(&b)
	for _, part := range g.parts {
		if !e.feasibleAll(part) {
			t.Fatal("native solve infeasible")
		}
	}
	s, err := json.Marshal(e.sel)
	mustOK(t, err)
	t.Logf("MA61NATPERF family=%s partitions=%d loops=%d ns=%d alloc=%d allocs=%d bytes=%d sel=%x", fam, len(g.parts), loops, ns, (b.TotalAlloc-a.TotalAlloc)/loops, (b.Mallocs-a.Mallocs)/loops, e.retainedBytes(), sha256.Sum256(s))
}
