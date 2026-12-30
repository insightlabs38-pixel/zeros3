package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func cache4952Key(i int) verifiedReplayRevision {
	return verifiedReplayRevision{bucket: "local", key: fmt.Sprintf("body-%03d", i), cacheEpoch: uint64(i)}
}
func cache4952Clone(c *verifiedBodyCache) *verifiedBodyCache {
	d := newVerifiedBodyCache(c.limit)
	d.size, d.clock, d.stats = c.size, c.clock, c.stats
	for k, v := range c.cache {
		q := *v
		d.cache[k] = &q
	}
	return d
}
func cache4952Fixture(n, seed, pin int) *verifiedBodyCache {
	r := rand.New(rand.NewSource(int64(seed)))
	c := newVerifiedBodyCache(0)
	for i := 0; i < n; i++ {
		z := 1 + r.Intn(4096)
		p := 0
		if pin > 0 && i%pin == 0 {
			p = 1
		}
		c.cache[cache4952Key(i)] = &verifiedBody{data: make([]byte, z/2+1, z), seq: uint64(i + 1), refs: p, buildNS: int64(i*7 + 1)}
		c.size += z
	}
	c.limit = c.size + seed%17
	c.clock = uint64(n + 1)
	c.stats.Resident = c.size
	c.stats.Peak = c.size
	return c
}
func TestVerifiedBodyVictims4952(t *testing.T) {
	for seed := 1; seed <= 512; seed++ {
		n := 1 + seed%128
		pin := seed % 7
		c := cache4952Fixture(n, seed, pin)
		d := cache4952Clone(c)
		key := cache4952Key(1000 + seed)
		size := 1 + seed*113%16384
		data := make([]byte, size/2+1, size)
		if seed%13 == 0 {
			key = cache4952Key(0)
		}
		if seed%17 == 0 {
			data = nil
		}
		var price func(verifiedReplayRevision, int64, int) float64
		if seed%3 == 0 {
			price = func(k verifiedReplayRevision, ns int64, cap int) float64 {
				return float64((k.cacheEpoch*19 + uint64(ns) + uint64(cap)) % 37)
			}
		}
		c.putLocked(key, data, 3, price)
		d.putLockedStock4952(key, data, 3, price)
		if c.size != d.size || !reflect.DeepEqual(c.stats, d.stats) || !reflect.DeepEqual(c.cache, d.cache) {
			t.Fatal("exact victim policy", seed, n, pin, c.stats, d.stats)
		}
	}
	// Distinct sequence precision above the exact float64 integer range must
	// preserve the existing secondary seq tie-break.
	c := cache4952Fixture(8, 2, 0)
	for _, b := range c.cache {
		b.seq += 1 << 54
	}
	d := cache4952Clone(c)
	data := make([]byte, 1000)
	c.putLocked(cache4952Key(999), data, 1, nil)
	d.putLockedStock4952(cache4952Key(999), data, 1, nil)
	if !reflect.DeepEqual(c.cache, d.cache) || c.stats != d.stats {
		t.Fatal("sequence tie break")
	}
	// Equal sequence ties use the original comparator/map-order fallback; no
	// stronger identity promise than the incumbent's equivalent tie choices.
	c = newVerifiedBodyCache(4096)
	for i := 0; i < 4; i++ {
		c.cache[cache4952Key(i)] = &verifiedBody{data: make([]byte, 1024), seq: 1}
	}
	c.size = 4096
	c.putLocked(cache4952Key(999), make([]byte, 1024), 0, nil)
	if len(c.cache) != 4 || c.size != 4096 || c.stats.Evicted != 1 {
		t.Fatal("tie policy")
	}
}
func TestVerifiedBodyVictimAlloc4952(t *testing.T) {
	// Reuse the fixture map/body storage in each arm; compare insertion only.
	for _, arm := range []struct {
		name         string
		n, pin, size int
		priced       bool
	}{{"single", 128, 0, 128, false}, {"multi", 128, 4, 16384, false}, {"all-pinned", 128, 1, 1024, false}, {"priced", 128, 4, 8192, true}} {
		f := cache4952Fixture(arm.n, 23, arm.pin)
		a, d := newVerifiedBodyCache(f.limit), newVerifiedBodyCache(f.limit)
		data := make([]byte, arm.size)
		key := cache4952Key(999)
		reset := func(c *verifiedBodyCache) {
			clear(c.cache)
			for k, v := range f.cache {
				c.cache[k] = v
			}
			c.size, c.clock, c.stats = f.size, f.clock, f.stats
		}
		var price func(verifiedReplayRevision, int64, int) float64
		if arm.priced {
			price = func(k verifiedReplayRevision, ns int64, n int) float64 { return float64(k.cacheEpoch) }
		}
		x := testing.AllocsPerRun(50, func() { reset(a); a.putLockedStock4952(key, data, 0, price) })
		y := testing.AllocsPerRun(50, func() { reset(d); d.putLocked(key, data, 0, price) })
		if y > x {
			t.Fatal(arm.name, x, y)
		}
		t.Logf("%s stock allocations %.0f candidate %.0f", arm.name, x, y)
	}
}

func BenchmarkVerifiedBodyVictim4952(b *testing.B) {
	for _, arm := range []struct {
		name         string
		n, pin, size int
		priced       bool
	}{{"single", 128, 0, 128, false}, {"multi", 128, 4, 16384, false}, {"all-pinned", 128, 1, 1024, false}, {"priced", 128, 4, 8192, true}} {
		f := cache4952Fixture(arm.n, 23, arm.pin)
		data := make([]byte, arm.size)
		key := cache4952Key(999)
		var price func(verifiedReplayRevision, int64, int) float64
		if arm.priced {
			price = func(k verifiedReplayRevision, ns int64, n int) float64 { return float64(k.cacheEpoch) }
		}
		for _, stock := range []bool{true, false} {
			name := "candidate"
			if stock {
				name = "stock"
			}
			b.Run(arm.name+"/"+name, func(b *testing.B) {
				c := newVerifiedBodyCache(f.limit)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					clear(c.cache)
					for k, v := range f.cache {
						c.cache[k] = v
					}
					c.size, c.clock, c.stats = f.size, f.clock, f.stats
					if stock {
						c.putLockedStock4952(key, data, 0, price)
					} else {
						c.putLocked(key, data, 0, price)
					}
				}
			})
		}
	}
}
