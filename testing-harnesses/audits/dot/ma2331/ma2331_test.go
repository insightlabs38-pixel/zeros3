//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func ma2331Reset() {
	c := &remoteReadIndexes
	c.Lock()
	c.m = map[remoteReadIndexKey]*remoteReadIndex{}
	c.order, c.head, c.tail, c.used = nil, nil, nil, 0
	c.Unlock()
}

func TestMA2331SidecarQueue(t *testing.T) {
	oldBudget := remoteReadIndexCacheBytes
	defer func() { remoteReadIndexCacheBytes = oldBudget; ma2331Reset(); ma2331Ordering.Store(0) }()
	backend := newDF22Remote(t)
	dir, _ := df22Store(t, 6, 1_200_000)
	serving := df23Offload(t, dir, backend, "")
	var body *remoteBody
	var stub string
	for _, p := range serving.packSnap().packs {
		b := remoteBodyAt(p.path)
		if b != nil && b.side.ReadIndexBytes > 0 {
			stub, body = p.path, b
			break
		}
	}
	if body == nil {
		t.Fatal("no valid cold stub")
	}
	master := body.readIndex(stub)
	if master == nil || len(master.entries) == 0 {
		t.Fatal("no verified read directory")
	}
	expected := master.entries[0].off
	pathbase := t.TempDir()
	names := make([]string, 2048)
	for i := range names {
		names[i] = filepath.Join(pathbase, fmt.Sprintf("remote-index-%05d", i))
		mustOK(t, os.Link(stub, names[i]))
	}
	verify := func(p string) *remoteReadIndex {
		idx := body.readIndex(p)
		if idx == nil || len(idx.entries) != len(master.entries) || idx.entries[0].off != expected {
			return nil
		}
		return idx
	}
	// Capacity-limited order proof on the real readIndex path, distinct from hot benchmarks.
	var reference [][]string
	trace := []int{0, 1, 2, 0, 3, 4, 0, 2, 5, 8, 8, 9, 5, 0, 11, 9, 8, 9, 0, 2, 1}
	for mode := uint32(0); mode < 4; mode++ {
		ma2331Reset()
		ma2331Ordering.Store(mode)
		remoteReadIndexCacheBytes = 4 * master.bytes
		for step, next := range trace {
			if verify(names[next]) == nil {
				t.Fatal("valid stub index lost", mode, step)
			}
			c := &remoteReadIndexes
			c.Lock()
			var order []string
			cycle := false
			if mode == 3 {
				for p := c.head; p != nil; p = p.ma2331Next {
					order = append(order, p.ma2331Key.path)
					if len(order) > len(c.m) {
						cycle = true
						break
					}
				}
			} else {
				for _, k := range c.order {
					order = append(order, k.path)
				}
			}
			valid := !cycle && len(order) == len(c.m) && c.used == int64(len(order))*master.bytes && c.used <= remoteReadIndexCacheBytes
			c.Unlock()
			if !valid {
				t.Fatal("inconsistent cache order", mode, step)
			}
			if mode == 0 {
				reference = append(reference, order)
			} else if !slices.Equal(order, reference[step]) {
				t.Fatal("different LRU victim/order", mode, step)
			}
		}
	}
	wantRequests := 32768
	rng := rand.New(rand.NewPCG(2331, 20261212))
	for _, n := range []int{16, 256, 2048} {
		remoteReadIndexCacheBytes = int64(n+1) * master.bytes
		points := map[string][]int{}
		for _, kind := range []string{"one", "hot-plus", "rotate"} {
			keys := make([]int, wantRequests)
			for i := range keys {
				if kind == "one" {
					keys[i] = n / 2
				} else if kind == "hot-plus" && i%8 != 0 {
					keys[i] = i % 4
				} else {
					keys[i] = rng.IntN(n)
				}
			}
			points[kind] = keys
		}
		for rep := range 5 {
			for arm := range 4 {
				mode := uint32((rep + arm) % 4)
				ma2331Reset()
				ma2331Ordering.Store(mode)
				for i := range n {
					if verify(names[i]) == nil {
						t.Fatal("lost seeded index")
					}
				}
				for _, kind := range []string{"one", "hot-plus", "rotate"} {
					for _, workers := range []int{1, 8} {
						var sums [8]int
						keys := points[kind]
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start, cpu := time.Now(), df72CPU()
						var wg sync.WaitGroup
						for w := range workers {
							wg.Go(func() {
								a := 0
								for i := w; i < len(keys); i += workers {
									if verify(names[keys[i]]) != nil {
										a++
									}
								}
								sums[w] = a
							})
						}
						wg.Wait()
						cpu, wall := df72CPU()-cpu, time.Since(start)
						runtime.ReadMemStats(&m1)
						got := 0
						for _, s := range sums {
							got += s
						}
						if got != wantRequests {
							t.Fatalf("warm lookup mismatch got %d expected %d", got, wantRequests)
						}
						if len(remoteReadIndexes.m) != n {
							t.Fatal("warm benchmark evicted an index")
						}
						t.Logf("MA2331 row n=%d kind=%s workers=%d rep=%d mode=%d requests=%d cpu=%d wall=%d alloc=%d allocs=%d sidebytes=%d", n, kind, workers, rep, mode, got, cpu, wall, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, master.bytes)
					}
				}
			}
		}
	}
	mustOK(t, serving.Close())
}
