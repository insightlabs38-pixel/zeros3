package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogReferenceAnchorBudget1903(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	var source [][]byte
	var digests [][32]byte
	for _, v := range versions {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		if e != nil {
			t.Fatal(e)
		}
		source = append(source, b)
		digests = append(digests, sha256.Sum256(b))
		t.Logf("source DF%d size=%d SHA=%x", v, len(b), digests[len(digests)-1])
	}
	for _, loc := range []int{0, 32, 64} {
		t.Run(fmt.Sprint(loc), func(t *testing.T) {
			p := dwDcoreLocalParams([]int{loc})
			c := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
			old, newcost, build := make([]int64, len(source)), make([]int64, len(source)), make([]int64, len(source))
			for j, b := range source {
				start := time.Now()
				x, e := c.get(digests[j], b, p)
				build[j] = time.Since(start).Nanoseconds()
				if e != nil {
					t.Fatal(e)
				}
				old[j] = int64(len(x.table))*8 + int64(cap(b))
				newcost[j] = int64(cap(x.table)+cap(x.bloom))*8 + int64(cap(b))
				var retained int64
				for _, ent := range c.m {
					if ent.x == nil {
						t.Fatal("incomplete reference")
					}
					retained += ent.cost + int64(cap(ent.x.bloom))*8
				}
				target := source[(j+1)%len(source)]
				target = target[len(target)/2 : len(target)/2+65536]
				ops := x.MatchLocal(target, loc)
				out := []byte{}
				for _, op := range ops {
					if op.N <= 0 || op.TPos != int64(len(out)) {
						t.Fatal("invalid native plan")
					}
					if op.Base < 0 {
						if int64(len(op.Lit)) != op.N {
							t.Fatal("literal length")
						}
						out = append(out, op.Lit...)
					} else {
						if op.Base != 0 || op.Off < 0 || op.Off+op.N > int64(len(b)) {
							t.Fatal("base geometry")
						}
						out = append(out, b[op.Off:op.Off+op.N]...)
					}
				}
				if !bytes.Equal(target, out) {
					t.Fatal("native program output")
				}
				t.Logf("loc=%d version=%d table=%d bloom=%d charged=%d backing=%d nativeCacheReported=%d nativeCacheBacking=%d buildNs=%d exactTarget=%x", loc, versions[j], cap(x.table)*8, cap(x.bloom)*8, old[j], newcost[j], c.used, retained, build[j], sha256.Sum256(out))
			}
			traces := [][]int{{0, 1, 2, 3, 4, 5, 0, 1, 2, 3, 4, 5}, {0, 1, 0, 1, 2, 0, 2, 1, 3, 4, 3, 4, 5, 3, 4, 5}, {0, 1, 2, 3, 4, 5, 5, 4, 3, 2, 1, 0, 5, 4, 5, 4, 2, 3, 2, 3}}
			for ti, trace := range traces {
				for _, correct := range []bool{false, true} {
					charge := old
					if correct {
						charge = newcost
					}
					var live []int
					var used, peak, missWork int64
					hits, misses := 0, 0
					for _, j := range trace {
						pos := -1
						for k, v := range live {
							if v == j {
								pos = k
								break
							}
						}
						if pos >= 0 {
							hits++
							live = append(append(live[:pos], live[pos+1:]...), j)
						} else {
							misses++
							missWork += build[j]
							if charge[j] <= authIdxCacheBytes {
								for used+charge[j] > authIdxCacheBytes {
									used -= charge[live[0]]
									live = live[1:]
								}
								used += charge[j]
								live = append(live, j)
							}
						}
						actual := int64(0)
						for _, k := range live {
							actual += newcost[k]
						}
						peak = max(peak, actual)
						if correct && actual > authIdxCacheBytes {
							t.Fatal("correct charge exceeded cap")
						}
					}
					t.Logf("loc=%d trace=%d exactBackingCharge=%t hits=%d misses=%d estimatedBuildNs=%d peakIndexedBacking=%d", loc, ti, correct, hits, misses, missWork, peak)
				}
			}
		})
	}
}
