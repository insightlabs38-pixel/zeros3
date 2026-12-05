//go:build linux && amd64

package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lr25ProductPanel(t *testing.T, st *packState, l *liveSet, label string) {
	t.Helper()
	if !slices.Equal(lr25Reference(st, l), packUsagesForState(st, l)) {
		t.Fatal("production guard changed an exact usage field")
	}
	var rows int64
	for _, ix := range st.levels {
		if ix.run != nil {
			rows += int64(ix.run.run.count)
		}
	}
	mark := l.chunks.len() + l.manifests.len()
	t.Logf("LR25GATE %s physicalRunRows=%d marks=%d eligible=%t", label, rows, mark, rows >= 1024 && mark <= 8192 && int64(mark) <= rows/16)
	f := []func(*packState, *liveSet) []packUsage{lr25Reference, packUsagesForState}
	for _, cold := range []bool{false, true} {
		n := 1
		if !cold {
			n = 4
		}
		for rep := 0; rep < 6; rep++ {
			for k := 0; k < 2; k++ {
				mode := (rep + k) % 2
				if cold {
					lr25HintCold(t, st)
				} else {
					lr25Sink = f[mode](st, l)
				}
				iobefore := lr25IO(t)
				cpu := lr25CPU(t)
				wall := time.Now()
				for j := 0; j < n; j++ {
					lr25Sink = f[mode](st, l)
				}
				elapsed := time.Since(wall).Microseconds()
				c := lr25CPU(t) - cpu
				ioafter := lr25IO(t)
				t.Logf("LR25PROD %s coldHint=%t rep=%d mode=%s iters=%d cpuUS=%d wallUS=%d rchar=%d readBytes=%d", label, cold, rep, []string{"stock", "patch"}[mode], n, c, elapsed, ioafter[0]-iobefore[0], ioafter[2]-iobefore[2])
			}
		}
	}
	for k, fn := range f {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		for j := 0; j < 7; j++ {
			lr25Sink = fn(st, l)
		}
		runtime.ReadMemStats(&b)
		t.Logf("LR25MEM %s mode=%s iters=7 allocatedB=%d mallocs=%d", label, []string{"stock", "patch"}[k], b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
	}
}
func TestLR25ProductionPanel(t *testing.T) {
	n := df18Env("LR25_N", 131072)
	_, st := lr25Obtain(t, n)
	for _, d := range []int{1, 8, 32, 128, 1024} {
		l := lr25Live(n, d, 7)
		lr25ProductPanel(t, st, l, fmt.Sprintf("n=%d stride=%d", n, d))
	}
}
