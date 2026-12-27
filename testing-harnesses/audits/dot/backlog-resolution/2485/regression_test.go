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

func TestBacklogHCLinkedBounded2485(t *testing.T) {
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
		// Real 64/256/1024KiB geometries and actual HC-produced frame;
		// long level12 panels stay limited to one actual family.
		if q.Name == "oci-b4-l0" || q.Name == "oci-b5-l0" || q.Name == "hdf5-b5-l0" || q.Name == "go-b5-l0" {
			continue
		}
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
				levels := []int{3, 6, 9, 10}
				if q.Name == "hdf5-b4-l0" {
					levels = append(levels, 12)
				}
				for _, lv := range levels {
					stock := &hcLz4z3HCLinked{Level: lv, Ext: ext}
					cand := &hcLinked2485{Level: lv, Ext: ext}
					start, peak, lagPeak, strictPeak := 0, 0, 0, 0
					var window []byte
					var stockTime, candTime time.Duration
					for _, end := range ends {
						a0 := time.Now()
						x, ok := stock.Next(plain[:end], end)
						stockTime += time.Since(a0)
						base := max(0, start-(1<<16))
						strictPeak = max(strictPeak, end-base)
						if cand.h != nil && !ext {
							// The stock insertion cursor can lag across a long match;
							// retain its exact uninserted source, not just match distance.
							pending := int(cand.h.next - hcLz4z3_hcStart)
							if pending < base {
								lagPeak = max(lagPeak, base-pending)
								base = pending
							}
						}
						window = append(window[:0], plain[base:end]...)
						peak = max(peak, len(window))
						a0 = time.Now()
						y, yes := cand.Next(window, base, end)
						candTime += time.Since(a0)
						h, c := stock.h, cand.h
						if ok != yes || !slices.Equal(x, y) || h.hash != c.hash || h.hstamp != c.hstamp || h.chain != c.chain || h.gen != c.gen || h.next != c.next || h.attempts != c.attempts || h.pa != c.pa || h.swap != c.swap || h.pfx != c.pfx || h.dlow != c.dlow {
							t.Fatalf("absolute native HC state differs frame=%s ext=%t level=%d blockStart=%d", q.Name, ext, lv, start)
						}
						if ok {
							hist := max(0, start-hcLz4z3_maxOff)
							a, e := hcLz4z3BuildH(plain[hist:start], plain[start:end], x)
							must(e)
							b, e := hcLz4z3BuildH(window[hist-base:start-base], window[start-base:], y)
							must(e)
							if !bytes.Equal(a, b) {
								t.Fatal("native exact predicted HC block wire")
							}
						}
						start = end
					}
					t.Logf("frame=%s profile=%d ext=%t blocks=%d stockSource=%d boundedSource=%d simpleWindow=%d extraLag=%d stockCPU=%s candidateCPU=%s exact=true", q.Name, lv, ext, len(ends), len(plain), peak, strictPeak, lagPeak, stockTime, candTime)
				}
			}
			t.Logf("actualOriginal frame=%s linkedFast=%d linkedHC=%d stored=%d", q.Name, linkedFast, linkedHC, stored)
		})
	}
}
