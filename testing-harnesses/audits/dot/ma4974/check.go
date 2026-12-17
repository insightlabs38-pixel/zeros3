package main

import (
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma4974CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4974ExactCohortHash(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 8, 9, 32, 64, 65, 191} {
		t.Run(fmt.Sprintf("n%d", n), func(t *testing.T) {
			type in struct {
				names  map[string]struct{}
				ignore bool
			}
			const shapes = 24
			cases := make([]in, shapes)
			want := make([]string, shapes)
			for j := range cases {
				m := make(map[string]struct{}, n)
				for i := range n {
					a := fmt.Sprintf("%c\x00源-%d\x00name-%d\xff-%c", rune(32+(i*59+j)%240), i, j, rune(31+(i+j*61)%127))
					if i%2 == 0 {
						a = "\x00" + a
					}
					m[a] = struct{}{}
				}
				cases[j] = in{names: m, ignore: j%11 == 10}
				want[j] = stockCohort(m, cases[j].ignore)
			}
			out := make([]string, shapes*192)
			fns := []func(map[string]struct{}, bool) string{stockCohort, digestCohort, bounded8, bounded64, stockCohort}
			for r := 0; r < 6; r++ {
				for j := 0; j < 5; j++ {
					arm := (r + j) % 5
					fn := fns[arm]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma4974CPU(t)
					ts := time.Now()
					for i := range out {
						c := cases[i%shapes]
						out[i] = fn(c.names, c.ignore)
					}
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4974CPU(t) - cpu
					runtime.ReadMemStats(&b)
					for start := 0; start < len(out); start += shapes {
						if !slices.Equal(out[start:start+shapes], want) {
							t.Fatalf("different hash for arm=%d", arm)
						}
					}
					t.Logf("MA4974 shape=n%d r=%d arm=%d requests=%d alloc=%d cpu_ns=%d ns=%d", n, r, arm, len(out), b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
