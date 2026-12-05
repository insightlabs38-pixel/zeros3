package main

import (
	"slices"
	"testing"
)

func TestMA61ScatteredOracleReceipts(t *testing.T) {
	g := ma61OracleGraph(13, 9)
	p := []int32{1, 3, 7}
	before := g.currentSel()
	e := newRGEval(g, before)
	if !e.oracle(p, 27) {
		t.Fatal("three 3-way choices should fit exactly")
	}
	for i, v := range e.sel {
		want := int32(0)
		if slices.Contains(p, int32(i)) {
			want = 1
		}
		if v != want {
			t.Fatalf("selection for global ordinal %d: want %d, got %d (part %v)", i, want, v, p)
		}
	}
}
