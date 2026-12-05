//go:build linux && amd64

package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lr25IO(t testing.TB) [3]int64 {
	t.Helper()
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	var vals [3]int64
	for _, line := range strings.Split(string(b), "\n") {
		key, r, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		for i, k := range []string{"rchar", "syscr", "read_bytes"} {
			if k == key {
				vals[i], e = strconv.ParseInt(strings.TrimSpace(r), 10, 64)
				if e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	return vals
}
func lr25CPU(t testing.TB) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func lr25HintCold(t testing.TB, st *packState) {
	t.Helper()
	for _, lv := range st.levels {
		if lv.run == nil {
			continue
		}
		fd := lv.run.run.f.Fd()
		// Linux POSIX_FADV_DONTNEED (value 4), scoped to this disposable run.
		// This is a hint only. Counters, not success, say if disk I/O occurred.
		if _, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, fd, 0, 0, 4, 0, 0); e != 0 {
			t.Fatalf("fadvise: %v", e)
		}
	}
}

func lr25MeasureIO(t testing.TB, s *Store, st *packState, live *liveSet, label string, cold bool) {
	t.Helper()
	modes := append(slices.Clone(lr25Modes), "point", "sorted-point")
	for rep := 0; rep < 4; rep++ {
		for i := range modes {
			m := modes[(rep*3+i)%len(modes)]
			f := func() []packUsage {
				if m == "stock" {
					return packUsagesForState(st, live)
				}
				return lr25Usage(st, live, m, nil)
			}
			if cold {
				lr25HintCold(t, st)
			} else {
				lr25Sink = f()
			}
			samples := 1
			if !cold {
				samples = 3
			}
			rs := s.locRuns.stats.RowsRead.Load()
			io := lr25IO(t)
			base := lr25CPU(t)
			wall := time.Now()
			for j := 0; j < samples; j++ {
				lr25Sink = f()
			}
			dur := time.Since(wall).Microseconds()
			elapsed := lr25CPU(t) - base
			diff := lr25IO(t)
			t.Logf("LR25IO %s coldHint=%t mode=%s rep=%d iters=%d cpuUS=%d wallUS=%d rchar=%d syscr=%d readBytes=%d pointRows=%d", label, cold, m, rep, samples, elapsed, dur, diff[0]-io[0], diff[1]-io[1], diff[2]-io[2], s.locRuns.stats.RowsRead.Load()-rs)
		}
	}
}

func TestLR25RunIODensity(t *testing.T) {
	n := df18Env("LR25_N", 131072)
	s, st := lr25Obtain(t, n)
	for _, stride := range []int{1, 8, 32, 128, 1024} {
		l := lr25Live(n, stride, 7)
		for _, m := range []string{"point", "sorted-point"} {
			if !slices.Equal(packUsagesForState(st, l), lr25Usage(st, l, m, nil)) {
				t.Fatalf("point baseline %s changed healthy usage", m)
			}
		}
		label := fmt.Sprintf("n=%d stride=%d marks=%d", n, stride, l.chunks.len()+l.manifests.len())
		for _, cold := range []bool{false, true} {
			lr25MeasureIO(t, s, st, l, label, cold)
		}
	}
}
