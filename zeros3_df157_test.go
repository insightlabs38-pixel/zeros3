package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- DF157: online repair --------------------------------------------------------------------------------------------

// df157Serve opens the store as a maintained server does, with a healer whose steps the test takes itself.
func df157Serve(t *testing.T, dir string) (*Store, *healer) {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	h := s.newHealer()
	if h == nil {
		t.Fatal("no healer")
	}
	close(h.done)
	return s, h
}

// drain takes steps until nothing is due.
func (h *healer) drain(t *testing.T) HealStatus {
	t.Helper()
	for range 1000 {
		if h.step() > 0 {
			return h.status()
		}
	}
	t.Fatal("the healer never rests")
	return HealStatus{}
}

func df157Exact(t *testing.T, s *Store, roots []df120Root) (failed int) {
	t.Helper()
	s.purgeReadCaches()
	for _, r := range roots {
		b, err := df120ReadRoot(s, r)
		if err != nil {
			failed++
		} else if sha256.Sum256(b) != r.want {
			t.Fatalf("root %s@%s was served with other bytes", r.key, r.version)
		}
	}
	return failed
}

func df157NoStaging(t *testing.T, dir string) {
	t.Helper()
	left, _ := filepath.Glob(filepath.Join(dir, "tmp", "*.tmp"))
	for _, p := range left {
		if b := filepath.Base(p); strings.HasPrefix(b, "protect-") || strings.HasPrefix(b, "scrub-repair-") {
			t.Fatalf("staging left behind: %s", b)
		}
	}
}

// TestDF157DamagedPackServesAndHeals: with a covered pack damaged under a serving store every root reads exactly from
// its set, also while the repair is staged and by readers that hold the damaged file; the repair restores the original
// file, and the store verifies.
func TestDF157DamagedPackServesAndHeals(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df233Modes(t, df157DamagedPackServesAndHeals)
}

func df157DamagedPackServesAndHeals(t *testing.T, staged bool) {
	l := newDF141Lab(t, 0, 8, 2)
	s, h := df157Serve(t, l.dir)
	pack := l.packs(t)[0]
	orig := df141Read(t, pack)
	df157Exact(t, s, l.roots) // descriptors are cached now
	held, err := s.fds.get(pack)
	mustOK(t, err)
	df141Overwrite(t, pack, int64(len(orig)/3), make([]byte, 9000))
	df141Overwrite(t, pack, int64(len(orig)-100), make([]byte, 100)) // the footer too: the locator is in memory
	if n := df157Exact(t, s, l.roots); n != 0 {
		t.Fatalf("%d roots failed while a covered pack was damaged", n)
	}
	st := h.status()
	if st.Clean || st.Queued != 1 || st.DegradedReads == 0 || st.PacksRepaired != 0 {
		t.Fatalf("status before the repair: %+v", st)
	}
	// Proofs and verification are not served from the set.
	if vr, err := s.Verify(true); err != nil || vr.OK() {
		t.Fatalf("verify hides the damage: %v", err)
	}
	// Sources are closed under the reads that use them, as eviction and a finished repair do.
	k := healKey{tierHot, strings.TrimSuffix(filepath.Base(pack), packFileSuffix)}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				h.dropSource(k)
			}
		}
	})
	for range 5 {
		if n := df157Exact(t, s, l.roots); n != 0 {
			t.Errorf("%d roots failed while sources were closed", n)
		}
	}
	close(stop)
	wg.Wait()
	point, written := hookHealBeforePublish, int64(len(orig))
	if !staged {
		point, written = hookMendPackBeforeWrite, 0
	}
	fired := false
	withTestHook(t, func(p string) {
		if p == point && !fired {
			fired = true
			if n := df157Exact(t, s, l.roots); n != 0 {
				t.Errorf("%d roots failed while the repair was staged", n)
			}
			if bytes.Equal(df141Read(t, pack), orig) {
				t.Error("the pack was replaced before its publication")
			}
		}
	})
	st = h.drain(t)
	if !fired || !st.Clean || st.PacksRepaired != 1 || st.Recent[0].Source != "set" || st.RecoveredBytes < 9000 || st.RecoveredBytes > 9000+4*4096 ||
		staged && st.WrittenBytes != written || !staged && (st.WrittenBytes != st.RecoveredBytes || st.WrittenBytes > 9100+4*4096) {
		t.Fatalf("status after the repair: %+v", st)
	}
	if !bytes.Equal(df141Read(t, pack), orig) {
		t.Fatal("the repaired pack has other bytes")
	}
	if staged && !held.dead.Load() {
		t.Fatal("the damaged file is still served from the descriptor cache")
	}
	if !staged { // the same file, repaired: what a reader holds reads the pack
		b := make([]byte, len(orig))
		if _, err := held.f.ReadAt(b, 0); err != nil || !bytes.Equal(b, orig) {
			t.Fatalf("a held descriptor after a repair in place: %v", err)
		}
	}
	s.fds.put(held)
	before := st.DegradedReads
	if n := df157Exact(t, s, l.roots); n != 0 || h.status().DegradedReads != before {
		t.Fatalf("reads after the repair: %d failed", n)
	}
	ino := func() any { fi, _ := os.Stat(pack); return fi.ModTime() }
	was := ino()
	h.add(healKey{tierHot, strings.TrimSuffix(filepath.Base(pack), packFileSuffix)}, "false alarm", false)
	if st = h.drain(t); !st.Clean || st.PacksRepaired != 1 || st.Recent[len(st.Recent)-1].Source != "sound" || ino() != was {
		t.Fatalf("a sound pack was replaced: %+v", st)
	}
	df157NoStaging(t, l.dir)
	mustOK(t, s.Close())
	l.exact(t)
}

// TestDF157BesideTraffic: readers, writers, deletes and maintenance passes run while packs are damaged and lost, one
// after another, and the worker repairs them. No read fails or returns other bytes.
func TestDF157BesideTraffic(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 5, 3, 2)
	s, err := openStoreWith(l.dir, true, true, true)
	mustOK(t, err)
	packs := l.packs(t)
	s.startHealing()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	run := func(fn func(i int)) {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
					fn(i)
				}
			}
		})
	}
	for w := range 2 {
		run(func(i int) {
			key, body := fmt.Sprintf("w%d-%d", w, i%7), genRandomBytes(int64(w*1000+i), 40000)
			if _, err := s.PutObject("b", key, body, "", nil); err != nil {
				t.Errorf("put: %v", err)
			}
			if _, b, err := s.GetObject("b", key); err != nil || !bytes.Equal(b, body) {
				t.Errorf("get %s: %v", key, err)
			}
			if i%3 == 2 {
				s.DeleteObject("b", key)
			}
		})
		run(func(i int) {
			r := l.roots[(i*7+w)%len(l.roots)]
			if i%16 == 0 {
				s.purgeReadCaches()
			}
			if b, err := df120ReadRoot(s, r); err != nil || sha256.Sum256(b) != r.want {
				t.Errorf("read %s@%s: %v", r.key, r.version, err)
			}
		})
	}
	opt := defaultMaintOptions()
	opt.Repack, opt.Wait = false, time.Minute // the fixture's packs stay; retired ones are the next test's
	run(func(int) {
		// A mark does not read from sets: while a manifest's own copy is damaged a pass deletes nothing and says so.
		if _, err := s.maintainOnline(t.Context(), opt); err != nil && !errors.Is(err, errGCUnsafe) {
			t.Errorf("pass: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	})
	h := s.heal.Load()
	for i, pack := range packs[:min(4, len(packs))] {
		orig := df141Read(t, pack)
		if i%2 == 0 {
			df141Overwrite(t, pack, 0, make([]byte, len(orig)))
		} else {
			os.Remove(pack)
		}
		mustOK(t, h.request(nil)) // reads find it, or the check does
		for end := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			if b, err := os.ReadFile(pack); err == nil && bytes.Equal(b, orig) {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("pack %d was not repaired: %+v", i, h.status())
			}
		}
	}
	close(stop)
	wg.Wait()
	for end := time.Now().Add(20 * time.Second); !h.status().Clean && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	if st := h.status(); !st.Clean || st.PacksRepaired < 4 {
		t.Fatalf("status: %+v", st)
	}
	mustOK(t, s.Close())
	df157NoStaging(t, l.dir)
	l.exact(t)
}

// TestDF157RetiredPackStaysGone: a pack that a pass retires while its repair is staged is not brought back.
func TestDF157RetiredPackStaysGone(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df233Modes(t, df157RetiredPackStaysGone)
}

func df157RetiredPackStaysGone(t *testing.T, staged bool) {
	l := newDF141Lab(t, 5, 3, 2)
	s, h := df157Serve(t, l.dir)
	defer s.Close()
	pack := l.packs(t)[0]
	id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
	df141Overwrite(t, pack, 500, make([]byte, 5000))
	h.add(healKey{tierHot, id}, "test", false)
	fired, point := false, hookHealBeforePublish
	if !staged {
		point = hookMendPackProven
	}
	withTestHook(t, func(p string) {
		if p != point || fired {
			return
		}
		fired = true
		// What a pass does with a dead pack: retire, swap, drain, unlink.
		s.retire.add(tierHot, id, pack, 1)
		st := s.packSnap()
		for i, info := range st.packs {
			if info.id == id {
				s.packSt.Store(st.withoutPacks([]int32{int32(i)}))
			}
		}
		s.retire.mu.Lock()
		s.retire.m[[2]string{"hot", id}].swapped = true
		s.retire.mu.Unlock()
		mustOK(t, s.retire.unlinkSwapped(&MaintReport{}, &s.fds))
	})
	st := h.drain(t)
	if !fired || protExists(pack) || !st.Clean || st.PacksRepaired != 0 {
		t.Fatalf("a retired pack: exists %v, %+v", protExists(pack), st)
	}
	df157NoStaging(t, l.dir)
}

// TestDF157NoSourceThenCopies: without protection sets a damaged record is reported unavailable and its reads fail; a
// client that writes the content again is not deduplicated against the damaged copy, reads work at once, and the pack is
// then restored exactly from the new copy.
func TestDF157NoSourceThenCopies(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, size := range []int{30000, 3 << 20} { // through segments, and through a pack of its own
		dir := t.TempDir()
		body := genRandomBytes(int64(size), size)
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		_, err = s.PutObject("b", "k", body, "", nil)
		mustOK(t, err)
		s.sealSegments()
		mustOK(t, s.Close())
		s, h := df157Serve(t, dir)
		var pack string
		var victim packEntry
		for _, p := range df120Packs(t, dir) {
			_, es, err := loadPackFile(filepath.Join(dir, p))
			mustOK(t, err)
			for _, e := range es {
				if e.logical > victim.logical && bytes.Contains(body, df141Read(t, filepath.Join(dir, p))[e.off:e.off+16]) {
					pack, victim = filepath.Join(dir, p), e
				}
			}
		}
		orig := df141Read(t, pack)
		df141Overwrite(t, pack, int64(victim.off)+5, []byte("damage"))
		if _, _, err := s.GetObject("b", "k"); err == nil {
			t.Fatal("a damaged object was served")
		}
		st := h.drain(t)
		if st.Clean || st.Unavailable != 1 || st.PacksRepaired != 0 || st.Damaged[0].Damaged != 1 || st.Damaged[0].Unavailable != 1 || st.Damaged[0].Next == nil {
			t.Fatalf("status without a source: %+v", st)
		}
		if b := df141Read(t, pack); bytes.Equal(b, orig) || len(b) != len(orig) {
			t.Fatal("a refused repair changed the pack")
		}
		_, err = s.PutObject("b", "again", body, "", nil)
		mustOK(t, err)
		s.purgeReadCaches()
		for _, k := range []string{"k", "again"} {
			if _, b, err := s.GetObject("b", k); err != nil || !bytes.Equal(b, body) {
				t.Fatalf("%s after the content was written again: %v", k, err)
			}
		}
		if at := h.status().Damaged[0].Next; at == nil || time.Until(*at) > 2*time.Second {
			t.Fatalf("the write did not bring the repair forward: %v", at)
		}
		time.Sleep(1100 * time.Millisecond)
		if st = h.drain(t); !st.Clean || st.PacksRepaired != 1 || st.Recent[0].Source != "copies" || !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("repair from the new copy: %+v", st)
		}
		if h.suspects.Load() != nil {
			t.Fatal("digests are still suspect after the repair")
		}
		s.sealSegments() // the segment that took the new copy holds it once
		mustOK(t, s.Close())
		s, err = OpenStore(dir)
		mustOK(t, err)
		if vr, err := s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify: %v %+v", err, vr.Issues)
		}
		mustOK(t, s.Close())
	}
}

// TestDF157LostFileWrite: a file lost whole leaves nothing to tell its records apart; a write of its content is stored again.
func TestDF157LostFileWrite(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := &df141Lab{df120Lab: newDF120Lab(t, 12, true)}
	s, h := df157Serve(t, l.dir)
	defer s.Close()
	for _, p := range l.packs(t) {
		os.Remove(p)
	}
	if n := df157Exact(t, s, l.roots); n == 0 {
		t.Fatal("reads of lost packs succeeded")
	}
	if st := h.drain(t); st.Clean || st.Unavailable == 0 {
		t.Fatalf("status: %+v", st)
	}
	body := genRandomBytes(int64(37000+7), 3000+7*911) // k007 as the fixture wrote it
	_, err := s.PutObject("b", "k007", body, "application/octet-stream", nil)
	mustOK(t, err)
	s.purgeReadCaches()
	if _, b, err := s.GetObject("b", "k007"); err != nil || !bytes.Equal(b, body) {
		t.Fatalf("an acknowledged write is unreadable: %v", err)
	}
}

// TestDF157AbsentAtOpen: packs whose index was damaged, or whose file was lost, while the store was closed are not in the
// locator; a server rebuilds them from their sets when it starts.
func TestDF157AbsentAtOpen(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 5, 3, 2)
	packs := l.packs(t)
	orig := [][]byte{df141Read(t, packs[0]), df141Read(t, packs[1])}
	df141Overwrite(t, packs[0], int64(len(orig[0])-60), make([]byte, 60))
	os.Remove(packs[1])
	s, h := df157Serve(t, l.dir)
	if n := df157Exact(t, s, l.roots); n == 0 || len(s.packSnap().bad) != 1 {
		t.Fatalf("fixture: %d roots failed, bad packs %v", n, s.packSnap().bad)
	}
	h.absent()
	st := h.drain(t)
	if !st.Clean || st.PacksRebuilt != 2 || len(st.Lost) != 0 || len(s.packSnap().bad) != 0 {
		t.Fatalf("status: %+v, bad %v", st, s.packSnap().bad)
	}
	if n := df157Exact(t, s, l.roots); n != 0 {
		t.Fatalf("%d roots failed after the rebuild", n)
	}
	for i := range orig {
		if !bytes.Equal(df141Read(t, packs[i]), orig[i]) {
			t.Fatalf("pack %d came back with other bytes", i)
		}
	}
	mustOK(t, s.Close())
	l.exact(t)
}

// TestDF157Check: a requested check finds damage nobody read, in a pack and in a set file, and restores both; the status
// claims a full check only once every pack was read.
func TestDF157Check(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 8, 2)
	s, h := df157Serve(t, l.dir)
	packs := l.packs(t)
	set := l.setFiles(t, packs[1])[0]
	orig, parity := df141Read(t, packs[0]), df141Read(t, set)
	df141Overwrite(t, packs[0], 300, []byte{^orig[300]})
	df141Overwrite(t, set, int64(len(parity)/2), []byte{^parity[len(parity)/2]})
	if st := h.status(); st.AllCheckedSince != nil || !st.Clean {
		t.Fatalf("status before a check: %+v", st)
	}
	mustOK(t, h.request(nil))
	st := h.drain(t)
	if !st.Clean || st.AllCheckedSince == nil || st.PacksChecked != int64(len(packs)) || st.PacksRepaired != 1 || st.SetsRepaired != 1 || st.ChecksPending != 0 || len(st.SetFaults) != 0 {
		t.Fatalf("status after a check: %+v", st)
	}
	if !bytes.Equal(df141Read(t, packs[0]), orig) || !bytes.Equal(df141Read(t, set), parity) {
		t.Fatal("restored files differ")
	}
	// Found damage brings the packs not read since forward: they are all due within the alert period.
	h.mu.Lock()
	for k := range h.checked {
		h.checked[k] = healCheck{at: time.Now(), read: true}
	}
	h.force, h.alert = time.Time{}, time.Time{}
	h.mu.Unlock()
	if _, due, ok := h.nextCheck(); !ok || time.Until(due) < healCheckPeriod-time.Hour {
		t.Fatalf("the next check is due in %v", time.Until(due))
	}
	h.mu.Lock()
	h.alert = time.Now().Add(-healAlertPeriod)
	for k := range h.checked {
		h.checked[k] = healCheck{at: h.alert.Add(-time.Hour), read: true}
	}
	h.mu.Unlock()
	if st := h.status(); st.ChecksPending != len(packs) {
		t.Fatalf("%d of %d checks are due a day after damage was found", st.ChecksPending, len(packs))
	}
	if h.request([]string{"hot/" + strings.Repeat("0", 64)}) == nil {
		t.Fatal("an unknown pack was accepted")
	}
	mustOK(t, s.Close())
}

// TestDF157ShutdownAndCrash: Close during a rebuild leaves the damaged pack and no staging; a crash before the rename
// leaves the damaged pack, one after it the repaired pack, and the next server completes either.
func TestDF157ShutdownAndCrash(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df233Modes(t, df157ShutdownAndCrash)
}

func df157ShutdownAndCrash(t *testing.T, staged bool) {
	l := newDF141Lab(t, 0, 8, 2)
	pack := l.packs(t)[0]
	id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
	orig := df141Read(t, pack)
	damaged := bytes.Clone(orig)
	copy(damaged[2000:], make([]byte, 6000))
	mustOK(t, os.WriteFile(pack, damaged, 0o644))
	s, h := df157Serve(t, l.dir)
	h.add(healKey{tierHot, id}, "test", false)
	h.cancel()
	h.step()
	if h.status().Clean || !bytes.Equal(df141Read(t, pack), damaged) {
		t.Fatal("a canceled repair finished")
	}
	mustOK(t, s.Close())
	df157NoStaging(t, l.dir)
	points := []string{hookHealBeforePublish, hookHealPublished}
	if !staged {
		points = []string{hookMendPackBeforeWrite, hookMendPackWritten}
	}
	for _, point := range points {
		mustOK(t, os.WriteFile(pack, damaged, 0o644))
		s, h := df157Serve(t, l.dir)
		h.add(healKey{tierHot, id}, "test", false)
		withTestHook(t, func(p string) {
			if p == point {
				panic(simulatedCrash{point: p})
			}
		})
		runExpectingSimulatedCrash(t, func() { h.step() })
		testHook = nil
		want := damaged
		if point == hookHealPublished {
			want = orig
		}
		if got := df141Read(t, pack); point == hookMendPackWritten {
			// Cut after the first slice: every byte is the damaged or the repaired one, and some are repaired.
			for i := range got {
				if got[i] != orig[i] && got[i] != damaged[i] {
					t.Fatalf("%s: byte %d is neither", point, i)
				}
			}
			if bytes.Equal(got, damaged) || bytes.Equal(got, orig) {
				t.Fatalf("%s: one slice of several was to be written", point)
			}
		} else if !bytes.Equal(got, want) {
			t.Fatalf("%s: the pack is neither the damaged nor the repaired file", point)
		}
		h.mu.Lock()
		h.items = map[healKey]*healItem{}
		h.mu.Unlock()
		mustOK(t, s.Close())
		s, h = df157Serve(t, l.dir)
		h.add(healKey{tierHot, id}, "test", false)
		if st := h.drain(t); !st.Clean || !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("%s: after a restart: %+v", point, st)
		}
		mustOK(t, s.Close())
	}
	l.exact(t)
}

// TestDF157RecordForms: every record of packs with raw, static, numeric, reference and relative records is decoded from
// two of three domains, with the pack file gone.
func TestDF157RecordForms(t *testing.T) {
	useProductionLayout(t)
	g1CDCSpecific(t, "layout")
	walk, r := 0.0, rand.New(rand.NewPCG(5, 157))
	objs := df132Collection(157, 40)
	objs["grid"] = df139Array(100000, 2, 0, true, df139Terrain(100000, 1201))
	objs["walk"] = df139Array(50000, 4, 80, false, func(int) uint64 { walk += r.NormFloat64(); return uint64(int64(walk * 100)) })
	objs["text"], objs["noise"] = b5Text(157, 300<<10), genRandomBytes(157, 200<<10)
	dir := df132Store(t, objs)
	l := &df141Lab{df120Lab: &df120Lab{dir: dir}}
	base := t.TempDir()
	for i := range 3 {
		l.doms = append(l.doms, filepath.Join(base, fmt.Sprint(i)))
	}
	mustOK(t, protectInit(dir, protInitOptions{M: -1, Domains: l.doms, SharedDevice: true}))
	l.sync(t)
	s, h := df157Serve(t, dir)
	defer s.Close()
	mustOK(t, os.RemoveAll(l.doms[1]))
	codecs := map[byte]int{}
	for _, p := range l.packs(t) {
		info, es, err := loadPackFile(p)
		mustOK(t, err)
		info.path = p
		want := map[[32]byte][]byte{}
		st := s.packSnap()
		for _, e := range es {
			for _, loc := range st.appendLocs(nil, e.sha) {
				if st.packs[loc.pack].path == p {
					want[e.sha], err = st.readPacked(e.sha, loc)
					mustOK(t, err)
				}
			}
		}
		os.Remove(p)
		src := h.source(info)
		if src == nil {
			t.Fatalf("no source for %s", p)
		}
		for _, e := range es {
			if b := want[e.sha]; b != nil {
				got, err := src.record(e.sha)
				if err != nil || !bytes.Equal(got, b) {
					t.Fatalf("codec %d record: %v", e.codec, err)
				}
				codecs[e.codec]++
			}
		}
	}
	for _, c := range []byte{packCodecRaw, packCodecStatic, packCodecNum, packCodecRefPage2, packCodecRel2} {
		if codecs[c] == 0 {
			t.Errorf("no record of codec %d: %v", c, codecs)
		}
	}
}

// TestDF157Endpoint: the status and request interface over HTTP.
func TestDF157Endpoint(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 8, 2)
	s, err := openStoreWith(l.dir, true, true, false)
	mustOK(t, err)
	defer s.Close()
	srv := httptest.NewServer(NewServer(s, df120Creds, "us-east-1"))
	defer srv.Close()
	client := srv.Client()
	signer := testSigner{accessKey: df120Creds.AccessKeyID, secretKey: df120Creds.SecretAccessKey, region: "us-east-1"}
	call := func(method, body string, want int) (st HealStatus) {
		t.Helper()
		resp := doSignedRequest(t, client, srv.URL, signer, method, zeros3RepairPath, []byte(body), nil)
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %q: %d, want %d", method, body, resp.StatusCode, want)
		}
		if want < 300 {
			mustOK(t, json.NewDecoder(resp.Body).Decode(&st))
		}
		return st
	}
	if call(http.MethodGet, "", 200).Enabled {
		t.Fatal("repair is reported as running")
	}
	call(http.MethodPost, "", http.StatusConflict)
	s.startHealing()
	pack := l.packs(t)[0]
	orig := df141Read(t, pack)
	df141Overwrite(t, pack, 700, make([]byte, 300))
	call(http.MethodPost, `{"pack":"x"}`, http.StatusBadRequest)
	call(http.MethodPost, `{"packs":["x"]}`, http.StatusNotFound)
	call(http.MethodPost, `{"packs":["hot/`+strings.TrimSuffix(filepath.Base(pack), packFileSuffix)+`"]}`, http.StatusAccepted)
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if st := call(http.MethodGet, "", 200); st.Clean && st.PacksRepaired == 1 && st.Protected {
			break
		} else if time.Now().After(end) {
			t.Fatalf("status: %+v", st)
		}
	}
	if !bytes.Equal(df141Read(t, pack), orig) {
		t.Fatal("the repaired pack has other bytes")
	}
	if resp, err := client.Get(srv.URL + zeros3RepairPath); err != nil || resp.StatusCode/100 == 2 {
		t.Fatalf("an unsigned request was answered: %v", err)
	}
}
