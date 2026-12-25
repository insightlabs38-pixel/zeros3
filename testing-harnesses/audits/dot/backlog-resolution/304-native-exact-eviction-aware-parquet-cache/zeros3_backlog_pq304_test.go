package main

import (
	"encoding/binary"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

func pq304Clone(c *repReadCache) *repReadCache {
	v := newRepReadCache(c.max)
	v.cost = c.cost
	v.reps = maps.Clone(c.reps)
	v.derived = maps.Clone(c.derived)
	v.roots = maps.Clone(c.roots)
	v.order = slices.Clone(c.order)
	return v
}
func TestBacklogPQ304Preview(t *testing.T) {
	r := rand.New(rand.NewPCG(304, 44))
	var wins, held, missed int
	for rep := 0; rep < 1600; rep++ {
		c := newRepReadCache(1 << 20)
		for i := 0; i < 80; i++ {
			var id [32]byte
			binary.LittleEndian.PutUint64(id[:], uint64(i+1))
			if i%3 == 0 {
				c.putRep(id, &repObject{}, int64(r.IntN(9000)+400))
			} else {
				c.putDerived(id, struct{}{}, int64(r.IntN(60000)+512))
			}
		}
		// Live root entries and stale tickets, then duplicate cache-order keys.
		// The exact admission oracle below uses the same native FIFO.
		for i := 0; i < 3; i++ {
			key := fmt.Sprintf("root-%d", i)
			ticket := uint64(i + 1)
			var id [32]byte
			binary.LittleEndian.PutUint64(id[:], ticket)
			cost := int64(128 + r.IntN(10000))
			c.roots[key] = repCacheRoot{cost: cost, ticket: ticket}
			c.cost += cost
			var bad [32]byte
			binary.LittleEndian.PutUint64(bad[:], ticket+100)
			c.order = append(c.order, repCacheKey{uuid: key, id: bad}, repCacheKey{uuid: key, id: id})
		}
		c.evictLocked()
		if len(c.order) > 3 && rep%2 == 0 {
			c.order = append(c.order[:1], append([]repCacheKey{c.order[0]}, c.order[1:]...)...)
		}
		w := int64(1000 + r.IntN(250000))
		small := w / 2
		got := c.compactSavesEvictionLocked(w, small)
		a, b := pq304Clone(c), pq304Clone(c)
		var id [32]byte
		binary.LittleEndian.PutUint64(id[:], 999999)
		a.putDerived(id, struct{}{}, w)
		b.putDerived(id, struct{}{}, small)
		size := func(c *repReadCache) int { return len(c.derived) + len(c.reps) + len(c.roots) }
		want := size(b) > size(a)
		if got && !want {
			t.Fatal("preview false positive", rep, got, want, size(a), size(b), c.cost, w, small)
		}
		if got {
			wins++
		} else if want {
			missed++
		} else {
			held++
		}
	}
	if wins == 0 || held == 0 {
		t.Fatal("uninformative preview", wins, held, missed)
	}
	t.Logf("exact admission cases=1600 predicted_saves=%d no_saving=%d conservative_missed=%d", wins, held, missed)
}
