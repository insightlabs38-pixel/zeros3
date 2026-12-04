//go:build linux

package main

import (
	"bytes"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func lr6BestFixed(ts []lr6TileSet, cap int) (int, lr6Choice) {
	best, stored := 0, math.MaxInt
	var c lr6Choice
	for j := range lr6Sizes {
		plan := lr6Flatten(ts, lr6Fixed(ts, j))
		if lr6Local(plan, cap) && plan.bytes() < stored {
			best, stored, c = j, plan.bytes(), plan
		}
	}
	if c == nil {
		panic("no feasible fixed plan")
	}
	return best, c
}

func lr6ReplayQueries(t testing.TB, c lr6Choice, raw []byte, query []int) float64 {
	t.Helper()
	var got [lr6Q]byte
	start := time.Now()
	for _, o := range query {
		lo, hi := lr6StepBounds(c, o, lr6Q)
		n := 0
		for _, f := range c[lo:hi] {
			data, e := lr6Body(f)
			if e != nil {
				t.Fatal(e)
			}
			n += copy(got[n:], data[max(0, o-f.start):min(f.n, o+lr6Q-f.start)])
		}
		if n != lr6Q || !bytes.Equal(got[:], raw[o:o+lr6Q]) {
			t.Fatalf("range %d", o)
		}
	}
	return float64(time.Since(start).Nanoseconds()) / float64(len(query))
}

func TestLR6Diagnostic(t *testing.T) {
	for _, name := range []string{"zeros3-prefix", "compiler-elf", "unicode-tables", "parquet-plain", "timezone-crosscheck"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(os.Getenv("LR6_CORPUS"), name))
			if e != nil {
				t.Fatal(e)
			}
			ts := lr6Choices(t, raw)
			for _, budget := range []int{9, 12, 16, 24, 32} {
				cap := budget*1024 - lr6Header
				b, base := lr6BestFixed(ts, cap)
				mix := lr6Flatten(ts, lr6Exact(ts, cap))
				guard := lr6Flatten(ts, lr6Guarded(ts, cap))
				if !lr6Local(mix, cap) || !lr6Local(guard, cap) || mix.bytes() > base.bytes() {
					t.Fatalf("invalid budget=%d", budget)
				}
				t.Logf("CAP %s %d fixed=%d base=%d exact=%d guard=%d pct=%.3f", name, budget, lr6Sizes[b]>>10, base.bytes()+lr6Header, mix.bytes()+lr6Header, guard.bytes()+lr6Header, 100*(float64(mix.bytes()+lr6Header)/float64(base.bytes()+lr6Header)-1))
			}
			if name == "zeros3-prefix" || name == "compiler-elf" {
				return
			}
			cap := lr6ReadLimit - lr6Header
			_, base := lr6BestFixed(ts, cap)
			mix := lr6Flatten(ts, lr6Exact(ts, cap))
			r := rand.New(rand.NewPCG(3007, 9228))
			qs := make([]int, 192)
			for i := range qs {
				qs[i] = r.IntN(len(raw) - lr6Q + 1)
			}
			lr6ReplayQueries(t, base, raw, qs)
			lr6ReplayQueries(t, mix, raw, qs)
			for i := 1; i <= 5; i++ {
				var a, b float64
				if i%2 == 0 {
					b = lr6ReplayQueries(t, mix, raw, qs)
					a = lr6ReplayQueries(t, base, raw, qs)
				} else {
					a = lr6ReplayQueries(t, base, raw, qs)
					b = lr6ReplayQueries(t, mix, raw, qs)
				}
				t.Logf("CPU %s pair=%d fixed_ns=%.1f exact_ns=%.1f pct=%.1f", name, i, a, b, 100*(b/a-1))
			}
		})
	}
}
