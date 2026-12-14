package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMA3123FirstPassCompactExact(t *testing.T) {
	if unsafe.Sizeof(dwDcoreOp{}) != 56 || unsafe.Sizeof(rgProgOp{}) != 16 {
		t.Fatal("update modeled descriptor charges for this architecture")
	}
	defer ma3123Mode.Store(0)
	labs := []struct {
		name string
		locs []int
	}{
		{"default", []int{0, 32, 256}},
		{"no-zero", []int{32, 256}},
	}
	exact := 0
	for _, shape := range labs {
		t.Run(shape.name, func(t *testing.T) {
			const seed = 5313
			var want string
			for _, mode := range []uint32{0, 1, 2} {
				s, cur := df53Store(t, seed)
				ma3123Mode.Store(mode)
				ma3123Raw.Store(0)
				ma3123Packed.Store(0)
				ma3123Rejected.Store(0)
				pol := defaultServeOptimizePolicy()
				pol.Locality = shape.locs
				pol.Candidates = 16
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				rep, e := s.AuthorityOptimize(t.Context(), pol)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if rep.Applied == 0 || rep.Failed != 0 {
					t.Fatalf("nonqualifying optimize %+v", rep)
				}
				outcome := df39Outcome(t, s)
				if mode == 0 {
					want = outcome
				} else if want != outcome {
					t.Fatal("exact representations changed")
				}
				path := s.root
				mustOK(t, s.Close())
				re, e := OpenStore(path)
				mustOK(t, e)
				for k, x := range cur {
					_, body, e := re.GetObject("b", k)
					mustOK(t, e)
					if !bytes.Equal(body, x) {
						t.Fatal("reopened payload changed", k)
					}
				}
				mustOK(t, re.Close())
				raw, packed, reject := ma3123Raw.Load(), ma3123Packed.Load(), ma3123Rejected.Load()
				if mode == 0 && raw == 0 || mode == 1 && (packed == 0 || packed >= 32<<20) || mode == 2 && reject == 0 {
					t.Fatalf("arm %d did not exercise trial retention raw=%d packed=%d rejected=%d", mode, raw, packed, reject)
				}
				t.Logf("MA3123_MODE shape=%s mode=%d raw_descriptor=%d compact_descriptor=%d rejected=%d ns=%d alloc=%d", shape.name, mode, raw, packed, reject, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				exact++
			}
		})
	}
	t.Logf("MA3123 exact applied and reopened outcomes=%d", exact)
	// A small graph oracle sees each ordered option, not just the winner.
	l := newAuthLab(t)
	for fam := 0; fam < 4; fam++ {
		body := b5Text(uint64(3123+fam), 140<<10)
		for i := 0; i < 5; i++ {
			l.put(fmt.Sprintf("f%d/key", fam), body)
			body = b5Mutate(body, uint64(200+fam*10+i), 6)
		}
	}
	l.reclaim()
	ma3123Mode.Store(0)
	p := df24NoCache(OptimizePolicy{})
	p.Candidates = 16
	ref := df24Sig(df24Graph(t, l.s, p))
	for _, mode := range []uint32{1, 2} {
		ma3123Mode.Store(mode)
		g := df24Graph(t, l.s, p)
		if got := df24Sig(g); got != ref || len(g.preOps) != 0 || len(g.preProg) != 0 || len(g.preFor) != 0 {
			t.Fatalf("full graph or retained roster differs mode=%d leftover %d/%d/%d", mode, len(g.preOps), len(g.preProg), len(g.preFor))
		}
	}
	t.Log("MA3123 exact full option graphs=2 and no leftover roster")
}
