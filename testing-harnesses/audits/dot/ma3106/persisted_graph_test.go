package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA3106PersistedHistory(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	df49Verify(t)
	defer ma3106Arm.Store(0)
	exact := 0
	for _, width := range []int{32, 256, 768} {
		for _, arm := range []uint32{0, 1, 2} {
			t.Run(fmt.Sprintf("width=%d/arm=%d", width, arm), func(t *testing.T) {
				ma3106Arm.Store(arm)
				s, _ := df48Store(t)
				defer s.Close()
				put := func(key string, id int) {
					_, e := s.PutObject("b", key, b4Body(id, 530+id%37), "application/octet-stream", nil)
					mustOK(t, e)
				}
				for i := 0; i < width; i++ {
					put("hot", i)
				}
				for i := 0; i < 24; i++ {
					put(fmt.Sprintf("other/%d", i), 1000+i)
				}
				mustOK(t, s.nsConsolidate(true))
				df49Mark(t, s, true)
				if _, r := df49Mark(t, s, true); r.GraphMark != "delta" {
					t.Fatal("mark did not warm into delta", r.GraphMark)
				}
				for ix := 0; ix < 3; ix++ {
					put("hot", 2000+ix)
					if ix == 1 {
						keep := max(1, width/2)
						p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&p))
					}
					mustOK(t, s.nsConsolidate(true))
					ma3106Persisted.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					tm := time.Now()
					rr, rep := df49Mark(t, s, true)
					elapsed := time.Since(tm)
					runtime.ReadMemStats(&b)
					if rep.GraphMark != "delta" {
						t.Fatalf("stage %d fell back to %q", ix, rep.GraphMark)
					}
					n := ma3106Persisted.Load()
					if (arm == 1 && n < 2) || (arm != 1 && n != 0) {
						t.Fatalf("persisted path wasn't exercised as expected: arm=%d rows=%d", arm, n)
					}
					df49Check(t, s, "persisted history delta", rr)
					t.Logf("MA3106_MARK width=%d arm=%d stage=%d streamed-rows=%d roots=%d ns=%d bytes=%d", width, arm, ix, n, rep.GraphRoots, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					exact++
				}
			})
		}
	}
	t.Logf("MA3106 exact persisted graph marks=%d", exact)
}
