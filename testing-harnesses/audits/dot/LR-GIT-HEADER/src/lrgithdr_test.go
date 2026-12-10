package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

type lrgithdrSet struct {
	original, split map[[32]byte]int64
	normalized      map[[32]byte]map[[32]byte]bool
	count           int
}

func lrgithdrAdd(t *testing.T, v []byte, out, memo map[[32]byte]int64) {
	price := func(b []byte) {
		h := sha256.Sum256(b)
		n := memo[h]
		if n == 0 {
			n = packPriceLen(b) + packRecordBytes
			memo[h] = n
		}
		out[h] = n
	}
	if len(v) <= repDirectMax {
		price(v)
		return
	}
	iter := newCDCChunker(bytes.NewReader(v))
	defer iter.release()
	for {
		b, e := iter.nextView()
		if e == io.EOF {
			return
		}
		mustOK(t, e)
		price(b)
	}
}
func lrgithdrRead(t *testing.T, path string, memo map[[32]byte]int64) lrgithdrSet {
	a, e := os.ReadFile(path)
	mustOK(t, e)
	p, e := repGTParsePackAt(bytes.NewReader(a), int64(len(a)), repGTSHA1, repGitLimits())
	mustOK(t, e)
	res := lrgithdrSet{original: map[[32]byte]int64{}, split: map[[32]byte]int64{}, normalized: map[[32]byte]map[[32]byte]bool{}, count: len(p.Entries)}
	for _, e := range p.Entries {
		x := a[e.ZOff:e.ZEnd]
		if len(x) < 2 {
			t.Fatal("validated zlib wrapper has no prefix")
		}
		tail := x[2:]
		y := append(append([]byte(nil), x[:2]...), tail...)
		if !bytes.Equal(x, y) {
			t.Fatal("header restoration changed bytes")
		}
		h, d := sha256.Sum256(tail), sha256.Sum256(x)
		if res.normalized[h] == nil {
			res.normalized[h] = map[[32]byte]bool{}
		}
		res.normalized[h][d] = true
		lrgithdrAdd(t, x, res.original, memo)
		lrgithdrAdd(t, tail, res.split, memo)
	}
	t.Logf("LRGITHDR input=%s bytes=%d digest=%x", path, len(a), sha256.Sum256(a))
	return res
}
func TestLRGitHeader(t *testing.T) {
	for _, fam := range []string{"curl", "nginx", "jq"} {
		t.Run(fam, func(t *testing.T) {
			memo := map[[32]byte]int64{}
			bank := map[string]lrgithdrSet{}
			for i := range 3 {
				bank[fmt.Sprintf("r%d", i)] = lrgithdrRead(t, fmt.Sprintf("../../lr-git-path/data/%s-%d-ordinary.pack", fam, i), memo)
			}
			for _, j := range []int{1, 9} {
				bank[fmt.Sprintf("l%d", j)] = lrgithdrRead(t, fmt.Sprintf("../../lr-git-semantic/data/%s-lvl%d.pack", fam, j), memo)
			}
			for r, vec := range [][]string{{"r0", "r1", "r2"}, {"l1", "r2", "l9"}, {"r2"}} {
				stock, split := map[[32]byte]int64{}, map[[32]byte]int64{}
				tracks := map[[32]byte]map[[32]byte]bool{}
				var a, b, hdr int64
				for _, k := range vec {
					t := bank[k]
					hdr += int64(t.count) * 2
					for d, v := range t.original {
						stock[d] = v
					}
					for d, v := range t.split {
						split[d] = v
					}
					for k, ls := range t.normalized {
						if tracks[k] == nil {
							tracks[k] = map[[32]byte]bool{}
						}
						for d := range ls {
							tracks[k][d] = true
						}
					}
				}
				var alias, versions int
				for _, ls := range tracks {
					if len(ls) > 1 {
						alias++
						versions += len(ls)
					}
				}
				for _, x := range stock {
					a += x
				}
				for _, x := range split {
					b += x
				}
				t.Logf("LRGITHDR family=%s cohort=%d native=%d split=%d side=%d paid=%d nativeChunks=%d tailChunks=%d aliasGroups=%d aliases=%d", fam, r, a, b, hdr, b+hdr, len(stock), len(split), alias, versions)
			}
		})
	}
}
