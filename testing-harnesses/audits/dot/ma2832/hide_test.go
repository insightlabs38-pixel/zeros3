package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestMA2832GenerationHide(t *testing.T) {
	shape := os.Getenv("MA2832_SHAPE")
	if shape == "" {
		t.Skip("retirement hide diagnostic")
	}
	n := 65536
	reps := 80
	if shape == "tiny-empty" {
		n, reps = 128, 4096
	}
	st := &packState{packs: make([]packInfo, n)}
	for i := range st.packs {
		st.packs[i] = packInfo{id: fmt.Sprintf("pack-%08x", i), tier: tier(i % 3)}
	}
	rt := &retireSet{}
	switch shape {
	case "tiny-empty", "empty":
	case "pending", "mixed":
		rt.m = make(map[[2]string]*retireEnt)
		for i := 0; i < 16; i++ {
			p := st.packs[(i*4093)%n]
			rt.m[[2]string{p.tier.String(), p.id}] = &retireEnt{swapped: shape == "mixed" && i%3 == 0}
		}
	default:
		t.Fatal(shape)
	}
	verify := func(after *packState) int {
		t.Helper()
		if st.gone != nil {
			t.Fatal("old snapshot changed")
		}
		marks := 0
		for i := range st.packs {
			p := &st.packs[i]
			e := rt.m[[2]string{p.tier.String(), p.id}]
			want := e != nil && e.swapped
			if after.isGone(uint32(i)) != want {
				t.Fatalf("changed visibility ordinal %d", i)
			}
			if want {
				marks++
			}
		}
		if (marks == 0) != (after == st) {
			t.Fatal("unchanged snapshot not reused")
		}
		return marks
	}
	want := verify(rt.hide(st))
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c := df72CPU()
	var after *packState
	for i := 0; i < reps; i++ {
		after = rt.hide(st)
	}
	cpu := df72CPU() - c
	runtime.ReadMemStats(&b)
	if verify(after) != want {
		t.Fatal("hidden rows changed")
	}
	t.Logf("MA2832 shape=%s arm=%s pair=%s rows=%d marks=%d reps=%d alloc=%d cpu=%d",
		shape, os.Getenv("MA2832_MODE"), os.Getenv("MA2832_PAIR"), n, want, reps, b.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}
