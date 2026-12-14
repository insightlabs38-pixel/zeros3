package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestMA3257IsolateSignalsIndependently(t *testing.T) {
	defer ma3257Mode.Store(0)
	for mode := range uint32(4) {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ma3257Mode.Store(mode)
			f := ma3255SignedCache(t)
			c := f.s.ccache
			sh := c.shard(&f.sums[0])
			sh.throttle.Store(4)
			_, m, e := f.s.HeadObject("audit", "0")
			mustOK(t, e)
			before := c.stats()
			for range chunkAdaptEvery {
				got, e := f.s.manifestBytes(m)
				mustOK(t, e)
				if !bytes.Equal(got, f.bodies[0]) {
					t.Fatal("background body changed")
				}
			}
			after := c.stats()
			throttle := sh.throttle.Load()
			want := uint32(3)
			if mode&1 != 0 {
				want = 4
			}
			if throttle != want || after.Hits-before.Hits != chunkAdaptEvery || after.Admits != before.Admits || after.Entries != before.Entries {
				t.Fatal("wrong cache feedback or report", after, before, throttle, want)
			}
			sh.throttle.Store(0)
			f.signed(2)
			f.signed(2)
			sh.mu.RLock()
			_, a := sh.m[f.sums[0]]
			_, b := sh.m[f.sums[1]]
			_, x := sh.m[f.sums[2]]
			sh.mu.RUnlock()
			if a != (mode&2 == 0) || b != (mode&2 != 0) || !x {
				t.Fatal("wrong CLOCK victim", mode, a, b, x)
			}
			f.signed(1)
			t.Logf("MA3257 exact modes=%d retainedA=%v retainedB=%v throttle=%d reported_bg_hits=%d", mode, a, b, throttle, after.Hits-before.Hits)
		})
	}
}

func TestMA3257ProbeKeepsVerificationAge(t *testing.T) {
	defer ma3257Mode.Store(0)
	ma3257Mode.Store(3)
	f := ma3255SignedCache(t)
	c := f.s.ccache
	sh := c.shard(&f.sums[0])
	sh.mu.Lock()
	sh.m[f.sums[0]].born = cacheNow() - int64(cacheRevalidateAfter+time.Second)
	sh.mu.Unlock()
	before := c.stats()
	_, m, e := f.s.HeadObject("audit", "0")
	mustOK(t, e)
	got, e := f.s.manifestBytes(m)
	mustOK(t, e)
	after := c.stats()
	if !bytes.Equal(got, f.bodies[0]) || after.Revalidations-before.Revalidations != 1 || after.Entries != before.Entries-1 || after.Misses <= before.Misses || after.Admits != before.Admits {
		t.Fatal("expired cached bytes bypassed verifier", before, after)
	}
	t.Log("MA3257 exact expired lane revalidated and did not refill")
}

func TestMA3257PriorReferenceContract(t *testing.T) {
	old := ma3257Mode.Swap(3)
	defer ma3257Mode.Store(old)
	t.Run("cdc-aggregate-stats", TestDF96BackgroundLoadsProbeOnly)
	t.Run("optimized-authority", TestDF96OptimizeLeavesServingCache)
	t.Run("authority-door", TestDF96ProbeOnlyContext)
}
