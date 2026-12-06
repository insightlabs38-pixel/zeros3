package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func order87(mode string) []int {
	a := make([]int, 384)
	rng := rand.New(rand.NewSource(734))
	for i := range a {
		switch mode {
		case "one":
			a[i] = 0
		case "grouped":
			a[i] = i / 96
		case "alt2":
			a[i] = i % 2
		case "alt4":
			a[i] = i % 4
		case "phase":
			a[i] = (i / 96) + rng.Intn(2)
			if rng.Intn(10) == 0 {
				a[i] = rng.Intn(12)
			}
		case "scan":
			a[i] = i % 2
			if i%32 >= 22 {
				a[i] = 2 + (i/32)%10
			}
		case "random8":
			a[i] = rng.Intn(8)
		}
	}
	return a
}
func held87(h *packHandles) int64 {
	if h.lr87Capacity < 2 {
		if h.f != nil {
			return 1
		}
		return 0
	}
	var n int64
	for _, s := range h.lr87Slots {
		if s.f != nil {
			n++
		}
	}
	return n
}
func TestLR87Native(t *testing.T) {
	for _, width := range []int{4096, 65536} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		groups := make([][][32]byte, 12)
		for i := range groups {
			groups[i] = pack142(t, s, tierWarm, 1+i*100000, 32, width, nil)
		}
		for _, mode := range []string{"one", "grouped", "alt2", "alt4", "phase", "scan", "random8"} {
			picks := order87(mode)
			var ref [32]byte
			for _, ctx := range []struct{ workers, block, window int }{{2, 32, 384}, {2, 1, 64}, {4, 1, 16}} {
				for _, policy := range []string{"one", "lru2", "fifo2", "lru4", "fifo4"} {
					cap := 1
					if policy != "one" {
						cap = int(policy[len(policy)-1] - '0')
					}
					fail := make([]error, len(picks))
					ordered := make([][32]byte, len(picks))
					var resident, peak atomic.Int64
					tier142Opens.Store(0)
					tier142Tracing.Store(true)
					t0 := time.Now()
					for start := 0; start < len(picks); start += ctx.window {
						parallelForState(min(ctx.window, len(picks)-start), ctx.workers, ctx.block,
							func() *packHandles {
								return &packHandles{lr87Capacity: cap, lr87FIFO: policy == "fifo2" || policy == "fifo4"}
							},
							func(h *packHandles) {
								resident.Add(-held87(h))
								h.close()
								if held87(h) != 0 {
									panic("close retained slot")
								}
							},
							func(h *packHandles, i int) {
								j := i + start
								key := groups[picks[j]][j%32]
								before := held87(h)
								fail[j] = s.copyAtTierH(key, tierWarm, nil, h)
								if fail[j] == nil {
									ordered[j] = key
								}
								after := held87(h)
								if after > int64(cap) {
									panic("worker exceeds FD cap")
								}
								now := resident.Add(after - before)
								for old := peak.Load(); now > old; old = peak.Load() {
									if peak.CompareAndSwap(old, now) {
										break
									}
								}
							})
					}
					wall := time.Since(t0)
					tier142Tracing.Store(false)
					h := sha256.New()
					for i, k := range ordered {
						mustOK(t, fail[i])
						h.Write(k[:])
					}
					var exact [32]byte
					h.Sum(exact[:0])
					if policy == "one" && ctx.window == 384 {
						ref = exact
					}
					if ref != exact || resident.Load() != 0 || peak.Load() > int64(ctx.workers*cap) {
						t.Fatal("output or bound differs")
					}
					fmt.Printf("FDS87\t%d\t%s\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%x\n", width, mode, ctx.workers, ctx.block, ctx.window, policy, tier142Opens.Load(), peak.Load(), wall.Microseconds(), exact)
				}
			}
		}
		mustOK(t, s.Close())
	}
}
func TestLR87Lifetime(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	groups := make([][][32]byte, 4)
	for i := range groups {
		groups[i] = pack142(t, s, tierWarm, 1+i*100000, 4, 4096, nil)
	}
	for _, capacity := range []int{2, 4} {
		h := &packHandles{lr87Capacity: capacity}
		var old []*packFile
		for i := 0; i < capacity; i++ {
			mustOK(t, s.copyAtTierH(groups[i][0], tierWarm, nil, h))
			old = append(old, h.f)
		}
		snap := h.st
		mustOK(t, s.reloadPacks())
		mustOK(t, s.copyAtTierH(groups[0][0], tierWarm, nil, h))
		if h.st == snap || held87(h) != 1 {
			t.Fatal("snapshot transition did not clear old slots")
		}
		for _, f := range old {
			if _, err := f.Stat(); err == nil {
				t.Fatal("prior snapshot descriptor remains open")
			}
		}
		stale := h.f
		mustOK(t, stale.Close()) // I/O failure without mutating the actual pack
		if s.copyAtTierH(groups[0][0], tierWarm, nil, h) == nil || held87(h) != 0 {
			t.Fatal("read error did not clear slots")
		}
		mustOK(t, s.copyAtTierH(groups[0][0], tierWarm, nil, h))
		live := h.f
		h.close()
		if _, err := live.Stat(); err == nil {
			t.Fatal("worker close did not release descriptors")
		}
	}
	// Slot cleanup on error should not modify packs on disk.
	for _, g := range groups {
		mustOK(t, s.copyAtTierH(g[0], tierWarm, nil, nil))
	}
	if _, e := os.Stat(s.packSnap().packs[0].path); e != nil {
		t.Fatal(e)
	}
}
