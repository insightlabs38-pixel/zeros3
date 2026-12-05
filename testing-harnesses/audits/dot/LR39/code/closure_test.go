package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"
)

func lr39Truth(p lr39Problem) (cost int64, ties int) {
	x := make([]bool, len(p.switchCost))
	cost = math.MaxInt64
	for mask := 0; mask < 1<<len(x); mask++ {
		for i := range x {
			x[i] = mask&(1<<i) != 0
		}
		c := p.cost(x)
		if c < cost {
			cost, ties = c, 1
		} else if c == cost {
			ties++
		}
	}
	return
}
func TestLR39Exact(t *testing.T) {
	rng := rand.New(rand.NewSource(20261205))
	qualified, strict, signedOnly, conflicts, ties := 0, 0, 0, 0, 0
	for lane := range 3 {
		for trial := range 300 {
			n := 1 + rng.Intn(12)
			p := lr39Problem{switchCost: make([]int64, n)}
			flip := make([]bool, n)
			for i := range n {
				p.switchCost[i] = int64(rng.Intn(65) - 32)
				flip[i] = lane > 0 && rng.Intn(2) == 0
			}
			for j := 0; j < 3*n; j++ {
				q := lr39Term{bytes: int64(rng.Intn(32)), fixed: rng.Intn(15) == 0}
				old := rng.Intn(2) == 0
				for i := range n {
					if rng.Intn(4) != 0 {
						continue
					}
					role := old != flip[i]
					if lane == 2 {
						role = rng.Intn(2) == 0
					}
					q.ls = append(q.ls, lr39Lit{i, role})
				}
				p.terms = append(p.terms, q)
			}
			a, e := p.solve(true, 1<<23)
			plain, pe := p.solve(false, 1<<23)
			if errors.Is(e, lr39Parity) && lane == 2 {
				conflicts++
				continue
			}
			if e != nil {
				t.Fatalf("lane=%d trial=%d err=%v", lane, trial, e)
			}
			qualified++
			best, nt := lr39Truth(p)
			if nt > 1 {
				ties++
			}
			if got := p.cost(a.switches); got != best || got-p.cost(make([]bool, n)) != a.delta {
				t.Fatalf("lane=%d trial=%d got=%d want=%d delta=%d", lane, trial, got, best, a.delta)
			}
			if pe == nil {
				strict++
				if plain.delta != a.delta {
					t.Fatal("plain inconsistency")
				}
			} else if errors.Is(pe, lr39Parity) {
				signedOnly++
			} else {
				t.Fatal(pe)
			}
			if a.scans > 0 {
				x, err := p.solve(true, a.scans-1)
				if !errors.Is(err, lr39Work) || x.switches != nil || x.scans != a.scans-1 {
					t.Fatalf("bad cap %+v err=%v optimal scans %d", x, err, a.scans)
				}
				y, err := p.solve(true, a.scans)
				if err != nil || !slices.Equal(y.switches, a.switches) {
					t.Fatal("unstable solution", err)
				}
			}
		}
	}
	if conflicts == 0 || signedOnly == 0 || strict == 0 || ties == 0 {
		t.Fatal("missing required coverage")
	}
	t.Logf("LR39EXACT qualified=%d plain=%d signedOnly=%d inconsistent=%d optimal_ties=%d", qualified, strict, signedOnly, conflicts, ties)
}
func TestLR39Guards(t *testing.T) {
	for _, p := range []lr39Problem{
		{switchCost: []int64{math.MinInt64}},
		{switchCost: []int64{math.MaxInt64}},
		{switchCost: []int64{1 << 62, 1 << 62}},
		{switchCost: []int64{10}, terms: []lr39Term{{-1, false, nil}}},
		{switchCost: []int64{10}, terms: []lr39Term{{10, false, []lr39Lit{{0, true}, {0, false}}}}},
		{switchCost: []int64{10}, terms: []lr39Term{{10, false, []lr39Lit{{1, true}}}}},
	} {
		a, e := p.solve(true, 4096)
		if !errors.Is(e, lr39Range) || a.switches != nil {
			t.Fatalf("unsafe input: %+v %v", a, e)
		}
	}
	p := lr39Problem{switchCost: []int64{math.MaxInt64 - 1, -0}}
	if a, e := p.solve(true, 16); e != nil || a.delta != 0 {
		t.Fatal(a, e)
	}
	// Contradictory incidence, despite the complementary terms summing to
	// a constant for the pair off-diagonal and tying at the minimum.
	p = lr39Problem{switchCost: []int64{0, 0}, terms: []lr39Term{
		{1, false, []lr39Lit{{0, false}, {1, false}}},
		{1, false, []lr39Lit{{0, false}, {1, true}}},
	}}
	if a, e := p.solve(true, 256); !errors.Is(e, lr39Parity) || a.switches != nil {
		t.Fatal(a, e)
	}
	// Both variables off minimizes on the exact tied model; no forced positive move.
	p = lr39Problem{switchCost: []int64{4, 4}, terms: []lr39Term{{8, false, []lr39Lit{{0, true}, {1, true}}}}}
	if a, e := p.solve(true, 256); e != nil || a.delta != 0 || a.switches[0] || a.switches[1] {
		t.Fatal(a, e)
	}
}
func BenchmarkLR39Closure(b *testing.B) {
	for _, kind := range []string{"hub", "sparse", "dense"} {
		for _, n := range []int{32, 256, 2048} {
			p := lr39Problem{switchCost: make([]int64, n)}
			for i := range n {
				p.switchCost[i] = int64(i%33 - 16)
			}
			switch kind {
			case "hub":
				q := lr39Term{bytes: 1 << 20}
				for i := range n {
					q.ls = append(q.ls, lr39Lit{i, true})
				}
				p.terms = append(p.terms, q)
			case "sparse", "dense":
				rng := rand.New(rand.NewSource(int64(n)))
				degree := 3
				if kind == "dense" {
					degree = 32
				}
				for j := range 2 * n {
					q := lr39Term{bytes: int64(rng.Intn(200) + 1)}
					vs := rng.Perm(n)[:degree]
					slices.Sort(vs)
					for _, i := range vs {
						q.ls = append(q.ls, lr39Lit{i, j%4 == 0})
					}
					p.terms = append(p.terms, q)
				}
			}
			b.Run(fmt.Sprintf("%s/%d", kind, n), func(b *testing.B) {
				b.ReportAllocs()
				var a lr39Answer
				for b.Loop() {
					var e error
					a, e = p.solve(true, 1<<29)
					if e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(a.scans), "scans/op")
				b.ReportMetric(float64(a.arcs), "arcs/op")
			})
		}
	}
}
