//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// df21Resident sets locResidentRecords for one test.
func df21Resident(t *testing.T, n int) {
	t.Helper()
	old := locResidentRecords
	locResidentRecords = n
	t.Cleanup(func() { locResidentRecords = old })
}

// df21Copy is one located copy by file and offset, comparable across
// pack numberings.
type df21Copy struct {
	path string
	off  uint64
	tier tier
}

func df21Copies(st *packState, sum [32]byte) []df21Copy {
	var out []df21Copy
	for _, l := range st.appendLocs(nil, sum) {
		out = append(out, df21Copy{st.packs[l.pack].path, l.off, l.tier})
	}
	slices.SortFunc(out, func(a, b df21Copy) int {
		if c := bytes.Compare([]byte(a.path), []byte(b.path)); c != 0 {
			return c
		}
		return int(a.off) - int(b.off)
	})
	return out
}

// df21Same checks that got answers every query on sum exactly as want: the
// same set of live copies, a primary among them in the hottest tier, and a
// batched lookup that agrees with the single one.
func df21Same(t *testing.T, want, got *packState, sum [32]byte) bool {
	t.Helper()
	wc, gc := df21Copies(want, sum), df21Copies(got, sum)
	if !slices.Equal(wc, gc) {
		t.Fatalf("%x: copies differ: native %v, runs %v", sum[:8], wc, gc)
	}
	w, wok := want.lookup(sum)
	g, gok := got.lookup(sum)
	if wok != gok {
		t.Fatalf("%x: native found %v, runs %v", sum[:8], wok, gok)
	}
	if !gok {
		return false
	}
	if w.tier != g.tier || !slices.Contains(gc, df21Copy{got.packs[g.pack].path, g.off, g.tier}) {
		t.Fatalf("%x: primary %v is not a hottest copy", sum[:8], g)
	}
	return true
}

func df21Exact(t *testing.T, want, got *packState, n int) {
	t.Helper()
	for i := range n {
		if !df21Same(t, want, got, df18Digest(i)) {
			t.Fatalf("record %d absent", i)
		}
		df21Same(t, want, got, df18Digest(n+i))
		near := df18Digest(i)
		near[31] ^= 1
		df21Same(t, want, got, near)
	}
	sums := make([][32]byte, 0, 64)
	for i := 0; i < 2*n; i += 37 {
		sums = append(sums, df18Digest(i))
	}
	out := make([]*locRec, len(sums))
	got.bestMany(sums, out)
	for k, sum := range sums {
		if b := got.best(&sum); (b == nil) != (out[k] == nil) || b != nil && (b.pack != out[k].pack || b.off() != out[k].off()) {
			t.Fatalf("%x: bestMany disagrees with best", sum[:8])
		}
	}
	prim := func(st *packState) map[[32]byte]tier {
		m := map[[32]byte]tier{}
		for sum, loc := range st.primaries() {
			if _, dup := m[*sum]; dup {
				t.Fatalf("%x yielded twice", sum[:8])
			}
			m[*sum] = loc.tier
		}
		return m
	}
	if wp, gp := prim(want), prim(got); !maps.Equal(wp, gp) {
		t.Fatalf("primaries differ: %d native, %d runs", len(wp), len(gp))
	}
	if want.distinct() != got.distinct() {
		t.Fatalf("distinct %d vs %d", want.distinct(), got.distinct())
	}
	for i := 0; i < n; i += max(1, n/200) {
		sum := df18Digest(i)
		loc, ok := got.lookup(sum)
		if !ok {
			t.Fatalf("record %d not found", i)
		}
		data, err := got.readPacked(sum, loc)
		mustOK(t, err)
		if !bytes.Equal(data, df18Payload(i)) {
			t.Fatalf("record %d read back wrong bytes", i)
		}
	}
}

// df21Native opens dir with every level resident: the reference.
func df21Native(t *testing.T, dir string) *packState {
	t.Helper()
	old := locResidentRecords
	locResidentRecords = 0
	defer func() { locResidentRecords = old }()
	s, err := openStoreWith(dir, true, true, false)
	mustOK(t, err)
	defer s.Close()
	st := s.packSnap()
	for _, ix := range st.levels {
		if ix.run != nil {
			t.Fatal("the native reference holds a run")
		}
	}
	return st
}

func df21Open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, false)
	mustOK(t, err)
	s.locMergeWait()
	return s
}

func TestDF21LocatorRunsDifferential(t *testing.T) {
	const n, per = 20000, 500
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 60, Seed: 21})
	want := df21Native(t, dir)
	df21Resident(t, 3000)

	t.Run("build-at-open", func(t *testing.T) {
		s := df21Open(t, dir)
		defer s.Close()
		ls := s.LocatorStats()
		if ls.Runs == 0 || ls.ResidentRecords > 3000 || ls.Builds == 0 {
			t.Fatalf("expected a bounded resident set and runs: %+v", ls)
		}
		df21Exact(t, want, s.packSnap(), n)
	})
	t.Run("reopen-binds-manifest", func(t *testing.T) {
		s := df21Open(t, dir)
		defer s.Close()
		if ls := s.LocatorStats(); ls.Builds != 0 || ls.Runs == 0 || ls.ResidentRecords != 0 {
			t.Fatalf("reopen should bind the existing runs: %+v", ls)
		}
		df21Exact(t, want, s.packSnap(), n)
		mustOK(t, s.reloadPacks())
		df21Exact(t, want, s.packSnap(), n)
	})
	t.Run("damaged-row-falls-back-and-is-repaired", func(t *testing.T) {
		s := df21Open(t, dir)
		name := s.locRuns.man.Runs[0]
		mustOK(t, s.Close())
		path := filepath.Join(dir, locRunDirName, name)
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		mustOK(t, err)
		var row [locRunRow]byte
		for i := int64(0); i < 64; i++ { // damage the rows, not the resident sections
			at := locRunHeader + i*locRunRow*7
			_, err := f.ReadAt(row[:], at)
			mustOK(t, err)
			row[40] ^= 0x5a
			_, err = f.WriteAt(row[:], at)
			mustOK(t, err)
		}
		mustOK(t, f.Close())
		s = df21Open(t, dir)
		df21Exact(t, want, s.packSnap(), n)
		if s.locRuns.stats.Fallbacks.Load() == 0 {
			t.Fatal("damaged rows were not detected")
		}
		s.locMergeKick()
		s.locMergeWait()
		if slices.Contains(s.locRuns.man.Runs, name) {
			t.Fatal("the damaged run was not rewritten")
		}
		df21Exact(t, want, s.packSnap(), n)
		mustOK(t, s.Close())
		s = df21Open(t, dir)
		defer s.Close()
		if s.locRuns.stats.Fallbacks.Load() != 0 {
			t.Fatal("the repaired runs still fail")
		}
		df21Exact(t, want, s.packSnap(), n)
	})
	t.Run("damaged-resident-section-is-ignored", func(t *testing.T) {
		s := df21Open(t, dir)
		name := s.locRuns.man.Runs[len(s.locRuns.man.Runs)-1]
		mustOK(t, s.Close())
		path := filepath.Join(dir, locRunDirName, name)
		info, err := os.Stat(path)
		mustOK(t, err)
		mustOK(t, os.Truncate(path, info.Size()-1))
		s = df21Open(t, dir)
		defer s.Close()
		df21Exact(t, want, s.packSnap(), n)
	})
	t.Run("retire-and-purge", func(t *testing.T) {
		s := df21Open(t, dir)
		defer s.Close()
		st := s.packSnap()
		var gone []int32
		paths := map[string]bool{}
		for i, p := range st.packs {
			if i%5 < 2 { // 40% of the packs: every run passes the purge share
				gone = append(gone, int32(i))
				paths[p.path] = true
			}
		}
		var wantGone []int32
		for i, p := range want.packs {
			if paths[p.path] {
				wantGone = append(wantGone, int32(i))
			}
		}
		s.packMu.Lock()
		s.packSt.Store(st.withoutPacks(gone))
		s.packMu.Unlock()
		s.loc.purge.Store(true)
		s.locMergeKick()
		s.locMergeWait()
		ls := s.LocatorStats()
		if ls.Purges == 0 {
			t.Fatalf("no run was purged: %+v", ls)
		}
		retired := want.withoutPacks(wantGone)
		for i := range 2 * n {
			df21Same(t, retired, s.packSnap(), df18Digest(i))
		}
		if retired.distinct() != s.packSnap().distinct() {
			t.Fatal("distinct digests differ after the purge")
		}
	})
	t.Run("lost-manifest-rebuilds", func(t *testing.T) {
		mustOK(t, os.WriteFile(filepath.Join(dir, locRunDirName, locRunManifestName), []byte("{not json"), 0o644))
		s := df21Open(t, dir)
		defer s.Close()
		if s.locRuns.stats.Builds.Load() == 0 {
			t.Fatal("no rebuild after the manifest was lost")
		}
		df21Exact(t, want, s.packSnap(), n)
		ents, err := os.ReadDir(filepath.Join(dir, locRunDirName))
		mustOK(t, err)
		if len(ents) != len(s.locRuns.man.Runs)+1 {
			t.Fatalf("orphan runs were not removed: %d files for %d runs", len(ents), len(s.locRuns.man.Runs))
		}
	})
}

// TestDF21LocatorRunsStalePack removes a pack the runs cover and adds one
// they do not; the binding must agree with a native open of the same packs.
func TestDF21LocatorRunsStalePack(t *testing.T) {
	const n, per = 8000, 400
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 80, Seed: 7})
	df21Resident(t, 1500)
	s := df21Open(t, dir)
	victim := s.packSnap().packs[3].path
	mustOK(t, s.Close())
	mustOK(t, os.Remove(victim))
	want := df21Native(t, dir)
	s = df21Open(t, dir)
	defer s.Close()
	got := s.packSnap()
	for i := range n {
		df21Same(t, want, got, df18Digest(i))
	}
	if want.distinct() != got.distinct() {
		t.Fatalf("distinct %d vs %d", want.distinct(), got.distinct())
	}
}

func TestDF21LocatorRunsCrashBeforeRename(t *testing.T) {
	const n, per = 6000, 300
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 20, Seed: 3})
	want := df21Native(t, dir)
	df21Resident(t, 1000)
	var fired atomic.Int32
	old := testHook
	testHook = func(point string) {
		if point == hookLocRunBeforeRename && fired.Add(1) == 2 {
			panic("crash before rename")
		}
	}
	func() {
		defer func() { recover() }()
		s, err := openStoreWith(dir, true, true, false)
		if err == nil {
			s.Close()
		}
	}()
	testHook = old
	if fired.Load() < 2 {
		t.Fatal("the crash point was not reached")
	}
	// The interrupted open left a staged run and maybe a published run the
	// manifest does not name; the next owner open removes both.
	s := df21Open(t, dir)
	defer s.Close()
	df21Exact(t, want, s.packSnap(), n)
	ents, err := os.ReadDir(filepath.Join(dir, locRunDirName))
	mustOK(t, err)
	for _, e := range ents {
		if e.Name() != locRunManifestName && !slices.Contains(s.locRuns.man.Runs, e.Name()) {
			t.Fatalf("orphan %s left behind", e.Name())
		}
	}
}

// TestDF21LocatorRunsLifecycle drives the ordinary engine: PUTs of new,
// repeated and cross-key duplicate content while readers GET, so the
// background spills, merges and purges runs; then deletes, maintenance and a
// reopen. Every acknowledged object must read back exactly throughout.
func TestDF21LocatorRunsLifecycle(t *testing.T) {
	df21Resident(t, 120)
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	r := rand.New(rand.NewPCG(21, 1))
	shared := make([][]byte, 8) // vendored blocks that unrelated keys share
	for i := range shared {
		shared[i] = b4Body(1000+i, 300<<10)
	}
	body := func(i int) []byte {
		var b []byte
		b = append(b, b4Body(i, 256<<10+r.IntN(256<<10))...)
		b = append(b, shared[i%len(shared)]...)
		if i > 0 && i%3 == 0 {
			b = append(b, b4Body(i-1, 128<<10)...) // a previous version's content
		}
		return b
	}
	var mu sync.Mutex
	acked := map[string][]byte{}
	// inflight is the body a PUT of the key is writing: it becomes visible when the PUT commits, before
	// the writer records it in acked, so a concurrent GET may already return it (DF29: the window made
	// this test fail on the DF28 engine too, 1 run in 20).
	inflight := map[string][]byte{}
	stop := make(chan struct{})
	var readers sync.WaitGroup
	var reads atomic.Int64
	for w := range 3 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			rr := rand.New(rand.NewPCG(uint64(w), 9))
			for {
				select {
				case <-stop:
					return
				default:
				}
				mu.Lock()
				keys := slices.Sorted(maps.Keys(acked))
				mu.Unlock()
				if len(keys) == 0 {
					continue
				}
				k := keys[rr.IntN(len(keys))]
				mu.Lock()
				want := acked[k]
				mu.Unlock()
				_, got, err := s.GetObject("b", k)
				mu.Lock()
				now := acked[k] // an overwrite may have been acknowledged meanwhile
				next := inflight[k]
				mu.Unlock()
				if err != nil || !bytes.Equal(got, want) && !bytes.Equal(got, now) && !bytes.Equal(got, next) {
					t.Errorf("GET %s during ingest: %v", k, err)
					return
				}
				reads.Add(1)
			}
		}()
	}
	const objects = 240
	for i := range objects {
		k := fmt.Sprintf("k%03d", i%160) // later epochs overwrite: prunable history
		b := body(i)
		mu.Lock()
		inflight[k] = b
		mu.Unlock()
		mustPutObject(t, s, "b", k, b, "application/octet-stream", nil)
		mu.Lock()
		acked[k] = b
		delete(inflight, k)
		mu.Unlock()
		if i%40 == 39 {
			s.locMergeWait()
		}
	}
	close(stop)
	readers.Wait()
	s.locMergeWait()
	ls := s.LocatorStats()
	t.Logf("after ingest: %+v (%d concurrent reads)", ls, reads.Load())
	if ls.Spills == 0 || ls.Runs == 0 {
		t.Fatalf("the locator never spilled: %+v", ls)
	}
	check := func(stage string) {
		t.Helper()
		for k, want := range acked {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s: GET %s: %v", stage, k, err)
			}
		}
	}
	check("ingested")
	for i := 0; i < 160; i += 2 {
		k := fmt.Sprintf("k%03d", i)
		mustOK(t, s.DeleteObject("b", k))
		delete(acked, k)
	}
	s.maintPruneHistory(0)
	o := b4Opts()
	o.Repack = true
	rep, err := s.maintainOnline(context.Background(), o)
	mustOK(t, err)
	s.locMergeWait()
	ls = s.LocatorStats()
	t.Logf("after maintenance (%d packs retired, %d B reclaimed): %+v", rep.PacksRetired, rep.BytesReclaimed, ls)
	if rep.PacksRetired == 0 {
		t.Fatalf("maintenance retired no pack: %+v", ls)
	}
	check("maintained")
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	s.locMergeWait()
	t.Logf("after reopen: %+v", s.LocatorStats())
	check("reopened")
}

// TestDF21LocatorRunRowFormat checks the row and pack-entry codecs and that
// a fingerprint split never decides membership.
func TestDF21LocatorRunRowFormat(t *testing.T) {
	var rec locRec
	for i := range rec.sum {
		rec.sum[i] = byte(i * 7)
	}
	rec.pack, rec.stored, rec.lc, rec.offLo, rec.offHi = 3, 100, 200|1<<24, 5000, 1
	var row [locRunRow]byte
	putLocRunRow(row[:], &rec)
	var back locRec
	mustOK(t, getLocRunRow(row[:], &back))
	if back != rec {
		t.Fatal("row round trip")
	}
	row[10] ^= 1
	if getLocRunRow(row[:], &back) == nil {
		t.Fatal("a damaged row was accepted")
	}
	p := locRunPack{info: packInfo{id: fmt.Sprintf("%064x", 1), tier: tierWarm, size: 1 << 20, records: 9, stored: 900, logical: 1000, deflated: 2}, indexCRC: 77, rows: 9}
	var e [locRunPackEntry]byte
	mustOK(t, putLocRunPack(e[:], &p))
	q, err := getLocRunPack(e[:])
	mustOK(t, err)
	if q != p {
		t.Fatalf("pack entry round trip: %+v vs %+v", q, p)
	}
	binary.LittleEndian.PutUint64(e[56:], 10) // more rows than the pack indexes
	if _, err := getLocRunPack(e[:]); err == nil {
		t.Fatal("an impossible row count was accepted")
	}
}

// TestDF21LocatorCorpusDedup ingests the pinned DF20 corpus (version series
// whose GNU grep and sed tars share gnulib files: authentic cross-key
// duplication) into an all-resident store and into one whose locator spills
// to runs throughout, and requires identical deduplication: the same unique
// chunks and the same stored payload bytes, with every object exact.
// ZEROS3_DF21_CORPUS names the directory fetch.py filled.
func TestDF21LocatorCorpusDedup(t *testing.T) {
	root := os.Getenv("ZEROS3_DF21_CORPUS")
	if root == "" {
		t.Skip("set ZEROS3_DF21_CORPUS to the DF20 fetch.py output")
	}
	ents, err := os.ReadDir(root)
	mustOK(t, err)
	var names []string
	for _, e := range ents {
		if n := e.Name(); !strings.HasPrefix(n, "wire-") && (strings.HasSuffix(n, ".tar") || strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".js")) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	if len(names) != 40 {
		t.Fatalf("expected the 40 DF20 objects, found %d", len(names))
	}
	family := func(n string) string { return n[:strings.IndexAny(n, "-.")] }
	type outcome struct {
		distinct int
		stored   int64
		chunks   map[[32]byte]string // digest -> first family
		cross    int64               // chunk bytes a family finds in another family's objects
		ls       LocatorStats
	}
	run := func(resident int) outcome {
		old := locResidentRecords
		locResidentRecords = resident
		defer func() { locResidentRecords = old }()
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		defer s.Close()
		mustOK(t, s.CreateBucket("b"))
		o := outcome{chunks: map[[32]byte]string{}}
		bodies := map[string][]byte{}
		for _, n := range names {
			body, err := os.ReadFile(filepath.Join(root, n))
			mustOK(t, err)
			entry := mustPutObject(t, s, "b", family(n)+"/"+n, body, "application/octet-stream", nil)
			bodies[family(n)+"/"+n] = body
			for _, c := range mustManifestFor(t, s, entry).Chunks {
				sum, err := decodeHexSHA256(c.SHA256)
				mustOK(t, err)
				if f, ok := o.chunks[sum]; !ok {
					o.chunks[sum] = family(n)
				} else if f != family(n) {
					o.cross += c.Length
				}
			}
		}
		s.locMergeWait()
		for k, want := range bodies {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("resident %d: GET %s: %v", resident, k, err)
			}
		}
		st := s.packSnap()
		o.distinct = st.distinct()
		for i, p := range st.packs {
			if !st.isGone(uint32(i)) {
				o.stored += p.stored
			}
		}
		o.ls = s.LocatorStats()
		return o
	}
	native := run(0)
	runs := run(256)
	t.Logf("native: %d unique chunks, %d stored bytes, %d cross-family duplicate bytes", native.distinct, native.stored, native.cross)
	t.Logf("runs: %d unique chunks, %d stored bytes, locator %+v", runs.distinct, runs.stored, runs.ls)
	if runs.ls.Spills == 0 || runs.ls.Runs == 0 {
		t.Fatalf("the runs lane never spilled: %+v", runs.ls)
	}
	if native.cross == 0 {
		t.Fatal("the corpus shows no cross-family duplication")
	}
	if native.distinct != runs.distinct || native.stored != runs.stored || native.cross != runs.cross || len(native.chunks) != len(runs.chunks) {
		t.Fatalf("deduplication differs: native %d/%d, runs %d/%d", native.distinct, native.stored, runs.distinct, runs.stored)
	}
}

// TestDF21LocatorRunsHostilePrefixes stores 512 digests that share their
// first 64 bits, so every one lands in one bucket with one fingerprint. Each
// must still be found exactly, a near miss must be rejected, and a lookup
// must cost a logarithmic number of row reads, not one per crowded row.
func TestDF21LocatorRunsHostilePrefixes(t *testing.T) {
	dir := t.TempDir()
	const n = 512
	recs := make([]locRec, n)
	for i := range recs {
		recs[i].sum = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		copy(recs[i].sum[:8], "HOSTILE!")
		recs[i].offLo = uint32(packHeaderSize + packRecordHeaderSize + i)
		recs[i].lc = 8
		recs[i].stored = 8
	}
	recs = append(recs, locRec{sum: [32]byte{0xff}, lc: 8, stored: 8, offLo: packHeaderSize + packRecordHeaderSize})
	ix := buildLocIndex(recs, func(*locRec, *locRec) { t.Fatal("clash") })
	var stats locRunStats
	w, err := newLocRunWriter(dir, len(ix.recs))
	mustOK(t, err)
	for i := range ix.recs {
		mustOK(t, w.add(&ix.recs[i]))
	}
	w.packs = []locRunPack{{info: packInfo{id: fmt.Sprintf("%064x", 7), size: 1 << 20, records: len(ix.recs)}, rows: len(ix.recs)}}
	run, err := w.finish(dir, "r0000000000000001.zlr", &stats, nil)
	mustOK(t, err)
	lv := &locRunLevel{run: run, bind: []uint32{0}, paths: []string{""}}
	for i := range ix.recs {
		rows, fb := lv.rows(&ix.recs[i].sum, nil)
		if fb != nil || len(rows) != 1 || rows[0].off() != ix.recs[i].off() {
			t.Fatalf("hostile record %d not found exactly", i)
		}
		near := ix.recs[i].sum
		near[31] ^= 1
		if rows, _ := lv.rows(&near, nil); len(rows) != 0 {
			t.Fatal("near-miss accepted")
		}
	}
	if per := float64(stats.RowsRead.Load()) / float64(2*len(ix.recs)); per > 16 {
		t.Fatalf("a crowded bucket cost %.1f row reads per lookup", per)
	} else {
		t.Logf("%.1f row reads per lookup in a bucket of %d equal fingerprints", per, n)
	}
}

// FuzzDF21LocatorRun opens arbitrarily damaged run files: an open either
// fails or yields a run whose lookups and streaming scan never panic and
// never return a row for a digest other than the one asked.
func FuzzDF21LocatorRun(f *testing.F) {
	dir := f.TempDir()
	var stats locRunStats
	recs := make([]locRec, 64)
	for i := range recs {
		recs[i].sum = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		recs[i].offLo = uint32(packHeaderSize + packRecordHeaderSize + 8*i)
		recs[i].lc, recs[i].stored = 8, 8
	}
	ix := buildLocIndex(slices.Clone(recs), func(*locRec, *locRec) {})
	w, err := newLocRunWriter(dir, len(ix.recs))
	if err != nil {
		f.Fatal(err)
	}
	for i := range ix.recs {
		if err := w.add(&ix.recs[i]); err != nil {
			f.Fatal(err)
		}
	}
	w.packs = []locRunPack{{info: packInfo{id: fmt.Sprintf("%064x", 1), size: 1 << 20, records: len(recs)}, rows: len(recs)}}
	if _, err := w.finish(dir, "r0000000000000001.zlr", &stats, nil); err != nil {
		f.Fatal(err)
	}
	valid, err := os.ReadFile(filepath.Join(dir, "r0000000000000001.zlr"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(valid, uint16(0), byte(0))
	f.Add(valid, uint16(100), byte(0x40))
	f.Fuzz(func(t *testing.T, data []byte, at uint16, flip byte) {
		data = slices.Clone(data)
		if len(data) > 0 {
			data[int(at)%len(data)] ^= flip
		}
		// One file per worker process, rewritten each time: a directory per
		// execution would spend the budget on setup, not on the target.
		mustOK(t, os.WriteFile(filepath.Join(dir, "r0000000000000002.zlr"), data, 0o644))
		run, err := openLocRun(dir, "r0000000000000002.zlr", &stats, nil)
		if err != nil {
			return
		}
		defer run.f.Close()
		bind := make([]uint32, len(run.packs))
		lv := &locRunLevel{run: run, bind: bind, paths: make([]string, len(run.packs))}
		for i := range recs {
			for _, q := range [][32]byte{recs[i].sum, {byte(i)}} {
				rows, fb := lv.rows(&q, nil)
				for _, r := range rows {
					if r.sum != q {
						t.Fatalf("a row for %x answered %x", r.sum[:4], q[:4])
					}
				}
				if fb != nil {
					return // damaged rows: answered from the (here empty) pack indexes
				}
			}
		}
		c := newRunCursor(lv)
		for len(c.head) > 0 {
			c.advance()
		}
	})
}
