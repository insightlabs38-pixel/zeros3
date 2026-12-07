package main

import (
	"slices"
	"testing"
)

func ma401Schedule(dep []int, compact bool) ([]int, int64, int) {
	done := make([]bool, len(dep))
	order := make([]int, 0, len(dep))
	rem := make([]int, len(dep))
	for i := range rem {
		rem[i] = i
	}
	var visits int64
	rounds := 0
	for len(order) < len(dep) {
		rounds++
		before := len(order)
		n := rem[:0]
		for _, i := range rem {
			visits++
			if done[i] {
				continue
			}
			if dep[i] >= 0 && !done[dep[i]] {
				if compact {
					n = append(n, i)
				}
				continue
			}
			order = append(order, i)
			done[i] = true
		}
		if len(order) == before {
			panic("not a valid acyclic fixture")
		}
		if compact {
			rem = n
		}
	}
	return order, visits, rounds
}
func TestMA401UnfinishedOrder(t *testing.T) {
	for _, n := range []int{4096, 32768} {
		for _, chain := range []int{1, 32, 256} {
			dep := make([]int, n)
			for i := range dep {
				dep[i] = -1
			}
			for i := n - chain; i < n-1; i++ {
				dep[i] = i + 1
			}
			a, x, r1 := ma401Schedule(dep, false)
			b, y, r2 := ma401Schedule(dep, true)
			if !slices.Equal(a, b) || r1 != r2 {
				t.Fatal("deterministic scheduling order changed", n, chain)
			}
			t.Logf("MA401 nodes %d tail_chain %d rounds %d original_visits %d compaction_visits %d", n, chain, r1, x, y)
		}
	}
}
