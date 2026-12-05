package main

import "testing"

func TestLR33AppendGuard(t *testing.T) {
	for _, bad := range []int{0, 1, 2} {
		m := lr33Case(512, 8, 0, 0)
		old := m.byKey[lr33Key]
		m.byKey[lr33Key] = nil
		m.historyOrdered = true
		if bad == 1 {
			old[30], old[31] = old[31], old[30]
		}
		if bad == 2 {
			old[500] = old[499]
		}
		for _, j := range old {
			m.addBase(j)
		}
		if m.historyOrdered != (bad == 0) {
			t.Fatalf("mutation %d left ordered=%t", bad, m.historyOrdered)
		}
		got, want := m.candidates(len(m.order)-1, nil, false), lr33Oracle(m, nil, nil, false)
		if len(got) != len(want) {
			t.Fatalf("mutation %d changed count", bad)
		}
		for i, j := range got {
			if j != want[i] {
				t.Fatalf("mutation %d rank %d got %d want %d", bad, i, j, want[i])
			}
		}
	}
}
