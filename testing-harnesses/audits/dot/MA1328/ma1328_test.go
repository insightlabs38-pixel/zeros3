package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1328ProjectCurrentDigest(t *testing.T) {
	for _, lane := range []struct {
		name                   string
		keys, versions, retain int
		repeat                 bool
	}{
		{"wide-narrow-history", 1024, 4, 1, false},
		{"deep-retain-one", 64, 70, 1, false},
		{"deep-retain-majority", 64, 70, 56, false},
		{"ordinary-redundant-rows", 24, 17, 3, true},
	} {
		t.Run(lane.name, func(t *testing.T) {
			keys := make([]string, lane.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/archive/object-%05d", i%11, i)
			}
			root, s := pruneFixture(t, keys, lane.versions)
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			s, e := OpenStore(root)
			mustOK(t, e)
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(lane.retain)})
			mustOK(t, e)
			wire, e := buildPruneFrames(plan.Versions, pruneFrameTargetBytes)
			mustOK(t, e)
			frames := make([]journalPruneHistoryPayload, len(wire))
			for i, b := range wire {
				frames[i], e = parsePruneHistoryPayload(b)
				mustOK(t, e)
			}
			if lane.repeat {
				for i := range frames {
					f := &frames[i]
					f.Entries = append(f.Entries, f.Entries[0], f.Entries[len(f.Entries)-1])
				}
			}
			// Prepare the same persisted rows repeatedly without installing changes.
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					drawn := 0
					s.mu.Lock()
					for range 4 {
						for _, f := range frames {
							var n int
							if mode == 0 {
								_, n, e = s.planHistoryRemoval(f)
							} else {
								_, n, e = s.ma1328PlanHistoryRemoval(f)
							}
							mustOK(t, e)
							drawn += n
						}
					}
					s.mu.Unlock()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if drawn != 4*len(plan.Versions) {
						t.Fatal("wrong selected count", drawn, len(plan.Versions))
					}
					t.Logf("MA1328 lane=%s pair=%d mode=%d frames=%d removed=%d ns=%d alloc=%d mallocs=%d", lane.name, pair, mode, len(frames), drawn, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			mustOK(t, s.Close())
			var count [2]int
			var rows [2][]*historyVersionEntry
			var retired [2][][32]byte
			var pending [2]int
			var wholesale [2]bool
			for mode := range 2 {
				s, e := OpenStore(root)
				mustOK(t, e)
				s.mu.Lock()
				for _, f := range frames {
					var apply func()
					var n int
					if mode == 0 {
						apply, n, e = s.planHistoryRemoval(f)
					} else {
						apply, n, e = s.ma1328PlanHistoryRemoval(f)
					}
					mustOK(t, e)
					apply()
					count[mode] += n
				}
				for _, key := range keys {
					got, e := s.histFindCK(nsKey("b", key))
					mustOK(t, e)
					if len(got) != lane.retain {
						t.Fatalf("wrong survivor count: %d", len(got))
					}
					rows[mode] = append(rows[mode], got...)
				}
				s.mu.Unlock()
				s.retired.mu.Lock()
				retired[mode] = append(retired[mode], s.retired.ring...)
				pending[mode] = s.retired.pending
				wholesale[mode] = s.retired.over
				s.retired.mu.Unlock()
				mustOK(t, s.Close())
			}
			if count[0] != count[1] || !reflect.DeepEqual(rows[0], rows[1]) || !reflect.DeepEqual(retired[0], retired[1]) || pending[0] != pending[1] || wholesale[0] != wholesale[1] {
				t.Fatal("ordinary live outcomes differ", count)
			}
		})
	}
}
