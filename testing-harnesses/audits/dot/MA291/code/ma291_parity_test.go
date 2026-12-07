package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func parity291(ctx []byte, parts [][]byte, mode, workers int) (hit, cover []bool, left int, ok, any bool) {
	if mode == 1 {
		c := newCtxCover(ctx)
		if c == nil {
			return nil, nil, 0, true, false
		}
		feeds291(parts, c.feed, workers)
		return c.hit, c.byte, c.left, c.complete(), c.hits(ctx[:len(ctx)/2])
	}
	c := newMa291OldCover(ctx)
	if c == nil {
		return nil, nil, 0, true, false
	}
	feeds291(parts, c.feed, workers)
	return c.hit, c.byte, c.left, c.complete(), c.hits(ctx[:len(ctx)/2])
}
func feeds291(parts [][]byte, feed func([]byte), workers int) {
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < len(parts); i += workers {
				feed(parts[i])
			}
		}(w)
	}
	wg.Wait()
}
func sameCover291(t *testing.T, ctx []byte, parts [][]byte) {
	t.Helper()
	a, b, l, ok, any := parity291(ctx, parts, 0, 1)
	c, d, m, got, anyNew := parity291(ctx, parts, 1, 4)
	if l != m || ok != got || any != anyNew || !slices.Equal(a, c) || !slices.Equal(b, d) {
		t.Fatal("state proof", len(ctx), l, m, ok, got, any, anyNew)
	}
}
func TestMA291ProductionParity(t *testing.T) {
	rng := rand.New(rand.NewPCG(421, 291))
	for trial := range 640 {
		data := make([]byte, rng.IntN(600))
		period := 1 + rng.IntN(87)
		for i := range data {
			if i < period || trial%3 == 1 {
				data[i] = byte(rng.Uint32())
			} else {
				data[i] = data[i%period]
			}
		}
		var records [][]byte
		if len(data) > 0 {
			for j := 0; j < 1+rng.IntN(18); j++ {
				a := rng.IntN(len(data) + 1)
				b := a + rng.IntN(len(data)-a+1)
				r := slices.Clone(data[a:b])
				if len(r) > 0 && j%3 == 1 {
					r[len(r)/2] ^= 2
				}
				records = append(records, r)
			}
		}
		sameCover291(t, data, records)
	}
}

func TestMA291ProductionTiming(t *testing.T) {
	if testing.Short() {
		t.Skip("timing only")
	}
	rng := rand.New(rand.NewPCG(502, 291))
	for _, n := range []int{2048, 8192, 65536} {
		for shape := range 3 {
			if n > 8192 && shape != 2 {
				continue
			}
			var parts [][]byte
			phrase := []byte("snapshot file version, first item, last item and index context: fixed trace\n")
			ctx := make([]byte, n)
			for j := range ctx {
				if shape == 0 || shape == 1 && j/251%2 == 0 {
					ctx[j] = phrase[j%len(phrase)]
				} else {
					ctx[j] = byte(rng.Uint32())
				}
			}
			for i := range 13 {
				a := (i * 511) % max(1, n/2)
				width := min(n/2, 12288)
				parts = append(parts, slices.Clone(ctx[a:a+width]))
			}
			sameCover291(t, ctx, parts)
			for r := range 6 {
				for i := range 3 {
					arm := (i + r) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					_, _, _, ok, _ := parity291(ctx, parts, arm, 4)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("MA291FINAL %d %d %d %d %v %d %d\n", n, shape, r, arm, ok, b.TotalAlloc-a.TotalAlloc, ns)
				}
			}
		}
	}
}

func TestMA291UniqueLaneConfirmation(t *testing.T) {
	rng := rand.New(rand.NewPCG(2991, 5020))
	for _, n := range []int{2048, 8192, 65536} {
		ctx := make([]byte, n)
		for i := range ctx {
			ctx[i] = byte(rng.Uint32())
		}
		var parts [][]byte
		for i := range 12 {
			start := (i * 353) % max(1, n/2)
			end := start + min(n/2, 6000)
			parts = append(parts, slices.Clone(ctx[start:end]))
		}
		sameCover291(t, ctx, parts)
		for r := range 11 {
			for q := range 3 {
				arm := (r + q) % 3
				runtime.GC()
				start := time.Now()
				for range 5 {
					parity291(ctx, parts, arm, 1)
				}
				fmt.Printf("MA291UNIQUE %d %d %d %d\n", n, r, arm, time.Since(start).Nanoseconds())
			}
		}
	}
}
