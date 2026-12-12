package main

import (
	"crypto/sha256"
	"encoding/binary"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1822LocatorSingleArena(t *testing.T) {
	defer func() { ma1822Slab = false }()
	type shape struct {
		num, overlap int
		retire       bool
	}
	for _, sh := range []shape{{4096, 0, false}, {32768, 0, false}, {32768, 50, false}, {32768, 95, false}, {32768, 95, true}} {
		const runs = 4
		levels := make([]*locIndex, runs)
		for j := range runs {
			var entries []locRec
			for i := range sh.num {
				k := i
				if i%100 >= sh.overlap {
					k += j * sh.num
				}
				s := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(k)))
				e := packEntry{sha: s, stored: 128, logical: 128, off: uint64(16 + (i+1)*192)}
				entries = append(entries, mkLocRec(&e, uint32(j), tierHot))
			}
			levels[j] = buildLocIndexF(entries, func(a, b *locRec) { t.Fatal("wrong fixture unique lengths") }, true)
		}
		var gone func(*locRec) bool
		if sh.retire {
			gone = func(r *locRec) bool { return r.packIdx() == 1 || r.packIdx() == 3 }
		}
		ma1822Slab = false
		expected := mergeLevels(levels, gone, true, func(a, b *locRec) { t.Fatal("unexpected fixture disagreement") })
		for pair := range 5 {
			for step := range 2 {
				arm := (pair + step) % 2
				ma1822Slab = arm == 1
				var u, v runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&u)
				var ticks int64
				const loops = 5
				for range loops {
					start := time.Now()
					got := mergeLevels(levels, gone, true, func(a, b *locRec) { t.Fatal("unexpected fixture disagreement") })
					ticks += time.Since(start).Nanoseconds()
					if !slices.Equal(expected.recs, got.recs) || !slices.Equal(expected.dups, got.dups) || !slices.Equal(expected.tbl, got.tbl) || !reflect.DeepEqual(expected.filter, got.filter) {
						t.Fatal("locator order changed")
					}
					if arm == 1 && (cap(got.recs) != len(got.recs) || cap(got.dups) != len(got.dups)) {
						t.Fatal("output views need clipped caps")
					}
				}
				runtime.ReadMemStats(&v)
				t.Logf("MA1822 row n=%d overlap=%d retire=%v pair=%d arm=%d ns_op=%d bytes_op=%d alloc_op=%d primaries=%d duplicates=%d", sh.num, sh.overlap, sh.retire, pair, arm, ticks/loops, (v.TotalAlloc-u.TotalAlloc)/loops, (v.Mallocs-u.Mallocs)/loops, len(expected.recs), len(expected.dups))
			}
		}
	}
}
