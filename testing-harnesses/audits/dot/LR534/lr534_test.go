package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"
	"testing"
)

func lr534Summarize(t *testing.T, dir, label string, compact bool, capKB int) {
	p := lr532Disk(t, dir)
	var total int64
	for _, v := range p {
		total += v.blocks
	}
	t.Logf("LR534 physical cap=%d compact=%v stage=%s manifests=%d manifest_blocks=%d segments=%d packs=%d journal=%d total_blocks=%d", capKB, compact, label, p["manifests"].files, p["manifests"].blocks, p["segments"].blocks, p["packs"].blocks, p["journal"].blocks, total)
}

// Calculate an alignment-only upper bound. No pack is altered; existing
// verified pack bytes and their digest are not discard-compatible.
func lr534AlignmentBound(t *testing.T, s *Store, rr reachabilityResult, kb int, compact bool) {
	type span struct{ lo, hi int64 }
	var raw, aligned, regions int64
	ps := s.packSnap()
	live := rr.liveSet()
	for _, pk := range ps.packs {
		if pk.open {
			continue
		}
		f, e := os.Open(pk.path)
		mustOK(t, e)
		var dead []span
		_, e = scanPackLayout(f, pk.size, bufio.NewReaderSize(f, 128<<10), nil, func(_ uint64, e *packEntry) error {
			if !live.has(e.sha) && e.codec != packCodecDict && e.codec != packCodecNativeDict {
				lo := int64(e.off) - pk.recHdr()
				hi := int64(e.off) + int64(e.stored)
				dead = append(dead, span{lo, hi})
			}
			return nil
		})
		mustOK(t, e)
		mustOK(t, f.Close())
		slices.SortFunc(dead, func(a, b span) int {
			if a.lo < b.lo {
				return -1
			}
			if a.lo > b.lo {
				return 1
			}
			return 0
		})
		var merged []span
		for _, x := range dead {
			if len(merged) > 0 && merged[len(merged)-1].hi == x.lo {
				merged[len(merged)-1].hi = x.hi
			} else {
				merged = append(merged, x)
			}
		}
		for _, x := range merged {
			raw += x.hi - x.lo
			a := max(0, (x.hi/4096)*4096-((x.lo+4095)/4096)*4096)
			if a > 0 {
				regions++
			}
			aligned += a
		}
	}
	t.Logf("LR534 bound cap=%d compact=%v dead_body=%d aligned_4k=%d aligned_ranges=%d", kb, compact, raw, aligned, regions)
}
func TestLR534BudgetedRepack(t *testing.T) {
	old := segInlineManifestMax
	t.Cleanup(func() { segInlineManifestMax = old })
	df56Writer(t, true)
	var bodies [][]byte
	// Distinct opaque segments, not the single repeated chunk of LR532.
	for j, n := range []int{640, 1290, 1910} {
		var buf bytes.Buffer
		for i := range 67 {
			buf.Write(ma1624SmallCut(t, 252001+j*30000+i*291))
		}
		period := buf.Bytes()
		all := bytes.Repeat(period, n/67)
		for i := range n % 67 {
			all = append(all, ma1624SmallCut(t, 252001+j*30000+i*291)...)
		}
		bodies = append(bodies, all)
	}
	for _, compact := range []bool{false, true} {
		for _, capKB := range []int{64, 128} {
			dir := t.TempDir()
			segInlineManifestMax = capKB << 10
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			if !s.txnOn() {
				t.Fatal("transaction mode not active")
			}
			s.writeCompactManifests, s.writeBinaryManifests = compact, compact
			for j, b := range bodies {
				src := fmt.Sprintf("source-%d", j)
				_, e = s.PutObject("b", src, b, "application/octet-stream", nil)
				mustOK(t, e)
				for i := range 8 {
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: src, DstBucket: "b", DstKey: fmt.Sprintf("clone-%d-%d", j, i)})
					mustOK(t, e)
				}
			}
			mustOK(t, s.Close())
			lr534Summarize(t, dir, "live", compact, capKB)
			s, e = OpenStore(dir)
			mustOK(t, e)
			for j := range bodies {
				for i := range 7 {
					mustOK(t, s.DeleteObject("b", fmt.Sprintf("clone-%d-%d", j, i)))
				}
			}
			z := 0
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &z})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&plan))
			if plan.VersionsPruned != 21 {
				t.Fatalf("pruned %d, wanted exactly 21", plan.VersionsPruned)
			}
			mustOK(t, s.Close())
			_, e = gcCollect(dir, true)
			mustOK(t, e)
			lr534Summarize(t, dir, "gc", compact, capKB)
			s, e = OpenStore(dir)
			mustOK(t, e)
			s.sealSegments()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatalf("invalid live set: %v", rr.Issues)
			}
			lr534AlignmentBound(t, s, rr, capKB, compact)
			for _, pct := range []int{20, 35, 60, 100} {
				rep, err := s.repack(rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: pct, DryRun: true})
				mustOK(t, err)
				if !rep.LiveSetOK {
					t.Fatal("invalid dry run")
				}
				t.Logf("LR534 estimate cap=%d compact=%v maxlive=%d selected=%d source_deleted=%d replacement=%d logical_read=%d net=%d", capKB, compact, pct, rep.PacksSelected, rep.BytesDeleted, rep.BytesWritten, rep.BytesRead, rep.BytesReclaimed)
			}
			rep, e := s.repack(rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 35})
			mustOK(t, e)
			t.Logf("LR534 applied cap=%d compact=%v selected=%d source_deleted=%d replacement=%d logical_read=%d net=%d", capKB, compact, rep.PacksSelected, rep.BytesDeleted, rep.BytesWritten, rep.BytesRead, rep.BytesReclaimed)
			mustOK(t, s.Close())
			lr534Summarize(t, dir, "repack", compact, capKB)
			s, e = OpenStore(dir)
			mustOK(t, e)
			for j, b := range bodies {
				ma1625Verify(t, s, fmt.Sprintf("source-%d", j), b)
				ma1625Verify(t, s, fmt.Sprintf("clone-%d-7", j), b)
			}
			mustOK(t, s.Close())
		}
	}
}
