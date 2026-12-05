package main

import (
	"slices"
	"testing"
)

func TestMA61RoundedParallelTie(t *testing.T) {
	const heavy = -(1 << 60)
	input := []rgEdge{{2, 0, 2}, {2, 0, 1}, {1, 0, heavy}, {0, 1, heavy}, {2, 1, 1 << 59}}
	got := rgEdmonds(3, 2, input)
	// The two root->0 arcs have distinct original weights but tie after the
	// subtraction of the negative cycle weight. Stock preserves first edge.
	if !slices.Contains(got, 0) || slices.Contains(got, 1) {
		t.Fatalf("rounded tie reordered edge identity: %v", got)
	}
	none := []rgEdge{{2, 0, 2}, {2, 0, 1}, {1, 0, 0}, {0, 1, 0}, {2, 1, 999}}
	want := rgEdmonds(3, 2, none)
	if !slices.Contains(want, 1) || slices.Contains(want, 0) {
		t.Fatalf("ordinary minimum changed: %v", want)
	}
	t.Logf("MA61TIE rounded=%v plain=%v", got, want)
}
