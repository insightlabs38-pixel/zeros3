package main

import (
	"bytes"
	"maps"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ma3125Snapshot struct {
	ghost map[xdProgKey]struct{}
	next  map[[32]byte]int64
	lru   []xdProgKey
	bytes int64
}

func ma3125ReadCache(c *xdProgCache) ma3125Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := ma3125Snapshot{ghost: maps.Clone(c.ghost), next: maps.Clone(c.next), bytes: c.bytes}
	for e := c.head; e != nil; e = e.next {
		r.lru = append(r.lru, e.k)
	}
	return r
}

func TestMA3125ProgramIsolation(t *testing.T) {
	defer ma3125Mode.Store(0)
	exact := 0
	for _, form := range []string{"xd", "windowed"} {
		t.Run(form, func(t *testing.T) {
			var l *authLab
			if form == "xd" {
				l = df42Lab(t)
			} else {
				g1CDCSpecific(t, "hook")
				l = df42WindowedLab(t)
			}
			hot, cold := "v1", "v2"
			if form == "windowed" {
				hot = ""
				for _, k := range []string{"v2", "v1", "v0"} {
					pm := l.man(k)
					sum, e := decodeHexSHA256(pm.ObjectSHA256)
					mustOK(t, e)
					c := l.s.newAuthScanCtx()
					body, _, e := c.body(sum, 0, 1)
					win, ok := body.(*authWinBody)
					c.close()
					mustOK(t, e)
					if ok && win.wr.segmented {
						hot = k
						break
					}
				}
				if hot == "" {
					t.Fatal("no actual segmented windowed reader")
				}
				if hot == cold {
					cold = "v1"
				}
			}
			pc := l.s.xdprogs
			if pc == nil {
				t.Fatal("fixture expected an enabled program cache")
			}
			for _, cap := range []int64{128 << 10, 16 << 20} {
				for _, arm := range []uint32{0, 1, 2} {
					ma3125Mode.Store(arm)
					pc.purge()
					pc.mu.Lock()
					pc.budget = cap
					pc.mu.Unlock()
					off := int64(len(l.want[hot]) / 3)
					fg := byteRange{start: off, end: off + 4095}
					for rep := 0; rep < 3; rep++ {
						got := df42Read(t, l, hot, fg)
						if !bytes.Equal(got, l.want[hot][off:off+4096]) {
							t.Fatal("warm foreground bytes changed")
						}
					}
					if pc.stats().Entries == 0 {
						t.Fatal("no foreground compiled programs")
					}
					prev, stats := ma3125ReadCache(pc), pc.stats()
					ma3125ProbeHits.Store(0)
					var mem, after runtime.MemStats
					runtime.ReadMemStats(&mem)
					start := time.Now()
					for rep := 0; rep < 4; rep++ {
						for _, key := range []string{hot, cold} {
							want := l.want[key]
							rg := byteRange{start: 0, end: int64(len(want)) - 1}
							rd, e := l.s.authOpenServedFor(l.man(key), [32]byte{}, rg, true)
							mustOK(t, e)
							if rd == nil {
								t.Fatal("background path didn't open authority body", key)
							}
							got := df42Drain(t, key, rg, rd)
							if !bytes.Equal(got, want) {
								t.Fatal("background bytes changed", key)
							}
							exact++
						}
					}
					took := time.Since(start)
					runtime.ReadMemStats(&after)
					now, state := ma3125ReadCache(pc), pc.stats()
					if arm == 0 && state.Admits <= stats.Admits && reflect.DeepEqual(prev, now) {
						t.Fatal("stock background reads did not perturb any cache state")
					}
					if arm != 0 && !reflect.DeepEqual(prev, now) {
						t.Fatal("background reader changed serving cache state", arm)
					}
					if arm == 1 && ma3125ProbeHits.Load() == 0 {
						t.Fatal("probe-only arm reused no compiled program")
					}
					if arm == 2 && ma3125ProbeHits.Load() != 0 {
						t.Fatal("disabled cache unexpectedly hit")
					}
					if got := df42Read(t, l, hot, fg); !bytes.Equal(got, l.want[hot][off:off+4096]) {
						t.Fatal("foreground bytes changed after background work")
					}
					t.Logf("MA3125_LANE form=%s cap=%d arm=%d admits=%d evictions=%d first=%d probe_hits=%d ns=%d alloc=%d",
						form, cap, arm, state.Admits-stats.Admits, state.Evictions-stats.Evictions, state.First-stats.First,
						ma3125ProbeHits.Load(), took.Nanoseconds(), after.TotalAlloc-mem.TotalAlloc)
				}
			}
		})
	}
	t.Logf("MA3125 exact background authoritative reads=%d", exact)
}
