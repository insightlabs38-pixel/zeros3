package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestBacklogRepCache346(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures/ersst-sst-dev-4-180.bin"))
	if e != nil || len(raw) < 2<<20 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 64
	var bodies [][]byte
	var starts []int64
	for i := 0; i < n; i++ {
		a := (i * 17341 % (len(raw) - (128 << 10))) &^ 3
		b := (i * 27183 % (len(raw) - (128 << 10))) &^ 3
		p := r342Safe(raw[a:a+(64<<10)], raw[b:b+(64<<10)], "F32", 4)
		// Controlled wrappers with actual source data. Some underlying tensor
		// contents can share; every root must be a native representation.
		ent, e := r342Put(s, "b", fmt.Sprintf("v/%d", i), p)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.loadRepRoot(ent.manifestUUID); e != nil {
			t.Fatal("native root", i, e)
		}
		spans, e := repModelLayout(bytes.NewReader(p), int64(len(p)))
		if e != nil {
			t.Fatal(e)
		}
		var start int64 = -1
		for _, q := range spans {
			if q.name == "stable" {
				start = q.begin
				break
			}
		}
		if start < 0 {
			t.Fatal("stable tensor span")
		}
		starts = append(starts, start)
		bodies = append(bodies, p)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	s.SetWindowCache(0)
	t.Logf("native reference struct bytes rep=%d derived=%d root=%d", unsafe.Sizeof(repCacheRep{}), unsafe.Sizeof(repCacheDerived{}), unsafe.Sizeof(repCacheRoot{}))
	for _, budget := range []int64{64 << 10, 256 << 10, 96 << 20} {
		for _, mode := range []string{"scan", "mixed-hot"} {
			for rep := 0; rep < 2; rep++ {
				for a := 0; a < 2; a++ {
					second := (rep+a)%2 == 1
					t.Run(fmt.Sprintf("%d/%s/%d/%v", budget, mode, rep, second), func(t *testing.T) {
						backlogSecond346 = second
						defer func() { backlogSecond346 = false }()
						s.purgeReadCaches()
						cache := newRepReadCache(budget)
						s.rep.rc.Store(cache)
						type req struct {
							key int
							off int64
						}
						trace := make([]req, 384)
						for i := range trace {
							k := i % n
							if mode == "mixed-hot" {
								if i%2 == 0 {
									k = (i / 2) % 4
								} else {
									k = 4 + (i/2)%60
								}
							}
							trace[i] = req{k, starts[k] + int64((i*5003)%(60<<10))}
						}
						runtime.GC()
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						repBefore, fallBefore := s.rep.rangeReads.Load(), s.rep.fallbacks.Load()
						cpu0 := r342CPU()
						at := time.Now()
						for _, x := range trace {
							_, m, e := s.headServed("b", fmt.Sprintf("v/%d", x.key))
							if e != nil {
								t.Fatal(e)
							}
							got, e := s.readServedRange(m, x.off, x.off+4096)
							if e != nil || !bytes.Equal(got, bodies[x.key][x.off:x.off+4096]) {
								t.Fatal("exact native representation range", x, e)
							}
						}
						dur := time.Since(at)
						cpu := r342CPU() - cpu0
						runtime.ReadMemStats(&a)
						if got := s.rep.rangeReads.Load() - repBefore; got != int64(len(trace)) || s.rep.fallbacks.Load() != fallBefore {
							t.Fatal("native path count", got, s.rep.fallbacks.Load()-fallBefore)
						}
						cache.mu.Lock()
						cost := cache.cost
						resident := len(cache.reps) + len(cache.derived) + len(cache.roots)
						orderLen := len(cache.order)
						cache.mu.Unlock()
						if cost > budget {
							t.Fatal("cache budget", cost, budget)
						}
						t.Logf("budget=%d mode=%s rep=%d second=%v reads=%d hits=%d misses=%d resident=%d charged=%d queue=%d cpu=%s wall=%s alloc=%d", budget, mode, rep, second, len(trace), cache.hits.Load(), cache.misses.Load(), resident, cost, orderLen, cpu, dur, a.TotalAlloc-b.TotalAlloc)
					})
				}
			}
		}
	}
	backlogSecond346 = false
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
}
