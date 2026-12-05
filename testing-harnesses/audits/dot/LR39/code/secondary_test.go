package main

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

func TestLR39Fewest(t *testing.T) {
	// An isolated zero-cost switch is neutral in the primary objective. A
	// second candidate is connected by mixed incidence to the first though,
	// so a canonical cut in transformed variables may change both.
	p := lr39Problem{switchCost: []int64{-9, -1}, terms: []lr39Term{{1, false, []lr39Lit{{0, true}, {1, false}}}}}
	a, e := p.fewest(true, 1024, 2)
	if e != nil || a.delta != -10 || !a.switches[0] || a.switches[1] {
		t.Fatalf("unexpected optimum %+v %v", a, e)
	}
	q := lr39Problem{switchCost: []int64{1, 1, 1, -15}, terms: []lr39Term{{100, false, []lr39Lit{{0, true}, {1, true}, {2, true}}}}}
	if got, e := q.fewest(true, 1024, 2); !errors.Is(e, lr39Work) || got.switches != nil {
		t.Fatal("unconstrained optimum should not fit", got, e)
	}
	if q.cost([]bool{false, false, false, true})-q.cost(make([]bool, 4)) != -15 {
		t.Fatal("hard-cap counterexample not exercised")
	}
	p = lr39Problem{switchCost: []int64{math.MaxInt64 - 1, 1}}
	if a, e = p.fewest(true, 1024, 2); !errors.Is(e, lr39Range) || a.switches != nil {
		t.Fatal("scale overflow not rejected", a, e)
	}

	rng := rand.New(rand.NewSource(609432))
	ties := 0
	for range 256 {
		n := 2 + rng.Intn(9)
		p = lr39Problem{switchCost: make([]int64, n)}
		flips := make([]bool, n)
		for i := range n {
			p.switchCost[i] = int64(rng.Intn(5) - 2)
			flips[i] = rng.Intn(2) == 0
		}
		for j := range n {
			old := j%2 == 0
			z := lr39Term{bytes: int64(rng.Intn(4))}
			for i := range n {
				if rng.Intn(3) == 0 {
					z.ls = append(z.ls, lr39Lit{i, old != flips[i]})
				}
			}
			p.terms = append(p.terms, z)
		}
		a, e := p.fewest(true, 1<<16, int64(2*n))
		if e != nil {
			t.Fatal(e)
		}
		best, count := int64(math.MaxInt64), math.MaxInt
		maskxs := make([]bool, n)
		actual := 0
		for _, x := range a.switches {
			if x {
				actual++
			}
		}
		minTies := 0
		for m := 0; m < 1<<n; m++ {
			c := 0
			for i := range n {
				maskxs[i] = m&(1<<i) != 0
				if maskxs[i] {
					c++
				}
			}
			v := p.cost(maskxs)
			if v < best {
				best, count, minTies = v, c, 1
			} else if v == best {
				count = min(count, c)
				minTies++
			}
		}
		if minTies > 1 {
			ties++
		}
		if want := best - p.cost(make([]bool, n)); a.delta != want || actual != count {
			t.Fatal("lexicographic mismatch", actual, count, a.delta, want)
		}
	}
	t.Logf("LR39FEWEST trials=256 byte_minimizer_ties=%d", ties)
}
