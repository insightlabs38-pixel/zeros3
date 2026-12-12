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

func ma1827OriginalMerge(levels []*locIndex, gone func(r *locRec) bool, filter bool, onClash func(prim, rep *locRec)) *locIndex {
	type run struct {
		recs []locRec
		uniq bool // a level's primaries: digests strictly increasing
	}
	runs := make([]run, 0, 2*len(levels))
	total := 0
	for _, ix := range levels {
		if len(ix.recs) > 0 {
			runs = append(runs, run{ix.recs, true})
		}
		if len(ix.dups) > 0 {
			runs = append(runs, run{ix.dups, false})
		}
		total += ix.size()
	}
	out := &locIndex{recs: make([]locRec, 0, total)}
	dropped := 0
	emit := func(r *locRec) {
		if gone != nil && gone(r) {
			dropped++
			return
		}
		if n := len(out.recs); n > 0 && out.recs[n-1].sum == r.sum {
			if out.recs[n-1].logical() != r.logical() {
				onClash(&out.recs[n-1], r)
			} else {
				out.dups = append(out.dups, *r)
			}
			return
		}
		out.recs = append(out.recs, *r)
	}
	// emitUniq appends records of a primaries run that follow one already
	// emitted: their digests are above every digest in out, so they are
	// copied in bulk, less the retired ones.
	emitUniq := func(r []locRec) {
		if gone == nil {
			out.recs = append(out.recs, r...)
			return
		}
		start := 0
		for i := range r {
			if gone(&r[i]) {
				out.recs = append(out.recs, r[start:i]...)
				start = i + 1
				dropped++
			}
		}
		out.recs = append(out.recs, r[start:]...)
	}
	for len(runs) > 0 {
		k := 0
		for j := 1; j < len(runs); j++ {
			if cmpLocRec(&runs[j].recs[0], &runs[k].recs[0]) < 0 {
				k = j
			}
		}
		// Copy run k while it stays at or below every other run's head.
		r, n := runs[k].recs, len(runs[k].recs)
		if len(runs) > 1 {
			var next *locRec
			for j := range runs {
				if j != k && (next == nil || cmpLocRec(&runs[j].recs[0], next) < 0) {
					next = &runs[j].recs[0]
				}
			}
			n = locRunBelow(r, next)
		}
		emit(&r[0]) // the one record that can share a digest with out's last
		if runs[k].uniq {
			emitUniq(r[1:n])
		} else {
			for i := 1; i < n; i++ {
				emit(&r[i])
			}
		}
		if n == len(r) {
			runs = slices.Delete(runs, k, k+1)
		} else {
			runs[k].recs = r[n:]
		}
	}
	if cap(out.recs)-len(out.recs) > len(out.recs)/16+64 {
		out.recs = slices.Clip(append(make([]locRec, 0, len(out.recs)), out.recs...))
	}
	if dropped > 0 {
		return finishLocIndex(out, filter)
	}
	return finishLocIndexFrom(out, filter, levels)
}

func TestMA1827LocatorArenaMatches(t *testing.T) {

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

		expected := ma1827OriginalMerge(levels, gone, true, func(a, b *locRec) { t.Fatal("unexpected fixture disagreement") })
		for pair := range 1 {
			for step := range 1 {
				arm := (pair + step) % 2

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
					if cap(got.recs) != len(got.recs) || cap(got.dups) != len(got.dups) {
						t.Fatal("output views need clipped caps")
					}
				}
				runtime.ReadMemStats(&v)
				t.Logf("MA1827 row n=%d overlap=%d retire=%v pair=%d arm=%d ns_op=%d bytes_op=%d alloc_op=%d primaries=%d duplicates=%d", sh.num, sh.overlap, sh.retire, pair, arm, ticks/loops, (v.TotalAlloc-u.TotalAlloc)/loops, (v.Mallocs-u.Mallocs)/loops, len(expected.recs), len(expected.dups))
			}
		}
	}
}
