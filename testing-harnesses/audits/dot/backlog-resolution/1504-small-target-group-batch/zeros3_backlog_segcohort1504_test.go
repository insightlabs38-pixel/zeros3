package main

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestBacklogSegCohort1504(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	old, oldLimit := segTargetBytes, segTargetBatchLimit
	defer func() { segTargetBytes, segTargetBatchLimit = old, oldLimit }()
	body := func(i int) []byte { off := (i*23831 + 127) % (len(raw) - (256 << 10)); return raw[off : off+(256<<10)] }
	for _, target := range []int64{1 << 20, 2 << 20} {
		for _, workers := range []int{8, 32} {
			budget := int64(2 << 20)
			for rep := 0; rep < 2; rep++ {
				for _, candidate := range []bool{rep%2 == 1, rep%2 == 0} {
					t.Run(fmt.Sprintf("target%d-workers%d-rep%d-%t", target>>20, workers, rep, candidate), func(t *testing.T) {
						segTargetBytes = target
						segTargetBatchLimit = candidate
						dir := t.TempDir()
						s, e := openStoreWith(dir, true, true, true)
						if e != nil {
							t.Fatal(e)
						}
						defer func() {
							if s != nil {
								s.Close()
							}
						}()
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						at := time.Now()
						var wg sync.WaitGroup
						var lats [96]float64
						batches0 := s.segs.nBatches.Load()
						work := make(chan int)
						errs := make(chan error, 96)
						for w := 0; w < workers; w++ {
							wg.Add(1)
							go func() {
								defer wg.Done()
								for i := range work {
									startOne := time.Now()
									if _, e := s.PutObject("b", fmt.Sprintf("k%03d", i), body(i), "", nil); e != nil {
										errs <- e
									}
									lats[i] = float64(time.Since(startOne).Microseconds()) / 1e3

								}
							}()
						}
						for i := 0; i < 96; i++ {
							work <- i
						}
						close(work)
						wg.Wait()
						close(errs)
						for e := range errs {
							t.Fatal(e)
						}

						s.sealSegments()
						ingest := time.Since(at)
						sort.Float64s(lats[:])
						batches := s.segs.nBatches.Load() - batches0
						count, physical, maxPack, oversize := func() (int, int64, int64, int) {
							n := 0
							var b, m int64
							x := 0
							st := s.packSnap()
							for i, p := range st.packs {
								if p.open || st.isGone(uint32(i)) {
									continue
								}
								n++
								b += p.size
								m = max(m, p.size)
								if p.size > budget {
									x++
								}
							}
							return n, b, m, x
						}()
						for i := 0; i < 96; i++ {
							if i%4 != 0 {
								if e = s.DeleteObject("b", fmt.Sprintf("k%03d", i)); e != nil {
									t.Fatal(e)
								}
							}
						}
						s.maintPruneHistory(0)
						initial := s.packSnap()
						oldIDs := map[string]bool{}
						for i, p := range initial.packs {
							if !p.open && !initial.isGone(uint32(i)) {
								oldIDs[p.id] = true
							}
						}
						var gross, write, source int64
						var retired, passes int
						var ms int64
						for j := 0; j < 24; j++ {
							o := defaultMaintOptions()
							o.MaxRewriteBytes = budget
							o.MaxStageBytes = 3 << 20
							o.MaxLivePercent = 80
							o.RecompressRaw = false
							at := time.Now()
							r, e := s.maintainOnline(t.Context(), o)
							ms += time.Since(at).Microseconds()
							if e != nil || !r.LiveSetOK || len(r.Issues) != 0 {
								t.Fatal("native maintain", e, r)
							}
							gross += r.BytesReclaimed
							write += r.BytesWritten
							source += r.RewriteSourceBytes
							retired += r.PacksRetired
							passes++
							if r.PacksRetired == 0 {
								break
							}
						}
						after := s.packSnap()
						var finalBytes int64
						finalCount, original := 0, 0
						for i, p := range after.packs {
							if p.open || after.isGone(uint32(i)) {
								continue
							}
							finalCount++
							finalBytes += p.size
							if oldIDs[p.id] {
								original++
							}
						}
						for i := 0; i < 96; i++ {
							if i%4 == 0 {
								_, b, e := s.GetObject("b", fmt.Sprintf("k%03d", i))
								if e != nil || !bytes.Equal(b, body(i)) {
									t.Fatal("exact", i, e)
								}
							}
						}
						v, e := s.Verify(true)
						if e != nil || !v.OK() {
							t.Fatal("deep", e, v.Issues)
						}
						t.Logf("segcohort1504 target=%d budget=%d workers=%d candidate=%t rep=%d batches=%d p95_ms=%.3f ingest_ms=%.2f initial=%d physical=%d max=%d oversized=%d passes=%d maintenance_ms=%.2f gross=%d write=%d source=%d retired=%d original=%d final=%d final_bytes=%d net=%d", target, budget, workers, candidate, rep, batches, lats[91], float64(ingest.Microseconds())/1e3, count, physical, maxPack, oversize, passes, float64(ms)/1e3, gross, write, source, retired, original, finalCount, finalBytes, physical-finalBytes)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						v, e = s.Verify(true)
						if e != nil || !v.OK() {
							t.Fatal("reopen", e, v.Issues)
						}
					})
				}
			}
		}
	}
}
