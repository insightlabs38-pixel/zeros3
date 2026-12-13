package main

import (
	"fmt"
	"runtime"
	"sync"
)

func (s *Store) ma2697StockCodeBundleChunks(plan []bundleChunkDesc, want func(i int) bool, compress bool, emit func(i int, rec *bundleCodedChunk) error) error {
	type slot struct {
		rec   bundleCodedChunk
		err   error
		panic any
		done  chan struct{}
	}
	type job struct{ i, n int }
	ring := make([]slot, bundleExportInflight)
	free := make(chan struct{}, len(ring))
	for i := range ring {
		ring[i].done = make(chan struct{}, 1)
		free <- struct{}{}
	}
	jobs := make(chan job, len(ring))
	quit := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // dispatch wanted chunks in plan order, one free slot each
		defer wg.Done()
		defer close(jobs)
		n := 0
		for i := range plan {
			if !want(i) {
				continue
			}
			select {
			case <-free:
			case <-quit:
				return
			}
			jobs <- job{i, n}
			n++
		}
	}()
	for range min(max(runtime.GOMAXPROCS(0), 1), bundleExportMaxWorkers) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			comp := newCompressor(compress)
			h := &packHandles{scratch: true}
			defer h.close()
			for j := range jobs {
				sl := &ring[j.n%len(ring)]
				select {
				case <-quit: // stopped: settle the slot without reading
					sl.err = errBundleExportStopped
					sl.done <- struct{}{}
					continue
				default:
				}
				func() {
					defer func() { sl.panic = recover() }()
					sl.rec, sl.err = s.ma2697StockCodeBundleChunk(plan[j.i], comp, h, sl.rec.payload)
				}()
				sl.done <- struct{}{}
			}
		}()
	}
	err := func() error {
		n := 0
		for i := range plan {
			if !want(i) {
				if err := emit(i, nil); err != nil {
					return err
				}
				continue
			}
			sl := &ring[n%len(ring)]
			<-sl.done
			n++
			if sl.panic != nil {
				p := sl.panic
				close(quit)
				for range jobs { // workers stop taking jobs once quit drains them
				}
				wg.Wait()
				panic(p)
			}
			if sl.err != nil {
				return sl.err
			}
			if err := emit(i, &sl.rec); err != nil {
				return err
			}
			free <- struct{}{}
		}
		return nil
	}()
	if err != nil {
		close(quit)
	}
	wg.Wait()
	return err
}

func (s *Store) ma2697StockCodeBundleChunk(c bundleChunkDesc, comp *packCompressor, h *packHandles, buf []byte) (bundleCodedChunk, error) {
	data, _, err := s.casReadOrVirtualH(c.sha, h)
	if err != nil {
		return bundleCodedChunk{}, fmt.Errorf("bundle export: chunk %x: %w", c.sha, err)
	}
	if len(data) != int(c.length) {
		return bundleCodedChunk{}, bundleErr("chunk %x is %d bytes in the store but %d in its manifest", c.sha, len(data), c.length)
	}
	payload, codec := comp.encode(data)
	return bundleCodedChunk{payload: append(buf[:0], payload...), codec: codec}, nil
}
