package main

import (
	"crypto/sha256"
	"io"
	"slices"
	"testing"
	"time"
)

func TestMA443PairedTiming(t *testing.T) {
	for _, rawOnly := range []bool{false, true} {
		raw, r, _, objects := ma430Fixture(t)
		if rawOnly {
			ma442Rawify(raw, r, objects)
		}
		wire, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		id := sha256.Sum256(wire)
		src := ma429Source(func(h [32]byte) ([]byte, error) { return objects[h], nil })
		env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
		batch := func(lazy bool, n int) int64 {
			start := time.Now()
			for range n {
				c := repCall{Rep: r, ID: id, env: env}
				if e := bitPatchReadLazySources(&c, 0, 4096, io.Discard, lazy); e != nil {
					t.Fatal(e)
				}
			}
			return time.Since(start).Nanoseconds() / int64(n)
		}
		batch(false, 24)
		batch(true, 24)
		var ratios []float64
		var base, trial []int64
		win := 0
		for k := range 28 {
			first := k%2 == 1
			x, y, z, w := batch(first, 160), batch(!first, 160), batch(!first, 160), batch(first, 160)
			older, newer := (x+w)/2, (y+z)/2
			if first {
				older, newer = newer, older
			}
			base = append(base, older)
			trial = append(trial, newer)
			ratio := float64(newer) / float64(older)
			ratios = append(ratios, ratio)
			if ratio < 1 {
				win++
			}
			t.Logf("MA443 paired raw=%t batch=%d baseline_ns=%d deferred_ns=%d ratio=%.3f", rawOnly, k, older, newer, ratio)
		}
		slices.Sort(base)
		slices.Sort(trial)
		slices.Sort(ratios)
		t.Logf("MA443 paired aggregate raw=%t old_median_ns=%d new_median_ns=%d median_pair_ratio=%.3f wins=%d/28", rawOnly, base[14], trial[14], ratios[14], win)
	}
}
