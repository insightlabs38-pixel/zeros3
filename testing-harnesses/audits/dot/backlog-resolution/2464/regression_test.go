package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func compactSample2464() (uint64, uint64, uint64) {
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
func digestOps2464(t *testing.T, ops []dwDcoreOp, b, target []byte) [32]byte {
	h := sha256.New()
	var buf [32]byte
	var out []byte
	for _, o := range ops {
		if o.N <= 0 || o.TPos != int64(len(out)) {
			t.Fatal("op geometry")
		}
		binary.LittleEndian.PutUint64(buf[:8], uint64(o.Base))
		binary.LittleEndian.PutUint64(buf[8:16], uint64(o.Off))
		binary.LittleEndian.PutUint64(buf[16:24], uint64(o.N))
		binary.LittleEndian.PutUint64(buf[24:], uint64(o.TPos))
		h.Write(buf[:])
		h.Write(o.Lit)
		if o.Base < 0 {
			if int64(len(o.Lit)) != o.N {
				t.Fatal("literal")
			}
			out = append(out, o.Lit...)
		} else {
			if o.Base != 0 || o.Off < 0 || o.Off+o.N > int64(len(b)) {
				t.Fatal("copy")
			}
			out = append(out, b[o.Off:o.Off+o.N]...)
		}
	}
	if !bytes.Equal(out, target) {
		t.Fatal("output mismatch")
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func TestBacklogSplitDense2464(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	trace := []int{0, 1, 2, 0, 1, 2, 0, 1, 2, 3, 4, 5, 3, 4, 5, 0, 1, 2}
	for _, n := range []int{3984588, 8178892} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			src := make([][]byte, len(versions))
			ids := make([][32]byte, len(src))
			for i, v := range versions {
				b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
				if e != nil {
					t.Fatal(e)
				}
				if n > len(b) {
					t.Fatal("prefix")
				}
				src[i] = make([]byte, n)
				copy(src[i], b[:n])
				ids[i] = sha256.Sum256(src[i])
				t.Logf("DF%d source=%x bytes=%d", v, ids[i], n)
			}
			p := dwDcoreLocalParams([]int{0})
			// Full slot-level control at a real complete index (before either timed arm).
			wide, e := dwDcoreBuildIndex([][]byte{src[0]}, p)
			if e != nil {
				t.Fatal(e)
			}
			compact, e := newCompact2464(src[0], p)
			if e != nil {
				t.Fatal(e)
			}
			if len(wide.table) != len(compact.lo32) || wide.Anchors != compact.Anchors || wide.Dropped != compact.Dropped {
				t.Fatal("index geometry")
			}
			for i, v := range wide.table {
				if compact.slot6(uint64(i)) != v {
					t.Fatalf("slot mismatch %d", i)
				}
			}
			wide = nil
			compact = nil
			var expected [][32]byte
			for round := 0; round < 2; round++ {
				for arm := 0; arm < 2; arm++ {
					packed := (arm+round)%2 == 1
					c := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
					cm := map[int]*compact2464Index{}
					var order []int
					var used, peak int64
					var hits, misses int
					var build, match time.Duration
					h0, i0, r0 := compactSample2464()
					start := time.Now()
					for j, k := range trace {
						var ops []dwDcoreOp
						target := src[(k+1)%len(src)]
						off := len(target)/2 + (j%4)*65536
						target = target[off : off+65536]
						if !packed {
							hit := c.m[ids[k]] != nil
							b := time.Now()
							x, e := c.get(ids[k], src[k], p)
							if e != nil {
								t.Fatal(e)
							}
							if hit {
								hits++
							} else {
								misses++
								build += time.Since(b)
							}
							m := time.Now()
							ops = x.MatchLocal(target, 0)
							match += time.Since(m)
							used = c.used
						} else {
							x, hit := cm[k]
							if hit {
								hits++
								for i, v := range order {
									if v == k {
										order = append(order[:i], order[i+1:]...)
										break
									}
								}
							} else {
								misses++
								b := time.Now()
								x, e = newCompact2464(src[k], p)
								if e != nil {
									t.Fatal(e)
								}
								build += time.Since(b)
								cost := int64(cap(x.lo32))*4 + int64(cap(x.hi16))*2 + int64(cap(src[k]))
								if cost > authIdxCacheBytes {
									t.Fatal("single index over budget")
								}
								for used+cost > authIdxCacheBytes {
									old := order[0]
									order = order[1:]
									used -= (int64(cap(cm[old].lo32))*4 + int64(cap(cm[old].hi16))*2) + int64(cap(src[old]))
									delete(cm, old)
								}
								used += cost
								cm[k] = x
							}
							order = append(order, k)
							m := time.Now()
							ops = x.MatchLocal(target, 0)
							match += time.Since(m)
						}
						if used > peak {
							peak = used
						}
						if used > authIdxCacheBytes {
							t.Fatal("cache cap")
						}
						d := digestOps2464(t, ops, src[k], target)
						if round != 0 || packed {
							if d != expected[j] {
								t.Fatalf("ops changed %d", j)
							}
						} else {
							expected = append(expected, d)
						}
						if j == 2 {
							h, i, r := compactSample2464()
							t.Logf("packed=%v initialTriple residentCharge=%d heapAllocDelta=%d heapInuseDelta=%d rssDelta=%d", packed, used, int64(h)-int64(h0), int64(i)-int64(i0), int64(r)-int64(r0))
						}
					}
					t.Logf("prefix=%d round=%d split=%v hits=%d misses=%d peakCharge=%d build=%s match=%s total=%s", n, round, packed, hits, misses, peak, build, match, time.Since(start))
					runtime.KeepAlive(c)
					runtime.KeepAlive(cm)
					runtime.KeepAlive(src)
				}
			}
		})
	}
}
