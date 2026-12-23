package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAppend184Cost(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, seed := range []uint64{17, 47} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			rng := rand.New(rand.NewPCG(seed, 37))
			const keys = 7200
			var lengths [keys]int
			const phases = 4
			var misses, logical int64
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			for phase := 0; phase < phases; phase++ {
				for range 8000 {
					var w int
					if rng.IntN(100) < 68 {
						r := rng.Float64()
						w = phase*900 + int(r*r*r*1400)
					} else {
						w = rng.IntN(keys)
					}
					off := lengths[w]
					n := 1024
					if off == 0 && w%19 == 0 {
						n = 256 << 10
					} else if w%7 == 0 {
						n = 4 << 10
					}
					start := (w % 32) * 4096
					before := s.appendRereads.Load()
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: fmt.Sprintf("log/%04d", w), off: int64(off), size: int64(n), id: fmt.Sprint(off)}, bytes.NewReader(raw[start+off:start+off+n]))
					done()
					if e != nil || o.size != int64(off+n) {
						t.Fatal("append", w, off, e)
					}
					delta := s.appendRereads.Load() - before
					if delta > 1 {
						t.Fatal("unexpected rereads", delta)
					}
					if delta == 1 {
						misses++
						logical += int64(off)
					}
					lengths[w] += n
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&b)
			if len(s.appendStates.idx) > appendStateEntries {
				t.Fatal("cache bound")
			}
			t.Logf("seed=%d appends=%d misses=%d logical_reread_bytes=%d wall=%s alloc_bytes=%d allocations=%d cache_states=%d", seed, phases*8000, misses, logical, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(s.appendStates.idx))
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for w, n := range lengths {
				if n == 0 {
					continue
				}
				_, m, e := s.headServed("b", fmt.Sprintf("log/%04d", w))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(n))
				start := (w % 32) * 4096
				if e != nil || !bytes.Equal(got, raw[start:start+n]) {
					t.Fatal("body mismatch", w, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
