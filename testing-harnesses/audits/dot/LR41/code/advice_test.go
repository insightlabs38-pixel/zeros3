package main

import (
	"crypto/sha256"
	"sync"
	"testing"
)

func lr41Sum(v byte) [32]byte { return sha256.Sum256([]byte{v}) }
func TestLR41AdviceContracts(t *testing.T) {
	a, b, c, n := lr41Sum(1), lr41Sum(2), lr41Sum(3), lr41Sum(4)
	adv := &rgApplyIndexAdvice{nextUse: map[[32]byte][]int{a: {5, 11}, b: {9}, c: {500}, n: {3, 6}}, valid: true}
	adv.observe(n)
	if adv.next(n) != 6 || adv.at != 1 {
		t.Fatal("actual request did not advance forecast")
	}
	cache := &authIdxCache{budget: 20, used: 20, order: [][32]byte{a, b}, m: map[[32]byte]*authIdxEnt{a: {cost: 10}, b: {cost: 10}}}
	if !adv.admit(n, 10, cache) {
		t.Fatal("useful short future declined")
	}
	if rgApplyFuture && adv.victim(cache.order) != 1 {
		t.Fatal("did not prefer later victim")
	}
	cache.order = append(cache.order, c)
	cache.m[c] = &authIdxEnt{cost: 1}
	if rgApplyFuture && adv.victim(cache.order) != 2 {
		t.Fatal("expired advice did not lose priority")
	}
	adv.observe(lr41Sum(9))
	if adv.valid {
		t.Fatal("an unexpected observed key did not stop advice")
	}
}
func TestLR41ChangeForecastShape(t *testing.T) {
	g := &rgGraph{}
	for v := range 43 {
		g.nodes = append(g.nodes, &rgNode{sha: lr41Sum(byte(v)), opts: []*rgOpt{{kind: rgDelta, bases: []int32{0, 1}}}})
	}
	for _, v := range []int{40, 41, 42} {
		g.nodes[v].opts[0].enc = []int32{1, 2}
	}
	g.nodes[40].opts[0].sparse = true
	g.nodes[41].opts[0].win = true
	g.nodes[42].opts[0].union = true
	e := &rgEval{g: g, sel: make([]int32, len(g.nodes))}
	changed := make([]int32, 0, 38)
	for v := 3; v < 43; v++ {
		changed = append(changed, int32(v))
	}
	a := g.applyIndexAdvice(e, changed)
	if a == nil || len(a.nextUse) != 2 || len(a.nextUse[g.nodes[0].sha]) != 37 || len(a.nextUse[g.nodes[1].sha]) != 37 {
		t.Fatal("forecast included paths that do not consult single-base cache")
	}
	a = sameLR41Coverage(t, a, g.nodes[0].sha, g.nodes[1].sha)
	if !a.valid || a.at != 74 || a.next(g.nodes[0].sha) != 0 || a.next(g.nodes[1].sha) != 0 {
		t.Fatal("encountered request coverage not exhausted correctly")
	}
	if g.applyIndexAdvice(e, changed[:2]) != nil {
		t.Fatal("minute fixture shouldn't incur forecast overhead")
	}
}
func sameLR41Coverage(t *testing.T, p *rgApplyIndexAdvice, a, b [32]byte) *rgApplyIndexAdvice {
	t.Helper()
	for i := 0; i < 37; i++ {
		p.observe(b)
		p.observe(a)
		if !p.valid {
			t.Fatalf("commuted pair %d rejected", i)
		}
	}
	return p
}
func TestLR41ConcurrentByteBound(t *testing.T) {
	var seq [][]byte
	for k := range 8 {
		b := make([]byte, 12<<10+k*1331)
		for i := range b {
			b[i] = byte((i*17 + k*53) ^ (i >> 6))
		}
		seq = append(seq, b)
	}
	cache := &authIdxCache{budget: 256 << 10, m: make(map[[32]byte]*authIdxEnt)}
	want := make([][32]byte, len(seq))
	for i, b := range seq {
		want[i] = sha256.Sum256(b)
	}
	advice := &rgApplyIndexAdvice{nextUse: make(map[[32]byte][]int), valid: true}
	for i := range 80 {
		k := sha256.Sum256(seq[i%len(seq)])
		advice.nextUse[k] = append(advice.nextUse[k], i+1)
	}
	cache.applyAdvice = advice
	var wg sync.WaitGroup
	for v := range 80 {
		wg.Go(func() {
			b := seq[v%len(seq)]
			sha := sha256.Sum256(b)
			x, err := cache.get(sha, b, dwDcoreDefaultParams())
			if x == nil || err != nil {
				t.Errorf("lost successful index: %v", err)
			}
			if sha256.Sum256(b) != want[v%len(seq)] {
				t.Error("immutable read broke")
			}
		})
	}
	wg.Wait()
	if cache.used > cache.budget || advice.at > 80 || (advice.valid && advice.at != 80) || (!advice.valid && (rgApplyLagLimit == 0 || advice.at == 80)) {
		t.Fatalf("mis-accounted concurrent forecast valid=%v used=%d cap=%d at=%d", advice.valid, cache.used, cache.budget, advice.at)
	}
}

func TestLR41ForecastLagStopsOnce(t *testing.T) {
	a, b := lr41Sum(9), lr41Sum(10)
	adv := &rgApplyIndexAdvice{valid: true, nextUse: map[[32]byte][]int{a: {80}, b: {2}}}
	adv.observe(a)
	if rgApplyLagLimit > 0 {
		if adv.valid || adv.at != 0 {
			t.Fatal("large positional divergence was trusted")
		}
		adv.observe(b)
		if adv.at != 0 || adv.valid {
			t.Fatal("fallback restarted inside the same apply")
		}
	} else if !adv.valid || adv.at != 1 {
		t.Fatal("control declined a predicted key")
	}
}
