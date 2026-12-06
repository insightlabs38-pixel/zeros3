package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func native147Fixture(t *testing.T, s *Store, d tier, width int, log uint8, mixed bool, start, n int) (ids [][32]byte) {
	t.Helper()
	src, _, _ := fixtures147(t, log, mixed)
	src = src[:width]
	b, e := s.newPackBuilder(d, &packCompressor{blockLog: log}, n)
	must147(t, e)
	defer b.Abort()
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint32(src, uint32(start+i))
		id := sha256.Sum256(src)
		ids = append(ids, id)
		b.Add(id, src)
	}
	path, entries, e := b.Finish()
	must147(t, e)
	for _, r := range entries {
		if r.codec != packCodecBlocked {
			t.Fatal("fixture selected other codec", r.codec, width, log, mixed)
		}
	}
	_, e = s.publishPack(d, path, entries)
	must147(t, e)
	return
}
func TestMA147PackedLanes(t *testing.T) {
	for _, cell := range []struct {
		width int
		log   uint8
		mixed bool
	}{
		{65536, 14, false}, {256 << 10, 14, false}, {256 << 10, 16, false}, {256 << 10, 17, false},
		{256 << 10, 14, true}, {256 << 10, 16, true}, {256 << 10, 17, true},
	} {
		t.Run(fmt.Sprintf("%d/%d/%t", cell.width, cell.log, cell.mixed), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must147(t, e)
			defer s.Close()
			var keys [][32]byte
			for p := 0; p < 4; p++ {
				keys = append(keys, native147Fixture(t, s, tierWarm, cell.width, cell.log, cell.mixed, p*1000, 24)...)
			}
			tbl := newDigestTable(len(keys))
			for _, key := range keys {
				tbl.put(key, int64(cell.width))
			}
			for repeat := 0; repeat < 6; repeat++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				es := s.checkChunksParallel(tbl, true)
				t1 := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				if len(es) > 0 {
					t.Fatal("verification differs", es[0])
				}
				fmt.Printf("NATIVE147\t%d\t%d\t%t\t%d\t%d\t%d\t%d\n", cell.width, cell.log, cell.mixed, repeat, len(keys), b.TotalAlloc-a.TotalAlloc, t1)
			}
			// A native returning read remains detached from any later proof scratch.
			h := &packHandles{}
			defer h.close()
			dat, e := s.casReadH(keys[0], nil, h)
			must147(t, e)
			for _, k := range keys[1:5] {
				must147(t, s.copyAtTierH(k, tierWarm, nil, h))
			}
			if sha256.Sum256(dat) != keys[0] {
				t.Fatal("returning reader aliased proof scratch")
			}
		})
	}
}
