package main

import (
	"bytes"
	"fmt"
	"testing"
)

func lr533Summarize(t *testing.T, dir, label string, compact bool, capKB int) {
	p := lr532Disk(t, dir)
	var total int64
	for _, v := range p {
		total += v.blocks
	}
	t.Logf("LR533 physical cap=%d compact=%v stage=%s manifests=%d manifest_blocks=%d segments=%d packs=%d journal=%d total_blocks=%d", capKB, compact, label, p["manifests"].files, p["manifests"].blocks, p["segments"].blocks, p["packs"].blocks, p["journal"].blocks, total)
}
func TestLR533Retention(t *testing.T) {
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
			lr533Summarize(t, dir, "live", compact, capKB)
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
			lr533Summarize(t, dir, "gc", compact, capKB)
			s, e = OpenStore(dir)
			mustOK(t, e)
			s.sealSegments()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatalf("invalid live set: %v", rr.Issues)
			}
			rep, e := s.repack(rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100})
			mustOK(t, e)
			t.Logf("LR533 repack cap=%d compact=%v live_ok=%v", capKB, compact, rep.LiveSetOK)
			mustOK(t, s.Close())
			lr533Summarize(t, dir, "repack", compact, capKB)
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
