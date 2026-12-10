package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestMA735CheckpointLocality(t *testing.T) {
	p := os.Getenv("MA735_NAMES")
	if p == "" {
		t.Skip("set MA735_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := map[string][]string{}
	for _, s := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		g, _, _ := strings.Cut(s, "/")
		names[g] = append(names[g], s)
	}
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	const copies = 8
	var cohorts [][]string
	var prefixes []string
	for i := range copies {
		for _, g := range []string{"go", "z"} {
			if len(names[g]) != 1440 {
				t.Fatal("bad base fixture")
			}
			prefix := fmt.Sprintf("copies/%02d/", i)
			prefixes = append(prefixes, prefix+g+"/")
			var cohort []string
			for _, key := range names[g] {
				k := prefix + key
				_, e := w.PutObject("b", k, []byte("fixture content"), "", nil)
				mustOK(t, e)
				cohort = append(cohort, k)
			}
			cohorts = append(cohorts, cohort)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	for _, cap := range []string{"1", "32"} {
		t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", cap)
		for _, workers := range []int{1, 4} {
			for _, shape := range []string{"one_page", "neighborhood", "wide", "ordered"} {
				r, e := openStore(root, false, true)
				mustOK(t, e)
				g := r.ns.gen
				if g == nil || r.ns.obj.pages() < 70 {
					t.Fatal("expected sizeable checkpoint")
				}
				do := func(n int, counterBase int) {
					var wg sync.WaitGroup
					for j := range workers {
						wg.Go(func() {
							for k := range n / workers {
								p, idx, size := 0, 0, 1
								counter := counterBase + k*workers + j
								switch shape {
								case "one_page":
									idx = 345
								case "neighborhood":
									idx = 390 + counter%99
									size = 20
								case "wide":
									p = (counter*131 + counter/17) % len(cohorts)
									idx = (counter*311 + counter/7) % 1400
									size = 20
								case "ordered":
									p = (counter / 1400) % len(cohorts)
									idx = counter % 1400
									size = 20
								}
								keys := cohorts[p]
								page, e := r.ListObjectsV2("b", prefixes[p], "", keys[idx], size)
								if e != nil || len(page.contents) != size || !page.truncated {
									t.Errorf("%s request %d invalid: %v", shape, counter, e)
									return
								}
								for i, x := range page.contents {
									if x.key != keys[idx+i+1] {
										t.Errorf("%s page mismatch %q", shape, x.key)
										return
									}
								}
							}
						})
					}
					wg.Wait()
				}
				stats := func() [4]uint64 {
					var x [4]uint64
					for j := range g.cache.shards {
						sh := &g.cache.shards[j]
						x[0] += sh.ma735Lookups
						x[1] += sh.ma735Hits
						x[2] += sh.ma735Front
					}
					x[3] = uint64(g.reads.Load())
					return x
				}
				prev := stats()
				for i, label := range []string{"initial", "steady"} {
					do(6800, 6800*i)
					cur := stats()
					look, hits, front, reads := cur[0]-prev[0], cur[1]-prev[1], cur[2]-prev[2], cur[3]-prev[3]
					if reads != look-hits || front > hits || look < 6800 {
						t.Fatal("invalid counters", cur, prev)
					}
					t.Logf("MA735 cap_mib=%s workers=%d shape=%s phase=%s pages=%d lookups=%d hits=%d front=%d reads=%d", cap, workers, shape, label, r.ns.obj.pages(), look, hits, front, reads)
					prev = cur
				}
				mustOK(t, r.Close())
			}
		}
	}
}
