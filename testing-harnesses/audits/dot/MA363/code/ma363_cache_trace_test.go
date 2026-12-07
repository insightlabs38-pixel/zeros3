package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma363TraceKey struct {
	payload []byte
	sum     [32]byte
}

func TestMA363CacheTrace(t *testing.T) {
	old := runtime.GOMAXPROCS(4)
	defer runtime.GOMAXPROCS(old)
	keys := make([]ma363TraceKey, 2048)
	for i := range keys {
		b := make([]byte, 8192)
		binary.LittleEndian.PutUint64(b, uint64(i+1))
		keys[i] = ma363TraceKey{b, sha256.Sum256(b)}
	}
	for _, shape := range []string{"uniform", "mixed", "drift"} {
		for _, workers := range []int{1, 4} {
			for rep := range 5 {
				c := newChunkCache(4 << 20)
				var jobs sync.WaitGroup
				var bad atomic.Bool
				start := time.Now()
				for w := range workers {
					jobs.Go(func() {
						rng := rand.New(rand.NewPCG(363, uint64(w+1)))
						for i := 0; i < 24000/workers; i++ {
							id := rng.IntN(len(keys))
							if shape != "uniform" && i%5 != 0 {
								id = rng.IntN(112)
								if shape == "drift" {
									id = (id + 257*(i/600)) % len(keys)
								}
							}
							k := &keys[id]
							if got, ok := c.get(&k.sum); ok {
								if !bytes.Equal(got, k.payload) {
									bad.Store(true)
								}
							} else {
								c.offer(&k.sum, k.payload, c.epoch.Load())
							}
						}
					})
				}
				jobs.Wait()
				if bad.Load() {
					t.Fatal("cache returned inexact verified bytes")
				}
				var hit, miss, admit uint64
				var peak int64
				for i := range c.shards {
					s := &c.shards[i]
					hit += uint64(s.hits.Load())
					miss += uint64(s.misses.Load())
					admit += uint64(s.admits.Load())
					peak = max(peak, int64(s.throttle.Load()))
				}
				if hit+miss != 24000 {
					t.Fatalf("missing lookups: %d", hit+miss)
				}
				fmt.Printf("MA363 %s %d %d %d %d %d %d %d\n", shape, workers, rep, hit, miss, admit, peak, time.Since(start).Microseconds())
			}
		}
	}
}
