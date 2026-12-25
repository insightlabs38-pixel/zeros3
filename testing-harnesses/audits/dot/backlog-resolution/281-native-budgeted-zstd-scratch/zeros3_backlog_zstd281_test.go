package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogZstd281Scratch(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_235_ROOT")
	for _, name := range []string{"source-default.zst", "source-race-1024.zst"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name))
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.repEnsure()
			b := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer b.close()
			b.sink.Abort()
			b.src.mem = make(map[[32]byte][]byte)
			b.sink = b.newSink()
			b.depth = 1
			b.seek = true
			b.canon = &repCanon{}
			defer b.canon.close()
			rep, e := b.encodeZstd(bytes.NewReader(raw), int64(len(raw)))
			if e != nil {
				t.Fatal(e)
			}
			id, e := b.finishRep(rep)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.flush(); e != nil {
				t.Fatal(e)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal("native full proof", e)
			}
			b.env.Cache = newRepReadCache(repReadCacheBytes)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			sk, e := repSeekerOf(c)
			if e != nil || sk == nil {
				t.Fatal("native seek", e)
			}
			z, ok := sk.(*zsSeek)
			if !ok {
				t.Fatal("native zstd seek")
			}
			var queries []zsSeg
			for _, q := range z.segs {
				if q.block >= 0 && z.s.Frames[q.frame].Blocks[q.block].Model && q.off >= int64(len(raw))/4 {
					queries = append(queries, q)
				}
			}
			if len(queries) < 4 {
				t.Fatal("native modeled blocks", len(queries))
			}
			r := rand.New(rand.NewPCG(279, 5))
			qs := make([]zsSeg, 12)
			for i := range qs {
				qs[i] = queries[r.IntN(len(queries))]
			}
			read := func(c *repCall, i int) error {
				q := qs[i]
				off := q.off
				if i%2 == 1 {
					off += q.n / 2
				}
				n := min(int64(4096), int64(len(raw))-off)
				var out bytes.Buffer
				e := z.readRange(c, off, n, &out)
				if e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
					return fmt.Errorf("range %d: %v", i, e)
				}
				return nil
			}
			for repN := 0; repN < 3; repN++ {
				for j := 0; j < 2; j++ {
					large := (j+repN)%2 == 1
					budget := int64(8 << 20)
					if large {
						budget = repReadCacheBytes
					}
					cache := newRepReadCache(budget)
					b.env.Cache = cache
					c := b.env.call(id, rep, 1, nil, io.Discard)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var peak int64
					for i := range qs {
						if e := read(c, i); e != nil {
							t.Fatal(e)
						}
						cache.mu.Lock()
						charge, cost := cache.zsScratchCost, cache.cost
						cache.mu.Unlock()
						if charge > budget/3 || cost > budget || !large && charge != 0 {
							t.Fatal("scratch budget", charge, cost, budget)
						}
						peak = max(peak, charge)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					if large && peak == 0 {
						t.Fatal("native scratch never admitted")
					}
					t.Logf("family=%s large=%t rep=%d actual_range_wall=%s allocation=%d objects=%d peak_idle_charge=%d", name, large, repN, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, peak)
					cache.purge()
				}
			}
			cache := newRepReadCache(repReadCacheBytes)
			b.env.Cache = cache
			c = b.env.call(id, rep, 1, nil, io.Discard)
			// Produce a real scratch entry through exact native range serving.
			for i := range qs {
				if e := read(c, i); e != nil {
					t.Fatal(e)
				}
				cache.mu.Lock()
				ok := cache.zsScratch != nil
				cache.mu.Unlock()
				if ok {
					break
				}
			}
			cache.mu.Lock()
			m := cache.zsScratch
			charge := cache.zsScratchCost
			initialCost := cache.cost
			cache.mu.Unlock()
			if m == nil {
				t.Fatal("missing actual idle workspace")
			}
			// Checkout removes the charged idle entry and uses exclusive ownership.
			span := min(m.window, max(0, int64(len(m.prev))-2*repZSmaxBlock))
			loan := zsScratchLoan{cache: cache}
			if got := loan.acquire(m.window, span); got != m {
				t.Fatal("shape checkout")
			}
			cache.mu.Lock()
			if cache.zsScratch != nil || cache.cost != initialCost-charge {
				cache.mu.Unlock()
				t.Fatal("checkout budget")
			}
			cache.mu.Unlock()
			// Purge while a worker owns the scratch; stale loan cannot repopulate.
			cache.purge()
			loan.release()
			cache.mu.Lock()
			if cache.zsScratch != nil || cache.cost != 0 {
				cache.mu.Unlock()
				t.Fatal("purged loan repopulated")
			}
			cache.mu.Unlock()
			for i := range qs {
				if e := read(c, i); e != nil {
					t.Fatal(e)
				}
				cache.mu.Lock()
				ok := cache.zsScratch != nil
				cache.mu.Unlock()
				if ok {
					break
				}
			}
			cache.mu.Lock()
			charge = cache.zsScratchCost
			cache.mu.Unlock()
			if charge == 0 {
				t.Fatal("scratch not admitted again")
			}
			// Real accounted immutable cache pressure; scratch must go first and
			// cannot displace the existing immutable entries to be readmitted.
			const cost = int64(24 << 20)
			for i := 0; i < 4; i++ {
				data := make([]byte, cost)
				data[0] = byte(i)
				key := sha256.Sum256([]byte(fmt.Sprint("pressure", i)))
				cache.putDerived(key, data, cost)
			}
			cache.mu.Lock()
			if cache.zsScratch != nil || cache.cost > cache.max {
				cache.mu.Unlock()
				t.Fatal("pressure did not evict scratch first")
			}
			cache.mu.Unlock()
			cache.purge()
			var wg sync.WaitGroup
			for w := 0; w < 2; w++ {
				wg.Add(1)
				go func(w int) {
					defer wg.Done()
					src := s.newRepSource(b.descs, nil)
					src.mem = b.src.mem
					defer src.close()
					env := *b.env
					env.Src = src
					env.Cache = cache
					cc := env.call(id, rep, 1, nil, io.Discard)
					for i := 0; i < 4; i++ {
						if e := read(cc, w*4+i); e != nil {
							t.Error(e)
							return
						}
					}
				}(w)
			}
			wg.Wait()
			cache.mu.Lock()
			costNow := cache.cost
			cache.mu.Unlock()
			if costNow > cache.max {
				t.Fatal("concurrent cache over budget")
			}
			cache.purge()
		})
	}
}
