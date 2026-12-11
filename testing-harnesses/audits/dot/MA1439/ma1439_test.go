package main

import (
	"fmt"
	"math"
	"runtime"
	"testing"
	"time"
)

func TestMA1439ProbeScratch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, mixed := range []bool{false, true} {
		source := ma1438Corpus(t, mixed)
		for _, noise := range []int{0, 2} {
			for _, pruned := range []bool{false, true} {
				t.Run(fmt.Sprintf("mixed=%t/noise=%d/pruned=%t", mixed, noise, pruned), func(t *testing.T) {
					root := t.TempDir()
					s, e := OpenStore(root)
					mustOK(t, e)
					defer s.Close()
					mustOK(t, s.CreateBucket("b"))
					want := make([][]byte, len(source))
					for i, x := range source {
						if noise > 0 && i%noise == 0 {
							x = b4Body(7200+i, len(x))
						}
						want[i] = x
						_, e = s.PutObject("b", fmt.Sprintf("k%06d", i), x, "application/octet-stream", nil)
						mustOK(t, e)
					}
					s.sealSegments()
					if pruned {
						for i := 0; i < len(want); i += 13 {
							mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%06d", i)))
							want[i] = nil
						}
						k := 0
						prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&prune))
					}
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					live := rr.liveSet()
					usage := s.packUsagesLive(live)
					if len(usage) != 1 || !usage[0].rawCandidate() {
						t.Fatal("need exactly one actual raw source pack")
					}
					u := usage[0]
					for _, mode := range []uint8{0, 14} {
						old := newRawSampler(s.packSnap(), live, mode)
						tmp := newMA1439Sampler(s.packSnap(), live, mode)
						defer old.close()
						defer tmp.close()
						for _, limit := range []int64{0, 13000, 128 << 10, math.MaxInt64} {
							a, b := old.read, tmp.read
							x, e := old.saving(u, limit)
							y, g := tmp.saving(u, limit)
							if fmt.Sprint(e) != fmt.Sprint(g) || x != y || old.read-a != tmp.read-b {
								t.Fatalf("unmatched budget %d: %v %v / %v %v", limit, x, e, y, g)
							}
						}
						if mode != 0 || pruned || noise != 0 || testing.Short() {
							continue
						}
						for _, limit := range []int64{0, math.MaxInt64} {
							for r := 0; r < 5; r++ {
								for j := 0; j < 2; j++ {
									name, fn := "stock", old.saving
									if (r+j)%2 != 0 {
										name, fn = "scratch", tmp.saving
									}
									var pre, post runtime.MemStats
									runtime.ReadMemStats(&pre)
									start := time.Now()
									const n = 20
									for i := 0; i < n; i++ {
										_, e := fn(u, limit)
										if e != nil && (limit != 0 || e != errRawSampleBudget) {
											t.Fatal(e)
										}
									}
									elapsed := time.Since(start)
									runtime.ReadMemStats(&post)
									t.Logf("MA1439 pair=%d arm=%s mixed=%t limit=%d ns=%d bytes=%d allocs=%d", r, name, mixed, limit, elapsed.Nanoseconds()/n, (post.TotalAlloc-pre.TotalAlloc)/n, (post.Mallocs-pre.Mallocs)/n)
								}
							}
						}
					}
				})
			}
		}
	}
}
