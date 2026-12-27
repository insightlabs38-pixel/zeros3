package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func compactSample2472() (uint64, uint64, uint64) {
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
func digestOps2472(t *testing.T, ops []dwDcoreOp, b, target []byte) [32]byte {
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

type entry2472 struct {
	x        *dwDcoreIndex
	cost     int64
	build    float64
	priority float64
	credit   int
}

func TestBacklogCausalAnchorCost2472(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	widths := []int{1 << 20, 3 << 20, 6 << 20, 8178892, 0, 0}
	var src [][]byte
	for i, v := range versions {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		if e != nil {
			t.Fatal(e)
		}
		z := len(b)
		if widths[i] > 0 {
			z = widths[i]
		}
		p := make([]byte, z)
		copy(p, b[:z])
		src = append(src, p)
		t.Logf("DF%d bytes=%d sha=%x", v, z, sha256.Sum256(p))
	}
	traces := [][]int{{0, 1, 2, 0, 1, 2, 3, 4, 5, 0, 1, 2, 0, 3, 3, 3, 4, 4, 4, 5, 5, 5, 0, 1, 2, 0, 1, 2}, {3, 4, 5, 3, 4, 5, 0, 1, 0, 2, 0, 1, 3, 4, 5, 0, 1, 0, 2, 0, 1, 4, 4, 5, 5, 0, 1, 2}}
	p := dwDcoreLocalParams([]int{32})
	for ti, trace := range traces {
		t.Run(fmt.Sprint(ti), func(t *testing.T) {
			var expected [][32]byte
			for round := 0; round < 2; round++ {
				for arm := 0; arm < 3; arm++ {
					mode := (arm + round) % 3
					cache := map[int]*entry2472{}
					var q []int
					hand := 0
					var aged float64
					var total int64
					var known int64
					sizes := map[int]int64{}
					var hits, misses, evicts int
					var peak int64
					var build, match time.Duration
					threshold := func(cost int64) int {
						mean := float64(known) / float64(max(1, len(sizes)))
						if float64(cost) < mean {
							return 2
						}
						if float64(cost) >= 2*mean {
							return 0
						}
						return 1
					}
					evictAt := func(i int) {
						id := q[i]
						total -= cache[id].cost
						delete(cache, id)
						q = append(q[:i], q[i+1:]...)
						evicts++
						if len(q) == 0 {
							hand = 0
						} else {
							if i < hand {
								hand--
							}
							if hand >= len(q) {
								hand = 0
							}
						}
					}
					h0, i0, r0 := compactSample2472()
					start := time.Now()
					for j, k := range trace {
						x, hit := cache[k]
						if hit {
							hits++
							switch mode {
							case 0:
								i := slices.Index(q, k)
								q = append(q[:i], q[i+1:]...)
								q = append(q, k)
							case 1:
								x.credit = threshold(x.cost)
							case 2:
								x.priority = aged + x.build/float64(x.cost)
							}
						} else {
							misses++
							st := time.Now()
							idx, e := dwDcoreBuildIndex([][]byte{src[k]}, p)
							if e != nil {
								t.Fatal(e)
							}
							d := time.Since(st)
							build += d
							cost := int64(cap(idx.table)+cap(idx.bloom))*8 + int64(cap(src[k]))
							x = &entry2472{x: idx, cost: cost, build: float64(d)}
							if _, ok := sizes[k]; !ok {
								sizes[k] = cost
								known += cost
							}
							if cost > authIdxCacheBytes {
								t.Fatal("oversize fixture")
							}
							if mode == 1 {
								x.credit = max(threshold(cost)-1, 0)
								cache[k] = x
								q = append(q, k)
								total += cost
								for total > authIdxCacheBytes {
									victim := cache[q[hand]]
									if victim.credit == 0 {
										evictAt(hand)
									} else {
										victim.credit--
										hand = (hand + 1) % len(q)
									}
								}
							} else {
								for total+cost > authIdxCacheBytes {
									which := 0
									if mode == 2 {
										low := math.Inf(1)
										for i, id := range q {
											if cache[id].priority < low {
												which, low = i, cache[id].priority
											}
										}
										aged = low
									}
									evictAt(which)
								}
								x.priority = aged + x.build/float64(cost)
								cache[k] = x
								q = append(q, k)
								total += cost
							}
						}
						if total > peak {
							peak = total
						}
						if total > authIdxCacheBytes {
							t.Fatal("complete byte charge")
						}
						target := src[(k+1)%len(src)]
						off := len(target) / 2
						target = target[off : off+65536]
						st := time.Now()
						ops := x.x.MatchLocal(target, 32)
						match += time.Since(st)
						d := digestOps2472(t, ops, src[k], target)
						if round == 0 && mode == 0 {
							expected = append(expected, d)
						} else if d != expected[j] {
							t.Fatal("exact program", j)
						}
					}
					h, i, r := compactSample2472()
					t.Logf("trace=%d round=%d mode=%d hits=%d misses=%d evicts=%d peakCharge=%d finalCharge=%d build=%s match=%s total=%s heapAllocDelta=%d heapInuseDelta=%d rssDelta=%d", ti, round, mode, hits, misses, evicts, peak, total, build, match, time.Since(start), int64(h)-int64(h0), int64(i)-int64(i0), int64(r)-int64(r0))
					runtime.KeepAlive(cache)
				}
			}
		})
	}
}
