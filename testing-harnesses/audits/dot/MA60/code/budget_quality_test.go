package main

import (
	"os"
	"testing"
)

func TestMA60BudgetQuality(t *testing.T) {
	strict := os.Getenv("MA60_REQUIRE_STRICT") == "1"
	for _, cap := range []int64{1, 8, 16, 64, 192, 2048, 32768, 131072} {
		for _, grp := range []int{1, 32} {
			g := ma60BudgetGraph(grp, 64, grp > 1)
			if grp == 1 {
				g.ext, g.cphys = make([]int32, 65), make([]int64, 65)
				for i, op := range g.nodes[0].opts {
					g.cphys[i] = int64(120000 - 1321*i)
					op.comps = []int32{int32(i)}
				}
				g.partition()
			}
			e := newRGEval(g, g.currentSel())
			a := e.objective()
			e.single = grp == 1
			if grp == 1 {
				e.localSearch(g.parts[0], cap)
			} else {
				e.jointMoves(g.parts[0], cap)
			}
			b := e.objective()
			if !e.feasibleAll(g.parts[0]) || a < b || strict && e.evals > cap {
				t.Fatalf("budget outcome invalid: cap=%d n=%d steps=%d before=%f after=%f", cap, grp, e.evals, a, b)
			}
			n := 0
			for _, v := range e.sel {
				if v != 0 {
					n++
				}
			}
			t.Logf("MA60QUALITY cap=%d groupsize=%d transitions=%d changed=%d before=%.0f after=%.0f", cap, grp, e.evals, n, a, b)
		}
	}
}
