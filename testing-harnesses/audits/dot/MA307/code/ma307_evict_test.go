package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA307EvictPhysicalPairs(t *testing.T) {
	for _, cell := range [][2]int{{256, 1}, {1024, 11}, {1024, 100}, {4096, 39}, {4096, 1000}, {4096, 3300}} {
		count, drop := cell[0], cell[1]
		var expect []bool
		perm := rand.New(rand.NewSource(int64(count))).Perm(count)
		last := make([]int64, count)
		for rank, idx := range perm {
			last[idx] = int64(rank + 1)
		}
		for r := 0; r < 5; r++ {
			for j := 0; j < 3; j++ {
				arm := (j + r) % 3
				dir, e := os.MkdirTemp(t.TempDir(), "phase-")
				if e != nil {
					t.Fatal(e)
				}
				stats := new(remoteStats)
				cache := openRemoteDiskCache(dir, 1<<30, stats)
				if cache == nil {
					t.Fatal("cache")
				}
				var names []string
				for i := 0; i < count; i++ {
					n := fmt.Sprintf("object-%06d.rpc", i)
					names = append(names, n)
					path := filepath.Join(dir, n)
					if e := os.WriteFile(path, []byte("fixture"), 0600); e != nil {
						t.Fatal(e)
					}
					charge := allocatedBytes(path)
					if charge != cache.block {
						t.Fatalf("expected one allocated block; file %d got %d", i, charge)
					}
					f := &remoteDiskFile{allocated: charge, last: last[i]}
					if i%37 == 1 {
						f.inflight = 1
					}
					cache.files[n] = f
					cache.used += charge
				}
				target := cache.used - int64(drop)*cache.block
				var b, a runtime.MemStats
				runtime.ReadMemStats(&b)
				at := time.Now()
				cache.mu.Lock()
				if arm == 1 {
					cache.evictTo(names[0], target)
				} else {
					cache.evictToStock307(names[0], target)
				}
				cache.mu.Unlock()
				elapsed := time.Since(at)
				runtime.ReadMemStats(&a)
				if stats.DiskEvictions.Load() != int64(drop) || cache.used != target {
					t.Fatal(count, drop, cache.used, target)
				}
				kept := make([]bool, count)
				for i, n := range names {
					_, present := cache.files[n]
					_, e := os.Stat(filepath.Join(dir, n))
					if present != (e == nil) || (!present && !os.IsNotExist(e)) {
						t.Fatal(i, present, e)
					}
					if (i == 0 || i%37 == 1) && !present {
						t.Fatal("pinned/keeper lost", i)
					}
					kept[i] = present
				}
				if expect == nil {
					expect = kept
				} else {
					for i := range kept {
						if kept[i] != expect[i] {
							t.Fatal("different victim", count, drop, i)
						}
					}
				}
				if e := os.RemoveAll(dir); e != nil {
					t.Fatal(e)
				}
				fmt.Printf("MA307 %d %d %d %d %d %d\n", count, drop, r, arm, elapsed.Nanoseconds(), a.TotalAlloc-b.TotalAlloc)
			}
		}
	}
}

func TestMA307EvictBoundaries(t *testing.T) {
	for mode := 0; mode < 2; mode++ {
		var want []string
		var wantUsed int64
		for arm := 0; arm < 2; arm++ {
			dir := t.TempDir()
			stats := new(remoteStats)
			cache := openRemoteDiskCache(dir, 1<<30, stats)
			const count = 281
			for i := 0; i < count+3; i++ {
				n := fmt.Sprintf("x-%04d.rpc", i)
				path := filepath.Join(dir, n)
				if mode == 1 && i == 31 {
					if e := os.Mkdir(path, 0700); e != nil {
						t.Fatal(e)
					}
					if e := os.WriteFile(filepath.Join(path, "not-empty"), []byte("keep"), 0600); e != nil {
						t.Fatal(e)
					}
				} else if e := os.WriteFile(path, []byte("fixture"), 0600); e != nil {
					t.Fatal(e)
				}
				charge := cache.block
				cache.used += charge
				if i >= count {
					continue
				} // on-disk entry from a previous process
				f := &remoteDiskFile{allocated: charge, last: int64(i + 1)}
				if i >= 60 && i < count {
					f.inflight = 1
				}
				cache.files[n] = f
			}
			cache.mu.Lock()
			if arm == 0 {
				cache.evictToStock307("x-0000.rpc", 0)
			} else {
				cache.evictTo("x-0000.rpc", 0)
			}
			cache.mu.Unlock()
			ent, e := os.ReadDir(dir)
			if e != nil {
				t.Fatal(e)
			}
			var names []string
			for _, v := range ent {
				names = append(names, v.Name())
			}
			if arm == 0 {
				want = names
				wantUsed = cache.used
			} else {
				if len(names) != len(want) || cache.used != wantUsed {
					t.Fatalf("mode %d survivors/accounting differ", mode)
				}
				for i := range names {
					if names[i] != want[i] {
						t.Fatal(mode, i, names[i], want[i])
					}
				}
			}
			if mode == 1 && stats.DiskEvictions.Load() != 30 {
				t.Fatal("did not stop at failed removal", stats.DiskEvictions.Load())
			}
			if mode == 0 && stats.DiskEvictions.Load() != 62 {
				t.Fatal("unregistered fallback or keeper", stats.DiskEvictions.Load())
			}
		}
	}
}
