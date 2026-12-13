package main

import (
	"bytes"
	"fmt"
	"math"
	"runtime/debug"
	"testing"
)

// F31 -> DF94 candidate: the planning pass's decoded-source budget follows GOMEMLIMIT (at most lim/8, floor 24 MiB).
func TestDF94PlanSrcLimitCap(t *testing.T) {
	old := debug.SetMemoryLimit(math.MaxInt64)
	defer debug.SetMemoryLimit(old)
	if got := planSrcLimitCap(160 << 20); got != 160<<20 {
		t.Fatalf("no limit: %d", got)
	}
	debug.SetMemoryLimit(320 << 20)
	if got := planSrcLimitCap(160 << 20); got != 40<<20 {
		t.Fatalf("320 MiB limit: %d", got)
	}
	if got := planSrcLimitCap(32 << 20); got != 32<<20 {
		t.Fatalf("below the cap: %d", got)
	}
	debug.SetMemoryLimit(64 << 20)
	if got := planSrcLimitCap(160 << 20); got != rgPlanSrcCacheMin/2 {
		t.Fatalf("64 MiB limit: %d", got)
	}
	g := &rgGraph{}
	if got := g.planSourceBudget(); got != rgPlanSrcCacheMin/2 {
		t.Fatalf("planSourceBudget under 64 MiB limit: %d", got)
	}
}

// The cap changes only how many decoded sources stay cached: the optimize outcome is identical with and without it.
// About 60 MiB of in-memory versions against a 24 MiB capped budget, so the capped arm must evict and re-read.
func TestDF94PlanSrcLimitOutcomeExact(t *testing.T) {
	old := debug.SetMemoryLimit(math.MaxInt64)
	defer debug.SetMemoryLimit(old)
	var sigs [2]string
	for arm, lim := range []int64{math.MaxInt64, 64 << 20} {
		debug.SetMemoryLimit(lim)
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		cur := map[string][]byte{}
		for i := range 6 {
			k := fmt.Sprintf("f%d", i)
			if i%3 == 2 {
				cur[k] = genRandomBytes(int64(9400+i), 2<<20)
			} else {
				cur[k] = b5Text(uint64(9400+i), 3<<20)
			}
			for v := range 4 {
				if v > 0 {
					cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
				}
				_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
				mustOK(t, err)
			}
		}
		rep, err := s.AuthorityOptimize(t.Context(), defaultServeOptimizePolicy())
		mustOK(t, err)
		if rep.Applied == 0 {
			t.Fatalf("arm %d: nothing applied", arm)
		}
		for k, want := range cur {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("arm %d %s: %v", arm, k, err)
			}
		}
		sigs[arm] = df39Outcome(t, s)
		mustOK(t, s.Close())
	}
	if sigs[0] != sigs[1] {
		t.Fatalf("outcome differs with the limit cap:\n%s\n%s", sigs[0], sigs[1])
	}
}
