package main

// DF101: live loose chunks (authority record pieces and small loose objects)
// join packs online once their rent is paid; loose copies go only after the
// pass's drain, under the reader lease, with a verified packed copy.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df101Age moves the modification time of every loose chunk file back by d.
func df101Age(t *testing.T, dir string, d time.Duration) {
	t.Helper()
	mustOK(t, filepath.WalkDir(filepath.Join(dir, "chunks"), func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		return os.Chtimes(p, fi.ModTime().Add(-d), fi.ModTime().Add(-d))
	}))
}

// df101LooseFiles lists the digest-named loose chunk files.
func df101LooseFiles(t *testing.T, dir string) map[[32]byte]bool {
	t.Helper()
	out := map[[32]byte]bool{}
	filepath.WalkDir(filepath.Join(dir, "chunks"), func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			if sum, err := decodeHexSHA256(e.Name()); err == nil {
				out[sum] = true
			}
		}
		return nil
	})
	return out
}

// df101Fixture is a packed-format store (one sealed segment) holding n small
// objects written as loose chunks and, when records, a delta record for every
// other one (record pieces are loose chunks, written by authWritePieces).
func df101Fixture(t *testing.T, dir string, n int, records bool) (*Store, map[string][]byte, []*authRecord) {
	t.Helper()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	df85Put(t, s, want, "seed", df72Text(1, 2<<10))
	s.sealSegments()
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	base := df72Text(7, 6000)
	bsha, err := g1Pin(s, base)
	mustOK(t, err)
	var recs []*authRecord
	for i := range n {
		b := append([]byte(nil), base...)
		b[i%5000] ^= byte(i) | 1
		b[(i*7)%5900+50] ^= byte(i>>8) | 1
		b = b[:1000+(i*37)%3000]
		df85Put(t, s, want, fmt.Sprintf("k%04d", i), b)
		if !records || i%2 == 1 {
			continue
		}
		sha := sha256Sum(b)
		if cur, err := s.authLoad(sha); err != nil || cur != nil {
			continue
		}
		blob, refs, err := xdEncode([]xdSrc{{bsha, base}}, b, 0)
		mustOK(t, err)
		rec := &authRecord{SHA: sha, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
		rec.Pieces, err = s.authWritePieces(context.Background(), blob)
		mustOK(t, err)
		mustOK(t, s.authPublish(rec))
		recs = append(recs, rec)
	}
	return s, want, recs
}

func df101Prove(t *testing.T, s *Store, recs []*authRecord) {
	t.Helper()
	for _, rec := range recs {
		got, err := s.authLoad(rec.SHA)
		mustOK(t, err)
		if got == nil {
			continue // retired by a hook lane
		}
		if _, _, err := s.authProve(got, 0); err != nil {
			t.Fatalf("record %x does not prove: %v", rec.SHA[:4], err)
		}
	}
}

// df101LiveLoose counts loose files of chunks the store's live set holds.
func df101LiveLoose(t *testing.T, s *Store, dir string) int {
	t.Helper()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	live := rr.liveSet()
	n := 0
	for sum := range df101LooseFiles(t, dir) {
		if live.has(sum) {
			n++
		}
	}
	return n
}

// Aged live loose files are packed in arrival order by one pass, their loose
// copies removed; reads, record proofs, deep verify and a reopen stay exact,
// and the next pass finds nothing.
func TestDF101LooseChunksPacked(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts loose chunk files and packs of CDC chunks
	dir := t.TempDir()
	s, want, recs := df101Fixture(t, dir, 120, true)
	before := df101LiveLoose(t, s, dir)
	if before < 120 {
		t.Fatalf("fixture has %d live loose files", before)
	}
	packs0 := df85Sealed(s)
	df101Age(t, dir, 1000*time.Hour)
	rep := df85Pass(t, s, df72TestOpts())
	if rep.LoosePacked < before || rep.LooseDropped != rep.LoosePacked || rep.LooseAllocFreed <= 0 {
		t.Fatalf("pass packed %d, dropped %d of %d live loose files (freed %d)", rep.LoosePacked, rep.LooseDropped, before, rep.LooseAllocFreed)
	}
	if n := df101LiveLoose(t, s, dir); n != 0 {
		t.Fatalf("%d live loose files left", n)
	}
	if n := df85Sealed(s); n > packs0+1 {
		t.Fatalf("%d packs for one batch (had %d)", n, packs0)
	}
	b4Check(t, s, want)
	df101Prove(t, s, recs)
	if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked+rep.LooseDropped != 0 || rep.LooseDue != nil {
		t.Fatalf("second pass: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// A loose file is the hot copy: while its only packed copy sits in a warm
// tier, the pass keeps it; once a hot pack holds the chunk, it goes.
func TestDF101LooseKeptBesideWarmCopy(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, _ := df101Fixture(t, dir, 60, false)
	defer func() { s.Close() }()
	df101Age(t, dir, 1000*time.Hour)
	opt := df72TestOpts()
	opt.MaxDeletes = 1
	rep := df85Pass(t, s, opt)
	if rep.LoosePacked < 60 || rep.LooseDropped != 1 {
		t.Fatalf("first pass packed %d, dropped %d", rep.LoosePacked, rep.LooseDropped)
	}
	var sum [32]byte
	for k := range df101LooseFiles(t, dir) {
		if loc, ok := s.packLookup(k); ok && loc.tier == tierHot {
			sum = k
			break
		}
	}
	// move the pack holding sum as `zeros3 tier move` does: exclusive open, move, reload, close
	move := func(from, to tier) {
		loc, ok := s.packLookup(sum)
		if !ok || loc.tier != from {
			t.Fatalf("packed copy %+v %v, want tier %v", loc, ok, from)
		}
		id := s.packSnap().packs[loc.pack].id
		mustOK(t, s.Close())
		x, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, x.movePack(id, from, to))
		mustOK(t, x.reloadPacks())
		mustOK(t, x.Close())
		s = b4OpenMaint(t, dir)
		if loc, ok := s.packLookup(sum); !ok || loc.tier != to {
			t.Fatalf("after the move: %+v %v", loc, ok)
		}
	}
	move(tierHot, tierWarm)
	// One pass sees the warm copy only (a later pass may place that pack back in the hot tier).
	if rep := df85Pass(t, s, df72TestOpts()); rep.LooseDropped != 0 {
		t.Fatalf("dropped %d loose files whose packed copy was warm", rep.LooseDropped)
	}
	if !df101LooseFiles(t, dir)[sum] {
		t.Fatal("the hot loose copy of a warm-packed chunk was removed")
	}
	b4Check(t, s, want)
	if loc, ok := s.packLookup(sum); ok && loc.tier == tierWarm {
		move(tierWarm, tierHot)
	}
	for range 2 {
		df85Pass(t, s, df72TestOpts())
	}
	if df101LooseFiles(t, dir)[sum] {
		t.Fatal("redundant loose copy kept beside a hot pack")
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
	s = b4OpenMaint(t, dir)
}

// Young files hold back too little to pay yet: the pass leaves them loose and
// names when they fall due; at that time (the clock seam) they are packed.
func TestDF101LooseRentTiming(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, _ := df101Fixture(t, dir, 40, false)
	defer s.Close()
	time.Sleep(10 * time.Millisecond) // every file predates the mark
	rep := df85Pass(t, s, df72TestOpts())
	if rep.LoosePacked != 0 || rep.LooseDue == nil {
		t.Fatalf("young files: packed %d, due %v", rep.LoosePacked, rep.LooseDue)
	}
	due := *rep.LooseDue
	if wait := time.Until(due); wait < time.Hour || wait > 2000*time.Hour {
		t.Fatalf("40 small files fall due in %v", wait)
	}
	defer func(f func() time.Time) { maintNow = f }(maintNow)
	maintNow = func() time.Time { return due.Add(-time.Minute) }
	if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked != 0 {
		t.Fatalf("packed %d before due", rep.LoosePacked)
	}
	maintNow = func() time.Time { return due.Add(time.Second) }
	if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked < 40 || rep.LooseDue != nil {
		t.Fatalf("at due: packed %d, due %v", rep.LoosePacked, rep.LooseDue)
	}
	b4Check(t, s, want)
}

// A loose chunk whose bytes no longer match its name is not packed (its read
// fails): it stays loose, reads of its object fail closed, deep verify names it.
func TestDF101CorruptLooseStaysLoose(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, _ := df101Fixture(t, dir, 20, false)
	defer s.Close()
	_, man, err := s.HeadObject("b", "k0003")
	mustOK(t, err)
	sum, err := decodeHexSHA256(man.Chunks[0].SHA256)
	mustOK(t, err)
	p := s.chunkPath(sum)
	data, err := os.ReadFile(p)
	mustOK(t, err)
	data[len(data)/2] ^= 0x55
	mustOK(t, os.WriteFile(p, data, 0o644))
	df101Age(t, dir, 1000*time.Hour)
	rep := df85Pass(t, s, df72TestOpts())
	if rep.LoosePacked == 0 {
		t.Fatalf("nothing packed: %+v", rep)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("damaged loose chunk removed: %v", err)
	}
	if _, ok := s.packLookup(sum); ok {
		t.Fatal("damaged chunk packed")
	}
	if _, _, err := s.GetObject("b", "k0003"); err == nil {
		t.Fatal("damaged object served")
	}
	delete(want, "k0003")
	b4Check(t, s, want)
	res, err := s.Verify(true)
	mustOK(t, err)
	if res.OK() {
		t.Fatal("deep verify misses the damaged chunk")
	}
}

// With a shared opener holding the reader lease, the new pack is published but
// no loose copy is removed; a later pass finds the copies redundant (live and
// packed, from the inventory) and removes them after reading the packed copy.
func TestDF101RedundantLooseAfterDeferral(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, recs := df101Fixture(t, dir, 60, true)
	defer s.Close()
	df101Age(t, dir, 1000*time.Hour)
	lease, err := flockStore(dir, readerLeaseDir, 1 /* LOCK_SH */, false)
	mustOK(t, err)
	rep := df85Pass(t, s, df72TestOpts())
	lease.release()
	if rep.LoosePacked == 0 || rep.LooseDropped != 0 || rep.Deferred == "" {
		t.Fatalf("leased pass: %+v", rep)
	}
	b4Check(t, s, want)
	rep = df85Pass(t, s, df72TestOpts())
	if rep.LoosePacked != 0 || rep.LooseDropped == 0 {
		t.Fatalf("pass after the lease: packed %d dropped %d", rep.LoosePacked, rep.LooseDropped)
	}
	if n := df101LiveLoose(t, s, dir); n != 0 {
		t.Fatalf("%d live loose files left", n)
	}
	b4Check(t, s, want)
	df101Prove(t, s, recs)
}

// Readers and writers that dedup against the loose copies race the pass at the
// publication and at each removal: every read is exact, every PUT of the same
// content commits, and the store verifies.
func TestDF101LoosePackConcurrentIO(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, _ := df101Fixture(t, dir, 80, false)
	defer s.Close()
	df101Age(t, dir, 1000*time.Hour)
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	var mu sync.Mutex
	var errs []error
	var calls atomic.Int32
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	io := func() {
		i := int(calls.Add(1))
		k := keys[i%len(keys)]
		_, got, err := s.GetObject("b", k)
		if err == nil && !bytes.Equal(got, want[k]) {
			err = fmt.Errorf("%s: wrong bytes", k)
		}
		if err == nil {
			_, err = s.PutObject("b", fmt.Sprintf("dup%04d", i), want[k], "text/plain", nil)
		}
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}
	}
	testHook = func(p string) {
		if p == hookMaintLoosePacked || p == hookMaintBeforeLooseDrop && calls.Load() < 40 {
			var wg sync.WaitGroup
			for range 2 {
				wg.Add(1)
				go func() { defer wg.Done(); io() }()
			}
			wg.Wait()
		}
	}
	defer func() { testHook = nil }()
	rep := df85Pass(t, s, df72TestOpts())
	testHook = nil
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	if rep.LoosePacked == 0 {
		t.Fatalf("nothing packed: %+v", rep)
	}
	for i := 1; i <= int(calls.Load()); i++ {
		want[fmt.Sprintf("dup%04d", i)] = want[keys[i%len(keys)]]
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// Pieces packed online follow their records: retired records (and the objects
// pruned with them) leave dead records in the pieces' pack, which later passes
// reclaim; a snapshot keeps what it names. Native and legacy record layouts.
func TestDF101PackedPiecesLifecycle(t *testing.T) {
	if os.Getenv("DF101_CTL") != "" {
		defer func(v bool) { maintPackLooseOn = v }(maintPackLooseOn)
		maintPackLooseOn = false
	}
	g1CDCSpecific(t, "layout")
	authEachLayout(t, func(t *testing.T) {
		dir := t.TempDir()
		s, want, recs := df101Fixture(t, dir, 60, true)
		defer func() { s.Close() }()
		df101Age(t, dir, 1000*time.Hour)
		if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked == 0 && maintPackLooseOn {
			t.Fatalf("nothing packed: %+v", rep)
		}
		entries, err := s.captureSnapshotEntries("b", "")
		mustOK(t, err)
		snapID := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID,
			CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
		snapWant := map[string][]byte{}
		for k, v := range want {
			snapWant[k] = v
		}
		for i := range 40 { // overwritten or deleted after the snapshot: their records are kept by it
			k := fmt.Sprintf("k%04d", i)
			if i < 20 {
				df85Put(t, s, want, k, df72Text(5000+i, 3000))
			} else {
				mustOK(t, s.DeleteObject("b", k))
				delete(want, k)
			}
		}
		zero := 0
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
		for range 2 {
			df85Pass(t, s, df72TestOpts())
		}
		df101Prove(t, s, recs)
		b4Check(t, s, want)
		mustOK(t, s.deleteSnapshot(snapID)) // now the old versions and their records die
		reclaimed := int64(0)
		for range 3 {
			reclaimed += df85Pass(t, s, df72TestOpts()).BytesReclaimed
		}
		if reclaimed == 0 {
			t.Fatal("nothing reclaimed after the snapshot went")
		}
		deadPieces, still := 0, 0
		for _, r := range recs {
			if got, err := s.authLoad(r.SHA); err != nil || got != nil {
				continue
			}
			for _, p := range r.Pieces {
				deadPieces++
				if _, ok := s.packLookup(p.SHA); ok {
					still++
				}
			}
		}
		if deadPieces == 0 || still != 0 {
			t.Fatalf("%d of %d pieces of dead records still packed", still, deadPieces)
		}
		b4Check(t, s, want)
		df101Prove(t, s, recs)
		mustOK(t, s.Close())
		s = b4OpenMaint(t, dir)
		vr, err := s.Verify(true)
		mustOK(t, err)
		if !vr.OK() {
			t.Fatalf("deep verify: %+v", vr.Issues)
		}
	})
}

func TestDF101CrashCuts(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, point := range []string{hookPackValidated, hookPackAfterRename, hookMaintLoosePacked, hookMaintDrained, hookMaintBeforeLooseDrop, hookMaintRetired} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, want, recs := df101Fixture(t, dir, 60, true)
			mustOK(t, s.Close())
			df101Age(t, dir, 1000*time.Hour)
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF101HelperProcess$", "-test.timeout=300s")
			cmd.Env = append(os.Environ(), "ZS3_DF101_DIR="+dir, "ZS3_DF101_POINT="+point)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 93 {
				t.Fatalf("cut not reached: %v\n%s", err, out)
			}
			b4Verify(t, dir, want)
			s = b4OpenMaint(t, dir)
			defer s.Close()
			df101Prove(t, s, recs)
			settled := false
			for range 4 {
				if rep := df85Pass(t, s, df72TestOpts()); rep.foundNothing() {
					settled = true
					break
				}
			}
			if !settled {
				t.Fatal("passes after the cut do not converge")
			}
			if n := df101LiveLoose(t, s, dir); n != 0 {
				t.Fatalf("%d live loose files after recovery", n)
			}
			b4Check(t, s, want)
		})
	}
}

func TestDF101HelperProcess(t *testing.T) {
	dir, point := os.Getenv("ZS3_DF101_DIR"), os.Getenv("ZS3_DF101_POINT")
	if dir == "" {
		return
	}
	var inPass atomic.Bool
	testHook = func(p string) {
		if p == point && inPass.Load() {
			os.Exit(93)
		}
	}
	s := b4OpenMaint(t, dir)
	inPass.Store(true)
	for range 2 {
		_, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
	}
	t.Fatalf("passes finished without reaching %s", point)
}

// The control keeps the pre-DF101 behavior: aged live loose files stay loose.
func TestDF101ControlOff(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func(v bool) { maintPackLooseOn = v }(maintPackLooseOn)
	maintPackLooseOn = false
	dir := t.TempDir()
	s, _, _ := df101Fixture(t, dir, 20, false)
	defer s.Close()
	df101Age(t, dir, 1000*time.Hour)
	if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked+rep.LooseDropped != 0 {
		t.Fatalf("control packed: %+v", rep)
	}
}

// DF101 x DF102 (pair-4 integration): authority pieces packed by the loose path are coded by the same small-record
// encoder as any hot pack, so DF102's byte-tie rule decides their block type. Every small DEFLATE or preset record of the
// packs the pass wrote must carry exactly the encoder's choice (type and length), that choice must obey the rule
// (shorter in bytes, fixed on a tie, both inflaters), and the pieces must prove and verify after reopen.
func TestDF101DF102Combined(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := t.TempDir()
	s, want, recs := df101Fixture(t, dir, 160, true)
	defer func() { s.Close() }()
	old := map[string]bool{}
	for _, p := range df101Packs(t, dir) {
		old[p] = true
	}
	df101Age(t, dir, 1000*time.Hour)
	if rep := df85Pass(t, s, df72TestOpts()); rep.LoosePacked < 160 {
		t.Fatalf("packed %d loose files", rep.LoosePacked)
	}
	var fixed, dynamic, ties int
	for _, p := range df101Packs(t, dir) {
		if old[p] {
			continue
		}
		raw, err := os.ReadFile(p)
		mustOK(t, err)
		var ctx *pdContext
		var dict []byte
		_, err = scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			if e.codec == packCodecPresetDict { // the pack's preset context, stored raw
				dict = raw[e.off : e.off+uint64(e.stored)]
				ctx = newPDContext(dict)
				return nil
			}
			c, d := (*pdContext)(nil), []byte(nil)
			switch {
			case e.codec == packCodecPreset && ctx != nil:
				c, d = ctx, dict
			case e.codec != packCodecDeflate:
				return nil
			}
			if e.logical > packPresetMaxRecord || e.stored == 0 {
				return nil
			}
			data, err := s.casRead(e.sha)
			mustOK(t, err)
			stored := raw[e.off : e.off+uint64(e.stored)]
			var enc pdEncoder
			out, ok := enc.Encode(nil, c, data, len(data))
			if !ok || len(out) != len(stored) || out[0]>>1&3 != stored[0]>>1&3 {
				t.Fatalf("record %x (codec %d): stored %d bytes type %d, encoder %d bytes type %d", e.sha[:6], e.codec, len(stored), stored[0]>>1&3, len(out), out[0]>>1&3)
			}
			if tie, ok := df102CheckChoice(t, c, d, data); ok && tie {
				ties++
			}
			if stored[0]>>1&3 == 1 {
				fixed++
			} else {
				dynamic++
			}
			return nil
		})
		mustOK(t, err)
	}
	if fixed+dynamic == 0 {
		t.Fatal("no small DEFLATE or preset records in the packs the pass wrote")
	}
	t.Logf("loose-packed small records: %d fixed, %d dynamic, %d byte ties", fixed, dynamic, ties)
	b4Check(t, s, want)
	df101Prove(t, s, recs)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
	s = b4OpenMaint(t, dir)
	df101Prove(t, s, recs)
}

func df101Packs(t *testing.T, dir string) (out []string) {
	mustOK(t, filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && filepath.Ext(p) == ".pack" {
			out = append(out, p)
		}
		return err
	}))
	return out
}
