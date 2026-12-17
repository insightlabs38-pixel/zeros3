package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func ma4964CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4964RegistrationSweep(t *testing.T) {
	root := "/synthetic/cold"
	for _, shape := range []struct {
		name          string
		global, local int
	}{
		{"quiet_128", 128, 0}, {"quiet_4096", 4096, 4}, {"quiet_65536", 65536, 128}, {"all_local", 4096, 4096}, {"almost_empty", 4, 4},
	} {
		t.Run(shape.name, func(t *testing.T) {
			var stock sync.Map
			roster := map[string][]string{}
			live := map[string]bool{}
			var expect []string
			for i := range shape.global {
				dir := root
				if i >= shape.local {
					dir = fmt.Sprintf("%s-suffix%d", root, (i-shape.local)%64)
				}
				p := filepath.Join(dir, fmt.Sprintf("%08d.pack", i))
				stock.Store(p, i)
				roster[dir] = append(roster[dir], p)
				if i < shape.local {
					if i%5 != 4 {
						live[p] = true
					} else {
						expect = append(expect, p)
					}
				}
			}
			sort.Strings(expect)
			for r := 0; r < 8; r++ {
				for j := 0; j < 3; j++ {
					arm := (r + j) % 3
					scanned := 0
					seen := func(string) bool { scanned++; return true }
					got := make([]string, 0, len(expect))
					drop := func(p string) { got = append(got, p) }
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					cpu := ma4964CPU(t)
					ts := time.Now()
					if arm == 1 {
						ma4964Directory(root, live, roster, seen, drop)
					} else {
						ma4964Stock(root, live, &stock, shape.global > 0, seen, drop)
					}
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4964CPU(t) - cpu
					runtime.ReadMemStats(&b)
					sort.Strings(got)
					need := shape.global
					if arm == 1 {
						need = shape.local
					}
					if need != scanned || !slices.Equal(got, expect) {
						t.Fatalf("membership mismatch: visits %d/%d keys %d/%d", scanned, need, len(got), len(expect))
					}
					t.Logf("MA4964 shape=%s r=%d arm=%d visits=%d retired=%d alloc=%d cpu_ns=%d ns=%d", shape.name, r, arm, scanned, len(got), b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
