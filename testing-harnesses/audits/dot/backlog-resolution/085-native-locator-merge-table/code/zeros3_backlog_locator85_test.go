package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func locator85CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func locator85Same(t *testing.T, a, b *locIndex) {
	t.Helper()
	if a.shift != b.shift || !slices.Equal(a.tbl, b.tbl) || !slices.Equal(a.recs, b.recs) || !slices.Equal(a.dups, b.dups) {
		t.Fatal("locator table/records differ")
	}
	if (a.filter == nil) != (b.filter == nil) || a.filter != nil && !slices.Equal(a.filter.blocks, b.filter.blocks) {
		t.Fatal("filters differ")
	}
}
func locator85Panel(t *testing.T, levels []*locIndex, retire bool) {
	t.Helper()
	var gone func(*locRec) bool
	if retire {
		gone = func(r *locRec) bool { return r.packIdx()%3 == 0 }
	}
	var wantClash [][2]locRec
	want := locator85Oracle(levels, gone, true, func(a, b *locRec) { wantClash = append(wantClash, [2]locRec{*a, *b}) })
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			arm := (i + j) % 3
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), locator85CPU()
			var clashes [][2]locRec
			cb := func(p, q *locRec) { clashes = append(clashes, [2]locRec{*p, *q}) }
			var got *locIndex
			if arm == 0 {
				got = locator85Oracle(levels, gone, true, cb)
			} else if arm == 1 {
				got = mergeLevels(levels, gone, true, cb)
			} else {
				got = locator85LinearMerge(levels, gone, true, cb)
			}
			elapsed, used := time.Since(at), locator85CPU()-cpu
			runtime.ReadMemStats(&b)
			locator85Same(t, want, got)
			if !slices.Equal(wantClash, clashes) {
				t.Fatal("clash order differs")
			}
			t.Logf("trial=%d arm=%d primary=%d duplicates=%d tbl=%d elapsed=%s cpu=%s alloc=%d retired=%v", i, arm, len(got.recs), len(got.dups), len(got.tbl), elapsed, used, b.TotalAlloc-a.TotalAlloc, retire)
		}
	}
}
func locator85Synthetic(n, overlap int, clash bool) []*locIndex {
	var shared [][32]byte
	rng := rand.New(rand.NewPCG(85, 63))
	for range overlap {
		var d [32]byte
		for k := 0; k < 32; k += 8 {
			binary.LittleEndian.PutUint64(d[k:], rng.Uint64())
		}
		shared = append(shared, d)
	}
	var levels []*locIndex
	for i := 0; i < 4; i++ {
		recs := make([]locRec, 0, n/4)
		for k := 0; k < n/4; k++ {
			var d [32]byte
			if k < overlap {
				d = shared[k]
			} else {
				for j := 0; j < 32; j += 8 {
					binary.LittleEndian.PutUint64(d[j:], rng.Uint64())
				}
			}
			sz := uint32(64)
			if clash && k == 0 && i == 3 {
				sz++
			}
			e := packEntry{sha: d, logical: sz, stored: sz, off: uint64(k) * 128}
			recs = append(recs, mkLocRec(&e, uint32(i+1), tier(i%2)))
		}
		levels = append(levels, buildLocIndexF(recs, func(a, b *locRec) {}, true))
	}
	return levels
}
func TestBacklogLocator85(t *testing.T) {
	for _, x := range []struct {
		n, dup        int
		clash, retire bool
	}{{65536, 0, false, false}, {400000, 0, false, false}, {400000, 75000, false, false}, {400000, 75000, true, false}, {400000, 20000, false, true}, {2000000, 0, false, false}} {
		t.Run(fmt.Sprintf("%d-overlap%d-clash%v-retire%v", x.n, x.dup, x.clash, x.retire), func(t *testing.T) { locator85Panel(t, locator85Synthetic(x.n, x.dup, x.clash), x.retire) })
	}
}
func TestBacklogLocator85RealPacks(t *testing.T) {
	root := os.Getenv("ZEROS3_LOC85_ROOT")
	paths, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(paths)
	if len(paths) < 4 {
		t.Fatal("real historical corpus missing")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var levels []*locIndex
	var proofs []struct {
		id [32]byte
		b  []byte
	}
	for i, path := range paths {
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.newPackBuilder(tierHot, nil, 75000)
		if e != nil {
			t.Fatal(e)
		}
		// Real source bytes sampled as small independent object fragments: native
		// packs contain authentic exact digests and lengths, not fake file offsets.
		seen := map[[32]byte]bool{}
		for off := i * 129; off+64 <= len(data) && b.Records() < 75000; off += 64 {
			q := data[off : off+64]
			id := sha256.Sum256(q)
			if seen[id] {
				continue
			}
			seen[id] = true
			b.Add(id, q)
			if b.Records()%5000 == 0 {
				proofs = append(proofs, struct {
					id [32]byte
					b  []byte
				}{id, bytes.Clone(q)})
			}
		}
		staged, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, staged, entries)
		if e != nil {
			t.Fatal(e)
		}
		_, rows, e := loadPackFile(info.path)
		if e != nil || !slices.Equal(entries, rows) {
			t.Fatal("native stored pack index differs", e)
		}
		recs := make([]locRec, 0, len(rows))
		for _, r := range rows {
			recs = append(recs, mkLocRec(&r, uint32(i+1), tierHot))
		}
		levels = append(levels, buildLocIndexF(recs, func(a, b *locRec) { t.Fatal("unexpected conflict") }, true))
		t.Logf("real pack %s records=%d file_bytes=%d", filepath.Base(path), len(entries), info.size)
	}
	s.locMergeWait()
	for _, p := range proofs {
		b, e := s.casRead(p.id)
		if e != nil || !bytes.Equal(b, p.b) {
			t.Fatal("actual native CAS locator differs", e)
		}
	}
	locator85Panel(t, levels, false)
}

func locator85Oracle(levels []*locIndex, gone func(r *locRec) bool, filter bool, onClash func(prim, rep *locRec)) *locIndex {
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

func locator85LinearMerge(levels []*locIndex, gone func(r *locRec) bool, filter bool, onClash func(prim, rep *locRec)) *locIndex {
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
		return locator85LinearFinish(out, filter, nil)
	}
	return locator85LinearFinish(out, filter, levels)
}

// Alternative to fusing counts into merge: compute each primary's bucket
// just once, using the immutable sorted output and filling skipped starts.
func locator85LinearFinish(ix *locIndex, filter bool, inputs []*locIndex) *locIndex {
	w := len(ix.recs)
	nb := min(bits.Len(uint(w/4)), 24)
	ix.shift = uint(32 - nb)
	ix.tbl = make([]uint32, 1<<nb+1)
	b := 0
	for j := range ix.recs {
		key := int(binary.BigEndian.Uint32(ix.recs[j].sum[:4]) >> ix.shift)
		for b <= key {
			ix.tbl[b] = uint32(j)
			b++
		}
	}
	for b < len(ix.tbl) {
		ix.tbl[b] = uint32(w)
		b++
	}
	ix.filter = nil
	if filter && w > 0 {
		ix.filter = locFilterFrom(ix.recs, inputs)
	}
	return ix
}
