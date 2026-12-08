package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMA626IndexedResolverMatchesOriginal(t *testing.T) {
	p := ma620Policy("dense")
	p.rules = append(p.rules, tierPolicyRule{Scope: "current", Tier: "cold"}, tierPolicyRule{Scope: "current", Bucket: "x", Tier: "warm"},
		tierPolicyRule{Scope: "current", Bucket: "x", Prefix: "物/", Tier: "hot"}, tierPolicyRule{Scope: "current", Bucket: "x", Prefix: "物/🦀", Tier: "cold"},
		tierPolicyRule{Scope: "current", Bucket: "x", Prefix: strings.Repeat("a", 1024), Tier: "cold"})
	current := p.resolver()
	ordinary := ma620Policy("ordinary").resolver()
	if current.index620 == nil || current.index620[scopeCurrent] == nil || current.index620[scopeSnapshot] != nil || ordinary.index620 != nil {
		t.Fatal("indexed and exact original small routes not both exercised")
	}
	var exact tierResolver
	for _, r := range p.rules {
		sc, e := parseScope(r.Scope)
		mustOK(t, e)
		tr, e := parseTier(r.Tier)
		mustOK(t, e)
		rank := [2]int{0, 0}
		if r.Bucket != "" {
			rank = [2]int{1, 0}
			if r.Prefix != "" {
				rank[1] = len(r.Prefix) + 1
			}
		}
		exact.rules[sc] = append(exact.rules[sc], resolvedRule{r.Bucket, r.Prefix, rank, tr})
	}
	for sc := range numScopes {
		for _, bucket := range []string{"b", "x", "xy", "a", "missing", ""} {
			for _, key := range []string{"", "物/🦀xy", "物/蛇", "物", "/", "cold/k-01234", "cold/k-00000/x", "cold/k-04567", strings.Repeat("a", 1024) + "z", strings.Repeat("a", 1023)} {
				if a, b := current.resolve(sc, bucket, key), exact.resolve(sc, bucket, key); a != b {
					t.Fatalf("different scope=%v key=%s", sc, key)
				}
			}
		}
	}
	for i := range 4096 {
		k := fmt.Sprintf("cold/k-%05d", i)
		if current.resolve(scopeCurrent, "b", k) != exact.resolve(scopeCurrent, "b", k) {
			t.Fatalf("wrong key %s", k)
		}
	}
}
