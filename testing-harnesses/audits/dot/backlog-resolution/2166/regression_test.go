package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogFastLinkedBoundedProvider2166(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2166"
	raw, e := os.ReadFile(d + "/manifest.json")
	must(e)
	var rows []struct {
		Name               string
		N, Block, Level    int
		PlainSHA, FrameSHA string
	}
	must(json.Unmarshal(raw, &rows))
	for _, q := range rows {
		t.Run(q.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(d, "data", q.Name+".lz4"))
			must(e)
			sh := sha256.Sum256(b)
			if hex.EncodeToString(sh[:]) != q.FrameSHA {
				t.Fatal("actual external frame SHA")
			}
			lim := hcLz4z3Limits{}.norm()
			plain, recipe, _, e := hcLz4z3AnalyzeFrames(b, lim)
			must(e)
			sh = sha256.Sum256(plain)
			if len(plain) != q.N || hex.EncodeToString(sh[:]) != q.PlainSHA {
				t.Fatal("actual independently decoded body")
			}
			rr := &hcLz4z3_rd{b: recipe}
			kind, e := rr.take(1)
			must(e)
			if kind[0] != 1 {
				t.Fatal("frame")
			}
			hl, e := rr.uv(64)
			must(e)
			hdr, e := rr.take(hl)
			must(e)
			desc, e := hcLz4z3_parseDescriptor(hdr)
			must(e)
			if desc.indep {
				t.Fatal("actual linked")
			}
			nb, e := rr.uv(uint64(lim.MaxBlocks))
			must(e)
			ends := make([]int, 0, nb)
			pos, linkedFast, linkedHC, stored := 0, 0, 0, 0
			for i := uint64(0); i < nb; i++ {
				tag, e := rr.take(1)
				must(e)
				n, e := rr.uv(uint64(desc.bmax))
				must(e)
				pos += int(n)
				ends = append(ends, pos)
				if tag[0]&1 == 0 {
					rc, k, e := hcLz4z3Unmarshal(rr.b[rr.i:], lim)
					must(e)
					rr.i += k
					if hcLz4z3_isLinkPred(rc) {
						if rc.Pred == hcLz4z3PredLinkPrefix || rc.Pred == hcLz4z3PredLinkExt {
							linkedFast++
						} else {
							linkedHC++
						}
					}
				} else {
					stored++
				}
				if tag[0]&2 != 0 {
					_, e = rr.take(4)
					must(e)
				}
			}
			if pos != len(plain) {
				t.Fatal("actual block endings")
			}
			original := sha256.New()
			must(hcLz4z3ReplayFrames(original, recipe, bytes.NewReader(plain), lim))
			if hex.EncodeToString(original.Sum(nil)) != q.FrameSHA {
				t.Fatal("original frame exact")
			}
			for _, ext := range []bool{false, true} {
				for _, accel := range []int{1, 2, 17} {
					stock, cand := &hcLz4z3Linked{Ext: ext, Accel: accel}, &hcLz4z3Linked{Ext: ext, Accel: accel}
					start := 0
					var window []byte
					peak, okCount, rawCount := 0, 0, 0
					begin := time.Now()
					var stockNS, candNS int64
					for _, end := range ends {
						a0 := time.Now()
						x, ok := stock.Next(plain[:end], end)
						stockNS += time.Since(a0).Nanoseconds()
						base := max(0, start-hcLz4z3_maxOff)
						window = append(window[:0], plain[base:end]...)
						peak = max(peak, len(window))
						a0 = time.Now()
						y, yes := cand.nextWindow2166(window, base, end)
						candNS += time.Since(a0).Nanoseconds()
						if ok != yes || !slices.Equal(x, y) || *stock != *cand {
							t.Fatalf("absolute provider state differs %s ext=%t accel=%d block-start=%d", q.Name, ext, accel, start)
						}
						if ok {
							a, e := hcLz4z3BuildH(plain[base:start], plain[start:end], x)
							must(e)
							b, e := hcLz4z3BuildH(window[:start-base], window[start-base:], y)
							must(e)
							if !bytes.Equal(a, b) {
								t.Fatal("exact predicted block wire")
							}
							okCount++
						} else {
							rawCount++
						}
						start = end
					}
					t.Logf("actual %s blocks=%d stored=%d linked-fast-recipes=%d linked-hc-recipes=%d ext=%t accel=%d ok=%d fallback=%d frame-body=%d peak-provider-input=%d stock-kernel-ns=%d bounded-kernel-ns=%d full-proof=%v", q.Name, nb, stored, linkedFast, linkedHC, ext, accel, okCount, rawCount, len(plain), peak, stockNS, candNS, time.Since(begin))
				}
			}
		})
	}
}
