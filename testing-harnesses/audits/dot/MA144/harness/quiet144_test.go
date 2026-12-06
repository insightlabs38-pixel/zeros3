package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

func (s *Store) copyAtTierLegacy144(sum [32]byte, t tier, skip map[int32]bool, h *packHandles) error {
	st := s.packSnap()
	var locs [4]packLoc
	var first error
	for _, loc := range st.appendLocs(locs[:0], sum) {
		if loc.tier != t || skip[loc.pack] {
			continue
		}
		_, err := st.readPackedH(sum, loc, h)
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

func TestMA144WideControl(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	var keys [][32]byte
	for i := 0; i < 4; i++ {
		block, _ := fixture144(t, s, 1000*i, 24, maxPackedChunkBytes, "blocked")
		keys = append(keys, block...)
	}
	es := make([]error, len(keys))
	for _, gc := range []int{73, -1} {
		oldg := debug.SetGCPercent(gc)
		for i := 0; i < 16; i++ {
			for j := 0; j < 2; j++ {
				guard := (j+i)%2 != 0
				f := s.copyAtTierLegacy144
				if guard {
					f = s.copyAtTierH
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				parallelForState(len(keys), 2, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
					func(h *packHandles, k int) { es[k] = f(keys[k], tierWarm, nil, h) })
				t1 := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				for _, err := range es {
					mustOK(t, err)
				}
				fmt.Printf("WIDE144\t%d\t%d\t%t\t%d\t%d\n", gc, i, guard, t1, b.TotalAlloc-a.TotalAlloc)
			}
		}
		debug.SetGCPercent(oldg)
	}
}
