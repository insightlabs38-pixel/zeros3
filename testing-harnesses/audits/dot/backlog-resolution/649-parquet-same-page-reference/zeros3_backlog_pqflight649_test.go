package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func cpu649() time.Duration {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

type flight649 struct {
	mu                 sync.Mutex
	active             map[int]chan struct{}
	leaders, followers atomic.Int64
}

func (f *flight649) run(si int, eligible bool, work func() error) error {
	if !eligible {
		return work()
	}
	f.mu.Lock()
	if wait, ok := f.active[si]; ok {
		f.followers.Add(1)
		f.mu.Unlock()
		<-wait
		// Use the existing native reader. If leader failed, or its page was not
		// retained, this follower independently replays and verifies its own getter.
		return work()
	}
	wait := make(chan struct{})
	f.active[si] = wait
	f.leaders.Add(1)
	f.mu.Unlock()
	defer func() { f.mu.Lock(); delete(f.active, si); close(wait); f.mu.Unlock() }()
	return work()
}
func TestBacklogParquetSamePageFlight649(t *testing.T) {
	for _, name := range []string{"large-brotli", "mixed", "large-lz4"} {
		t.Run(name, func(t *testing.T) {
			original, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_649_PQ"), name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comps := map[repPQID][]byte{}
			recipe, _, st, e := repPQEncode(bytes.NewReader(original), int64(len(original)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("component conflict")
				}
				comps[id] = bytes.Clone(b)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			get0 := func(id repPQID) ([]byte, error) {
				b, ok := comps[id]
				if !ok || sha256.Sum256(b) != [32]byte(id) {
					return nil, fmt.Errorf("exact component identity")
				}
				return b, nil
			}
			var full bytes.Buffer
			if e = repPQDecode(&full, recipe, get0, lim); e != nil || !bytes.Equal(full.Bytes(), original) {
				t.Fatal("native complete original Parquet", e)
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			var pages []int
			for si, s := range rec.Segs {
				if (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard && s.Total >= 1024 {
					pages = append(pages, si)
				}
			}
			if len(pages) < 8 {
				t.Fatalf("actual hard pages %d", len(pages))
			}
			t.Logf("native_source file=%s sha=%x native_logical_pages=%d eligible_hard_pages=%d", name, sha256.Sum256(original), st.LogicalPages, len(pages))
			for _, workers := range []string{"1", "4"} {
				t.Run("workers="+workers, func(t *testing.T) {
					t.Setenv("ZEROS3_PQ_WORKERS", workers)
					for _, p := range []struct {
						name           string
						clients, pages int
						full           bool
					}{{"same8", 8, 1, false}, {"same16", 16, 1, false}, {"two16", 16, 2, false}, {"distinct8", 8, 8, false}, {"full8", 8, 1, true}} {
						t.Run(p.name, func(t *testing.T) {
							for round := 0; round < 3; round++ {
								for j := 0; j < 2; j++ {
									arm := (round + j) % 2
									cache := newRepReadCache(96 << 20)
									memo := &repPQpageMemo{cache: cache, id: sha256.Sum256(recipe)}
									f := &flight649{active: map[int]chan struct{}{}}
									var gets, fetchBytes atomic.Int64
									getter := func(id repPQID) ([]byte, error) {
										b, e := get0(id)
										gets.Add(1)
										fetchBytes.Add(int64(len(b)))
										return b, e
									}
									var wg, ready sync.WaitGroup
									errs := make([]error, p.clients)
									start := make(chan struct{})
									for i := range errs {
										wg.Add(1)
										ready.Add(1)
										go func(i int) {
											defer wg.Done()
											si := pages[i%p.pages]
											seg := rec.Segs[si]
											n := min(int64(512), seg.Total/2)
											off := seg.Off + int64(i*173)%(seg.Total-n)
											if p.full {
												off = seg.Off
												n = seg.Total
											}
											work := func() error {
												var out bytes.Buffer
												_, e := repPQdecodeRangeMemo(&out, rec, getter, off, n, lim, memo)
												if e != nil {
													return e
												}
												if !bytes.Equal(out.Bytes(), original[off:off+n]) {
													return fmt.Errorf("exact original range %d/%d", off, n)
												}
												return nil
											}
											ready.Done()
											<-start
											if arm == 0 {
												errs[i] = work()
											} else {
												errs[i] = f.run(si, !p.full && seg.Total+repPQpageMemoCost <= cache.max/4, work)
											}
										}(i)
									}
									ready.Wait()
									runtime.GC()
									var a, b runtime.MemStats
									runtime.ReadMemStats(&a)
									cpu, begin := cpu649(), time.Now()
									close(start)
									wg.Wait()
									used, wall := cpu649()-cpu, time.Since(begin)
									runtime.ReadMemStats(&b)
									for _, e := range errs {
										if e != nil {
											t.Fatal(e)
										}
									}
									cache.mu.Lock()
									cost := cache.cost
									cache.mu.Unlock()
									t.Logf("same_page_reference file=%s workers=%s profile=%s arm=%d round=%d queries=%d getter_calls=%d fetched_bytes=%d leaders=%d followers=%d cache_cost=%d cpu=%s wall=%s allocation=%d", name, workers, p.name, arm, round, p.clients, gets.Load(), fetchBytes.Load(), f.leaders.Load(), f.followers.Load(), cost, used, wall, b.TotalAlloc-a.TotalAlloc)
								}
							}
						})
					}
				})
			}
		})
	}
}
