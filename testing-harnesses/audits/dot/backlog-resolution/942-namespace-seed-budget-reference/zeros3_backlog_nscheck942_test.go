package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

func (g *nsGen) check942(seedBytes int64) error {
	obj, hist := g.tables()
	type job struct {
		t *nsTable
		i int
	}
	jobs := make(chan job, 64)
	go func() {
		defer close(jobs)
		for _, t := range []*nsTable{obj, hist} {
			for i := range t.pages() {
				jobs <- job{t, i}
			}
		}
	}()
	var bad atomic.Bool
	var wg sync.WaitGroup
	workers := min(runtime.GOMAXPROCS(0), 8)
	// DF77: the pages check reads and validates are what an adopting open
	// reads next (suffix replay, first lookups and listings). They seed the
	// page cache, within its byte budget, instead of being read, checksummed
	// and validated a second time on demand.
	var seed atomic.Int64
	if g.cache != nil {
		seed.Store(min(seedBytes, g.cache.limit*int64(len(g.cache.shards))))
	}
	errs := make([]error, workers)
	rows := make([][2]int, workers)            // object and history rows seen
	buckets := make([]map[string]int, workers) // object rows per bucket
	for w := range errs {
		buckets[w] = map[string]int{}
		wg.Go(func() {
			var buf, scratch []byte
			for j := range jobs {
				if bad.Load() {
					continue
				}
				var err error
				var n int
				if buf, err = j.t.readPage(j.i, buf); err == nil {
					n, err = nsCheckRows(buf, j.t.hist, g.strs, &scratch, buckets[w])
				}
				if err != nil {
					errs[w] = err
					bad.Store(true)
				} else if seed.Add(-int64(len(buf))) >= 0 {
					g.cache.put(nsPageKey{g.id, uint32(j.i), j.t.hist}, buf)
					buf = nil // the cache owns it now
				}
				rows[w][btoi(j.t.hist)] += n
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var total [2]int
	count := map[string]int{}
	for w := range workers {
		total[0], total[1] = total[0]+rows[w][0], total[1]+rows[w][1]
		for b, n := range buckets[w] {
			count[b] += n
		}
	}
	if total[0] != obj.dir.Rows || total[1] != hist.dir.Rows {
		return errors.New("namespace generation: row counts disagree with the pages")
	}
	for _, b := range g.meta.Buckets {
		if count[b.Name] != b.Count {
			return fmt.Errorf("namespace generation: bucket %q has %d rows, the trailer says %d", b.Name, count[b.Name], b.Count)
		}
		delete(count, b.Name)
	}
	if len(count) != 0 {
		return errors.New("namespace generation: rows for an unknown bucket")
	}
	return nil
}
