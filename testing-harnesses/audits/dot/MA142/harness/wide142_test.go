package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestMA142PairedWide(t *testing.T) {
	if os.Getenv("ZS_MA142_WIDE") == "" {
		t.Skip("set ZS_MA142_WIDE=on")
	}
	const width = 65536
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, dest := range []tier{tierWarm, tierCold} {
		groups := make([][][32]byte, 4)
		for i := range groups {
			groups[i] = pack142(t, s, dest, 1+int(dest)*1000000+i*100000, 96, width, nil)
		}
		for _, shape := range []string{"one", "grouped", "alternating"} {
			var keys [][32]byte
			if shape == "one" {
				keys = groups[0]
			} else if shape == "grouped" {
				for _, g := range groups {
					keys = append(keys, g...)
				}
			} else {
				for i := range groups[0] {
					for _, g := range groups {
						keys = append(keys, g[i])
					}
				}
			}
			errs := make([]error, len(keys))
			verify := func(mode string) {
				parallelForState(len(keys), 2, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
					func(h *packHandles, i int) {
						if mode == "handle" {
							errs[i] = s.copyAtTierH(keys[i], dest, nil, h)
						} else {
							errs[i] = s.copyAtTier(keys[i], dest, nil)
						}
					})
				for _, e := range errs {
					mustOK(t, e)
				}
			}
			verify("handle")
			for _, policy := range []string{"normal", "no-gc"} {
				for n := 0; n < 10; n++ {
					modes := []string{"open", "handle"}
					if n%2 != 0 {
						modes[0], modes[1] = modes[1], modes[0]
					}
					for _, mode := range modes {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						saved := debug.SetGCPercent(73)
						if policy == "no-gc" {
							debug.SetGCPercent(-1)
						}
						start := time.Now()
						verify(mode)
						took := time.Since(start)
						debug.SetGCPercent(saved)
						runtime.ReadMemStats(&b)
						fmt.Printf("WIDE142\t%s\t%s\t%s\t%d\t%s\t%d\t%d\t%d\n", dest.String(), shape, policy, n, mode, took.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.NumGC-a.NumGC)
					}
				}
			}
		}
	}
}
