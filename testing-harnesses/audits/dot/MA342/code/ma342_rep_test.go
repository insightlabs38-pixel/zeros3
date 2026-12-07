package main

import (
	"os"
	"testing"
)

func TestMA342RepresentationFirstObservationPinned(t *testing.T) {
	st, err := openStoreWith(t.TempDir(), true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a, b := newUUIDv7(), newUUIDv7()
	if a == b || st.rep.mayHaveRoots.Load() {
		t.Fatal("empty representation store required")
	}
	var rr reachabilityResult
	rc := st.newRepReachCtx(&rr, 2)
	m := manifestV1{}
	if rc.closureOf(0, a, m) != nil || len(rr.Issues) != 0 {
		t.Fatal("first absent result")
	}
	// Later publication is visible for new ordinals; the already-observed
	// absence stays cached even after the capability flag flips.
	if err := os.MkdirAll(st.repRootsDir(), 0755); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{a, b} {
		if err := os.WriteFile(st.repRootPath(u), []byte("not a representation"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	st.rep.mayHaveRoots.Store(true)
	if rc.closureOf(0, a, m) != nil || len(rr.Issues) != 0 {
		t.Fatal("cached absence was not preserved")
	}
	for i := 0; i < 3; i++ {
		if rc.closureOf(1, b, m) != nil || len(rr.Issues) != 1 || rr.RepFaults[b] == "" {
			t.Fatal(i, rr.Issues)
		}
	}
}
