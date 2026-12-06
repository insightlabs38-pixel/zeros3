package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestLR88KeepsIndependentFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	a := pack145(t, s, tierWarm, 3300, 6, 4096, nil)
	_ = pack145(t, s, tierWarm, 3300, 7, 4096, nil)
	st := s.packSnap()
	target := a[2]
	primary, ok := st.lookup(target)
	if !ok {
		t.Fatal("missing original")
	}
	var needs []lr88Need
	for _, id := range a {
		for _, loc := range st.appendLocs(nil, id) {
			if loc.pack == primary.pack {
				needs = append(needs, lr88Need{id, loc})
				break
			}
		}
	}
	if len(needs) != len(a) {
		t.Fatal("missing duplicate fixture")
	}
	slices.SortFunc(needs, func(a, b lr88Need) int {
		if a.loc.off < b.loc.off {
			return -1
		}
		if a.loc.off > b.loc.off {
			return 1
		}
		return 0
	})
	runs := makeRuns88(needs, 256<<10, 0)
	if len(runs) != 1 {
		t.Fatal("fixture should share one contiguous read", len(runs))
	}
	flipPackedByte(t, s, target)
	_, _, fallback, es := readRuns88(s, st, needs, runs)
	if fallback != 1 {
		t.Fatal("one bad record should neither poison neighbors nor escape", fallback)
	}
	for i, k := range needs {
		mustOK(t, es[i])
		mustOK(t, s.copyAtTier(k.id, tierWarm, nil))
	}
	fmt.Printf("FALLBACK88\t%d\t%d\n", len(needs), fallback)
}
