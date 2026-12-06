package main

// DF43 lab harness (research only; copied into the repository root for a run, never committed there).
// TestDF43HeapPeak runs the DF39 integrated workload while sampling the live heap after every GC; whenever the
// post-GC live heap reaches a new maximum it writes an inuse heap profile, so the profile names the owners of
// the peak working set rather than of the end state.

import (
	"fmt"
	"os"
	"strings"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"testing"
	"time"
)

// TestDF43Timeline samples VmRSS, the live heap, the heap goal and total heap bytes every 20 ms during the DF39
// workload and writes them to $ZEROS3_DF43_HEAPDIR/timeline.tsv.
func TestDF43Timeline(t *testing.T) {
	out := os.Getenv("ZEROS3_DF43_HEAPDIR")
	if out == "" || os.Getenv("ZEROS3_DF39_PROFILE") == "" {
		t.Skip("set ZEROS3_DF43_HEAPDIR and ZEROS3_DF39_PROFILE")
	}
	f, err := os.Create(filepath.Join(out, "timeline.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stop, done := make(chan struct{}), make(chan struct{})
	t0 := time.Now()
	go func() {
		defer close(done)
		s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/heap/goal:bytes"}, {Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
		fmt.Fprintln(f, "ms\trss_kib\tlive\tgoal\tobjects\ttotal\treleased")
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
			}
			metrics.Read(s)
			rss := ""
			if st, err := os.ReadFile("/proc/self/status"); err == nil {
				for _, l := range strings.Split(string(st), "\n") {
					if strings.HasPrefix(l, "VmRSS:") {
						rss = strings.Fields(l)[1]
					}
				}
			}
			fmt.Fprintf(f, "%d\t%s\t%d\t%d\t%d\t%d\t%d\n", time.Since(t0).Milliseconds(), rss, s[0].Value.Uint64(), s[1].Value.Uint64(), s[2].Value.Uint64(), s[3].Value.Uint64(), s[4].Value.Uint64())
		}
	}()
	TestDF39IntegratedProfile(t)
	close(stop)
	<-done
}

func TestDF43HeapPeak(t *testing.T) {
	out := os.Getenv("ZEROS3_DF43_HEAPDIR")
	if out == "" || os.Getenv("ZEROS3_DF39_PROFILE") == "" {
		t.Skip("set ZEROS3_DF43_HEAPDIR and ZEROS3_DF39_PROFILE")
	}
	runtime.MemProfileRate = 64 << 10
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
		var max, lastCyc uint64
		for {
			select {
			case <-stop:
				t.Logf("DF43H max_live=%d", max)
				return
			case <-time.After(5 * time.Millisecond):
			}
			metrics.Read(s)
			live, cyc := s[0].Value.Uint64(), s[1].Value.Uint64()
			if cyc != lastCyc && live > max+max/50 {
				max, lastCyc = live, cyc
				f, err := os.Create(filepath.Join(out, "peak.heap"))
				if err == nil {
					pprof.Lookup("heap").WriteTo(f, 0)
					f.Close()
				}
			}
			lastCyc = cyc
		}
	}()
	TestDF39IntegratedProfile(t)
	close(stop)
	<-done
}
