package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func ma3296Mode(arm int) {
	ma3296Lazy.Store(arm == 1 || arm == 2)
	ma3296OnePass.Store(arm == 2)
}

func TestMA3296ExactMarkMerge(t *testing.T) {
	defer ma3296Mode(0)
	for _, fault := range []string{"none", "mixed", "all", "empty"} {
		t.Run(fault, func(t *testing.T) {
			for _, observer := range []bool{false, true} {
				for _, direct := range []bool{false, true} {
					s := ma3247Shape(t, 19, 3, 39, fault == "mixed")
					if fault == "all" || fault == "empty" {
						s.mu.Lock()
						for _, u := range s.uploads {
							for n, p := range u.parts {
								cp := *p
								cp.chunks = nil
								if fault == "all" {
									cp.chunks = []chunkRef{{SHA256: "z", Length: 1}, {SHA256: "000", Length: 2}}
								}
								u.parts[n] = &cp
							}
						}
						s.mu.Unlock()
					}
					var baseline reachabilityResult
					var prior []string
					for arm := range 3 {
						ma3296Mode(arm)
						var seen []string
						opt := reachOpts{deep: true, dependencies: direct, snapRoots: true}
						if observer {
							opt.obs = func(scope rootScope, bucket, key string, ch []chunkRef) {
								seen = append(seen, fmt.Sprintf("%s %s %s %v", scope, bucket, key, ch))
							}
						}
						got, err := s.reachabilityScanOpts(opt)
						mustOK(t, err)
						if !observer {
							// Capture map iteration is not ordered across sessions.
							key := func(x VerifyIssue) string { k, _, _ := strings.Cut(x.Subject, "/part"); return k }
							sort.SliceStable(got.Issues, func(i, j int) bool { return key(got.Issues[i]) < key(got.Issues[j]) })
						}
						if arm == 0 {
							wantIssues := map[string]int{"none": 0, "mixed": 8, "all": 156, "empty": 0}[fault]
							if got.MultipartRootCount != 78 || len(got.Issues) != wantIssues {
								t.Fatalf("reference fixture coverage: fault=%s roots=%d issues=%d expected=%d", fault, got.MultipartRootCount, len(got.Issues), wantIssues)
							}
							baseline, prior = got, seen
						} else if !reflect.DeepEqual(baseline, got) || !reflect.DeepEqual(prior, seen) {
							t.Fatalf("mark changed fault=%s observer=%t direct=%t arm=%d issues %v/%v", fault, observer, direct, arm, baseline.Issues, got.Issues)
						}
					}
					t.Logf("MA3296 exact fault=%s observer=%t direct=%t roots=%d issues=%d events=%d", fault, observer, direct, baseline.MultipartRootCount, len(baseline.Issues), len(prior))
					mustOK(t, s.Close())
				}
			}
		})
	}
}

func TestMA3296NativeMarkAllocation(t *testing.T) {
	defer ma3296Mode(0)
	for _, n := range []int{257, 8193} {
		s := ma3247Shape(t, n, 1, 0, false)
		for round := range 4 {
			for _, arm := range []int{0, 1, 2, 3} {
				ma3296Mode(arm)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				now := time.Now()
				got, err := s.reachabilityScanOpts(reachOpts{dependencies: true, snapRoots: true})
				dur := time.Since(now)
				runtime.ReadMemStats(&after)
				mustOK(t, err)
				if !got.OK() || got.MultipartRootCount != n+1 {
					t.Fatal(got.Issues, got.MultipartRootCount)
				}
				t.Logf("MA3296 sample n=%d round=%d arm=%d ns=%d alloc=%d mallocs=%d", n, round, arm, dur.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
			}
		}
		mustOK(t, s.Close())
	}
}
