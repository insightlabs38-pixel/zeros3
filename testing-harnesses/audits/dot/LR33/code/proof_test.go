package main

import (
	"slices"
	"testing"
)

func TestLR33ProofEdges(t *testing.T) {
	for _, lane := range []string{"equality", "membership", "duplicate", "inverted"} {
		t.Run(lane, func(t *testing.T) {
			m := lr33Case(512, 2, 0, 0)
			h := m.byKey[lr33Key]
			switch lane {
			case "equality":
				m.index[0] = []int{1, 5, 9}
			case "membership":
				m.index[0] = []int{0, 1, 3}
			case "duplicate":
				h[25] = h[24]
			case "inverted":
				h[20], h[511] = h[511], h[20]
			}
			got, want := m.candidates(len(m.order)-1, []uint64{0}, false), lr33Oracle(m, []uint64{0}, nil, false)
			if !slices.Equal(got, want) {
				t.Fatalf("proof edge %s got=%v want=%v", lane, got, want)
			}
		})
	}
}
