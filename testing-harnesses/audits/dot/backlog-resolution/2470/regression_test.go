package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func compactSample2470() (uint64, uint64, uint64) {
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
func digestOps2470(t *testing.T, ops []dwDcoreOp, b, target []byte) [32]byte {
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

type entry2470 struct {
	w    *dwDcoreIndex
	n    *step2470Index
	cost int64
}

func TestBacklogSteppedCompact2470(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	trace := []int{0, 1, 2, 0, 1, 2, 0, 1, 2, 3, 4, 5, 3, 4, 5, 0, 1, 2}
	for _, width := range []int{6291456, 8178892, 0} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var src [][]byte
			for _, v := range versions {
				b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
				if e != nil {
					t.Fatal(e)
				}
				z := len(b)
				if width != 0 {
					z = width
				}
				p := make([]byte, z)
				copy(p, b[:z])
				src = append(src, p)
				t.Logf("DF%d source=%x bytes=%d", v, sha256.Sum256(p), z)
			}
			prm := dwDcoreLocalParams([]int{32})
			w, e := dwDcoreBuildIndex([][]byte{src[0]}, prm)
			if e != nil {
				t.Fatal(e)
			}
			n, e := newStep2470(src[0], prm)
			if e != nil {
				t.Fatal(e)
			}
			if len(w.table) != len(n.low) || w.Anchors != n.Anchors || w.Dropped != n.Dropped || !slices.Equal(w.bloom, n.bloom) {
				t.Fatal("slot/bloom geometry")
			}
			for i, v := range w.table {
				if n.full(i) != v {
					t.Fatalf("slot parity %d", i)
				}
			}
			w = nil
			n = nil
			var expected [][32]byte
			for round := 0; round < 2; round++ {
				for arm := 0; arm < 2; arm++ {
					compact := (round+arm)%2 == 1
					cache := map[int]entry2470{}
					var order []int
					var used, peak int64
					var hits, misses int
					var build, match time.Duration
					h0, i0, r0 := compactSample2470()
					start := time.Now()
					for j, k := range trace {
						x, hit := cache[k]
						if hit {
							hits++
							order = append(order[:slices.Index(order, k)], order[slices.Index(order, k)+1:]...)
						} else {
							misses++
							st := time.Now()
							if compact {
								x.n, e = newStep2470(src[k], prm)
								if e != nil {
									t.Fatal(e)
								}
								x.cost = int64(cap(x.n.low))*4 + int64(cap(x.n.high))*3 + int64(cap(x.n.bloom))*8 + int64(cap(src[k]))
							} else {
								x.w, e = dwDcoreBuildIndex([][]byte{src[k]}, prm)
								if e != nil {
									t.Fatal(e)
								}
								x.cost = int64(cap(x.w.table)+cap(x.w.bloom))*8 + int64(cap(src[k]))
							}
							build += time.Since(st)
							if x.cost > authIdxCacheBytes {
								t.Fatal("individual cap")
							}
							for used+x.cost > authIdxCacheBytes {
								old := order[0]
								order = order[1:]
								used -= cache[old].cost
								delete(cache, old)
							}
							used += x.cost
							cache[k] = x
						}
						order = append(order, k)
						if used > peak {
							peak = used
						}
						if used > authIdxCacheBytes {
							t.Fatal("budget")
						}
						target := src[(k+1)%len(src)]
						off := len(target)/2 + (j%4)*65536
						target = target[off : off+65536]
						st := time.Now()
						var ops []dwDcoreOp
						if compact {
							ops = x.n.matchStep(target, 32)
						} else {
							ops = x.w.MatchLocal(target, 32)
						}
						match += time.Since(st)
						d := digestOps2470(t, ops, src[k], target)
						if round == 0 && !compact {
							expected = append(expected, d)
						} else if expected[j] != d {
							t.Fatal("exact original program changed", j)
						}
						if j == 2 {
							h, i, r := compactSample2470()
							t.Logf("width=%d round=%d compact=%v resident=%d charge=%d heapAllocDelta=%d heapInuseDelta=%d rssDelta=%d", width, round, compact, len(cache), used, int64(h)-int64(h0), int64(i)-int64(i0), int64(r)-int64(r0))
						}
					}
					t.Logf("width=%d round=%d compact=%v hits=%d misses=%d peakCharge=%d build=%s match=%s total=%s", width, round, compact, hits, misses, peak, build, match, time.Since(start))
					runtime.KeepAlive(cache)
					runtime.KeepAlive(src)
				}
			}
		})
	}
}
