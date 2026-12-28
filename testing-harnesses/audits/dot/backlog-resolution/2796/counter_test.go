package countertest

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCounterTelemetry(t *testing.T) {
	const iterations = 100000
	prev := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(prev)
	for _, p := range []int{1, 2, 4, 8} {
		runtime.GOMAXPROCS(p)
		for _, cadence := range []int{0, 4096, 64, 1} {
			for rep := 0; rep < 6; rep++ {
				sharded := rep%2 != 0
				var calls, bytes atomic.Int64
				var sc, sb sync.Counter[int64]
				var wg sync.WaitGroup
				var observed atomic.Int64
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for worker := 0; worker < p; worker++ {
					wg.Go(func() {
						var last int64
						for i := 0; i < iterations; i++ {
							// Two telemetry-only updates representing one operation and its byte count.
							if sharded {
								sc.Add(1)
								sb.Add(4096)
							} else {
								calls.Add(1)
								bytes.Add(4096)
							}
							if cadence > 0 && i%cadence == 0 {
								if sharded {
									last = sc.Value() + sb.Value()
								} else {
									last = calls.Load() + bytes.Load()
								}
							}
						}
						observed.Add(last)
					})
				}
				wg.Wait()
				elapsed := time.Since(at)
				runtime.ReadMemStats(&after)
				n, b := calls.Load(), bytes.Load()
				if sharded {
					n, b = sc.Value(), sb.Value()
				}
				if n != int64(p*iterations) || b != n*4096 {
					t.Fatal("exact quiescent telemetry total", n, b)
				}
				t.Logf("Go1.28rc1 telemetry workers=%d sample-every=%d sharded=%t operations=%d wall=%s allocated=%d sample-sink=%d", p, cadence, sharded, n, elapsed, after.TotalAlloc-before.TotalAlloc, observed.Load())
			}
		}
	}
}
