package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA3124VerifyPrograms(t *testing.T) {
	defer ma3124Mode.Store(0)
	l := newAuthLab(t)
	for fam := 0; fam < 3; fam++ {
		body := b5Text(uint64(3124+fam), 112<<10)
		for i := 0; i < 11; i++ {
			l.put(fmt.Sprintf("real/layout/%d/version", fam), body)
			body = b5Mutate(body, uint64(fam*27+i), 5)
		}
	}
	l.reclaim()
	pol := df24NoCache(OptimizePolicy{})
	pol.Candidates = 2
	var sig [32]byte
	for mode := uint32(0); mode < 3; mode++ {
		ma3124Mode.Store(mode)
		ma3124Raw.Store(0)
		ma3124Compact.Store(0)
		ma3124Miss.Store(0)
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		g := df24Graph(t, l.s, pol)
		elapsed := time.Since(start)
		runtime.ReadMemStats(&b)
		if mode == 0 {
			sig = df24Sig(g)
		} else if df24Sig(g) != sig {
			t.Fatal("verify layout changed graph")
		}
		if len(g.ma3124VProg) != 0 {
			t.Fatal("verified compact programs outlived target")
		}
		raw, compact, miss := ma3124Raw.Load(), ma3124Compact.Load(), ma3124Miss.Load()
		if mode == 0 && raw == 0 || mode == 1 && compact == 0 || mode == 2 && miss == 0 {
			t.Fatalf("arm didn't use verify retention mode=%d raw=%d compact=%d refused=%d", mode, raw, compact, miss)
		}
		t.Logf("MA3124_MODE mode=%d raw=%d compact=%d refused=%d alloc=%d ns=%d", mode, raw, compact, miss, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
		g.close()
	}
	t.Log("MA3124 exact verified program graphs=3")
}

func TestMA3124AppliedArchive(t *testing.T) {
	defer ma3124Mode.Store(0)
	var ref string
	for mode := uint32(0); mode < 3; mode++ {
		ma3124Mode.Store(mode)
		s, current := df53Store(t, 5300)
		p := defaultServeOptimizePolicy()
		p.Candidates = 2
		rep, e := s.AuthorityOptimize(t.Context(), p)
		mustOK(t, e)
		if rep.Applied == 0 || rep.Failed != 0 {
			t.Fatal("no exact applied test coverage")
		}
		out := df39Outcome(t, s)
		if mode == 0 {
			ref = out
		} else if out != ref {
			t.Fatal("verified operation retention changed storage")
		}
		dir := s.root
		mustOK(t, s.Close())
		re, e := OpenStore(dir)
		mustOK(t, e)
		for k, want := range current {
			_, got, e := re.GetObject("b", k)
			mustOK(t, e)
			if !bytes.Equal(got, want) {
				t.Fatal("applied bytes changed after reopening")
			}
		}
		mustOK(t, re.Close())
	}
	t.Log("MA3124 exact stored and reopened outcomes=3")
}
