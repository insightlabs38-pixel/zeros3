package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestMA407RankInGraph(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprint(mixed), func(t *testing.T) {
			l := df24Lab(t)
			prefix := b5Text(40777, 32<<10)
			for i := range 28 {
				payload := b7Rand(uint64(4070+i), 32<<10)
				if mixed && i%3 != 0 {
					payload = slices.Concat(prefix, payload)
				}
				for r := range 3 {
					l.put(fmt.Sprintf("ma407-%04d", i), payload)
					payload = b5Mutate(payload, uint64(407000+i*4+r), 14)
				}
			}
			l.reclaim()
			pol := df24NoCache(OptimizePolicy{})
			var sum [32]byte
			var enc, verified int
			for j, newer := range []bool{false, true, true, false, false, true} {
				if newer {
					ma407RankFn = (*rsIndex).ma407Rank
				} else {
					ma407RankFn = (*rsIndex).ma404Reference
				}
				start := time.Now()
				g := df24Graph(t, l.s, pol)
				elapsed := time.Since(start)
				if j == 0 {
					sum, enc, verified = df24Sig(g), g.encs, g.disc.Verified
				} else if sum != df24Sig(g) || enc != g.encs || verified != g.disc.Verified {
					t.Fatal("graph or encoder invocation changed")
				}
				t.Logf("MA407 mixed %t bounded %t phase %d nodes %d postings %d graph_us %d rank_us %.0f encode_calls %d",
					mixed, newer, j, len(g.nodes), len(g.rs.hs), elapsed.Microseconds(), g.disc.RankSeconds*1e6, g.encs)
				g.close()
			}
		})
	}
}
