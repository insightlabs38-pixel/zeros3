package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func servedDigest1117(s *Store, key string) ([32]byte, error) {
	e, sm, err := s.headServed("b", key)
	if err != nil {
		return [32]byte{}, err
	}
	r := s.openServedReader(sm, byteRange{0, e.size - 1})
	defer r.close()
	h := sha256.New()
	for {
		b, err := r.next()
		if len(b) > 0 {
			h.Write(b)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return [32]byte{}, err
		}
	}
	return [32]byte(h.Sum(nil)), nil
}
func cached1117(s *Store) (c, m int) {
	for i := range s.ccache.shards {
		sh := &s.ccache.shards[i]
		sh.mu.RLock()
		c += len(sh.m)
		sh.mu.RUnlock()
	}
	for i := range s.mcache.shards {
		sh := &s.mcache.shards[i]
		sh.mu.RLock()
		m += len(sh.m)
		sh.mu.RUnlock()
	}
	return
}
func TestBacklogNoopPrune1117(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1117_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, count := range []int{8, 64, 256} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := make([][32]byte, count)
			for i := range want {
				off := (i * 71471) % (len(src) - (64 << 10))
				data := src[off : off+(64<<10)]
				want[i] = sha256.Sum256(data)
				if _, e = s.PutObject("b", fmt.Sprintf("hot/%04d", i), data, "", nil); e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < 8; i++ {
				off := i * 65536
				if _, e = s.PutObject("b", "history", src[off:off+65536], "", nil); e != nil {
					t.Fatal(e)
				}
			}
			check := func(i int) error {
				got, e := servedDigest1117(s, fmt.Sprintf("hot/%04d", i))
				if e != nil || got != want[i] {
					return fmt.Errorf("served identity %d: %v", i, e)
				}
				return nil
			}
			for warm := 0; warm < 3; warm++ {
				for i := range want {
					if e = check(i); e != nil {
						t.Fatal(e)
					}
				}
			}
			c, m := cached1117(s)
			if m == 0 {
				t.Fatal("cache fixture empty", c, m)
			}
			keep := 100
			p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "history", KeepLast: &keep})
			if e != nil || len(p.Versions) != 0 {
				t.Fatal("no-op plan", e, len(p.Versions))
			}
			for trial := 0; trial < 4; trial++ {
				for j := 0; j < 2; j++ {
					mode := (j + trial) % 2
					for i := range want {
						if e = check(i); e != nil {
							t.Fatal(e)
						}
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var ns int64
					epoch := s.replayCacheEpoch.Load()
					for i := 0; i < 64; i++ {
						if mode == 1 {
							q := p
							st := time.Now()
							if e = s.ApplyHistoryPrune(&q); e != nil || !q.Applied || q.VersionsPruned != 0 {
								t.Fatal("no-op", e)
							}
							ns += time.Since(st).Nanoseconds()
						}
						if e = check(i % count); e != nil {
							t.Fatal(e)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					c1, m1 := cached1117(s)
					t.Logf("noopprune1117 count=%d trial=%d mode=%d ops=64 combined_wall_ns=%d prune_ns=%d alloc=%d chunks=%d manifests=%d epoch_delta=%d", count, trial, mode, elapsed.Nanoseconds(), ns, b.TotalAlloc-a.TotalAlloc, c1, m1, s.replayCacheEpoch.Load()-epoch)
				}
			}
			// Healthy local concurrent readers of unrelated immutable keys. No skipped purges.
			var wg sync.WaitGroup
			var reads atomic.Int64
			errs := make(chan error, 4)
			stop := make(chan struct{})
			for g := 0; g < 4; g++ {
				wg.Add(1)
				go func(g int) {
					defer wg.Done()
					for i := 0; ; i++ {
						select {
						case <-stop:
							return
						default:
						}
						if e := check((g + i) % count); e != nil {
							errs <- e
							return
						}
						reads.Add(1)
					}
				}(g)
			}
			for i := 0; i < 32; i++ {
				q := p
				if e = s.ApplyHistoryPrune(&q); e != nil {
					close(stop)
					wg.Wait()
					t.Fatal(e)
				}
			}
			before := reads.Load()
			zero := 0
			real, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "history", KeepLast: &zero})
			if e != nil || len(real.Versions) == 0 {
				close(stop)
				wg.Wait()
				t.Fatal("real prune plan", e)
			}
			at := time.Now()
			if e = s.ApplyHistoryPrune(&real); e != nil {
				close(stop)
				wg.Wait()
				t.Fatal(e)
			}
			rr, e := s.reachabilityScan(false, nil)
			if e != nil || !rr.OK() {
				close(stop)
				wg.Wait()
				t.Fatal("reachability", e)
			}
			if _, e = s.compact(rr.ReferencedChunks, compactOptions{TargetBytes: 256 << 10, MinBytes: 32 << 10}); e != nil {
				close(stop)
				wg.Wait()
				t.Fatal("compact", e)
			}
			duration := time.Since(at)
			close(stop)
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Fatal(e)
			}
			if reads.Load() == 0 {
				t.Fatal("no overlap")
			}
			for i := range want {
				if e = check(i); e != nil {
					t.Fatal(e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
			t.Logf("noopprune1117 count=%d initial_chunks=%d initial_manifests=%d concurrent_reads=%d reads_during_real_prune_compact=%d real_pruned=%d real_compact_ns=%d", count, c, m, reads.Load(), reads.Load()-before, real.VersionsPruned, duration.Nanoseconds())
		})
	}
}
