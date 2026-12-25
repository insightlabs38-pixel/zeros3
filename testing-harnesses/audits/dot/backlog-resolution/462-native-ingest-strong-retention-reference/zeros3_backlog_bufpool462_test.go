package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestBacklogBufPool462(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 16<<20 {
		t.Fatal(e, len(raw))
	}
	raw = raw[:16<<20]
	original := debug.SetGCPercent(100)
	defer debug.SetGCPercent(original)
	defer func() {
		backlogPool462Strong = false
		for i := range backlogPool462 {
			backlogPool462[i] = nil
		}
		backlogPool462Held.Store(0)
	}()
	for _, gc := range []int{35, 100} {
		for _, repeat := range []bool{true, false} {
			t.Run(fmt.Sprintf("gc%d-repeat%t", gc, repeat), func(t *testing.T) {
				for _, strong := range []bool{false, true} {
					debug.SetGCPercent(gc)
					for i := range backlogPool462 {
						backlogPool462[i] = make(chan *[]byte, 16)
					}
					backlogPool462Strong = strong
					backlogPool462Held.Store(0)
					backlogPool462Hits.Store(0)
					backlogPool462Misses.Store(0)
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						s.Close()
						t.Fatal(e)
					}
					s.writeBinaryManifests = true
					runtime.GC()
					runtime.GC()
					var a, z, idle runtime.MemStats
					runtime.ReadMemStats(&a)
					const clients = 16
					const reqs = 12
					const size = 1 << 20
					expected := make([][]byte, clients*reqs)
					lat := make([]time.Duration, clients*reqs)
					errs := make([]error, clients*reqs)
					start := time.Now()
					var wg sync.WaitGroup
					for lane := 0; lane < clients; lane++ {
						wg.Add(1)
						go func() {
							defer wg.Done()
							for k := 0; k < reqs; k++ {
								i := lane*reqs + k
								seed := i
								if repeat {
									seed = i % 4
								}
								off := (seed * 97123) % (len(raw) - size)
								b := raw[off : off+size]
								expected[i] = b
								at := time.Now()
								done := s.beginOp()
								ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
								if e == nil {
									_, e = s.commitIngested("b", fmt.Sprintf("r/%05d", i), ing, "application/octet-stream", nil, putCondition{})
								}
								done()
								errs[i] = e
								lat[i] = time.Since(at)
							}
						}()
					}
					wg.Wait()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&z)
					for i, e := range errs {
						if e != nil {
							s.Close()
							t.Fatal("actual ingest", i, e)
						}
					}
					runtime.GC()
					runtime.GC()
					runtime.ReadMemStats(&idle)
					slices.Sort(lat)
					t.Logf("gc=%d repeat=%t strong=%t requests=%d elapsed=%s p50=%s p95=%s alloc=%d mallocs=%d gc_cycles=%d heap_before=%d heap_after=%d idle_heap=%d retained_bytes=%d hits=%d misses=%d", gc, repeat, strong, len(lat), elapsed, lat[len(lat)/2], lat[len(lat)*95/100], z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC, a.HeapAlloc, z.HeapAlloc, idle.HeapAlloc, backlogPool462Held.Load(), backlogPool462Hits.Load(), backlogPool462Misses.Load())
					if backlogPool462Held.Load() > backlogPool462Budget {
						s.Close()
						t.Fatal("bounded retained pool")
					}
					for i, b := range expected {
						o441Check(t, s, fmt.Sprintf("r/%05d", i), b)
					}
					o441Deep(t, s)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					backlogPool462Strong = false
					for i := range backlogPool462 {
						backlogPool462[i] = nil
					}
				}
			})
		}
	}
}
