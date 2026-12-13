package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
)

func ma2826Fixture(n, d int) (*packState, *retireSet, []packUsage) {
	st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
	for i := range st.packs {
		t, key := tier(i%3), uint64(i/3)
		if os.Getenv("MA2826_SHAPE") == "mostly-hot" {
			key = uint64(i)
			if i < n*9/10 {
				t = tierHot
			}
		}
		var seed [8]byte
		binary.LittleEndian.PutUint64(seed[:], key)
		st.packs[i] = packInfo{id: fmt.Sprintf("%x", sha256.Sum256(seed[:])), tier: t}
		if i%9 == 4 {
			st.gone[i>>6] |= 1 << (i & 63)
		}
	}
	if n > 1 {
		st.packs[n-1] = st.packs[0]
	}
	rt := &retireSet{m: map[[2]string]*retireEnt{}}
	if n > 0 {
		p := st.packs[max(0, n-2)]
		rt.m[[2]string{p.tier.String(), p.id}] = &retireEnt{}
	}
	var doomed []packUsage
	for i := 0; i < d; i++ {
		p := st.packs[(i*(n/max(d, 1)))%n]
		name := p.tier.String()
		doomed = append(doomed, packUsage{tier: p.tier, Tier: name, ID: p.id})
		// A missing target has been republished since being selected.
		if i%3 != 1 {
			rt.m[[2]string{name, p.id}] = &retireEnt{}
		}
	}
	return st, rt, doomed
}

func ma2826Check(t *testing.T, n, d int) {
	t.Helper()
	st, a, doomed := ma2826Fixture(n, d)
	_, b, _ := ma2826Fixture(n, d)
	if d > 0 {
		doomed = append(doomed, doomed[0])
	}
	gone := slices.Clone(st.gone)
	x := st.withoutPacks(st.ma2826StockOrdinals(a, doomed))
	y := st.withoutPacks(st.ma2826RetireOrdinals(b, doomed))
	if !slices.Equal(x.gone, y.gone) || !slices.Equal(gone, st.gone) {
		t.Fatalf("different ordinal memberships n=%d d=%d", n, d)
	}
	for k, v := range a.m {
		if v.swapped != b.m[k].swapped {
			t.Fatal("retire-set state differs", k)
		}
	}
}
func TestMA2826Ordinals(t *testing.T) {
	for _, n := range []int{1, 2, 63, 64, 65, 128, 1024} {
		for _, d := range []int{0, 1, 2, 8, 17} {
			ma2826Check(t, n, d)
		}
	}
}

func TestMA2826Costs(t *testing.T) {
	shape := os.Getenv("MA2826_SHAPE")
	var n, d, reps int
	switch shape {
	case "tiny":
		n, d, reps = 128, 2, 4096
	case "singleton":
		n, d, reps = 65536, 1, 32
	case "medium":
		n, d, reps = 4096, 8, 256
	case "mostly-hot":
		n, d, reps = 65536, 8, 16
	case "crossover":
		n, d, reps = 65536, 23, 16
	case "large":
		n, d, reps = 65536, 32, 12
	case "many":
		n, d, reps = 65536, 128, 8
	default:
		t.Skip("retirement planning benchmark")
	}
	ma2826Check(t, n, d)
	st, rc, doomed := ma2826Fixture(n, d)
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	u := df72CPU()
	var idx []int32
	for i := 0; i < reps; i++ {
		idx = st.ma2826RetireOrdinals(rc, doomed)
	}
	cpu := df72CPU() - u
	runtime.ReadMemStats(&z)
	t.Logf("MA2828 shape=%s arm=%s pair=%s rows=%d doomed=%d marks=%d reps=%d alloc=%d cpu=%d", shape, os.Getenv("MA2826_MODE"), os.Getenv("MA2826_PAIR"), n, d, len(idx), reps, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}
