package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogRelPool474(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, path := range []string{"elf116-corpus/rg-14.1.1.elf", "dex111-corpus/calendar-25.dex"} {
		raw, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{4096, 16384} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(path), size), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close(); backlogRel474 = false; backlogRel474Pool = sync.Pool{} }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				const n = 512
				var expected [][]byte
				for i := 0; i < n; i++ {
					off := (i * 7919) % (len(raw) - size)
					b := bytes.Clone(raw[off : off+size])
					expected = append(expected, b)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("r/%05d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				baseline, e := s.computeReachability(false)
				if e != nil || !baseline.JournalOK || !baseline.issueTracker.ok() {
					t.Fatal(e)
				}
				for rep := 0; rep < 4; rep++ {
					for j := 0; j < 2; j++ {
						pool := (rep+j)%2 == 1
						backlogRel474Pool = sync.Pool{}
						backlogRel474 = pool
						runtime.GC()
						runtime.GC()
						var a, b, after runtime.MemStats
						runtime.ReadMemStats(&a)
						calls := backlogRel474Calls.Load()
						at := time.Now()
						var rr reachabilityResult
						for k := 0; k < 4; k++ {
							rr, e = s.computeReachability(false)
							if e != nil || !rr.JournalOK || !rr.issueTracker.ok() {
								t.Fatal(e)
							}
							if !maps.Equal(rr.ReferencedChunks, baseline.ReferencedChunks) || !maps.Equal(rr.ChunkLength, baseline.ChunkLength) || !maps.Equal(rr.ManifestSHA, baseline.ManifestSHA) {
								t.Fatal("stock exact reachable state")
							}
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						runtime.GC()
						runtime.GC()
						runtime.ReadMemStats(&after)
						t.Logf("relative_calls=%d pool=%t rep=%d scans=4 alloc=%d mallocs=%d gc_cycles=%d wall=%s initial_heap=%d heap_after=%d idle_heap=%d", backlogRel474Calls.Load()-calls, pool, rep, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, b.NumGC-a.NumGC, wall, a.HeapAlloc, b.HeapAlloc, after.HeapAlloc)
						runtime.KeepAlive(rr)
					}
				}
				for _, pool := range []bool{false, true} {
					backlogRel474 = pool
					for i, b := range expected {
						o441Check(t, s, fmt.Sprintf("r/%05d", i), b)
					}
					o441Deep(t, s)
				}
			})
		}
	}
}
