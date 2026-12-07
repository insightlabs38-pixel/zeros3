package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMA575NativeGraphDeltas(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	data := os.Getenv("LR275_INPUT")
	if data == "" {
		t.Fatal("authentic release histories required")
	}
	for _, c := range []struct {
		family, old, new string
		count, delta     int
	}{
		{"curl-fast", "curl-8.20.0", "curl-8.23.0", 400, 8},
		{"curl-wide", "curl-8.20.0", "curl-8.23.0", 600, 64},
		{"lua-wide", "lua-5.4.6", "lua-5.4.9", 35, 10},
	} {
		t.Run(c.family, func(t *testing.T) {
			fs := lr275Read(t, filepath.Join(data, c.old+".tar.gz"), 0)
			later := lr275Read(t, filepath.Join(data, c.new+".tar.gz"), 1)
			prev := make(map[string]lr275File)
			for _, f := range fs {
				prev[f.name] = f
			}
			var old, new []lr275File
			for _, f := range later {
				a, ok := prev[f.name]
				if ok && a.sha != f.sha {
					old = append(old, a)
					new = append(new, f)
				}
			}
			if len(new) < c.count {
				c.count = len(new)
			}
			if c.count < 3*c.delta+2 {
				t.Fatalf("not enough authentic changed files: %d, delta %d", c.count, c.delta)
			}
			s, _ := df48Store(t)
			defer s.Close()
			mustOK(t, s.CreateBucket("corpus"))
			put := func(i int, f lr275File) {
				_, e := s.PutObject("corpus", fmt.Sprintf("v-%06d", i), f.data, "application/octet-stream", nil)
				mustOK(t, e)
			}
			for i := 0; i < c.count; i++ {
				put(i, old[i])
			}
			s.sealSegments()
			rr, _ := df49Mark(t, s, true)
			df49Check(t, s, "initial", rr)
			for k := 0; k < 6; k++ {
				for j := 0; j < c.delta; j++ {
					i := j + ((k / 2) * c.delta)
					f := new[i]
					if k%2 == 1 {
						f = old[i]
					}
					put(i, f)
				}
				zero := 0
				links, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "corpus", KeepLast: &zero})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&links))
				s.sealSegments()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				pc := ma483CPU(t)
				r, report := df49Mark(t, s, true)
				elapsed := ma483CPU(t) - pc
				runtime.ReadMemStats(&b)
				if report.GraphMark != "delta" || report.GraphReads < 2 || !r.OK() {
					t.Fatalf("expected native incremental mark: %s reads=%d valid=%t", report.GraphMark, report.GraphReads, r.OK())
				}
				df49Check(t, s, "native archive membership", r)
				t.Logf("MA575 family=%s cycle=%d count=%d delta=%d graphReads=%d live=%d cpuNS=%d allocB=%d allocs=%d", c.family, k, c.count, c.delta, report.GraphReads, s.graph.chunks.live, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		})
	}
}
