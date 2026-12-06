package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Works on verified probe bytes only. Unlike the writer this does not
// construct a frame or hash a block. The supplied ceiling is an
// already computed exact unprimed price; equality cannot change bytes.
func nativePrice156(e **lzrcEncoder, d *packDict, body []byte, ceil int) (int, bool) {
	bs := 1 << nativeBlockLog
	n := (len(body) + bs - 1) / bs
	limit := min(ceil, len(body)-max(1, len(body)/16))
	table := packBlockHeader + n*packBlockEntry
	if len(body) == 0 || n > 0xffff || table >= limit {
		return 0, false
	}
	saw := false
	pos := table
	for i := 0; i < n; i++ {
		b := body[i*bs : min(len(body), (i+1)*bs)]
		remain := limit - pos
		if lzrcWorthTrying(b) {
			if *e == nil {
				*e = newLZRCEncoder()
				if d != nil {
					(*e).setDict(d.data, d.model)
				}
			}
			if out, ok := (*e).encodeBlock((*e).rc.out[:0], b, min(len(b)-1, remain)); ok {
				pos += len(out)
				saw = true
				continue
			}
		}
		if len(b) > remain {
			return 0, false
		}
		pos += len(b)
	}
	return pos, saw
}

func lengthMinima156(p []probe156, d *packDict) []int {
	var e *lzrcEncoder
	lens := make([]int, len(p))
	for i, q := range p {
		n := q.independent
		if x, ok := nativePrice156(&e, d, q.body, n); ok {
			n = min(n, x)
		}
		lens[i] = n
	}
	return lens
}
func TestMA156PriceLengths(t *testing.T) {
	for _, x := range fixtureList156(t) {
		r := instrument156(x.list, func(k [32]byte) ([]byte, error) { return x.source[k], nil }, nativeDictMaxBytes, true)
		ids := sample156(x.list, 12)
		if len(r.cands) == 0 {
			r.cands = []*packDict{nil}
		}
		for _, prefix := range []bool{true, false} {
			p := prepare156(x, ids, prefix)
			for i, d := range r.cands {
				if i != 0 && d == nil {
					continue
				}
				want := baselineLengths156(p, d)
				got := lengthMinima156(p, d)
				if !slices.Equal(got, want) {
					t.Fatalf("%s prefix=%v candidate=%d: %v != %v", x.name, prefix, i, got, want)
				}
			}
			for rep := 0; rep < 3; rep++ {
				for k := range 2 {
					compact := (k+rep)%2 == 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for i, d := range r.cands {
						if i != 0 && d == nil {
							continue
						}
						if compact {
							_ = lengthMinima156(p, d)
						} else {
							_ = minima156(p, d)
						}
					}
					took := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("MA156LEN %s %t %d %t %d %d\n", x.name, prefix, rep, compact, took, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
