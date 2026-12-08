package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The old small rules shape, solely for attribution. Not used as the stock
// binary in the paired end-to-end test.
type ma626OriginalSmall [numScopes][]resolvedRule

func (rs ma626OriginalSmall) resolve(scope rootScope, bucket, key string) tier {
	best, bestRank := builtinScopeTiers[scope], [2]int{-1, -1}
	for _, r := range rs[scope] {
		if (r.bucket == "" || r.bucket == bucket && strings.HasPrefix(key, r.prefix)) && (r.rank[0] > bestRank[0] || r.rank[0] == bestRank[0] && r.rank[1] > bestRank[1]) {
			best, bestRank = r.t, r.rank
		}
	}
	return best
}
func TestMA626TinyAttribution(t *testing.T) {
	p := ma620Policy("ordinary").resolver()
	if p.index620 != nil {
		t.Fatal("tiny scope allocated an unnecessary index")
	}
	a, b := ma626OriginalSmall(p.rules).resolve, p.resolve
	const n = 8192
	var keys [n]string
	var count int
	for i := range keys {
		keys[i] = fmt.Sprintf("%s/k-%05d", []string{"cold", "warm", "hot"}[i%3], i)
		if got, want := b(scopeCurrent, "b", keys[i]), a(scopeCurrent, "b", keys[i]); got != want {
			t.Fatal("tiny differential mismatch")
		} else {
			count += int(want)
		}
	}
	order := []struct {
		m string
		f func(rootScope, string, string) tier
	}{{"orig", a}, {"compact", b}, {"orig", a}, {"compact", b}}
	if os.Getenv("MA620_REVERSE") == "1" {
		order[0], order[1], order[2], order[3] = order[1], order[0], order[3], order[2]
	}
	for _, x := range order {
		start := ma483CPU(t)
		sum := 0
		const reps = 256
		for range reps {
			for _, k := range keys {
				sum += int(x.f(scopeCurrent, "b", k))
			}
		}
		cost := ma483CPU(t) - start
		if sum != count*reps {
			t.Fatal("tiny measured target drift")
		}
		t.Logf("MA626 tiny arm=%s roots=%d reps=%d cpuNS=%d", x.m, n, reps, cost)
	}
}
