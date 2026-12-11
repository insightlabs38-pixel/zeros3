package main

import (
	"crypto/sha256"
	"testing"
)

func TestLR500EqualPresetHoldouts(t *testing.T) {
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
		for _, n := range []int{64, 96, 122} {
			if min(len(price), len(holdout)) < n {
				t.Fatal("size matching not possible")
			}
		}
		pick := func(xs [][]byte, n, seed int) [][]byte {
			if n > len(xs) {
				t.Fatal("sample cannot be drawn without duplicates")
			}
			off := (seed * (len(xs)/7 + 1)) % len(xs)
			y := make([][]byte, n)
			for i := range n {
				y[i] = xs[(i*len(xs)/n+off)%len(xs)]
			}
			return y
		}
		type obj struct {
			data  []byte
			plain int
		}
		base := func(src [][]byte) []obj {
			c := newPackCompressor()
			out := make([]obj, len(src))
			for i, b := range src {
				x, _ := c.encodeIndependent(b)
				out[i] = obj{b, len(x)}
			}
			return out
		}
		savings := func(d *packDict, xs []obj) int {
			c := newPackCompressor()
			c.blk = d
			saved := 0
			for _, x := range xs {
				if p := c.encodePreset(x.data, x.plain); p != nil {
					saved += x.plain - len(p)
				}
			}
			return saved
		}
		for _, nt := range []int{64, 128, 256} {
			dict := coverPackDict(pick(train, nt, 0), smallContextBytes)
			if len(dict) != smallContextBytes {
				t.Fatal("stock dictionary length changed")
			}
			sizes := [4]int{4096, 8192, 12288, 16384}
			ds := [4]*packDict{}
			for i, n := range sizes {
				ds[i] = &packDict{data: dict[len(dict)-n:]}
			}
			for _, n := range []int{64, 96, 122} {
				for seed := 0; seed < 4; seed++ {
					pe, he := base(pick(price, n, seed)), base(pick(holdout, n, seed))
					type arm struct{ p, h, c int }
					var results [4]arm
					for i, w := range sizes {
						results[i] = arm{savings(ds[i], pe), savings(ds[i], he), 2*w + len(packDictCopyMagic) + 2*packRecordBytes}
					}
					def := -1
					if a := results[3]; 4*a.p > 5*a.c {
						def = 3
					}
					adaptive := func(mul, div int) int {
						best := -1
						for i, a := range results {
							if div*a.p > mul*a.c && (best < 0 || a.p-a.c > results[best].p-results[best].c) {
								best = i
							}
						}
						return best
					}
					size, net := func(i int) int {
						if i < 0 {
							return 0
						}
						return sizes[i]
					}, func(i int) int {
						if i < 0 {
							return 0
						}
						return results[i].h - results[i].c
					}
					flex, tight := adaptive(5, 4), adaptive(7, 4)
					safe := flex
					if def < 0 {
						safe = -1
					}
					t.Logf("LR500 paired mixed=%t train=%d n=%d seed=%d stock=%d flex=%d tight=%d guarded=%d stock_net=%d flex_net=%d tight_net=%d guarded_net=%d",
						mix, nt, n, seed, size(def), size(flex), size(tight), size(safe), net(def), net(flex), net(tight), net(safe))
				}
			}
		}
	}
}
