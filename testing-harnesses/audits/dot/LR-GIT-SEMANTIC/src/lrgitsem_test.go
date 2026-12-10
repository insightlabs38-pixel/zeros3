package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

type lrgitSemSet struct {
	raw, inflated map[[32]byte]int64
	variants      map[[32]byte]map[[32]byte]bool
}

func lrgitSemPrice(t *testing.T, s map[[32]byte]int64, d []byte, memo map[[32]byte]int64) {
	newCDC := len(d) > repDirectMax
	var iter *cdcChunker
	if newCDC {
		iter = newCDCChunker(bytes.NewReader(d))
		defer iter.release()
	}
	for {
		v := d
		if newCDC {
			var e error
			v, e = iter.nextView()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
		}
		if len(v) == 0 {
			break
		}
		h := sha256.Sum256(v)
		q := memo[h]
		if q == 0 {
			q = packPriceLen(v) + packRecordBytes
			memo[h] = q
		}
		s[h] = q
		if !newCDC {
			break
		}
	}
}
func lrgitSemAnalyze(t *testing.T, path string, memo map[[32]byte]int64) lrgitSemSet {
	data, e := os.ReadFile(path)
	mustOK(t, e)
	p, e := repGTParsePackAt(bytes.NewReader(data), int64(len(data)), repGTSHA1, repGitLimits())
	mustOK(t, e)
	_, e = p.Resolve()
	mustOK(t, e)
	out := lrgitSemSet{raw: map[[32]byte]int64{}, inflated: map[[32]byte]int64{}, variants: map[[32]byte]map[[32]byte]bool{}}
	var scratch bytes.Buffer
	var ws []*zlib.Writer
	for level := 0; level <= 9; level++ {
		w, e := zlib.NewWriterLevel(&scratch, level)
		mustOK(t, e)
		ws = append(ws, w)
	}
	stride := max(1, len(p.Entries)/192)
	good, sampled := 0, 0
	for i, entry := range p.Entries {
		a := data[entry.ZOff:entry.ZEnd]
		zr, e := zlib.NewReader(bytes.NewReader(a))
		mustOK(t, e)
		plain, e := io.ReadAll(io.LimitReader(zr, entry.Size+1))
		mustOK(t, e)
		mustOK(t, zr.Close())
		if int64(len(plain)) != entry.Size {
			t.Fatal("verified stream length changed")
		}
		lrgitSemPrice(t, out.raw, a, memo)
		lrgitSemPrice(t, out.inflated, plain, memo)
		sh, h := sha256.Sum256(plain), sha256.Sum256(a)
		if out.variants[sh] == nil {
			out.variants[sh] = map[[32]byte]bool{}
		}
		out.variants[sh][h] = true
		if i%stride == 0 {
			sampled++
			for _, w := range ws {
				scratch.Reset()
				w.Reset(&scratch)
				_, e := w.Write(plain)
				mustOK(t, e)
				mustOK(t, w.Close())
				if bytes.Equal(scratch.Bytes(), a) {
					good++
					break
				}
			}
		}
	}
	t.Logf("LRGITSEM path=%s rawBytes=%d entries=%d digest=%x sampled=%d exactGoEncoder=%d", path, len(data), len(p.Entries), sha256.Sum256(data), sampled, good)
	return out
}
func TestLRGitSemantic(t *testing.T) {
	for _, f := range []string{"curl", "nginx", "jq"} {
		t.Run(f, func(t *testing.T) {
			memo := map[[32]byte]int64{}
			bank := map[string]lrgitSemSet{}
			for k := range 3 {
				name := fmt.Sprintf("history%d", k)
				bank[name] = lrgitSemAnalyze(t, fmt.Sprintf("../../lr-git-path/data/%s-%d-ordinary.pack", f, k), memo)
			}
			for _, level := range []int{1, 9} {
				bank[fmt.Sprintf("lvl%d", level)] = lrgitSemAnalyze(t, fmt.Sprintf("../data/%s-lvl%d.pack", f, level), memo)
			}
			for k, which := range [][]string{{"history0", "history1", "history2"}, {"lvl1", "history2", "lvl9"}, {"history2"}} {
				native, ideal := map[[32]byte]int64{}, map[[32]byte]int64{}
				aliases := map[[32]byte]map[[32]byte]bool{}
				for _, name := range which {
					b := bank[name]
					for h, q := range b.raw {
						native[h] = q
					}
					for h, q := range b.inflated {
						ideal[h] = q
					}
					for sem, rs := range b.variants {
						if aliases[sem] == nil {
							aliases[sem] = map[[32]byte]bool{}
						}
						for x := range rs {
							aliases[sem][x] = true
						}
					}
				}
				var a, b int64
				var repeated, totalVariants int
				for _, n := range native {
					a += n
				}
				for _, n := range ideal {
					b += n
				}
				for _, m := range aliases {
					if len(m) > 1 {
						repeated++
						totalVariants += len(m)
					}
				}
				t.Logf("LRGITSEM family=%s cohort=%d native=%d idealized=%d nativeChunks=%d semanticChunks=%d aliasGroups=%d aliasVariants=%d", f, k, a, b, len(native), len(ideal), repeated, totalVariants)
			}
		})
	}
}
