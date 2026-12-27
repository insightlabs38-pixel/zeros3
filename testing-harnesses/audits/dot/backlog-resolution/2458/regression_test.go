package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const accountingFixed2458 = false

func sample2458() (uint64, uint64, uint64) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	b, _ := os.ReadFile("/proc/self/statm")
	f := strings.Fields(string(b))
	var rss uint64
	if len(f) > 1 {
		n, _ := strconv.ParseUint(f[1], 10, 64)
		rss = n * uint64(os.Getpagesize())
	}
	return m.HeapAlloc, m.HeapInuse, rss
}
func TestBacklogAnchorBinding2458(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	trace := []int{0, 1, 2, 0, 1, 2, 0, 1, 2, 3, 4, 5, 3, 4, 5, 0, 1, 2}
	for _, n := range []int{6 << 20, 8178892, 0} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			src := make([][]byte, len(versions))
			ids := make([][32]byte, len(src))
			for i, v := range versions {
				b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
				if e != nil {
					t.Fatal(e)
				}
				z := len(b)
				if n > 0 {
					z = n
				}
				if z > len(b) {
					t.Fatal("prefix size")
				}
				src[i] = make([]byte, z)
				copy(src[i], b[:z])
				ids[i] = sha256.Sum256(src[i])
				t.Logf("source=%d bytes=%d SHA=%x", v, z, ids[i])
			}
			h0, i0, r0 := sample2458()
			p := dwDcoreLocalParams([]int{32})
			c := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
			var maxActual, maxReported int64
			var hits, misses int
			var buildNanos int64
			for step, j := range trace {
				hit := c.m[ids[j]] != nil
				start := time.Now()
				x, e := c.get(ids[j], src[j], p)
				if e != nil {
					t.Fatal(e)
				}
				if hit {
					hits++
				} else {
					misses++
					buildNanos += time.Since(start).Nanoseconds()
				}
				target := src[(j+1)%len(src)]
				off := len(target) / 2
				target = target[off : off+65536]
				var out []byte
				for _, op := range x.MatchLocal(target, 32) {
					if op.N <= 0 || op.TPos != int64(len(out)) {
						t.Fatal("geometry")
					}
					if op.Base < 0 {
						if int64(len(op.Lit)) != op.N {
							t.Fatal("literal")
						}
						out = append(out, op.Lit...)
					} else {
						if op.Base != 0 || op.Off < 0 || op.Off+op.N > int64(len(src[j])) {
							t.Fatal("copy")
						}
						out = append(out, src[j][op.Off:op.Off+op.N]...)
					}
				}
				if !bytes.Equal(out, target) {
					t.Fatal("exact reconstruction")
				}
				var actual int64
				for _, ent := range c.m {
					if ent.x == nil || len(ent.x.bases) != 1 {
						t.Fatal("incomplete entry")
					}
					actual += int64(cap(ent.x.table)+cap(ent.x.bloom))*8 + int64(cap(ent.x.bases[0]))
				}
				if actual > maxActual {
					maxActual = actual
				}
				if c.used > maxReported {
					maxReported = c.used
				}
				if c.used > c.budget || accountingFixed2458 && actual != c.used {
					t.Fatalf("reported=%d actual=%d budget=%d", c.used, actual, c.budget)
				}
				if step == 2 {
					h, i, r := sample2458()
					t.Logf("initialTriple entries=%d actual=%d reported=%d heapAllocDelta=%d heapInuseDelta=%d rssDelta=%d", len(c.m), actual, c.used, int64(h)-int64(h0), int64(i)-int64(i0), int64(r)-int64(r0))
				}
				if step < 3 {
					t.Logf("step=%d table=%d bloom=%d actual=%d charged=%d targetSHA=%x", step, cap(x.table)*8, cap(x.bloom)*8, actual, c.used, sha256.Sum256(out))
				}
			}
			t.Logf("prefix=%d hits=%d misses=%d rebuildNs=%d peakBacking=%d peakReported=%d budget=%d", n, hits, misses, buildNanos, maxActual, maxReported, c.budget)
			if n == 8178892 {
				if !accountingFixed2458 && maxActual <= c.budget {
					t.Fatal("preregistered binding lane did not bind")
				}
				if accountingFixed2458 && maxActual > c.budget {
					t.Fatal("corrected bound exceeded")
				}
			}
			runtime.KeepAlive(src)
			runtime.KeepAlive(c)
		})
	}
}
