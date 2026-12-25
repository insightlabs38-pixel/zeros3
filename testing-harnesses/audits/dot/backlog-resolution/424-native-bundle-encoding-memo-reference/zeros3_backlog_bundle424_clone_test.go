package main

import (
	"crypto/sha256"
	"encoding/binary"
	"io"
	"runtime"
	"slices"
	"sync"
)

func (s *Store) codeBundleChunks424(memo *bm424, plan []bundleChunkDesc, want func(i int) bool, compress bool, emit func(i int, rec *bundleCodedChunk) error, limit ...int) error {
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
	for range slices.Min(append(limit, max(runtime.GOMAXPROCS(0), 1), bundleExportMaxWorkers)) {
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
					sl.rec, sl.err = s.codeBundleChunk424(memo, plan[j.i], comp, h, sl.rec.payload)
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
func (s *Store) exportBundle424(memo *bm424, id string, w io.Writer, compress bool, limit ...int) (BundleStats, error) {
	sp, err := s.planBundleSnapshot(id)
	if err != nil {
		return BundleStats{}, err
	}
	d, frame, refs, plan, uniqueBytes := sp.d, sp.frame, sp.refs, sp.plan, sp.uniqueBytes

	st := bundleDescriptorStats(d, len(refs))
	st.Status, st.ChunkOccurrences, st.UniqueChunks, st.UniqueLogicalBytes = "exported", sp.occurrences, int64(len(plan)), uniqueBytes

	hw := &bundleHashWriter{w: w, h: sha256.New()}
	hdr := make([]byte, bundleHeaderSize)
	copy(hdr, bundleMagic)
	binary.BigEndian.PutUint16(hdr[8:], bundleFormatVersion)
	binary.BigEndian.PutUint32(hdr[12:], uint32(len(frame)))
	binary.BigEndian.PutUint32(hdr[16:], uint32(len(refs)))
	binary.BigEndian.PutUint64(hdr[20:], uint64(len(plan)))
	binary.BigEndian.PutUint64(hdr[28:], uint64(uniqueBytes))
	if _, err := hw.Write(hdr); err != nil {
		return BundleStats{}, err
	}
	if _, err := hw.Write(frame); err != nil {
		return BundleStats{}, err
	}
	if err := s.writeBundleManifestRecords(hw, refs); err != nil {
		return BundleStats{}, err
	}
	rec := make([]byte, bundleChunkHdr)
	err = s.codeBundleChunks424(memo, plan, func(int) bool { return true }, compress, func(i int, c *bundleCodedChunk) error {
		if err := writeBundleChunkRecord(hw, rec, plan[i], c.payload, c.codec); err != nil {
			return err
		}
		st.StoredPayloadBytes += int64(len(c.payload))
		if c.codec == bundleCodecDeflate {
			st.CompressedRecords++
		} else {
			st.RawRecords++
		}
		return nil
	}, limit...)
	if err != nil {
		return BundleStats{}, err
	}
	foot := make([]byte, 32)
	copy(foot, bundleFooterMagic)
	binary.BigEndian.PutUint64(foot[8:], uint64(st.StoredPayloadBytes))
	binary.BigEndian.PutUint64(foot[16:], uint64(st.RawRecords))
	binary.BigEndian.PutUint64(foot[24:], uint64(st.CompressedRecords))
	if _, err := hw.Write(foot); err != nil {
		return BundleStats{}, err
	}
	if _, err := w.Write(hw.h.Sum(nil)); err != nil {
		return BundleStats{}, err
	}
	st.BundleBytes = hw.n + sha256.Size
	st.finish()
	return st, nil
}
