package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func (c *chunkCache) offerBase268(sum *[32]byte, data []byte, epoch uint64) {
	if !c.enabled() || len(data) == 0 {
		return
	}
	sh := c.shard(sum)
	fp := binary.LittleEndian.Uint64(sum[8:16]) | 1
	slot := &sh.door[(fp>>5)%uint64(len(sh.door))]
	if slot.Load() != fp {
		slot.Store(fp)
		return
	}
	sh.mu.RLock()
	_, present := sh.m[*sum]
	sh.mu.RUnlock()
	if present { // a run re-read a chunk that is already cached: nothing to copy
		return
	}
	if k := sh.throttle.Load(); k > 0 && sh.sightings.Add(1)&(1<<k-1) != 0 {
		return // admission is throttled: this repeat sighting is not the one that is copied
	}
	cp := bytes.Clone(data)
	sh.mu.Lock()
	if epoch != c.epoch.Load() {
		sh.mu.Unlock()
		sh.stale.Add(1)
		return
	}
	if old := sh.m[*sum]; old != nil { // raced with another reader of the same chunk
		sh.mu.Unlock()
		return
	}
	ev, stored, _, _ := sh.insertLocked(*sum, cp, int64(len(cp))+128, sh.gen)
	sh.mu.Unlock()
	sh.evictions.Add(ev)
	if stored && sh.admits.Add(1)-sh.snapAdmits.Load() >= chunkAdaptAdmits {
		sh.adapt()
	}
}

func TestMA268StaleOfferPanel(t *testing.T) {
	for _, size := range []int{64 << 10, 256 << 10} {
		body := make([]byte, size)
		for i := range body {
			body[i] = byte(i + i/929)
		}
		key := sha256.Sum256(body)
		for _, stale := range []bool{false, true} {
			for r := range 9 {
				for j := range 3 {
					a := (r + j) % 3
					c := newChunkCache(32 << 20)
					prev := c.epoch.Load()
					c.purge()
					fresh := c.epoch.Load()
					epoch := fresh
					if stale {
						epoch = prev
					}
					// Legitimate reader first-sighting primes the native repeat door. Stale
					// repeat offers may arrive after a purge completes while it is hot.
					c.offer(&key, body, fresh)
					var h0, h1 runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&h0)
					now := time.Now()
					for range 96 {
						if a == 1 {
							c.offer(&key, body, epoch)
						} else {
							c.offerBase268(&key, body, epoch)
						}
					}
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&h1)
					s := c.stats()
					if stale {
						if s.Entries != 0 || s.StaleDrop != 96 {
							t.Fatal(size, stale, a, s)
						}
					} else {
						got, ok := c.get(&key)
						if !ok || !bytes.Equal(got, body) || s.Entries != 1 || s.StaleDrop != 0 {
							t.Fatal(size, stale, a, s)
						}
					}
					fmt.Printf("MA268 %d %v %d %d 96 %d %d\n", size, stale, r, a, h1.TotalAlloc-h0.TotalAlloc, ns)
				}
			}
		}
	}
}
