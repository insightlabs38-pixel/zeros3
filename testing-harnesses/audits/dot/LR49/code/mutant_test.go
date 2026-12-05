package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func TestLR49SeedWindowMutation(t *testing.T) {
	n, witness := 0, 0
	for _, root := range []string{"LR49_FIT", "LR49_HELD"} {
		for _, x := range lr49Fixtures(t, root) {
			p, _, seq := lr49Read(t, x)
			for _, a := range []int{1, 2, 8, 32, 96, 128, 4096} {
				u := len(p) < 65547
				base := lr49Prefix(lr49_stock, p, seq, a, u, u)
				mutant := lr49Prefix(lr49_unsafeNarrow, p, seq, a, u, u)
				n++
				if mutant != base {
					witness++
					if witness <= 6 {
						fmt.Printf("narrow counterexample %s accel=%d base=%d mutant=%d\n", x.wire, a, base, mutant)
					}
				}
			}
		}
	}
	// With acceleration eight, the scan visits 18, 26, 34, and 42.
	// The copied region starts at 41, one byte before the later visited seed.
	crafted := make([]byte, 128)
	for i := range crafted {
		crafted[i] = byte(i)
	}
	copy(crafted[41:57], crafted[17:33])
	target, stopped := lr49_stock(crafted, 8, true, true, nil)
	if stopped || len(target) < 2 || target[0].Lit != 41 {
		t.Fatalf("expected a one-byte backward catchup: %v", target)
	}
	b := lr49Prefix(lr49_stock, crafted, target, 8, true, true)
	m := lr49Prefix(lr49_unsafeNarrow, crafted, target, 8, true, true)
	c := lr49Prefix(lr49_combined, crafted, target, 8, true, true)
	fmt.Printf("constructed catchup actual start=41 seed=42 first=%+v prefixes stock=%d narrow=%d selected=%d\n", target[0], b, m, c)
	if b != c || m == b {
		t.Fatal("start-only gate was not distinguished")
	}
	witness++
	n++

	original := witness
	rng := rand.New(rand.NewSource(21889))
	for k := 0; k < 160 && witness == original; k++ {
		p := make([]byte, 24576)
		_, _ = rng.Read(p)
		from := 50 + rng.Intn(8000)
		to := 9000 + rng.Intn(12000)
		ncopy := 128 + rng.Intn(1024)
		copy(p[to:to+ncopy], p[from:from+ncopy])
		for _, a := range []int{2, 3, 4, 5, 8, 12, 16, 48, 64} {
			expected, stop := lr49_stock(p, a, true, true, nil)
			if stop {
				t.Fatal("no-target predictor stopped")
			}
			if len(expected) <= 1 {
				continue
			}
			n++
			base := lr49Prefix(lr49_stock, p, expected, a, true, true)
			mutant := lr49Prefix(lr49_unsafeNarrow, p, expected, a, true, true)
			got := lr49Prefix(lr49_combined, p, expected, a, true, true)
			if got != base || base != len(expected) {
				t.Fatal("true bound didn't accept the controlled seed")
			}
			if mutant != base {
				witness++
				fmt.Printf("derived catchup counterexample seed=21889 iteration=%d from=%d to=%d size=%d accel=%d first=%+v base=%d mutant=%d\n", k, from, to, ncopy, a, expected[0], base, mutant)
				break
			}
		}
	}

	if witness == 0 {
		t.Fatal("unsafe start-only mutant not detected")
	}
	fmt.Printf("unsafe-start mutant disagreements=%d of %d\n", witness, n)
}
func TestLR49ImmutableTail(t *testing.T) {
	x := lr49Fixture{"LR49_FIT", "typescript65535.plain", "typescript65535.l1.lzb"}
	p, _, seq := lr49Read(t, x)
	snapshot := slices.Clone(seq)
	for _, n := range []int{0, 1, len(seq) / 2, len(seq) - 1, len(seq)} {
		q := seq[:n] // capacity deliberately includes the protected suffix
		for _, a := range []int{1, 2, 16, 128} {
			want := lr49Prefix(lr49_stock, p, q, a, true, true)
			for _, f := range lr49Tests {
				if got := lr49Prefix(f.fn, p, q, a, true, true); got != want {
					t.Fatalf("prefix %d %d %s=%d want %d", n, a, f.name, got, want)
				}
			}
		}
		if !slices.Equal(seq, snapshot) {
			t.Fatal("input or target suffix was changed")
		}
	}
}
