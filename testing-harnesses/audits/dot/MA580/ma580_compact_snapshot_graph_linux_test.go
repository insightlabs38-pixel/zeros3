package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMA580ActualSnapshotGraph(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	fixtures := os.Getenv("MA551_FIXTURES")
	if fixtures == "" {
		t.Fatal("require previously frozen native stores")
	}
	for _, f := range []string{"curl-8.21.0.tar.gz", "nginx-1.28.3.tar.gz"} {
		for _, snap := range []int{0, 3} {
			cell := fmt.Sprintf("%s-%d", f, snap)
			t.Run(cell, func(t *testing.T) {
				t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
				t.Setenv("ZEROS3_MAINT_WORKERS", "1")
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(fixtures, f))))
				s := b3Store(t, dir, true)
				if !s.graphAdmitted() {
					t.Fatal("fixture is not a live-graph store")
				}
				ids := make([]string, snap)
				for j := range ids {
					e, err := s.captureSnapshotEntries("obj-primary", "")
					mustOK(t, err)
					ids[j] = fmt.Sprintf("019b8952-3a75-7000-8000-%012d", j+1)
					if len(e) == 0 {
						t.Fatal("real fixture has no namespace entries")
					}
					mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: ids[j], CreatedAt: time.Unix(1770000000+int64(j), 0).UTC(), SourceBucket: "obj-primary", Entries: e}))
				}
				for k := range 6 {
					s.graphDrop()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					pc, w := ma483CPU(t), time.Now()
					rr, rep := df49Mark(t, s, true)
					cpu, wall := ma483CPU(t)-pc, time.Since(w)
					runtime.ReadMemStats(&b)
					if !rr.OK() || s.graph == nil || rep.GraphMark != "rebuild: no graph" || s.graph.sroots != rr.SnapshotRootCount || (snap > 0) != (rr.SnapshotRootCount > 0) {
						t.Fatalf("graph fixture not admitted: %s with %d snapshot roots/valid %t", rep.GraphMark, rr.SnapshotRootCount, rr.OK())
					}
					df49Check(t, s, cell, rr)
					var retained int
					for _, gs := range s.graph.snaps {
						if !gs.kept {
							t.Fatal("canonical actual snapshot was not kept")
						}
						retained += cap(gs.roots) * int(unsafe.Sizeof(graphSnapRoot{}))
					}
					t.Logf("MA580 cell=%s cycle=%d roots=%d graphBytes=%d physicalRootsB=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", cell, k, rr.SnapshotRootCount, rep.GraphBytes, retained, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
				if snap > 0 {
					mustOK(t, s.deleteSnapshot(ids[1]))
					rr, rep := df49Mark(t, s, true)
					if rep.GraphMark != "delta" {
						t.Fatalf("retained root removal unexpectedly rebuilt: %s", rep.GraphMark)
					}
					df49Check(t, s, "after one retained snapshot deleted", rr)
				}
			})
		}
	}
}
