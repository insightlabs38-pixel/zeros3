package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

func TestMA582FixedDeletePruneDelta(t *testing.T) {
	fixtures := os.Getenv("MA551_FIXTURES")
	if fixtures == "" {
		t.Fatal("require frozen native stores")
	}
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	for _, c := range []struct {
		family, file string
		step         int
	}{
		{"curl-small", "curl-8.21.0.tar.gz", 8},
		{"curl-wide", "curl-8.21.0.tar.gz", 64},
		{"nginx-wide", "nginx-1.28.3.tar.gz", 32},
	} {
		t.Run(c.family, func(t *testing.T) {
			t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
			t.Setenv("ZEROS3_MAINT_WORKERS", "1")
			d := t.TempDir()
			mustOK(t, os.CopyFS(d, os.DirFS(filepath.Join(fixtures, c.file))))
			s := b3Store(t, d, true)
			const bucket = "obj-primary"
			prune := func() {
				zero := 0
				w, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: bucket, KeepLast: &zero})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&w))
			}
			prune()
			es, e := s.captureSnapshotEntries(bucket, "")
			mustOK(t, e)
			var keys []string
			for _, en := range es {
				keys = append(keys, en.Key)
			}
			sort.Strings(keys)
			if len(keys) < 6*c.step+1 || !s.graphAdmitted() {
				t.Fatal("frozen store cardinality/admission mismatch")
			}
			rr, _ := df49Mark(t, s, true)
			df49Check(t, s, "initial fixed graph", rr)
			for cycle := range 6 {
				for _, k := range keys[cycle*c.step : (cycle+1)*c.step] {
					mustOK(t, s.DeleteObject(bucket, k))
				}
				prune()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				w := ma483CPU(t)
				v, rep := df49Mark(t, s, true)
				cpu := ma483CPU(t) - w
				runtime.ReadMemStats(&b)
				if rep.GraphMark != "delta" || rep.GraphReads < 1 || !v.OK() {
					t.Fatalf("expected authentic native delete delta: %s reads=%d", rep.GraphMark, rep.GraphReads)
				}
				df49Check(t, s, "exact live-set and counts after prune", v)
				t.Logf("MA575 family=%s cycle=%d count=%d delta=%d graphReads=%d live=%d cpuNS=%d allocB=%d allocs=%d", c.family, cycle, len(keys), c.step, rep.GraphReads, s.graph.chunks.live, cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		})
	}
}
