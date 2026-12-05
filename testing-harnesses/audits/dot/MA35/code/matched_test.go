//go:build linux

package main

import (
	"fmt"
	"syscall"
	"testing"
	"time"
)

func ma35CPU(t testing.TB) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

// Fixed-work, rotated repeats supplement noisy wall-clock runs. The
// resident loop is a post-screen control, not a first-round candidate.
func TestMA35MatchedCPU(t *testing.T) {
	for _, levels := range []int{1, 4} {
		for _, mode := range []string{"zero", "recent"} {
			if levels > 1 && mode == "zero" {
				continue
			}
			st, sums := ma35Fixture(ma35Shape{levels: levels, digests: 131072, copies: levels > 1, retire: mode == "recent"})
			for _, stride := range []int{1, 8, 32, 128, 256, 1024} {
				for _, man := range []int{0, 7} {
					l := ma35Live(sums, stride, man)
					ma35Assert(t, st, l)
					if got, want := ma35Resident(st, l), ma35Reference(st, l); len(got) != len(want) {
						t.Fatal("resident length")
					} else {
						for i := range got {
							if got[i] != want[i] {
								t.Fatal("resident usage differs")
							}
						}
					}
					methods := []struct {
						name string
						fn   func(*packState, *liveSet) []packUsage
					}{
						{"base", ma35Reference}, {"sparse", ma35Sparse}, {"probe", ma35Probe}, {"merge", ma35Merge}, {"lookup", ma35AlwaysProbe}, {"resident", ma35Resident},
					}
					runs := 6
					for rep := 0; rep < 6; rep++ {
						for k := range methods {
							v := methods[(k+rep)%len(methods)]
							ma35UsageSink = v.fn(st, l)
							iters := runs
							if (v.name == "sparse" || v.name == "lookup") && stride >= 128 {
								iters = 256
							}
							begin := ma35CPU(t)
							wall := time.Now()
							for j := 0; j < iters; j++ {
								ma35UsageSink = v.fn(st, l)
							}
							us := ma35CPU(t) - begin
							t.Logf("MA35CPU levels=%d mode=%s stride=%d man=%d rep=%d lane=%s iters=%d cpuUS=%d wallUS=%d", levels, mode, stride, man, rep, v.name, iters, us, time.Since(wall).Microseconds())
						}
					}
				}
			}
		}
	}
	fmt.Sprint(ma35UsageSink[:0]) // retain the result sink through the final measurement
}
