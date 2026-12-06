package main

import (
	"math/rand"
	"sort"
	"testing"
)

func TestMA104CoarseBucketExact(t *testing.T) {
	count := 0
	for _, n := range []int{0, 1, 511, 512, 513, 4096, 65536} {
		for _, step := range []int64{0, 1, 17, 128, 4096} {
			s := make([]int64, n)
			for i := range s {
				s[i] = 19 + int64(i)*step + int64(i/7)
			}
			b := repDXmakeOffBuckets(s)
			rng := rand.New(rand.NewSource(int64(n) + step))
			for i := 0; i < 1024; i++ {
				p := int64(rng.Int63n(1+int64(n)*max(step, 1))) + 19
				if i%4 == 0 && n > 0 {
					p = s[i%n]
				}
				a := 0
				z := s
				if b != nil && p >= b.lo && p <= b.hi {
					k := int((p - b.lo) >> b.shift)
					a = int(b.start[k])
					z = s[a:int(b.start[k+1])]
				}
				expect := sort.Search(len(s), func(k int) bool { return s[k] >= p })
				hit := sort.Search(len(z), func(k int) bool { return z[k] >= p })
				ok := hit < len(z) && z[hit] == p
				eok := expect < len(s) && s[expect] == p
				if ok != eok || (ok && a+hit != expect) {
					t.Fatal(n, step, p, expect, hit, a)
				}
				count++
			}
		}
	}
	t.Logf("exact coarse offset comparisons: %d", count)
}
