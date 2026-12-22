//go:build backloglab

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"runtime"
	"testing"
	"time"
)

func TestBacklogGraphCountPhase(t *testing.T) {
	const n = 100000
	for _, shape := range []string{"tiny", "mixed", "wide"} {
		t.Run(shape, func(t *testing.T) {
			s := new(Store)
			g := newLiveGraph(0)
			keys := make([][32]byte, n)
			size := make([]int64, n)
			pin1, pin32 := backlogGraphRecord(1, 0), backlogGraphRecord(32, 0)
			var b [8]byte
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint64(b[:], uint64(i))
				key := sha256.Sum256(b[:])
				keys[i] = key
				pieces := 1
				if shape == "wide" || shape == "mixed" && i%2 == 0 {
					pieces = 32
				}
				rec := pin1
				if pieces == 32 {
					rec = pin32
				}
				v, e := s.graphBodyOf(rec)
				if e != nil {
					t.Fatal(e)
				}
				v.nMan = 1
				g.bodies[key] = v
				size[i] = v.size
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			a := &graphAuth{s: s, g: g, dirty: map[[32]byte]struct{}{}, recs: map[[32]byte]*authRecord{}, pend: map[[32]byte]*graphPend{}, nodes: map[[32]byte]*graphBody{}, aux: map[[32]byte]uint64{}, zero: map[[32]byte]bool{}, queue: map[[32]byte]bool{}}
			a.add = func([32]byte, int64, int64, tier) bool { t.Fatal("count-only mark changed exact edges"); return false }
			start := time.Now()
			for i, key := range keys {
				a.serve(key, size[i], 1, tierHot)
			}
			a.resolve()
			if a.why != "" {
				t.Fatal(a.why)
			}
			a.apply()
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			for _, key := range keys {
				v := g.bodies[key]
				if v == nil || v.nMan != 2 || v.nBase != 0 {
					t.Fatal("wrong live count")
				}
			}
			if len(g.bodies) != n || len(g.zero) != 0 {
				t.Fatal("live count or orphans")
			}
			t.Logf("nodes=%d phase=%s alloc=%d mallocs=%d", n, elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
			runtime.KeepAlive(g)
		})
	}
}
