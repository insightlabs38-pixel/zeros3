package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// Candidate preserves exact LRU order; it only changes the direction in which
// a known-resident key is found, and avoids rewriting a hit at the tail.
func ma1492Touch(order []remoteReadIndexKey, k remoteReadIndexKey, arm int) []remoteReadIndexKey {
	if arm == 0 {
		if i := slices.Index(order, k); i >= 0 {
			return append(slices.Delete(order, i, i+1), k)
		}
	} else if arm == 1 {
		if n := len(order); n > 0 && order[n-1] == k {
			return order
		}
		if i := slices.Index(order, k); i >= 0 {
			return append(slices.Delete(order, i, i+1), k)
		}
	} else {
		for i := len(order) - 1; i >= 0; i-- {
			if order[i] != k {
				continue
			}
			if i+1 < len(order) {
				copy(order[i:], order[i+1:])
				order[len(order)-1] = k
			}
			return order
		}
	}
	return order
}
func ma1492Keys(n int) []remoteReadIndexKey {
	src := make([]remoteReadIndexKey, n)
	for i := range src {
		src[i] = remoteReadIndexKey{fmt.Sprintf("volume-%03d/pack-%08d.pack", i%11, i), fmt.Sprintf("%064x", i+3492)}
	}
	return src
}
func ma1492Tape(shape string, src []remoteReadIndexKey, seed uint64, n int) []remoteReadIndexKey {
	rng := rand.New(rand.NewPCG(seed, 1492))
	out := make([]remoteReadIndexKey, n)
	for i := range out {
		var ix int
		switch shape {
		case "repeat":
			ix = (i / 12 * 37) % len(src)
		case "rotate":
			ix = i % (len(src))
		case "mixed":
			if i%7 == 3 {
				ix = rng.IntN(len(src))
			} else {
				ix = rng.IntN(min(16, len(src)))
			}
		case "uniform":
			ix = rng.IntN(len(src))
		default:
			panic("shape")
		}
		out[i] = src[ix]
	}
	return out
}
func TestMA1492ExactOrder(t *testing.T) {
	for _, n := range []int{32, 256, 4096} {
		all := ma1492Keys(n + 32)
		for _, shape := range []string{"repeat", "rotate", "mixed", "uniform"} {
			base, gated, rev := slices.Clone(all[:n]), slices.Clone(all[:n]), slices.Clone(all[:n])
			tape := ma1492Tape(shape, all, 13, 8192)
			for i, k := range tape {
				if !slices.Contains(base, k) {
					base, gated, rev = append(base[1:], k), append(gated[1:], k), append(rev[1:], k)
				} else {
					base, gated, rev = ma1492Touch(base, k, 0), ma1492Touch(gated, k, 1), ma1492Touch(rev, k, 2)
				}
				if !slices.Equal(base, gated) || !slices.Equal(base, rev) {
					t.Fatalf("LRU order mismatch shape=%s n=%d index=%d", shape, n, i)
				}
			}
			t.Logf("MA1492 exact shape=%s entries=%d count=%d", shape, n, len(tape))
		}
	}
}
func BenchmarkMA1492OrderMutation(b *testing.B) {
	for _, n := range []int{32, 256, 4096} {
		src := ma1492Keys(n)
		for _, shape := range []string{"repeat", "rotate", "mixed", "uniform"} {
			tape := ma1492Tape(shape, src, 31, 8192)
			for arm := range 3 {
				b.Run(fmt.Sprintf("n%d/%s/arm%d", n, shape, arm), func(b *testing.B) {
					order := slices.Clone(src)
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						order = ma1492Touch(order, tape[i&8191], arm)
						i++
					}
					if len(order) != n {
						b.Fatal("wrong resident length")
					}
				})
			}
		}
	}
}
