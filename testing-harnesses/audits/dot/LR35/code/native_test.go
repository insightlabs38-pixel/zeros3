package main

import (
	"fmt"
	"testing"
)

func BenchmarkLR35ColdBest(b *testing.B) {
	for _, shape := range []string{"synthetic", "authentic"} {
		b.Run(shape, func(b *testing.B) {
			m, o, v, sk, srcs, ids := ma49BestFixture(b, shape, 1)
			b.ReportAllocs()
			for b.Loop() {
				m.idx = &authIdxCache{budget: authIdxCacheBytes, m: make(map[[32]byte]*authIdxEnt)}
				c := m.bestDelta(o, v, sk, srcs, ids)
				if c == nil || len(c.rec.Bases) != 2 {
					b.Fatalf("cold native two-base trial not reached %+v", c)
				}
			}
		})
	}
}
func TestLR35SelectedBaseline(t *testing.T) {
	m, o, v, sk, srcs, ids := ma49BestFixture(t, "authentic", 1)
	c := m.bestDelta(o, v, sk, srcs, ids)
	if c == nil || len(c.rec.Bases) != 2 {
		t.Fatalf("no native exact candidate %+v", c)
	}
	t.Logf("LR35NATIVE tiers=%d price=%d bases=%s", len(c.rec.Bases), c.added, fmt.Sprint(c.plan.Bases))
}
