package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func TestMA1362CompactRefCPU(t *testing.T) {
	p := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(p)
	for _, n := range []int{1, 64, 1024, 8192, 32768} {
		for _, refs := range []bool{false, true} {
			t.Run(fmt.Sprintf("refs-%t-n-%d", refs, n), func(t *testing.T) {
				m := df66Manifest(n, 4, 5, 0)
				b, e := encodeCompactManifest(m)
				mustOK(t, e)
				want, v, e := decodeCompactManifest(b, refs, true)
				mustOK(t, e)
				got, w, e := ma1361Compact(b, refs, true)
				mustOK(t, e)
				if !reflect.DeepEqual(want, got) || !bytes.Equal(v, w) {
					t.Fatal("shape mismatch", n, refs)
				}
				reps := max(8, min(16000, 52428/n))
				if !refs {
					reps = max(reps, 160)
				}
				for pair := range 9 {
					for slot := range 2 {
						mode := (pair + slot) % 2
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						prev := debug.SetGCPercent(-1)
						start := time.Now()
						var sum int64
						for range reps {
							var m manifestV1
							var e error
							if mode == 0 {
								m, _, e = decodeCompactManifest(b, refs, true)
							} else {
								m, _, e = ma1361Compact(b, refs, true)
							}
							if e != nil || (len(m.Chunks) == n) != refs {
								t.Fatal("unexpected decode", e, len(m.Chunks), refs)
							}
							sum += m.TotalLength
						}
						elapsed := time.Since(start)
						debug.SetGCPercent(prev)
						runtime.ReadMemStats(&z)
						if sum != want.TotalLength*int64(reps) {
							t.Fatal("bad total")
						}
						t.Logf("MA1362 n=%d refs=%t pair=%d mode=%d reps=%d ns=%d alloc=%d", n, refs, pair, mode, reps, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
}
