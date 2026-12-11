package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"time"
)

func TestLR499SharedContextSuffixes(t *testing.T) {
	for _, mix := range []bool{false, true} {
		old, newer := lr498Corpus(t, mix, true), lr498Corpus(t, mix, false)
		seen := map[[32]byte]bool{}
		var train, price, holdout [][]byte
		for _, b := range newer {
			h := sha256.Sum256(b)
			if seen[h] {
				continue
			}
			seen[h] = true
			if h[31]&1 == 0 {
				train = append(train, b)
			} else {
				price = append(price, b)
			}
		}
		for _, b := range old {
			h := sha256.Sum256(b)
			if seen[h] {
				continue
			}
			seen[h] = true
			holdout = append(holdout, b)
		}
		makeSample := func(src [][]byte, k int) [][]byte {
			k = min(k, len(src))
			r := make([][]byte, k)
			for i := range r {
				r[i] = src[i*len(src)/k]
			}
			return r
		}
		type datum struct {
			b []byte
			n int
		}
		base := func(src [][]byte) []datum {
			samples := make([]datum, len(src))
			c := newPackCompressor()
			for i, b := range src {
				x, _ := c.encodeIndependent(b)
				samples[i] = datum{b, len(x)}
			}
			return samples
		}
		sameRead := 0
		try := func(dict []byte, src []datum, check bool) (saving int, nanos int64) {
			c := newPackCompressor()
			c.blk = &packDict{data: dict}
			start := time.Now()
			for i, r := range src {
				if b := c.encodePreset(r.b, r.n); b != nil {
					saving += r.n - len(b)
					if check && (i%17) == 0 {
						out := make([]byte, len(r.b))
						if err := inflateExact(out, b, dict); err != nil || !bytes.Equal(out, r.b) {
							t.Fatal("suffix replay changed original bytes")
						}
						sameRead++
					}
				}
			}
			return saving, time.Since(start).Nanoseconds()
		}
		for _, k := range []int{64, 128, 256} {
			data := coverPackDict(makeSample(train, k), smallContextBytes)
			if len(data) == 0 {
				t.Fatal("no context to price")
			}
			for _, limit := range []int{64, 128, 256} {
				pricing := base(makeSample(price, limit))
				confirm := base(makeSample(holdout, limit))
				var cand [4]struct{ n, s, pred, actual, cost int }
				best := -1
				for i, n := range []int{4096, 8192, 12288, 16384} {
					n = min(n, len(data))
					dict := data[len(data)-n:]
					p, timeNS := try(dict, pricing, false)
					h, _ := try(dict, confirm, true)
					cost := 2*n + len(packDictCopyMagic) + 2*packRecordBytes
					cand[i].n, cand[i].s, cand[i].pred, cand[i].actual, cand[i].cost = n, p, p-cost, h-cost, cost
					if 4*p > 5*cost && (best < 0 || cand[i].pred > cand[best].pred) {
						best = i
					}
					t.Logf("LR499 arm mixed=%t train=%d target=%d price_records=%d confirm_records=%d suffix=%d predict=%d actual=%d cpu_ns=%d", mix, k, limit, len(pricing), len(confirm), n, p-cost, h-cost, timeNS)
				}
				stock, variant, which := 0, 0, 0
				if c := cand[len(cand)-1]; 4*c.s > 5*c.cost {
					stock = c.actual
				}
				if best >= 0 {
					variant = cand[best].actual
					which = cand[best].n
				}
				t.Logf("LR499 selection mixed=%t train=%d target=%d selected=%d stock_net=%d adaptive_net=%d", mix, k, limit, which, stock, variant)
			}
		}
		t.Logf("LR499 exact nested replay mixed=%t checks=%d", mix, sameRead)
	}
}
