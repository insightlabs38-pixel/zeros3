package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func (st *packState) readPackedLegacy147(sum [32]byte, loc packLoc, h *packHandles, tr *packTrace, deferRawHash bool, proof *packProofScratch) ([]byte, error) {
	if int(loc.pack) >= len(st.packs) {
		return nil, fmt.Errorf("pack: locator for chunk %x is from a replaced pack set", sum)
	}
	var f *packFile
	var err error
	if h != nil {
		f, err = h.open(st, loc.pack)
	} else if f, err = openPack(st.packs[loc.pack].path); err == nil {
		defer f.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}
	var t0 time.Time
	if tr != nil && tr.OnRecord != nil {
		t0 = time.Now()
	}
	size := packRecordHeaderSize + int(loc.stored)
	var buf []byte
	if proof == nil {
		buf = make([]byte, size)
	} else {
		buf = packProofBuffer(&proof.stored, size, packRecordHeaderSize)
	}
	if _, err := f.ReadAt(buf, int64(loc.off)-packRecordHeaderSize); err != nil {
		h.close()
		return nil, fmt.Errorf("pack: reading chunk %x: %w", sum, err)
	}
	if !t0.IsZero() {
		t1 := time.Now()
		defer func() {
			tr.OnRecord(&sum, loc.pack, int64(loc.off), loc.stored, loc.logical, loc.codec, int64(t1.Sub(t0)), int64(time.Since(t1)))
		}()
	}
	var want [packRecordHeaderSize]byte
	putPackRecordHeader(want[:], packEntry{sha: sum, stored: loc.stored, logical: loc.logical, codec: loc.codec})
	if [packRecordHeaderSize]byte(buf[:packRecordHeaderSize]) != want && !f.refetch(buf, int64(loc.off)-packRecordHeaderSize, func() bool {
		return [packRecordHeaderSize]byte(buf[:packRecordHeaderSize]) == want
	}) {
		return nil, fmt.Errorf("pack: record header for chunk %x disagrees with the index", sum)
	}
	if deferRawHash && loc.codec == packCodecRaw {
		return buf[packRecordHeaderSize:], nil // only a private pack builder may consume these bytes
	}
	// Maintenance and verification read through handles and also prove a blocked record's table.
	var work []byte
	if proof != nil && (isBlockedCodec(loc.codec) || loc.codec == packCodecDeflate || loc.codec == packCodecPreset) &&
		loc.logical <= packProofScratchLimit && checkPackLengths(loc.codec, loc.stored, loc.logical) == nil {
		work = packProofBuffer(&proof.decoded, int(loc.logical), 0)
	}
	data, err := decodePackPayloadD(loc.codec, buf[packRecordHeaderSize:], loc.logical, sum, work, st.dictFor(loc.pack), h != nil)
	if err != nil && f.refetch(buf, int64(loc.off)-packRecordHeaderSize, func() bool {
		data, err = decodePackPayloadD(loc.codec, buf[packRecordHeaderSize:], loc.logical, sum, work, st.dictFor(loc.pack), h != nil)
		return err == nil
	}) {
		err = nil
	}
	if err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}
	if proof != nil {
		return nil, nil
	}
	return data, nil
}

func (s *Store) copyAtTierLegacy147(sum [32]byte, t tier, skip map[int32]bool, h *packHandles) error {
	st := s.packSnap()
	var locs [4]packLoc
	var first error
	for _, loc := range st.appendLocs(locs[:0], sum) {
		if loc.tier != t || skip[loc.pack] {
			continue
		}
		var work *packProofScratch
		if h != nil && loc.logical <= packProofScratchLimit {
			if h.proof == nil {
				h.proof = &packProofScratch{}
			}
			work = h.proof
		}
		_, err := st.readPackedLegacy147(sum, loc, h, nil, false, work)
		if err == nil {
			return nil
		}
		if first == nil {
			first = err
		}
	}
	if t == tierHot {
		if looseProof142(s.chunkPath(sum), sum, h) {
			return nil
		}
	}
	if first != nil {
		return first
	}
	return fmt.Errorf("no valid %s copy of chunk %x", t, sum)
}

func TestMA147SmallControl(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	must147(t, e)
	defer s.Close()
	var keys [][32]byte
	for p := 0; p < 4; p++ {
		keys = append(keys, native147Fixture(t, s, tierWarm, 65536, 14, false, p*1000, 24)...)
	}
	es := make([]error, len(keys))
	for _, g := range []int{73, -1} {
		old := debug.SetGCPercent(g)
		for i := 0; i < 14; i++ {
			for j := 0; j < 2; j++ {
				candidate := (i+j)%2 != 0
				f := s.copyAtTierLegacy147
				if candidate {
					f = s.copyAtTierH
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				parallelForState(len(keys), 2, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
					func(h *packHandles, k int) { es[k] = f(keys[k], tierWarm, nil, h) })
				us := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				for _, e := range es {
					must147(t, e)
				}
				fmt.Printf("SMALL147\t%d\t%d\t%t\t%d\t%d\n", g, i, candidate, b.TotalAlloc-a.TotalAlloc, us)
			}
		}
		debug.SetGCPercent(old)
	}
}
