package main

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

func ma3870Price(xs []packUsage) (src, stage, net, dead int64) {
	for _, u := range xs {
		if u.fullyDead() {
			dead += u.Size
			continue
		}
		src += u.Size
		stage += u.LiveBytes + u.overhead + int64(u.LiveRecords)*packRecordBytes + packFixedBytes
		net += u.benefit()
	}
	return
}
func ma3870Oracle(xs []packUsage, budget, cap int64) (bmax, lowStage int64) {
	if len(xs) > 16 {
		panic("unbounded selection")
	}
	for mask := 0; mask < (1 << len(xs)); mask++ {
		var a, b, c int64
		for i, u := range xs {
			if mask>>i&1 == 0 || u.fullyDead() {
				continue
			}
			a += u.Size
			b += u.LiveBytes + u.overhead + int64(u.LiveRecords)*packRecordBytes + packFixedBytes
			c += u.benefit()
		}
		if a <= budget && b <= cap && (c > bmax || c == bmax && b < lowStage) {
			bmax, lowStage = c, b
		}
	}
	return
}
func TestMA3870ActualVictimGeometry(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	for fixture := range 2 {
		t.Run(fmt.Sprintf("fixture-%d", fixture), func(t *testing.T) {
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			roster := []int{3, 12, 5, 8, 9, 4, 10, 6, 7}
			want := map[string][]byte{}
			var retiring []string
			for i, n := range roster {
				kills := (i*3+fixture*2)%(n-1) + 1
				if i == 0 {
					kills = n
				}
				for j := range n {
					key := fmt.Sprintf("f%d-%02d-%02d", fixture, i, j)
					body := b4Body(i*25+j+fixture*256, 8<<10)
					_, e := s.PutObject("b", key, body, "application/octet-stream", nil)
					mustOK(t, e)
					if j < kills {
						retiring = append(retiring, key)
					} else {
						want[key] = body
					}
				}
				r, e := s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !r.OK() {
					t.Fatal("pack fixture live-set incomplete")
				}
				_, e = s.compactLive(r.liveSet(), compactOptions{TargetBytes: 1 << 20, MinBytes: 1})
				mustOK(t, e)
			}
			for _, key := range retiring {
				mustOK(t, s.DeleteObject("b", key))
			}
			b4Prune(t, s)
			live, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			if !live.OK() {
				t.Fatal("pruned live-set incomplete")
			}
			us := packUsagesForState(s.packSnap(), live.liveSet())
			var cand []packUsage
			for _, u := range us {
				if u.partiallyDead() || u.fullyDead() {
					cand = append(cand, u)
				}
			}
			if len(cand) < 6 || len(cand) > 16 {
				t.Fatalf("want 6..16 actual candidates got %d", len(cand))
			}
			var arb MaintReport
			zero := selectMaintRewriteBytes(slices.Clone(cand), 1, &arb)
			_, _, _, dead := ma3870Price(zero)
			if dead == 0 || dead != arb.DeadSourceBytes || arb.RewriteSourceBytes != 0 {
				t.Fatal("fully dead was not zero-work")
			}
			for budget := int64(24 << 10); budget <= 192<<10; budget += 8 << 10 {
				var report MaintReport
				stock := selectMaintRewriteBytes(slices.Clone(cand), budget, &report)
				src, stage, benefit, free := ma3870Price(stock)
				if src > budget || free != dead || report.RewriteSourceBytes != src {
					t.Fatal("budget/retirement changed")
				}
				o, _ := ma3870Oracle(cand, budget, 1<<50)
				if o < benefit {
					t.Fatal("oracle failed to dominate a feasible stock selection")
				}
				// Additional equal-stage policy compares against the same actual
				// stage cost as greedy, not an unobserved filesystem threshold.
				bounded, bs := ma3870Oracle(cand, budget, stage)
				if bounded < benefit || bs > stage || bounded > o {
					t.Fatal("same-stage dominance inconsistent")
				}
				t.Logf("MA3870 price f=%d budget=%d candidates=%d source=%d stage=%d stock=%d exact=%d stageexact=%d stageused=%d", fixture, budget, len(cand), src, stage, benefit, o, bounded, bs)
			}
			opt := b4Opts()
			opt.RecompressRaw = false
			opt.MaxRewriteBytes = 96 << 10
			rep, e := s.maintainOnline(context.Background(), opt)
			mustOK(t, e)
			if !rep.LiveSetOK || rep.RewriteSourceBytes > opt.MaxRewriteBytes || rep.DeadSourceBytes == 0 {
				t.Fatalf("stock apply did not exercise bounded victim selection: %+v", rep)
			}
			b4Check(t, s, want)
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
			t.Logf("MA3870 exact: fixture %d native shadow geometry and reopened survivors", fixture)
		})
	}
}
