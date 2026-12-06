package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"testing"
	"time"
)

func (s *Store) casReadLegacy145(sum [32]byte, skip map[int32]bool, h *packHandles) ([]byte, error) {
	if s.chunkRetired(sum) {
		return nil, &fs.PathError{Op: "open", Path: s.chunkPath(sum), Err: fs.ErrNotExist}
	}
	var packErr, looseErr error
	var looseData []byte
	looseDone := false
	// A loose chunk is hot, so it is tried before the first warm or cold
	// packed copy; otherwise it follows the hot packed copies.
	loose := func() bool {
		if looseDone {
			return false
		}
		looseDone = true
		var data []byte
		var err error
		for {
			data, err = os.ReadFile(s.chunkPath(sum))
			if err != nil {
				break
			}
			c := s.pub.inFlight(sum)
			if c == nil {
				break
			}
			<-c.done // not durable yet: wait, then read what was left
		}
		if err == nil {
			if got := sha256.Sum256(data); got != sum {
				err = fmt.Errorf("cas: chunk %x is corrupt (%w)", sum, errChunkCorrupt)
			} else {
				looseData = data
				return true
			}
		}
		looseErr = err
		return false
	}
	st := s.packSnap()
	var locs [4]packLoc
	for retried := false; ; {
		stale := false
		for _, loc := range st.appendLocs(locs[:0], sum) {
			if skip[loc.pack] {
				continue
			}
			if loc.tier != tierHot && loose() {
				return looseData, nil
			}
			data, err := st.readPackedT(sum, loc, h, s.packTrace)
			if err == nil {
				return data, nil
			}
			if errors.Is(err, fs.ErrNotExist) && !retried && int(loc.pack) < len(st.packs) && st.packs[loc.pack].open {
				// A segment was sealed (its name moved to packs/) after this snapshot
				// was taken: read again through the current locator.
				if cur := s.refreshAfterSeal(st); cur != st {
					st, stale, packErr = cur, true, nil
					break
				}
			}
			if packErr == nil {
				packErr = err
			}
		}
		if !stale {
			break
		}
		retried = true
	}
	if loose() {
		return looseData, nil
	}
	if packErr != nil && os.IsNotExist(looseErr) {
		return nil, packErr
	}
	if packErr != nil {
		return nil, fmt.Errorf("%w; loose copy: %v", packErr, looseErr)
	}
	return nil, looseErr
}

func TestMA145DefaultControl(t *testing.T) {
	for _, mode := range []string{"loose", "packed"} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		var keys [][32]byte
		if mode == "loose" {
			for j := 0; j < 32; j++ {
				data := bytes.Repeat([]byte{byte(j)}, 4096)
				k := sha256.Sum256(data)
				mustOK(t, s.casRepairPublish(k, data))
				keys = append(keys, k)
			}
		} else {
			keys = pack145(t, s, tierWarm, 30000, 32, 4096, nil)
		}
		for i := 0; i < 12; i++ {
			for j := 0; j < 2; j++ {
				cand := (i+j)%2 != 0
				f := s.casReadLegacy145
				if cand {
					f = s.casReadH
				}
				h := &packHandles{}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				for k := 0; k < 1024; k++ {
					want := keys[k%len(keys)]
					data, e := f(want, nil, h)
					if e != nil || len(data) != 4096 {
						t.Fatal("ordinary READ failed", e, len(data))
					}
					if k%256 == 0 && sha256.Sum256(data) != want {
						t.Fatal("ordinary READ differs")
					}
				}
				t1 := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("DEFAULT145\t%s\t%d\t%t\t%d\t%d\n", mode, i, cand, t1, b.TotalAlloc-a.TotalAlloc)
				h.close()
			}
		}
		mustOK(t, s.Close())
	}
}
