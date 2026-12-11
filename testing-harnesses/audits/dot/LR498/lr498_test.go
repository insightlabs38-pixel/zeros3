package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestLR498DictionaryTableTradeoff(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		input := lr498Corpus(t, mixed, false)
		earlier := lr498Corpus(t, mixed, true)
		known := map[[32]byte]bool{}
		train, dev, holdout := [][]byte{}, [][]byte{}, [][]byte{}
		for _, src := range input {
			h := sha256.Sum256(src)
			if known[h] {
				continue
			}
			known[h] = true
			if h[31]&1 == 0 {
				train = append(train, src)
			} else {
				dev = append(dev, src)
			}
		}
		for _, src := range earlier {
			h := sha256.Sum256(src)
			if known[h] {
				continue
			}
			known[h] = true
			holdout = append(holdout, src)
		}
		screen := func(d []byte, cohort [][]byte) (plain, saved, records int) {
			c := newPackCompressor()
			if len(d) > 0 {
				c.blk = &packDict{data: d}
			}
			for _, r := range cohort {
				x, _ := c.encodeIndependent(r)
				n := len(x)
				plain += n
				if len(d) == 0 {
					continue
				}
				if p := c.encodePreset(r, n); p != nil {
					if n <= len(p) {
						t.Fatal("preset did not improve record")
					}
					saved += n - len(p)
					records++
				}
			}
			return
		}
		for _, n := range []int{64, 256} {
			if len(train) < n || len(dev) < 50 || len(holdout) < 50 {
				t.Fatal("unbalanced public panels", len(train), len(dev), len(holdout))
			}
			sampled := make([][]byte, n)
			for i := range sampled {
				sampled[i] = train[i*len(train)/n]
			}
			want := coverPackDict(sampled, smallContextBytes)
			if !bytes.Equal(want, lr498Cover(sampled, smallContextBytes, 20, 1)) {
				t.Fatal("misconfigured stock control")
			}
			t.Run(fmt.Sprintf("mixed=%t/n=%d", mixed, n), func(t *testing.T) {
				for _, opt := range []struct{ h, s int }{{20, 1}, {18, 1}, {16, 1}, {20, 2}, {18, 2}, {16, 2}, {18, 4}} {
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					var d []byte
					for range 3 {
						d = lr498Cover(sampled, smallContextBytes, opt.h, opt.s)
					}
					dur := time.Since(start)
					runtime.ReadMemStats(&post)
					cost := 0
					if len(d) > 0 {
						cost = len(d)*2 + len(packDictCopyMagic) + 2*packRecordBytes
					}
					for _, set := range []struct {
						name string
						rows [][]byte
					}{{"dev", dev}, {"holdout", holdout}} {
						p, s, k := screen(d, set.rows)
						t.Logf("LR498 mixed=%t n=%d f=%d stride=%d set=%s records=%d dict=%d baseline=%d gross=%d net=%d coded=%d train_ns=%d train_alloc=%d",
							mixed, n, opt.h, opt.s, set.name, len(set.rows), len(d), p, s, s-cost, k, dur.Nanoseconds()/3, (post.TotalAlloc-pre.TotalAlloc)/3)
					}
				}
			})
		}
	}
}
