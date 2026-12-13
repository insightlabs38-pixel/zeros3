package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
)

func TestMA2852SnapshotChurn(t *testing.T) {
	shape := os.Getenv("MA2852_SHAPE")
	n, attempts, interval := 4096, 192, 0
	switch shape {
	case "stable-mid":
	case "mixed-mid":
		interval = 8
	case "active-mid":
		interval = 1
	case "mixed-dense":
		n, attempts, interval = 65536, 96, 16
	default:
		t.Skip("descriptor replacement churn")
	}
	state := ma2848Fixture(n)
	var closed, open, sealed []packInfo
	for i := 0; i < attempts; i++ {
		makeInfo := func(label string) packInfo {
			return packInfo{id: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s-%d", label, i)))), tier: tierHot}
		}
		x := makeInfo("open")
		x.open = true
		open = append(open, x)
		sealed = append(sealed, makeInfo("seal"))
		closed = append(closed, makeInfo("ordinary"))
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c := df72CPU()
	coldBuilds, replacements, count := 0, 0, 0
	for i := 0; i < attempts; i++ {
		input := closed[i]
		doSeal := interval != 0 && i%interval == 0
		if doSeal {
			input = open[i]
		}
		next, e := state.withPack(input, nil)
		mustOK(t, e)
		if next == state || len(next.packs) != len(state.packs)+1 {
			t.Fatal("missing new descriptor")
		}
		if len(state.ma2849Needles) == 0 && len(next.ma2849Needles) > 0 {
			coldBuilds++
		}
		state = next
		if doSeal {
			// Follow the descriptor-replacement lifetime of publishSeal:
			// retain the old snapshot, replace the entry in a new slice.
			p := slices.Clone(state.packs)
			p[len(p)-1] = sealed[i]
			state = &packState{packs: p, levels: state.levels, bad: state.bad, clash: state.clash, gone: state.gone}
			replacements++
		}
		count++
	}
	cpu := df72CPU() - c
	runtime.ReadMemStats(&z)
	if len(state.packs) != n+count {
		t.Fatal("snapshot size")
	}
	for i := 0; i < attempts; i += 7 {
		k := closed[i]
		if interval != 0 && i%interval == 0 {
			k = sealed[i]
		}
		same, e := state.withPack(k, nil)
		mustOK(t, e)
		if same != state {
			t.Fatal("final native duplicate decisions", i)
		}
	}
	t.Logf("MA2852 shape=%s arm=%s pair=%s rows=%d attempts=%d replaced=%d builds=%d alloc=%d cpu=%d",
		shape, os.Getenv("MA2849_MODE"), os.Getenv("MA2852_PAIR"), n, count, replacements, coldBuilds, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}
