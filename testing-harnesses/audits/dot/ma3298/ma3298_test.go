package main

import (
	"fmt"

	"sort"
	"strings"
	"testing"
)

func TestMA3298ExactMarkMerge(t *testing.T) {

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

					{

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
						{
							wantIssues := map[string]int{"none": 0, "mixed": 8, "all": 156, "empty": 0}[fault]
							if got.MultipartRootCount != 78 || len(got.Issues) != wantIssues {
								t.Fatalf("reference fixture coverage: fault=%s roots=%d issues=%d expected=%d", fault, got.MultipartRootCount, len(got.Issues), wantIssues)
							}
							if observer && len(seen) != 79 || !observer && len(seen) != 0 {
								t.Fatal("observer cardinality", len(seen))
							}
							if direct && got.directChunks == nil && fault == "none" {
								t.Fatal("missing direct chunk roster")
							}
							t.Logf("MA3298 exact fault=%s observer=%t direct=%t roots=%d issues=%d events=%d", fault, observer, direct, got.MultipartRootCount, len(got.Issues), len(seen))
						}
					}
					mustOK(t, s.Close())
				}
			}
		})
	}
}
