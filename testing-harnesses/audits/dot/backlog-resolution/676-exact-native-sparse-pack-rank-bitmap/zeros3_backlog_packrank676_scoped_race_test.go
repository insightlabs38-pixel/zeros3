package main

import (
	"os"
	"testing"
)

func TestBacklogPackRankScopedNativeRace676(t *testing.T) {
	path := os.Getenv("ZEROS3_BACKLOG_676_SHARED")
	if path == "" {
		t.Fatal("explicit persisted scratch")
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	s, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var g *rgGraph
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "lib/ts", Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: false, MaxDepth: 1, MaxBases: 1, Candidates: 1}, Algorithm: "local", Profile: "archive", FastReencode: true, Locality: []int{0}, JointPlacement: true, analyze: true, observeDiscovery: func(x *rgGraph, v int32, found rgCandSet) { g = x }}
	report, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || report.Failed != 0 {
		t.Fatal("native focused scope", e)
	}
	if g == nil || report.Options == 0 {
		t.Fatal("native scoped graph not observed")
	}
	// Replay exact native selection state and feasible trial reversions against
	// the copied unchanged stock arithmetic; no complete-store race rerun.
	eval := newRGEval(g, g.currentSel())
	compare := func() {
		eval.layoutValid = false
		a, b := eval.projectedPackBytesStock676()
		eval.layoutValid = false
		c, d := eval.projectedPackBytes()
		if a != c || b != d {
			t.Fatal("actual native scoped projection", a, b, c, d)
		}
	}
	compare()
	moves := 0
	for v, nd := range g.nodes {
		old := eval.sel[v]
		for o := range nd.opts {
			if int32(o) == old {
				continue
			}
			eval.set(int32(v), int32(o))
			compare()
			eval.set(int32(v), old)
			compare()
			moves++
			if moves >= 40 {
				break
			}
		}
		if moves >= 40 {
			break
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("actual source proof", e, v.Issues)
	}
	t.Logf("focused_native_race nodes=%d components=%d rank_len=%d bitmap=%t actual_trial_reversions=%d options=%d", report.Nodes, report.Components, len(g.layoutRank), len(eval.layoutBits) > 0, moves, report.Options)
}
