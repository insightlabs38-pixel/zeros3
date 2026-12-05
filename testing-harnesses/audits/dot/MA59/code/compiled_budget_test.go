package main

import (
	"fmt"
	"testing"
)

func TestMA59CompiledBudgetProbe(t *testing.T) {
	l := newAuthLab(t)
	for i := 0; i < 5; i++ {
		raw := genRandomBytes(5903, 240<<10)
		data := df3Gzip(t, raw, fmt.Sprintf("compressed-%d", i))
		l.put(fmt.Sprintf("history/%d", i), data)
	}
	for _, compile := range []bool{false, true} {
		for _, budget := range []int64{0, 1} {
			var yields int
			p := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, Order: "oldest"}, Profile: "archive", CompiledTransforms: compile, WorkBudget: budget}
			p.yield = func() { yields++ }
			g, e := l.s.rgBuild(t.Context(), df24NoCache(p.norm()))
			mustOK(t, e)
			mustOK(t, g.generate(t.Context()))
			hits := 0
			for _, nd := range g.nodes {
				for _, o := range nd.opts {
					if o.compiled != nil {
						hits++
					}
				}
			}
			if compile && hits == 0 || !compile && hits != 0 {
				t.Fatalf("fixture lacks separation: %v options=%d", compile, hits)
			}
			t.Logf("MA59COMPILED compiled=%t budget=%d work=%d deferred=%d yield_calls=%d encode_trials=%d compiled_options=%d", compile, budget, g.work, g.deferred, yields, g.encs, hits)
			g.close()
		}
	}
}
