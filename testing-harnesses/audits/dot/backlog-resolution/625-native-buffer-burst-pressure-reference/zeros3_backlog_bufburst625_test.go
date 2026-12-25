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

func drain625() {
	for i := range backlogPool462 {
		for draining := true; draining; {
			select {
			case p := <-backlogPool462[i]:
				backlogPool462Held.Add(-int64(cap(*p)))
			default:
				draining = false
			}
		}
	}
}
func TestBacklogBufferBurst625(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_625_TENSORS"), "base-subset.safetensors"))
	if e != nil || len(raw) < 8<<20 {
		t.Fatal("real source data", e)
	}
	gc := debug.SetGCPercent(100)
	defer debug.SetGCPercent(gc)
	oldLimit := debug.SetMemoryLimit(1 << 60)
	defer debug.SetMemoryLimit(oldLimit)
	for _, limit := range []int64{96 << 20, 192 << 20} {
		for _, repeat := range []bool{true, false} {
			t.Run(fmt.Sprintf("%d-%t", limit, repeat), func(t *testing.T) {
				for _, arm := range []int{0, 1, 2} {
					t.Run(fmt.Sprint(arm), func(t *testing.T) {
						debug.SetMemoryLimit(limit)
						for i := range backlogPool462 {
							backlogPool462[i] = make(chan *[]byte, 16)
						}
						backlogPool462Strong = arm != 0
						backlogPool462Held.Store(0)
						backlogPool462Hits.Store(0)
						backlogPool462Misses.Store(0)
						// Independent, real live application heap. Go limit is soft; report actual heap and GC, do not infer physical RSS.
						live := make([]byte, 24<<20)
						for i := 0; i < len(live); i += 4096 {
							live[i] = byte(i >> 12)
						}
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						s.writeBinaryManifests = true
						defer func() {
							s.Close()
							backlogPool462Strong = false
							drain625()
							for i := range backlogPool462 {
								backlogPool462[i] = nil
							}
						}()
						const lanes = 12
						const reqs = 6
						const bursts = 3
						const size = 1 << 20
						expect := make([][]byte, lanes*reqs*bursts)
						lat := make([]time.Duration, len(expect))
						errs := make([]error, len(expect))
						runtime.GC()
						runtime.GC()
						var baseline runtime.MemStats
						runtime.ReadMemStats(&baseline)
						var allocated uint64
						var totalTime time.Duration
						var peakIdle uint64
						var totalGC uint32
						for burst := 0; burst < bursts; burst++ {
							var a, b, idle runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var wg sync.WaitGroup
							for lane := 0; lane < lanes; lane++ {
								wg.Add(1)
								go func(lane int) {
									defer wg.Done()
									for k := 0; k < reqs; k++ {
										i := burst*lanes*reqs + lane*reqs + k
										seed := i
										if repeat {
											seed = i % 4
										}
										off := (seed * 97123) % (len(raw) - size)
										body := raw[off : off+size]
										expect[i] = body
										at := time.Now()
										done := s.beginOp()
										ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
										if e == nil {
											_, e = s.commitIngested("b", fmt.Sprintf("r/%05d", i), ing, "application/octet-stream", nil, putCondition{})
										}
										done()
										errs[i] = e
										lat[i] = time.Since(at)
									}
								}(lane)
							}
							wg.Wait()
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							allocated += b.TotalAlloc - a.TotalAlloc
							totalGC += b.NumGC - a.NumGC
							totalTime += elapsed
							for i := burst * lanes * reqs; i < (burst+1)*lanes*reqs; i++ {
								if errs[i] != nil {
									t.Fatal("native ingest", i, errs[i])
								}
							}
							if arm == 2 {
								drain625()
							}
							runtime.GC()
							runtime.GC()
							runtime.ReadMemStats(&idle)
							peakIdle = max(peakIdle, idle.HeapAlloc)
							if backlogPool462Held.Load() > backlogPool462Budget || backlogPool462Held.Load() < 0 {
								t.Fatal("retention budget")
							}
							t.Logf("burst limit=%d repeat=%t arm=%d index=%d active_alloc=%d active_gc=%d wall=%s idle_heap=%d retained=%d", limit, repeat, arm, burst, b.TotalAlloc-a.TotalAlloc, b.NumGC-a.NumGC, elapsed, idle.HeapAlloc, backlogPool462Held.Load())
						}
						slices.Sort(lat)
						t.Logf("aggregate limit=%d repeat=%t arm=%d requested=%d active_alloc=%d active_gc=%d active_wall=%s p95=%s idle_peak=%d baseline_heap=%d hits=%d misses=%d", limit, repeat, arm, len(lat), allocated, totalGC, totalTime, lat[len(lat)*95/100], peakIdle, baseline.HeapAlloc, backlogPool462Hits.Load(), backlogPool462Misses.Load())
						for i, b := range expect {
							o441Check(t, s, fmt.Sprintf("r/%05d", i), b)
						}
						o441Deep(t, s)
						runtime.KeepAlive(live)
					})
				}
			})
		}
	}
}
