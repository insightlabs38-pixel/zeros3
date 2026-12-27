//go:build df235lab

package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// go test -tags df235lab -run TestDF235Scale -v .   (raw/scale.txt)
func TestDF235Scale(t *testing.T) {
	root := filepath.Join(t.TempDir(), "s")
	s, err := openStoreWith(root, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.KeepVersions("b"))
	n := 100_000
	for v := range 2 {
		for i := range n {
			_, err := s.PutObject("b", fmt.Sprintf("k/%06d", i), []byte(fmt.Sprintf("%d %d", v, i)), "", nil)
			mustOK(t, err)
		}
	}
	mustOK(t, s.Close())
	for r := range 3 {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t0 := time.Now()
		p, err := makeRecoveryPlan(root, nil, nil)
		mustOK(t, err)
		d := time.Since(t0)
		runtime.ReadMemStats(&b)
		seal, _ := p.seal()
		t.Logf("round %d: %d keys x 2 versions: plan %v, %d bytes, allocated %.0f MB, peak heap %.0f MB", r, n, d.Round(time.Millisecond), len(seal),
			float64(b.TotalAlloc-a.TotalAlloc)/1e6, float64(b.HeapSys)/1e6)
	}
}
