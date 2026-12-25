package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var backlogCuts701 bool
var backlogGroups701 int

func backlogPlan701(c []compactCandidate, live *liveSet, target int64) (out [][]compactCandidate, tail []compactCandidate) {
	var cur []compactCandidate
	var nominal, actual int64
	limit := target + target/8
	for _, x := range c {
		n := x.size + packRecordHeaderSize
		charge := n
		if live.hasManifest(x.sum) {
			charge = 256 + packRecordHeaderSize
		}
		if len(cur) > 0 && actual+n > limit {
			out = append(out, cur)
			cur = nil
			actual, nominal = 0, 0
		}
		cur = append(cur, x)
		actual += n
		nominal += charge
		if nominal >= target {
			out = append(out, cur)
			cur = nil
			actual, nominal = 0, 0
		}
	}
	if len(cur) == 0 {
		return
	}
	if actual < target/packMinFraction && len(out) > 0 {
		var p int64
		for _, x := range out[len(out)-1] {
			p += x.size + packRecordHeaderSize
		}
		if p+actual <= limit {
			out[len(out)-1] = append(out[len(out)-1], cur...)
			return
		}
	}
	if len(out) == 0 && actual < target/packMinFraction {
		return out, cur
	}
	return append(out, cur), nil
}

type cut701Stats struct {
	partitions                      map[[32]byte]bool
	packBytes, dataBytes, metaBytes int64
	packs, records                  int
}

func cut701Inventory(t *testing.T, s *Store) cut701Stats {
	t.Helper()
	rr, e := s.reachabilityScan(false, nil)
	if e != nil {
		t.Fatal(e)
	}
	live := rr.liveSet()
	out := cut701Stats{partitions: map[[32]byte]bool{}}
	st := s.packSnap()
	for _, p := range st.packs {
		if p.tier != tierWarm {
			continue
		}
		info, rows, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		out.packBytes += info.size
		out.packs++
		h := sha256.New()
		n := 0
		for _, r := range rows {
			if !live.has(r.sha) || isPackDict(r.codec) {
				continue
			}
			out.records++
			if live.hasManifest(r.sha) {
				out.metaBytes += int64(r.stored)
			} else {
				out.dataBytes += int64(r.stored)
				h.Write(r.sha[:])
				n++
			}
		}
		if n > 0 {
			var v [32]byte
			copy(v[:], h.Sum(nil))
			out.partitions[v] = true
		}
	}
	return out
}
func TestBacklogNativeWarmManifestCuts701(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_701_ROOT")
	for _, family := range []string{"fused684-study/qkv.safetensors", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil || len(raw) < 1<<20 {
			t.Fatal(e)
		}
		prior := map[bool]cut701Stats{}
		for _, shift := range []bool{false, true} {
			for _, candidate := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/shift=%v/candidate=%v", filepath.Base(family), shift, candidate), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					var bodies [][]byte
					for i := 0; i < 72; i++ {
						n := (96 + i%5*37) << 10
						off := i * 71471 % (len(raw) - n)
						b := raw[off : off+n]
						bodies = append(bodies, b)
						md := map[string]string{"class": "sample"}
						if shift {
							md["label"] = strings.Repeat("x", 16+i%8*113)
						}
						done := s.beginOp()
						in, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(n), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("obj-%03d", i), in, "application/octet-stream", md, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if _, e = compactStore(dir, compactOptions{Tier: tierHot, TargetBytes: 2 << 20, MinBytes: 256 << 10, Layout: layoutLocality, Compress: false}); e != nil {
						t.Fatal(e)
					}
					if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierWarm, All: true, Apply: true}); e != nil {
						t.Fatal(e)
					}
					backlogCuts701 = candidate
					backlogGroups701 = 0
					defer func() { backlogCuts701 = false }()
					start := time.Now()
					res, e := repackStore(dir, repackOptions{Tier: "warm", TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
					wall := time.Since(start)
					backlogCuts701 = false
					if e != nil || !res.LiveSetOK {
						t.Fatal("actual warm repack", res, e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					inv := cut701Inventory(t, s)
					if inv.packs == 0 || inv.records == 0 {
						t.Fatal("actual warm packs")
					}
					same := 0
					if !shift {
						prior[candidate] = inv
					} else {
						for id := range inv.partitions {
							if prior[candidate].partitions[id] {
								same++
							}
						}
					}
					t.Logf("warmcut701 family=%s shift=%v candidate=%v packs=%d records=%d actual_pack_bytes=%d actual_data_stored=%d actual_meta_stored=%d data_partitions=%d same_prior_partitions=%d wall=%s groups=%d report=%+v", filepath.Base(family), shift, candidate, inv.packs, inv.records, inv.packBytes, inv.dataBytes, inv.metaBytes, len(inv.partitions), same, wall, backlogGroups701, res)
					for i, b := range bodies {
						_, m, e := s.headServed("b", fmt.Sprintf("obj-%03d", i))
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, 0, int64(len(b)))
						if e != nil || !bytes.Equal(got, b) {
							t.Fatal("native original after repack", i, e)
						}
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("native deep after warm repack", e, v.Issues)
					}
				})
			}
		}
	}
}
