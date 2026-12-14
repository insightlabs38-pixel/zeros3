package main

import (
	"fmt"
	"testing"
	"unsafe"
)

func ma3127Payload(g *rgGraph) (int64, int64) {
	raw, compact := int64(0), int64(0)
	seen := map[*dwDcoreOp]bool{}
	seenP := map[*rgProgOp]bool{}
	add := func(p []dwDcoreOp) {
		if len(p) > 0 && !seen[&p[0]] {
			seen[&p[0]] = true
			raw += int64(cap(p)) * int64(unsafe.Sizeof(dwDcoreOp{}))
		}
	}
	for _, p := range g.preEst {
		add(p.ops)
	}
	for _, p := range g.preOps {
		add(p)
	}
	for _, m := range g.preUnion {
		for _, p := range m {
			for _, ops := range p {
				add(ops)
			}
		}
	}
	for _, p := range g.preProg {
		if len(p) > 0 && !seenP[&p[0]] {
			seenP[&p[0]] = true
			compact += int64(cap(p)) * int64(unsafe.Sizeof(rgProgOp{}))
		}
	}
	return raw, compact
}

func TestMA3127TransientBoundary(t *testing.T) {
	defer ma3127Drop.Store(false)
	checked, hold := 0, 0
	for _, width := range []int{4, 11} {
		for _, families := range []int{3, 6} {
			t.Run(fmt.Sprintf("width=%d/families=%d", width, families), func(t *testing.T) {
				l := newAuthLab(t)
				for fam := 0; fam < families; fam++ {
					v := b5Text(uint64(3127+fam), 140<<10)
					for i := 0; i < width; i++ {
						l.put(fmt.Sprintf("versioned/%d/item", fam), v)
						v = b5Mutate(v, uint64(fam*209+i), 6)
					}
				}
				l.reclaim()
				p := df24NoCache(OptimizePolicy{})
				p.Candidates = 3
				ma3127Drop.Store(false)
				base := df24Graph(t, l.s, p)
				raw, comp := ma3127Payload(base)
				if raw+comp > 0 {
					hold++
				}
				s0, k0 := df24Sig(base), len(base.preEst)
				ma3127Drop.Store(true)
				got := df24Graph(t, l.s, p)
				a, b := ma3127Payload(got)
				if a+b != 0 || len(got.preEst)+len(got.preFor)+len(got.preOps)+len(got.preProg)+len(got.preRank)+len(got.preUnion) != 0 {
					t.Fatal("warm scratch survived the consumer boundary")
				}
				if df24Sig(got) != s0 {
					t.Fatal("full option graph changed")
				}
				t.Logf("MA3127_CASE width=%d families=%d stock_est=%d stock_raw_descriptors=%d stock_compact_descriptors=%d", width, families, k0, raw, comp)
				checked++
			})
		}
	}
	if hold == 0 {
		t.Fatal("stock did not retain any warm-block programs in real graph")
	}
	t.Logf("MA3127 exact full option graphs=%d holding controls=%d", checked, hold)
}
