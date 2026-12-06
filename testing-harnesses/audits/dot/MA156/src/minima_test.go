package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

type probe156 struct {
	body        []byte
	independent int
}

func prepare156(x fixture156, sample []int, first bool) []probe156 {
	pre := make([]probe156, 0, len(sample))
	c := newPackCompressor()
	for _, i := range sample {
		body := x.source[x.list[i].sum]
		if first {
			body = body[:min(len(body), 1<<nativeBlockLog)]
		}
		z, _ := c.encodeIndependent(body)
		pre = append(pre, probe156{body: body, independent: len(z)})
	}
	return pre
}
func minima156(p []probe156, d *packDict) []int {
	c := newPackCompressor()
	c.native, c.blockLog, c.blk = true, nativeBlockLog, d
	lengths := make([]int, len(p))
	for i, q := range p {
		n := q.independent
		if z, ok := c.encodeNative(q.body); ok {
			n = min(n, len(z))
		}
		lengths[i] = n
	}
	return lengths
}
func baselineLengths156(p []probe156, d *packDict) []int {
	c := newPackCompressor()
	c.native, c.blockLog, c.blk = true, nativeBlockLog, d
	lengths := make([]int, len(p))
	for i, q := range p {
		z, _ := c.encode(q.body)
		lengths[i] = len(z)
	}
	return lengths
}
func TestMA156Minima(t *testing.T) {
	for _, x := range fixtureList156(t) {
		r := instrument156(x.list, func(sum [32]byte) ([]byte, error) { return x.source[sum], nil }, nativeDictMaxBytes, true)
		if len(r.cands) == 0 {
			continue
		}
		for _, first := range []bool{true, false} {
			ids := sample156(x.list, 12)
			for rep := 0; rep < 4; rep++ {
				var minBuf156 [][]int
				for j := range 2 {
					alternative := (j+rep)%2 == 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var p []probe156
					if alternative {
						p = prepare156(x, ids, first)
					} else {
						for _, i := range ids {
							body := x.source[x.list[i].sum]
							if first {
								body = body[:min(len(body), 1<<nativeBlockLog)]
							}
							p = append(p, probe156{body: body})
						}
					}
					rates := make([][]int, len(r.cands))
					for i, d := range r.cands {
						if i != 0 && d == nil {
							continue
						}
						if alternative {
							rates[i] = minima156(p, d)
						} else {
							rates[i] = baselineLengths156(p, d)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("MA156MIN %s %t %d %t %d %d\n", x.name, first, rep, alternative, ns, b.TotalAlloc-a.TotalAlloc)
					if j == 0 {
						minBuf156 = rates
					} else {
						for i, row := range minBuf156 {
							if !slices.Equal(row, rates[i]) {
								t.Fatalf("%s first=%v candidate %d: lower bound changed true price", x.name, first, i)
							}
						}
					}
				}
			}
		}
	}
}
