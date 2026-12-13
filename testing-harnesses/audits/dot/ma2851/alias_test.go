package main

import (
	"testing"
)

func TestMA2851RetiredBranchDoesNotShareTail(t *testing.T) {
	stock := ma2848Fixture(6500)
	warm, e := stock.withPack(ma2849AppendInfo(0), nil)
	mustOK(t, e)
	if len(warm.ma2849Needles) != len(warm.packs) || cap(warm.ma2849Needles) == len(warm.ma2849Needles) {
		t.Fatal("need a real side column with spare suffix")
	}
	removed := warm.withoutPacks([]int32{17})
	// Use a genuinely live row, so this branch is also checking prior bits.
	if warm.isGone(18) {
		t.Fatal("test seed row already gone")
	}
	removed = removed.withoutPacks([]int32{18})
	x, y := ma2849AppendInfo(177), ma2849AppendInfo(178)
	if ma2849Needle(x.tier, x.id) == ma2849Needle(y.tier, y.id) {
		t.Fatal("non-distinct fixture IDs")
	}
	a, e := warm.withPack(x, nil)
	mustOK(t, e)
	b, e := removed.withPack(y, nil)
	mustOK(t, e)
	if len(a.packs) != len(warm.packs)+1 || len(b.packs) != len(removed.packs)+1 ||
		a.packs[len(a.packs)-1].id != x.id || b.packs[len(b.packs)-1].id != y.id {
		t.Fatal("published descriptor slices differ")
	}
	if !b.isGone(18) || a.isGone(18) {
		t.Fatal("older physical retirement visibility changed")
	}
	again, e := a.withPack(x, nil)
	mustOK(t, e)
	if again != a || a.ma2849Needles[len(a.packs)-1] != ma2849Needle(x.tier, x.id) {
		t.Fatal("a sibling retired snapshot wrote another branch's side-column suffix")
	}
	again, e = b.withPack(y, nil)
	mustOK(t, e)
	if again != b {
		t.Fatal("duplicate not found in retired successor")
	}
}
