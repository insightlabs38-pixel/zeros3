package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMA630StemResolverExact(t *testing.T) {
	p := ma630Policy("near-miss")
	for i := range 96 {
		p.rules = append(p.rules, tierPolicyRule{Scope: "current", Bucket: "unicode", Prefix: "工/è" + strings.Repeat("a", i) + fmt.Sprintf("%02x", i), Tier: [...]string{"cold", "warm", "hot"}[i%3]})
	}
	for i := range 64 {
		p.rules = append(p.rules, tierPolicyRule{Scope: "current", Bucket: "scattered", Prefix: fmt.Sprintf("%c/%03d/", 'A'+rune(i%26), i) + strings.Repeat("z", i), Tier: "cold"})
	}
	var original ma626OriginalSmall
	for _, r := range p.rules {
		mustOK(t, r.validate())
		sc, e := parseScope(r.Scope)
		mustOK(t, e)
		tr, e := parseTier(r.Tier)
		mustOK(t, e)
		rank := [2]int{}
		if r.Bucket != "" {
			rank = [2]int{1, 0}
			if r.Prefix != "" {
				rank[1] = len(r.Prefix) + 1
			}
		}
		original[sc] = append(original[sc], resolvedRule{r.Bucket, r.Prefix, rank, tr})
	}
	x := p.resolver()
	for _, bucket := range []string{"b", "unicode", "scattered", "unknown", ""} {
		for _, query := range []string{"", "工/è", "工/èaaa06猫", "工/", "工程", "schema", "schema/schema", "schema/schema/a!suffix", "schema/schema/", "A/000/foo", "#", "🔥/a"} {
			for sc := range numScopes {
				if a, b := x.resolve(sc, bucket, query), original.resolve(sc, bucket, query); a != b {
					t.Fatalf("precedence drift %s %q %s: %s vs %s", bucket, query, sc, a, b)
				}
			}
		}
	}
	for i := range 8192 {
		for _, shape := range []string{"wrong-stem", "near-miss", "mixed-long"} {
			q := ma630Key(shape, i)
			if a, b := x.resolve(scopeCurrent, "b", q), original.resolve(scopeCurrent, "b", q); a != b {
				t.Fatalf("long precedence drift shape=%s i=%d", shape, i)
			}
		}
	}
}
