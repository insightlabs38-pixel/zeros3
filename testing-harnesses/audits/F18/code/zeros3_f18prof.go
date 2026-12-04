package main

// F18 research tooling (not for integration): CPU profile of a CLI run when ZEROS3_F18_CPUPROFILE is set; heap
// profile (in-use at the largest live heap seen, sampled every 500 ms) when ZEROS3_F18_HEAPPROFILE is set.

import (
	"os"
	"runtime/metrics"
	"runtime/pprof"
	"time"
)

var f18ProfFile *os.File

func init() {
	if p := os.Getenv("ZEROS3_F18_CPUPROFILE"); p != "" {
		if f, err := os.Create(p); err == nil && pprof.StartCPUProfile(f) == nil {
			f18ProfFile = f
		}
	}
	if p := os.Getenv("ZEROS3_F18_HEAPPROFILE"); p != "" {
		go func() {
			s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
			var best uint64
			for range time.Tick(500 * time.Millisecond) {
				metrics.Read(s)
				if live := s[0].Value.Uint64(); live > best+best/20 {
					best = live
					if f, err := os.Create(p + ".tmp"); err == nil {
						pprof.Lookup("heap").WriteTo(f, 0)
						f.Close()
						os.Rename(p+".tmp", p)
					}
				}
			}
		}()
	}
}

func f18StopProfile() {
	if f18ProfFile != nil {
		pprof.StopCPUProfile()
		f18ProfFile.Close()
		f18ProfFile = nil
	}
}
