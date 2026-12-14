package main

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3113SelectionOracle(t *testing.T) {
	defer ma3113Arm.Store(0)
	rng := rand.New(rand.NewPCG(3113, 3))
	exact := 0
	for i := 0; i < 1024; i++ {
		n := 1 + rng.IntN(96)
		src := make([]*historyVersionEntry, n)
		now := time.Unix(1024, 0).UTC()
		for j := range src {
			id := j
			if i%3 == 0 {
				id = n - 1 - j
			}
			src[j] = &historyVersionEntry{versionID: fmt.Sprint(j), seq: uint64(id + 1), archivedAt: now.Add(time.Duration(rng.IntN(20)) * time.Second)}
		}
		keep := rng.IntN(n + 3)
		cutoff := now.Add(time.Duration(i%25) * time.Second)
		for _, p := range []struct {
			keep *int
			cut  *time.Time
		}{{nil, nil}, {&keep, nil}, {&keep, &cutoff}, {nil, &cutoff}} {
			want := selectPruneVersions(src, p.keep, p.cut)
			got := ma3113Borrow(src, p.keep, p.cut)
			if !reflect.DeepEqual(want, got) {
				t.Fatal("selection changed", i)
			}
			for j := range src {
				if src[j].versionID != fmt.Sprint(j) {
					t.Fatal("mutated a borrowed history")
				}
			}
			exact++
		}
	}
	t.Logf("MA3113 exact ordered/nonmonotone selections=%d", exact)
}

func TestMA3113PrunePlans(t *testing.T) {
	s, _ := df48Store(t)
	defer s.Close()
	defer ma3113Arm.Store(0)
	for i := 0; i < 420; i++ {
		for j := 0; j < 6; j++ {
			_, e := s.PutObject("b", fmt.Sprintf("wave-%d/file-%04d", i%7, i), b4Body(100+i+j*2, 415+i%28), "application/octet-stream", nil)
			mustOK(t, e)
		}
	}
	mustOK(t, s.nsConsolidate(true))
	keep0, keep3, keep9 := 0, 3, 9
	now := time.Now().UTC()
	cases := []historyPruneOptions{
		{Bucket: "b", KeepLast: &keep0},
		{Bucket: "b", KeepLast: &keep3},
		{Bucket: "b", KeepLast: &keep9},
		{Bucket: "b", Prefix: "wave-2/", KeepLast: &keep3, Now: now, OlderThan: time.Nanosecond},
		{Bucket: "b", Key: "wave-0/file-0000", KeepLast: &keep0, Now: now, OlderThan: 24 * time.Hour},
		{Bucket: "b", Key: "missing", KeepLast: &keep0},
	}
	n := 0
	for ix, opts := range cases {
		ma3113Arm.Store(0)
		want, e := s.PlanHistoryPrune(opts)
		mustOK(t, e)
		for r, order := range [5][5]uint32{{0, 1, 2, 3, 4}, {4, 3, 0, 2, 1}, {1, 2, 4, 3, 0}, {2, 1, 3, 0, 4}, {3, 4, 2, 1, 0}} {
			for _, a := range order {
				ma3113Arm.Store(a)
				var before, after runtime.MemStats
				var got [8]HistoryPruneResult
				var errs [8]error
				runtime.ReadMemStats(&before)
				start := time.Now()
				for k := range got {
					got[k], errs[k] = s.PlanHistoryPrune(opts)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				for k := range got {
					if errs[k] != nil || !reflect.DeepEqual(want, got[k]) {
						t.Fatalf("plan differs case=%d arm=%d error=%v", ix, a, errs[k])
					}
					n++
				}
				t.Logf("MA3113_PAIR case=%d rep=%d arm=%d selected=%d ns=%d bytes=%d allocs=%d", ix, r, a, want.HistoricalSelected, elapsed.Nanoseconds()/8, (after.TotalAlloc-before.TotalAlloc)/8, (after.Mallocs-before.Mallocs)/8)
			}
		}
	}
	t.Logf("MA3113 exact applied-engine prune plans=%d", n)
}
