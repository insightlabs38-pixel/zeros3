package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"
)

type lr296Extent struct{ lo, hi int64 }

func lr296Aligned(e lr296Extent, block int64) int64 {
	return max(0, e.hi/block*block-((e.lo+block-1)/block)*block)
}

func TestLR296PackDiscardGeometry(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, size := range []int{1024, 4096, 65536} {
		for _, dead := range []int{48, 72} {
			for _, stripe := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/dead=%d/stripe=%t", size, dead, stripe), func(t *testing.T) {
					s, _ := df49LooseStore(t)
					defer s.Close()
					const n = 96
					var raw [n][]byte
					var desired [n]bool
					for i := range raw {
						for j := range 128 {
							raw[i] = b4Body(296000+i*128+j, size)
							if findCDCBoundary(raw[i], true) == size {
								break
							}
						}
						if findCDCBoundary(raw[i], true) != size {
							t.Fatal("no deterministic one-record sample")
						}
						desired[i] = i >= dead
						if stripe {
							desired[i] = i%(n/(n-dead)) == 0
						}
						if desired[i] {
							_, e := s.PutObject("b", fmt.Sprintf("k-%04d", i), raw[i], "application/octet-stream", nil)
							mustOK(t, e)
						}
					}
					p, _ := fb07AddRawPack(t, s, raw[:]...)
					before, e := os.ReadFile(p.path)
					mustOK(t, e)
					_, entries, e := verifyPackFile(p.path)
					mustOK(t, e)
					rr, e := s.computeReachability(true)
					mustOK(t, e)
					if !rr.OK() {
						t.Fatalf("native exact reachability: %+v", rr)
					}
					live := rr.liveSet()
					for i, b := range raw {
						if live.has(sha256.Sum256(b)) != desired[i] {
							t.Fatalf("unexpected split or mark at %d", i)
						}
					}
					us := s.packUsagesLive(live)
					if len(us) != 1 || us[0].LiveRecords != n-dead || us[0].DeadRecords != dead ||
						us[0].DeadBytes != int64(dead*size) || len(entries) != n {
						t.Fatalf("unexpected census %+v", us)
					}
					slices.SortFunc(entries, func(a, b packEntry) int { return cmp.Compare(a.off, b.off) })
					var payload, framed []lr296Extent
					for _, r := range entries {
						if live.has(r.sha) {
							continue
						}
						if r.codec != packCodecRaw || int(r.stored) != size {
							t.Fatal("not uniform raw physical records")
						}
						a, b := int64(r.off), int64(r.off)+int64(r.stored)
						payload = append(payload, lr296Extent{a, b})
						a -= packRecordHeaderSize
						if k := len(framed) - 1; k >= 0 && framed[k].hi == a {
							framed[k].hi = b
						} else {
							framed = append(framed, lr296Extent{a, b})
						}
					}
					maxLive := defaultMaintOptions().MaxLivePercent
					sel := selectRepackPacks(us, maxLive, false)
					for _, block := range []int64{4096, 16384, 65536} {
						var pbytes, fbytes int64
						for _, ex := range payload {
							pbytes += lr296Aligned(ex, block)
						}
						for _, ex := range framed {
							fbytes += lr296Aligned(ex, block)
						}
						if pbytes > fbytes || fbytes > int64(dead)*int64(size+packRecordHeaderSize) {
							t.Fatal("invalid extent accounting")
						}
						t.Logf("LR296 size=%d deadRows=%d stripe=%t block=%d pack=%d deadPayload=%d payloadUnitsB=%d framedUnitsB=%d framedRuns=%d stockSelect=%t stockCutoff=%d stockCarry=%d", size, dead, stripe, block, us[0].Size, us[0].DeadBytes, pbytes, fbytes, len(framed), len(sel) > 0, maxLive, us[0].livePhysical())
					}
					after, e := os.ReadFile(p.path)
					mustOK(t, e)
					if !bytes.Equal(before, after) {
						t.Fatal("pack was changed by analysis")
					}
					_, _, e = verifyPackFile(p.path)
					mustOK(t, e)
				})
			}
		}
	}
}
