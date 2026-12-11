package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

// LR535 compares planners, not the storage format or automatic policy. All
// candidates and costs come from real sealed packs with exact reachability.
func TestLR535RepackBudgetOracle(t *testing.T) {
	initial := segInlineManifestMax
	t.Cleanup(func() { segInlineManifestMax = initial })
	segInlineManifestMax = 128 << 10
	df56Writer(t, true)
	for lane := range 2 {
		t.Run(fmt.Sprint(lane), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			defer s.Close()
			s.writeCompactManifests, s.writeBinaryManifests = true, true
			var sample []byte
			for g, n := range []int{312, 550, 925, 1048, 1320, 1580, 1800, 2010} {
				chunk := ma1624SmallCut(t, 652941+lane*61993+g*2531)
				body := bytes.Repeat(chunk, n)
				prefix := fmt.Sprintf("cohort-%02d", g)
				_, e = s.PutObject("b", prefix+"-source", body, "application/octet-stream", nil)
				mustOK(t, e)
				copies := []int{5, 9, 6, 11, 8, 11, 6, 10}[g]
				if lane != 0 {
					copies = 6 + (g*7)%7 + g%3
				}
				for i := range copies {
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: prefix + "-source", DstBucket: "b", DstKey: fmt.Sprintf("%s-clone-%02d", prefix, i)})
					mustOK(t, e)
				}
				s.sealSegments()
				keep := 1
				if lane != 0 && g%3 == 0 {
					keep = 2
				}
				for i := range copies - keep {
					mustOK(t, s.DeleteObject("b", fmt.Sprintf("%s-clone-%02d", prefix, i)))
				}
				if g == 0 {
					sample = body
				}
			}
			z := 0
			p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &z})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&p))
			s.sealSegments()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatal("non-exact live set")
			}
			var u []packUsage
			var cap int64
			for _, x := range s.packUsagesLive(rr.liveSet()) {
				if x.partiallyDead() && x.Utilization < .5 {
					u = append(u, x)
					cap += x.Size
					t.Logf("LR535 pack lane=%d size=%d net=%d live=%d", lane, x.Size, x.benefit(), x.livePhysical())
				}
			}
			if len(u) < 5 || len(u) > 16 {
				t.Fatalf("unexpected oracle dimension %d", len(u))
			}
			for _, pct := range []int64{17, 24, 33, 42, 51, 60, 72} {
				budget := cap * pct / 100
				rep := MaintReport{}
				selected := selectMaintRewriteBytes(slices.Clone(u), budget, &rep)
				var greedy, best, oracle, gcost int64
				for _, x := range selected {
					greedy += x.benefit()
					gcost += x.Size
				}
				for _, x := range u {
					if x.Size <= budget {
						best = max(best, x.benefit())
					}
				}
				for mask := 1; mask < 1<<len(u); mask++ {
					var cost, gain int64
					for i, x := range u {
						if mask&(1<<i) != 0 {
							cost += x.Size
							gain += x.benefit()
						}
					}
					if cost <= budget {
						oracle = max(oracle, gain)
					}
				}
				if gcost > budget || max(greedy, best) > oracle {
					t.Fatal("invalid plan accounting")
				}
				t.Logf("LR535 row lane=%d budget_pct=%d budget=%d density=%d single=%d bounded=%d oracle=%d", lane, pct, budget, greedy, best, max(greedy, best), oracle)
			}
			ma1625Verify(t, s, "cohort-00-source", sample)
		})
	}
}
