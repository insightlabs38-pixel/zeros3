package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestLR176NativeDiskPressure(t *testing.T) {
	page := make([]byte, remotePageBytes)
	for i := range page {
		page[i] = byte(i * 77)
	}
	for _, capm := range []int{2, 8, 32} {
		for mode := 0; mode < 4; mode++ {
			dir := t.TempDir()
			stats := new(remoteStats)
			cache := openRemoteDiskCache(dir, int64(capm)<<20, stats)
			if cache == nil {
				t.Fatal("cache")
			}
			rng := rand.New(rand.NewSource(int64(capm*19 + mode)))
			var evictions, writes, skips, bursts, largest, untrackedTotal, eligibleBursts int64
			var hist [6]int64
			const n = 2816
			for i := 0; i < n; i++ {
				if mode == 3 && i == n/2 {
					cache.close()
					cache = openRemoteDiskCache(dir, int64(capm)<<20, stats)
					if cache == nil {
						t.Fatal("reopen")
					}
				}
				obj, idx := i, 0
				switch mode {
				case 1:
					obj, idx = rng.Intn(234), rng.Intn(56)
				case 2:
					obj, idx = 1, i
				}
				name := fmt.Sprintf("obj-%06d.rpc", obj)
				cache.mu.Lock()
				before, knownBefore := len(cache.files), cache.files[name] != nil
				cache.mu.Unlock()
				be, bw := stats.DiskEvictions.Load(), stats.DiskWrites.Load()
				cache.put(name, int64(idx), page)
				e, w := stats.DiskEvictions.Load()-be, stats.DiskWrites.Load()-bw
				if w == 0 {
					skips++
				} else {
					writes += w
				}
				evictions += e
				if e > 0 {
					bursts++
					largest = max(largest, e)
					bin := 0
					switch {
					case e > 256:
						bin = 5
					case e > 64:
						bin = 4
					case e > 16:
						bin = 3
					case e > 4:
						bin = 2
					case e > 1:
						bin = 1
					}
					hist[bin]++
					cache.mu.Lock()
					used, after, knownAfter := cache.used, len(cache.files), cache.files[name] != nil
					cache.mu.Unlock()
					registered := int64(before - after)
					if !knownBefore && knownAfter {
						registered++
					}
					if registered < 0 || registered > e {
						t.Fatal("registration accounting", before, after, e, registered)
					}
					untrackedTotal += e - registered
					if before >= 256 && registered > 32 {
						eligibleBursts++
					}
					fmt.Printf("LR176_EVENT %d %d %d %d %d %d %d %d\n", capm, mode, i, e, w, used, before, registered)
				}
			}
			ents, e := os.ReadDir(dir)
			if e != nil {
				t.Fatal(e)
			}
			physical := int64(0)
			for _, x := range ents {
				physical += allocatedBytes(filepath.Join(dir, x.Name()))
			}
			if mode == 0 || mode == 3 {
				key := fmt.Sprintf("obj-%06d.rpc", n-1)
				got, ok := cache.get(key, 0, len(page))
				if !ok || !bytes.Equal(got, page) {
					t.Fatal(capm, mode, "survivor mismatch")
				}
			}
			fmt.Printf("LR176_SUMMARY %d %d %d %d %d %d %d %d %d %d %d %d %v\n", capm, mode, evictions, bursts, largest, writes, skips, physical, cache.bytes(), len(ents), untrackedTotal, eligibleBursts, hist)
			cache.close()
		}
	}
}
