package main

// F12 overlay (audit evidence, not engine code): is a plan-only optimizer
// pass deterministic for an unchanged store? Copy next to zeros3.go at the
// audited source; runs only with ZEROS3_F12_DET=1.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestF12PlanDeterminism(t *testing.T) {
	if os.Getenv("ZEROS3_F12_DET") == "" {
		t.Skip("set ZEROS3_F12_DET=1")
	}
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	for f := range 24 {
		base := b5Text(uint64(9100+f), 32<<10)
		for k := range 2 {
			v := b5Mutate(base, uint64(f*10+k), 4)
			for ver := range 2 {
				v = b5Mutate(v, uint64(f*100+k*10+ver), 3)
				_, err := s.PutObject("b", fmt.Sprintf("fam%05d/k%d", f, k), v, "text/plain", nil)
				mustOK(t, err)
			}
		}
	}
	pol := defaultServeOptimizePolicy()
	pol.Apply = false
	objectives := map[uint64]int{}
	plans := map[string]int{}
	var lo, hi float64 = math.Inf(1), math.Inf(-1)
	for range 20 {
		rep, err := s.AuthorityOptimize(context.Background(), pol)
		mustOK(t, err)
		b, err := json.Marshal(rep.Changes)
		mustOK(t, err)
		plans[string(b)]++
		j := rep.Planned.Objective
		objectives[math.Float64bits(j)]++
		lo, hi = min(lo, j), max(hi, j)
	}
	t.Logf(`{"runs":20,"distinct_plans":%d,"distinct_objectives":%d,"objective_min":%.17g,"objective_max":%.17g,"spread":%.3g}`,
		len(plans), len(objectives), lo, hi, hi-lo)
}
