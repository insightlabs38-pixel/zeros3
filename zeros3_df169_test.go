//go:build linux

package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// df169Run writes a run over recs (sorted by digest, offsets anywhere within
// 1 MiB) and the file whose index it refers to: recs in offset order.
func df169Run(t testing.TB, dir, name string, recs []locRec, stats *locRunStats) (*locRun, string) {
	t.Helper()
	order := make(map[uint64]int, len(recs))
	const size = 4 << 20
	at := int64(size - packFooterSize - len(recs)*packIndexEntrySize)
	index := make([]byte, 0, len(recs)*packIndexEntrySize)
	sorted := append([]locRec(nil), recs...)
	slices.SortFunc(sorted, func(a, b locRec) int { return cmp.Compare(a.off(), b.off()) })
	for i, r := range sorted {
		order[r.off()] = i
		var b [packIndexEntrySize]byte
		putPackIndexEntry(b[:], packEntry{sha: r.sum, off: r.off(), stored: r.stored, logical: r.logical(), codec: byte(r.lc >> 24)})
		index = append(index, b[:]...)
	}
	pack := filepath.Join(dir, name+".index")
	f, err := os.Create(pack)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt(index, at); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	info := packInfo{id: "00000000000000000000000000000000000000000000000000000000000000aa", size: size, records: len(recs)}
	w, err := newLocRunWriter(dir, len(recs), 64)
	if err != nil {
		t.Fatal(err)
	}
	k, err := w.addPack(locRunPack{info: info, rows: len(recs), indexCRC: crc32.Checksum(index, castagnoliTable)})
	if err != nil {
		t.Fatal(err)
	}
	for i := range recs {
		e := order[recs[i].off()]
		if err := w.add(binary.BigEndian.Uint64(recs[i].sum[:8]), k, uint32(e), locRunCheck(index[e*packIndexEntrySize:]), false); err != nil {
			t.Fatal(err)
		}
	}
	run, err := w.finish(dir, name, stats)
	if err != nil {
		t.Fatal(err)
	}
	return run, pack
}

// df169Store is a store of n 8-byte records in packs of per, opened with a
// resident bound that puts nearly all of them in runs.
func df169Store(t *testing.T, n, per, dup, resident int) (dir string, want *packState) {
	t.Helper()
	dir = t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: dup, Seed: 169})
	want = df21Native(t, dir)
	df21Resident(t, resident)
	return dir, want
}

func df169Entry(info packInfo, e int) int64 {
	return info.size - packFooterSize - int64(info.records-e)*packIndexEntrySize
}

// TestDF169DamagedPackIndex damages entries of a pack's index: the run restores
// each from the record headers, in the running store, after a restart and for a
// scan; the run is kept, since the pack's index alone could not be used.
func TestDF169DamagedPackIndex(t *testing.T) {
	const n = 6000
	dir, want := df169Store(t, n, 300, 50, 1000)
	s := df21Open(t, dir)
	info := s.packSnap().packs[2]
	runs := slices.Clone(s.locRuns.man.Runs)
	f, err := os.OpenFile(info.path, os.O_RDWR, 0)
	mustOK(t, err)
	for _, d := range []struct{ entry, at, n int }{
		{5, 33, 2},                       // offset
		{40, 20, 1},                      // the part of the digest a format 2 header lacks
		{41, 2, 1},                       // the part it holds
		{90, 48, 1},                      // codec
		{120, 0, 3 * packIndexEntrySize}, // three whole entries
		{299, 41, 1},                     // the last length
	} {
		b := make([]byte, d.n)
		at := df169Entry(info, d.entry) + int64(d.at)
		_, err := f.ReadAt(b, at)
		mustOK(t, err)
		for i := range b {
			b[i] ^= 0xa5
		}
		_, err = f.WriteAt(b, at)
		mustOK(t, err)
	}
	mustOK(t, f.Close())
	df21Exact(t, want, s.packSnap(), n)
	if s.locRuns.stats.Fallbacks.Load() == 0 {
		t.Fatal("the damage was not detected")
	}
	s.locMergeKick()
	s.locMergeWait()
	if !slices.Equal(runs, s.locRuns.man.Runs) {
		t.Fatalf("the run that vouches for the pack was replaced: %v, now %v", runs, s.locRuns.man.Runs)
	}
	mustOK(t, s.Close())

	s = df21Open(t, dir) // the scan comes first here
	defer s.Close()
	if len(s.packSnap().bad) != 0 {
		t.Fatalf("bad packs: %v", s.packSnap().bad)
	}
	if got, all := s.packSnap().distinct(), want.distinct(); got != all {
		t.Fatalf("the scan finds %d digests of %d", got, all)
	}
	df21Exact(t, want, s.packSnap(), n)
}

// TestDF169HealedPackIndex: online repair is told of the damaged index, restores
// the pack, and the runs answer from their rows again.
func TestDF169HealedPackIndex(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df21Resident(t, 4)
	l := newDF141Lab(t, 0, 8, 2)
	s, h := df157Serve(t, l.dir)
	defer s.Close()
	s.locMergeWait()
	var info packInfo
	for _, ix := range s.packSnap().levels {
		if ix.run == nil {
			continue
		}
		for _, to := range ix.run.bind { // the bound pack with the most records
			if to != locRunDropped && !s.packSnap().isGone(to) && s.packSnap().packs[to].records > info.records {
				info = s.packSnap().packs[to]
			}
		}
	}
	if info.id == "" {
		t.Fatal("the fixture has no run")
	}
	orig := df141Read(t, info.path)
	for e := range info.records {
		at := df169Entry(info, e) + 9
		df141Overwrite(t, info.path, at, []byte{^orig[at]})
	}
	if n := df157Exact(t, s, l.roots); n != 0 {
		t.Fatalf("%d roots failed before the repair", n)
	}
	for range s.packSnap().primaries() {
	}
	st := h.drain(t)
	if !st.Clean || st.PacksRepaired != 1 || !bytes.Equal(df141Read(t, info.path), orig) {
		t.Fatalf("status: %+v", st)
	}
	for _, ix := range s.packSnap().levels {
		if ix.run != nil && ix.run.fallback.Load() != nil {
			t.Fatal("a run still answers from its rebuilt level")
		}
	}
	if n := df157Exact(t, s, l.roots); n != 0 {
		t.Fatalf("%d roots failed after the repair", n)
	}
}

// TestDF169ViewsEndWithTheirPack replaces and removes packs under lookups: the
// answers stay exact, and no mapping outlives its pack's path.
func TestDF169ViewsEndWithTheirPack(t *testing.T) {
	const n = 8000
	dir, want := df169Store(t, n, 400, 30, 1000)
	s := df21Open(t, dir)
	st := s.packSnap()
	var stop atomic.Bool
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			for i := w; !stop.Load(); i = (i + 7) % n {
				sum := df18Digest(i)
				l, ok := st.lookup(sum)
				if p, _ := want.lookup(sum); !ok || l.off != p.off || st.packs[l.pack].id != want.packs[p.pack].id {
					t.Errorf("record %d: %+v, %v", i, l, ok)
					return
				}
			}
		})
	}
	for range 5 {
		for _, p := range st.packs {
			tmp := p.path + ".copy"
			b, err := os.ReadFile(p.path)
			mustOK(t, err)
			mustOK(t, os.WriteFile(tmp, b, 0o644))
			mustOK(t, s.fds.unlinked(func() error { return os.Rename(tmp, p.path) }, p.path))
		}
	}
	stop.Store(true)
	wg.Wait()
	if s.locRuns.stats.Fallbacks.Load() != 0 {
		t.Fatal("a replaced pack was taken for damage")
	}
	maps := func() string {
		b, err := os.ReadFile("/proc/self/maps")
		mustOK(t, err)
		return string(b)
	}
	df21Exact(t, want, st, n)
	victim := st.packs[1]
	if !strings.Contains(maps(), victim.id) {
		t.Skip("pack indexes are not mapped here")
	}
	mustOK(t, s.fds.unlinked(func() error { return os.Remove(victim.path) }, victim.path))
	for l := range strings.Lines(maps()) {
		if strings.Contains(l, victim.id) || strings.Contains(l, dir+"/packs") && strings.Contains(l, "(deleted)") {
			t.Fatalf("a removed or replaced pack is still mapped: %s", l)
		}
	}
	// Retired, the pack's rows are passed over; the rest is as before.
	if a, b := st.distinct(), want.distinct(); a >= b || a < b-400 { // a scan of the older snapshot
		t.Fatalf("the scan finds %d of %d digests", a, b)
	}
	if s.locRuns.stats.Fallbacks.Load() != 0 {
		t.Fatal("a removed pack was taken for damage")
	}
	gone := st.withoutPacks([]int32{1})
	k := slices.IndexFunc(want.packs, func(p packInfo) bool { return p.id == victim.id })
	left := want.withoutPacks([]int32{int32(k)})
	for i := range n {
		df21Same(t, left, gone, df18Digest(i))
	}
	mustOK(t, s.Close())
	if strings.Contains(maps(), dir+"/packs") {
		t.Fatal("a closed store keeps packs mapped")
	}
}

// TestDF169MergeAcrossRetirement merges runs of a snapshot taken before
// maintenance retired a pack and removed its file, and checks that a merge
// reads the pack indexes only for copies of one digest.
func TestDF169MergeAcrossRetirement(t *testing.T) {
	const n = 9000
	dir, want := df169Store(t, n, 300, 100, 1500)
	s := df21Open(t, dir)
	defer s.Close()
	st := s.packSnap()
	nr := locFixedPrefix(st.levels)
	if nr < 2 {
		t.Fatalf("%d runs", nr)
	}
	rows := 0
	for _, ix := range st.levels[:nr] {
		rows += ix.size()
	}
	victim := st.packs[4]
	s.packMu.Lock()
	s.packSt.Store(st.withoutPacks([]int32{4}))
	s.packMu.Unlock()
	mustOK(t, s.fds.unlinked(func() error { return os.Remove(victim.path) }, victim.path))
	read := s.locRuns.stats.RowsRead.Load()
	out, err := s.writeLocRunOp(st, locRunOp{"merge", 0, nr - 1}, st.levels[:nr])
	mustOK(t, err)
	if d := s.locRuns.stats.RowsRead.Load() - read; d > int64(rows)/3 {
		t.Fatalf("the merge of %d rows read %d index entries", rows, d)
	}
	merged := &packState{packs: st.packs, levels: append([]*locIndex{{run: out.level}}, st.levels[nr:]...), gone: s.packSnap().gone}
	k := slices.IndexFunc(want.packs, func(p packInfo) bool { return p.id == victim.id })
	left := want.withoutPacks([]int32{int32(k)})
	for i := range 2 * n {
		df21Same(t, left, merged, df18Digest(i))
	}
	if left.distinct() != merged.distinct() {
		t.Fatalf("distinct %d, merged %d", left.distinct(), merged.distinct())
	}
	// The same loss without a retirement is an error, not a shorter run.
	s.packMu.Lock()
	s.packSt.Store(&packState{packs: st.packs, levels: st.levels})
	s.packMu.Unlock()
	st = s.packSnap()
	lost := &packState{packs: st.packs, levels: []*locIndex{buildLocIndex([]locRec{mkLocRec(&packEntry{sha: df18Digest(1), off: 100, stored: 8, logical: 8}, 4, tierHot)}, nil)}}
	if _, err := s.writeLocRunOp(lost, locRunOp{"spill", 0, 0}, lost.levels); err == nil {
		t.Fatal("a run was written for a pack that is missing")
	}
}

// TestDF169MergeOfNearDigests merges levels whose digests agree in more leading
// bits than the runs hold, and runs whose keys are too short for the output.
func TestDF169MergeOfNearDigests(t *testing.T) {
	dir := t.TempDir()
	var stats locRunStats
	fds := &packFDCache{}
	defer fds.close()
	st := &packState{}
	var all [][32]byte
	for r, size := range []int{2400, 600, 150, 600} { // runs whose keys differ in length, then a resident level
		var recs []locRec
		for i := range size {
			rec := locRec{sum: sha256.Sum256([]byte{byte(r), byte(i), byte(i >> 8)}), lc: 8, stored: 8, offLo: uint32(packHeaderSize + packRecordHeaderSize + 60*i)}
			if i%3 == 0 { // 38 to 70 bits in common with a digest of every run
				copy(rec.sum[:8], []byte{byte(i), 1, 2, 3, 4, 5, 6, 7}[:5+i%4])
			}
			recs, all = append(recs, rec), append(all, rec.sum)
		}
		if r > 0 { // and a copy of a digest of the first run
			recs = append(recs, locRec{sum: all[0], lc: 8, stored: 8, offLo: uint32(packHeaderSize + packRecordHeaderSize + 60*size)})
		}
		for i := range recs {
			recs[i].pack = uint32(r)
		}
		ix := buildLocIndex(recs, func(_, _ *locRec) { t.Fatal("clash") })
		if r == 3 {
			st.packs, st.levels = append(st.packs, packInfo{}), append(st.levels, ix)
			break
		}
		for i := range ix.recs {
			ix.recs[i].pack = 0
		}
		run, path := df169Run(t, dir, fmt.Sprintf("r%016d.zlr", r+1), ix.recs, &stats)
		info := run.packs[0].info
		info.path = path
		st.packs = append(st.packs, info)
		lv := newLocRunLevel(run, fds, nil)
		lv.bindTo(0, uint32(r), path)
		st.levels = append(st.levels, &locIndex{run: lv})
	}
	slices.SortFunc(all, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for _, full := range []bool{false, true} {
		var got [][32]byte
		read := 0
		_, err := mergeLocStreams(st, st.levels, full, func(uint32) bool { return false }, func(rows []locMergeRow) error {
			for i := range rows {
				r := &rows[i]
				if r.full {
					read++
				} else if full {
					t.Fatal("a row was not read")
				} else {
					mustOK(t, r.lv.resolve(r.i, r.ref, &r.rec))
				}
				if n := len(got); n == 0 || got[n-1] != r.rec.sum {
					got = append(got, r.rec.sum)
				}
			}
			return nil
		})
		mustOK(t, err)
		if !slices.Equal(got, all) || !full && (read < 200 || read > len(all)/2) {
			t.Fatalf("full=%v: order wrong or %d of %d rows read", full, read, len(all))
		}
	}
	if _, err := newLocRunWriter(dir, 1<<20, 32); err == nil {
		t.Fatal("a run was started with keys shorter than its fingerprints")
	}
	n := 0
	for sum := range st.primaries() {
		if _, ok := slices.BinarySearchFunc(all, *sum, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }); !ok {
			t.Fatal("unknown digest")
		}
		n++
	}
	if n != len(all) {
		t.Fatalf("the scan yields %d of %d", n, len(all))
	}
}

// TestDF169OtherFormatIsDerivedAgain opens a store whose runs another version
// wrote: they are replaced, and nothing of them stays.
func TestDF169OtherFormatIsDerivedAgain(t *testing.T) {
	const n = 6000
	dir, want := df169Store(t, n, 300, 50, 1000)
	s := df21Open(t, dir)
	old := slices.Clone(s.locRuns.man.Runs)
	mustOK(t, s.Close())
	for _, name := range old {
		path := filepath.Join(dir, locRunDirName, name)
		b, err := os.ReadFile(path)
		mustOK(t, err)
		b[7] = '1'
		binary.LittleEndian.PutUint32(b[60:], crc32.Checksum(b[:60], castagnoliTable))
		mustOK(t, os.WriteFile(path, b, 0o644))
	}
	ro, err := openStoreWith(dir, false, true, false) // a reader neither uses nor replaces them
	mustOK(t, err)
	df21Exact(t, want, ro.packSnap(), n)
	mustOK(t, ro.Close())
	s = df21Open(t, dir)
	defer s.Close()
	if s.locRuns.stats.Builds.Load() == 0 {
		t.Fatal("nothing was derived")
	}
	df21Exact(t, want, s.packSnap(), n)
	ents, err := os.ReadDir(filepath.Join(dir, locRunDirName))
	mustOK(t, err)
	for _, e := range ents {
		if slices.Contains(old, e.Name()) {
			t.Fatalf("%s is still there", e.Name())
		}
	}
}

// TestDF169MergesBesideOpenSegment: a resident level that cannot be spilled,
// its records being in a segment still open, does not keep runs from merging.
func TestDF169MergesBesideOpenSegment(t *testing.T) {
	dir, want := df169Store(t, 8000, 400, 0, 1000)
	s := df21Open(t, dir)
	defer s.Close()
	if !s.segmentsEnabled() {
		t.Skip("the store keeps no segments")
	}
	// Runs are derived again with the background off, whose steps are taken here.
	s.loc.mu.Lock()
	s.loc.closed = true
	s.loc.mu.Unlock()
	s.locRuns.mu.Lock()
	mustOK(t, s.locRuns.writeManifest(locRunManifest{Version: 1, Store: s.locRuns.storeID, Next: s.locRuns.man.Next}))
	s.locRuns.mu.Unlock()
	mustOK(t, s.reloadPacks())
	mustOK(t, s.CreateBucket("b"))
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Go(func() {
			for i := range 150 {
				if _, err := s.PutObject("b", fmt.Sprint(w, i), fmt.Appendf(nil, "%d of %d", i, w), "", nil); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	st := s.packSnap()
	if n := locFixedPrefix(st.levels); n < 2*locRunFanIn-1 || st.openPacks() == 0 || locResident(st.levels) <= locResidentRecords {
		t.Fatalf("fixture: %d runs, %d open segments, %d resident records", n, st.openPacks(), locResident(st.levels))
	}
	for n := 0; s.locRunOnce(); n++ {
		if n == 100 {
			t.Fatal("the run work never ends")
		}
	}
	if n := locFixedPrefix(s.packSnap().levels); n >= 2*locRunFanIn-1 || s.locRuns.stats.Merges.Load() == 0 {
		t.Fatalf("%d runs are left unmerged", n)
	}
	s.segs.pause()() // seals the segment: now the level is spilled
	for s.locRunOnce() {
	}
	if n := locResident(s.packSnap().levels); n > locResidentRecords {
		t.Fatalf("%d records stay resident after the seal", n)
	}
	for i := range 8000 {
		df21Same(t, want, s.packSnap(), df18Digest(i))
	}
}
