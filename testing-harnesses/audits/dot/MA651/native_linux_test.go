package main

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func TestMA651ExactNativeSchedule(t *testing.T) {
	useProductionLayout(t)
	for _, n := range []int{8, 24, 64} {
		t.Run(fmt.Sprintf("cold-%d", n), func(t *testing.T) {
			for _, hot := range []int{0, 4} {
				t.Run(fmt.Sprintf("hot-%d", hot), func(t *testing.T) {
					remote := newDF22Remote(t)
					remoteDiskCacheBytes = 128 << 20
					root, bodies := df22Store(t, n, 1_200_000)
					s := df23Offload(t, root, remote, "")
					defer s.Close()
					for i := range hot {
						key := fmt.Sprintf("local-probe-%d", i)
						body := genRandomBytes(int64(i+651), 1_200_000)
						if _, e := s.PutObject("b", key, body, "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
						bodies[key] = body
					}
					r, err := remoteStoreFor(root)
					mustOK(t, err)
					rr, err := s.computeReachabilityObserved(false, nil)
					mustOK(t, err)
					if rr.tbl.len() == 0 {
						t.Fatal("fixture missing chunk reachability")
					}
					var visits, pending, refs int
					var schedule time.Duration
					defer func() { witnessSchedule651 = nil }()
					witnessSchedule651 = func(n, v, p int, h time.Duration) { refs, visits, pending, schedule = n, v, p, h }
					var sample, all []int64
					var nPacks int
					var get0, getBytes0 int64
					for range 4 {
						x := r.snapshot()
						start := time.Now()
						bad, packs := s.checkChunksProven(rr.tbl, true)
						elapsed := time.Since(start)
						y := r.snapshot()
						if refs != rr.tbl.len() || pending >= refs || (hot > 0 && pending == 0) || len(packs) == 0 || len(bad) != 0 || y.Gets <= x.Gets || y.GetBytes <= x.GetBytes {
							t.Fatalf("invalid proof refs=%d visits=%d pending=%d packs=%d failures=%v", refs, visits, pending, len(packs), bad)
						}
						nPacks = len(packs)
						if os.Getenv("MA651_FILTER") == "1" {
							if visits != pending {
								t.Fatalf("candidate scheduled %d for %d pending", visits, pending)
							}
						} else if visits != refs {
							t.Fatalf("incumbent visits=%d want %d", visits, refs)
						}
						for _, v := range packs {
							mustOK(t, v)
						}
						get0, getBytes0 = y.Gets-x.Gets, y.GetBytes-x.GetBytes
						sample = append(sample, schedule.Nanoseconds())
						all = append(all, elapsed.Nanoseconds())
					}
					df22ReadAll(t, s, bodies)
					slices.Sort(sample)
					slices.Sort(all)
					t.Logf("MA651 cold=%d hot=%d refs=%d pending=%d visits=%d packs=%d GETs=%d remoteBytes=%d scheduleNS=%v checkNS=%v exact=true", n, hot, refs, pending, visits, nPacks, get0, getBytes0, sample, all)
				})
			}
		})
	}
}
