package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMA3138PredictedGroupBudget(t *testing.T) {
	defer func() { ma3138Enabled = false }()
	for _, enabled := range []bool{false, true} {
		ma3138Enabled = enabled
		var charge atomic.Int64
		ok := 0
		for _, group := range []int64{25, 96, 5, 2} {
			if ma3138TryBudget(&charge, group, 32) {
				ok++
			}
		}
		if (enabled && (ok != 3 || charge.Load() != 32)) || (!enabled && ok != 1) {
			t.Fatal("uneven-group boundary mismatch", enabled, ok, charge.Load())
		}
	}
	ma3138Enabled = true
	var used, published atomic.Int64
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Go(func() {
			for i := range 48 {
				n := int64((worker+i)%31 + 1)
				if ma3138TryBudget(&used, n, 144) {
					published.Add(n)
				}
			}
		})
	}
	wg.Wait()
	if used.Load() != published.Load() || used.Load() > 144 || used.Load() <= 0 {
		t.Fatal("parallel conserved charge", used.Load(), published.Load())
	}
	l := newAuthLab(t)
	for f := range 7 {
		body := b5Text(uint64(3138+f), 156<<10)
		for v := range 11 {
			l.put(fmt.Sprintf("family-%02d/object", f), body)
			body = b5Mutate(body, uint64(v*32+f), 3+v%3)
		}
	}
	l.reclaim()
	pol := df24NoCache(OptimizePolicy{})
	pol.Candidates = 3
	pol.Workers = 1
	prior := rgPredictBytes
	defer func() { rgPredictBytes = prior }()
	for _, limit := range []int64{4 << 10, 12 << 10, prior} {
		rgPredictBytes = limit
		var sig [32]byte
		for _, enabled := range []bool{false, true} {
			ma3138Enabled = enabled
			ma3138Admitted.Store(0)
			ma3138Rejected.Store(0)
			ma3138Raw.Store(0)
			graph := df24Graph(t, l.s, pol)
			got := df24Sig(graph)
			graph.close()
			if !enabled {
				sig = got
			} else if got != sig {
				t.Fatal("full option graph changed", limit)
			}
			t.Logf("MA3138_LANE cap=%d candidate=%v admitted=%d rejected=%d raw_descriptor_charges=%d", limit, enabled, ma3138Admitted.Load(), ma3138Rejected.Load(), ma3138Raw.Load())
		}
	}
	l.close()
	l.open()
	l.exact("MA3138 planning-only reopened objects")
	t.Log("MA3138 exact second-pass graph pairs=3")
}
