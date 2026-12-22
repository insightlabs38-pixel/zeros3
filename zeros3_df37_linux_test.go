package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// DF37: online rotation of the active segment (maintRotate, segMgr.rotate).

func df37SetRotateMin(t *testing.T, n int64) {
	t.Helper()
	old := segRotateMinBytes
	segRotateMinBytes = n
	t.Cleanup(func() { segRotateMinBytes = old })
}

// df37Open writes keys x 3 versions of ~400 KB (segment-sized objects) into
// an open maintainer store and leaves them in the active segment: history is
// cold by the built-in policy, so the segment holds placement debt.
func df37Open(t *testing.T, keys int) (*Store, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	cur := map[string][]byte{}
	for v := range 3 {
		for k := range keys {
			key := fmt.Sprintf("k%02d", k)
			body := df31Body(uint64(k*10+v), 400_000+k*1000)
			_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
			mustOK(t, err)
			cur[key] = body
		}
	}
	if s.segs == nil || s.segs.activeRecords.Load() == 0 {
		t.Fatal("fixture: nothing in the active segment")
	}
	return s, cur
}

// df37Converge runs passes until placement finds nothing and no pass rotated.
func df37Converge(t *testing.T, s *Store, opt MaintOptions, max int) []MaintReport {
	t.Helper()
	var reps []MaintReport
	for range max {
		rep, err := s.maintainOnline(context.Background(), opt)
		if err != nil {
			t.Fatalf("pass: %v (%+v)", err, rep)
		}
		reps = append(reps, rep)
		p := rep.Placement
		if p == nil || p.PolicyError != "" || p.RotateError != "" {
			t.Fatalf("placement report: %+v", p)
		}
		if rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && p.RotatedBytes == 0 && !p.RotateWaiting {
			return reps
		}
	}
	t.Fatalf("no convergence in %d passes: %+v", max, reps[len(reps)-1].Placement)
	return nil
}

// TestDF37RotateActiveSegmentPlacesHistory: with readers and a writer running,
// a pass seals an active segment holding cold-bound history and the next pass
// places it; without rotation the same store converges with the history hot.
func TestDF37RotateActiveSegmentPlacesHistory(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	for _, rotate := range []bool{false, true} {
		t.Run(fmt.Sprintf("rotate=%v", rotate), func(t *testing.T) {
			df37SetRotateMin(t, map[bool]int64{false: math.MaxInt64, true: 1 << 20}[rotate])
			s, cur := df37Open(t, 8)
			tr := &df31Traffic{acked: map[string][][]byte{}}
			for k, b := range cur {
				tr.acked[k] = [][]byte{b}
			}
			stop := make(chan struct{})
			var wg sync.WaitGroup
			tr.run(s, stop, &wg, 3)
			opt := defaultMaintOptions()
			opt.Placement, opt.Wait = true, time.Minute
			// DF117: a placement pass also seals a quiet segment by the DF85 rule (with RecompressRaw); the
			// control disables both rules.
			opt.RecompressRaw = rotate
			// Passes beside the traffic (the writer keeps adding history, so
			// these need not converge), then convergence once it stops.
			var reps []MaintReport
			for range 4 {
				rep, err := s.maintainOnline(context.Background(), opt)
				if err != nil || rep.Placement == nil || rep.Placement.RotateError != "" {
					t.Fatalf("pass beside traffic: %v %+v", err, rep.Placement)
				}
				reps = append(reps, rep)
			}
			close(stop)
			wg.Wait()
			if len(tr.failures) > 0 {
				t.Fatalf("traffic: %v", tr.failures)
			}
			reps = append(reps, df37Converge(t, s, opt, 20)...)
			rotated, placed := int64(0), 0
			for _, r := range reps {
				rotated += r.Placement.RotatedBytes
				placed += r.Placement.Packs
			}
			_, cold, _ := df31Census(s)
			first := reps[0].Placement
			t.Logf("%d passes, rotated %d B, placed %d packs, cold %d; first pass eligible %d B; %d reads %d writes",
				len(reps), rotated, placed, cold, first.ActiveEligibleBytes, tr.reads.Load(), tr.writes.Load())
			// 8 keys x 2 history versions x ~400 KB are cold-bound.
			if first.ActiveEligibleBytes < 6_000_000 {
				t.Fatalf("first pass saw %d eligible bytes in the active segment", first.ActiveEligibleBytes)
			}
			if rotate {
				if rotated == 0 || cold == 0 || placed == 0 {
					t.Fatalf("rotation: rotated %d, cold packs %d, placed %d", rotated, cold, placed)
				}
				if got := s.segs.nRotations.Load(); got == 0 {
					t.Fatal("no rotation counted")
				}
				last := reps[len(reps)-1].Placement
				if last.ActiveEligibleBytes >= segRotateMinBytes {
					t.Fatalf("converged with %d eligible bytes still in the active segment", last.ActiveEligibleBytes)
				}
			} else if rotated != 0 || cold != 0 {
				t.Fatalf("without rotation: rotated %d, cold packs %d", rotated, cold)
			}
			for k := range tr.acked {
				got, err := df31Read(s, k)
				if err != nil || !tr.admissible(k, got) || !bytes.Equal(got, tr.acked[k][len(tr.acked[k])-1]) {
					t.Fatalf("%s: %v", k, err)
				}
			}
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("deep verify: %v %+v", err, res.Issues)
			}
			dir := s.root
			mustOK(t, s.Close())
			r, err := openStoreWith(dir, true, true, true)
			mustOK(t, err)
			defer r.Close()
			if res, err := r.Verify(true); err != nil || !res.OK() {
				t.Fatalf("deep verify after reopen: %v %+v", err, res.Issues)
			}
			for k := range tr.acked {
				got, err := df31Read(r, k)
				if err != nil || !bytes.Equal(got, tr.acked[k][len(tr.acked[k])-1]) {
					t.Fatalf("%s after reopen: %v", k, err)
				}
			}
		})
	}
}

// TestDF37RotateThreshold: below the minimum, or when eligible payload is
// under a quarter of the segment, nothing rotates.
func TestDF37RotateThreshold(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	df37SetRotateMin(t, 64<<20)
	s, _ := df37Open(t, 4)
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.Placement.RotatedBytes != 0 || rep.Placement.ActiveEligibleBytes == 0 {
		t.Fatalf("above-threshold rotation or no measurement: %+v", rep.Placement)
	}
	// Current-only content: nothing eligible however low the minimum.
	segRotateMinBytes = 1
	s2, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s2.Close()
	mustOK(t, s2.CreateBucket("b"))
	for k := range 6 {
		_, err := s2.PutObject("b", fmt.Sprintf("u%d", k), df31Body(uint64(k), 300_000), "", nil)
		mustOK(t, err)
	}
	rep, err = s2.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.Placement.RotatedBytes != 0 || rep.Placement.ActiveEligibleBytes != 0 {
		t.Fatalf("current-only segment rotated: %+v", rep.Placement)
	}
	// Placement off: no targets, no rotation.
	opt.Placement = false
	rep, err = s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if s.segs.nRotations.Load() != 0 {
		t.Fatalf("rotation without placement: %+v", rep)
	}
}

// TestDF37RotateConcurrentCommits: rotations interleaved with many concurrent
// group commits lose and duplicate nothing; every acknowledged object reads
// back exactly, before and after reopen.
func TestDF37RotateConcurrentCommits(t *testing.T) {
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	var mu sync.Mutex
	acked := map[string][]byte{}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for w := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 60; i++ {
				key := fmt.Sprintf("w%d/%03d", w, i)
				body := df31Body(uint64(w*1000+i), 3_000+(i*977)%40_000)
				if _, err := s.PutObject("b", key, body, "", nil); err != nil {
					t.Errorf("put %s: %v", key, err)
					return
				}
				mu.Lock()
				acked[key] = body
				mu.Unlock()
			}
		}()
	}
	var rotations atomic.Int64
	var rw sync.WaitGroup
	rw.Add(1)
	go func() {
		defer rw.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			n, err := s.segs.rotate(func(_ uint64, entries []packEntry, _ int64) bool { return len(entries) >= 4 })
			if err != nil {
				t.Errorf("rotate: %v", err)
				return
			}
			if n > 0 {
				rotations.Add(1)
			}
			time.Sleep(time.Millisecond)
		}
	}()
	wg.Wait()
	close(stop)
	rw.Wait()
	t.Logf("%d objects, %d rotations, %d seals", len(acked), rotations.Load(), s.segs.nSeals.Load())
	if rotations.Load() < 3 {
		t.Fatalf("only %d rotations", rotations.Load())
	}
	check := func(s *Store, stage string) {
		t.Helper()
		for k, b := range acked {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, b) {
				t.Fatalf("%s %s: %v", stage, k, err)
			}
		}
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("%s deep verify: %v %+v", stage, err, res.Issues)
		}
	}
	check(s, "live")
	mustOK(t, s.Close())
	r, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer r.Close()
	check(r, "reopen")
}

// TestDF37RotateSealFailure: a failed seal of a rotated segment keeps its
// records readable, writers continue on a fresh segment, and the segment is
// sealed by the next pause (or the next open).
func TestDF37RotateSealFailure(t *testing.T) {
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	put := func(k string, n int) []byte {
		b := df31Body(uint64(len(k)*7919+n), n)
		_, err := s.PutObject("b", k, b, "", nil)
		mustOK(t, err)
		return b
	}
	acked := map[string][]byte{"a": put("a", 20_000), "b": put("b", 30_000)}
	var fail atomic.Bool
	old := segSync
	segSync = func(f *os.File) error {
		if fail.Load() {
			return errors.New("injected seal fsync failure")
		}
		return old(f)
	}
	t.Cleanup(func() { segSync = old })
	fail.Store(true)
	n, err := s.segs.rotate(func(uint64, []packEntry, int64) bool { return true })
	fail.Store(false)
	if err == nil || n != 0 {
		t.Fatalf("rotate with a failing seal: %d %v", n, err)
	}
	s.segs.mu.Lock()
	retired := len(s.segs.retired)
	s.segs.mu.Unlock()
	if retired != 1 {
		t.Fatalf("%d retired segments", retired)
	}
	acked["c"] = put("c", 25_000) // a fresh segment
	for k, b := range acked {
		if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	s.sealSegments() // the retired segment seals now
	s.segs.mu.Lock()
	retired = len(s.segs.retired)
	s.segs.mu.Unlock()
	if retired != 0 {
		t.Fatalf("%d segments left unsealed after pause", retired)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
	mustOK(t, s.Close())
	r, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer r.Close()
	for k, b := range acked {
		if _, got, err := r.GetObject("b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s after reopen: %v", k, err)
		}
	}
}

// TestDF37RotateCrash: process death at every seal boundary of a rotation
// (in-process panic, files copied as they are) recovers every acknowledged
// object and verifies deeply.
func TestDF37RotateCrash(t *testing.T) {
	for _, point := range []string{hookSegSealWritten, hookSegSealSynced, hookSegBeforeRename, hookSegAfterRename, hookSegSealed} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, err := openStoreWith(dir, true, true, true)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			acked := map[string][]byte{}
			for i := range 5 {
				k := fmt.Sprintf("o%d", i)
				acked[k] = df31Body(uint64(40+i), 12_000+i*3000)
				_, err := s.PutObject("b", k, acked[k], "", nil)
				mustOK(t, err)
			}
			var crashed atomic.Bool
			withTestHook(t, func(p string) {
				if crashed.Load() || p == point {
					crashed.Store(true)
					panic(simulatedCrash{point: p})
				}
			})
			func() {
				defer func() { recover() }()
				s.segs.rotate(func(uint64, []packEntry, int64) bool { return true })
			}()
			if !crashed.Load() {
				t.Fatalf("%s never fired", point)
			}
			waitSegIdle(t, s)
			testHook = nil
			snap := t.TempDir()
			copyTree(t, dir, snap)
			s.Close()
			r, err := OpenStore(snap)
			mustOK(t, err)
			defer r.Close()
			for k, b := range acked {
				if _, got, err := r.GetObject("b", k); err != nil || !bytes.Equal(got, b) {
					t.Fatalf("%s after crash at %s: %v", k, point, err)
				}
			}
			if res, err := r.Verify(true); err != nil || !res.OK() {
				t.Fatalf("deep verify after crash at %s: %v %+v", point, err, res.Issues)
			}
		})
	}
}

// TestDF37RunnerContinuesBacklog: a pass whose budget leaves misplaced packs
// pending is continued after a short gap, not after the (hour-long) interval;
// the drained store reports nothing pending and schedules no continuation.
func TestDF37RunnerContinuesBacklog(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	old := maintContinueMinGap
	maintContinueMinGap = 10 * time.Millisecond
	t.Cleanup(func() { maintContinueMinGap = old })
	dir, cur := df31Fixture(t, nil, 8)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	hot0, _, _ := df31Census(s)
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait, opt.MaxSourcePacks = true, time.Minute, 1
	mustOK(t, s.startMaintenance(opt, time.Hour, -1))
	defer s.stopMaintenance()
	s.triggerMaintenance()
	deadline := time.Now().Add(60 * time.Second)
	var st MaintStatus
	for {
		st = s.maintenanceStatus()
		if l := st.Last; l != nil && !st.Running && st.ContinueAt == nil && st.Continued > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("backlog not drained: %+v", st)
		}
		time.Sleep(20 * time.Millisecond)
	}
	_, cold, _ := df31Census(s)
	p := st.Last.Placement
	t.Logf("%d hot packs at start; %d passes, %d continuations; cold %d; last %+v", hot0, st.Passes, st.Continued, cold, p)
	if st.Passes < 2 || st.Continued != st.Passes-1 || cold == 0 || p.PendingPacks != 0 {
		t.Fatalf("status after drain: %+v placement %+v", st, p)
	}
	s.stopMaintenance()
	if rep, err := s.maintainOnline(context.Background(), opt); err != nil || rep.Placement.MisplacedPacks != 0 || rep.continuation() {
		t.Fatalf("a pass after the drain: %v %+v", err, rep.Placement)
	}
	for k, b := range cur {
		if got, err := df31Read(s, k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
}

// TestDF37ContinuationRule: only progress with budgeted work left continues.
func TestDF37ContinuationRule(t *testing.T) {
	r := &maintRunner{every: time.Hour}
	t0 := time.Now()
	cases := []struct {
		name string
		rep  MaintReport
		want bool
	}{
		{"nothing", MaintReport{}, false},
		{"done", MaintReport{PacksRetired: 2, PacksWritten: 1}, false},
		{"repack backlog", MaintReport{PacksRetired: 8, PacksDeferred: 3}, true},
		{"placement backlog", MaintReport{Placement: &PlacementReport{Packs: 1, PendingPacks: 4}}, true},
		{"rotated", MaintReport{Placement: &PlacementReport{RotatedBytes: 1 << 20}}, true},
		{"offload backlog", MaintReport{Placement: &PlacementReport{Offload: &RemoteOffloadReport{Objects: 1, PendingPacks: 2}}}, true},
		{"shard directory backlog", MaintReport{ShardDirsRemoved: 2048, ShardDirsPending: 900}, true}, // DF105
		{"shard directories done", MaintReport{ShardDirsRemoved: 300}, false},
		{"shard directories not removable", MaintReport{ShardDirsPending: 900}, false},
		{"loose backlog", MaintReport{PacksWritten: 1, LooseDeferred: 5}, true}, // DF126
		{"loose files left to probe", MaintReport{LooseProbed: 9, LooseDeferred: 5}, true},
		{"loose files past the bounds, none packed", MaintReport{LooseDeferred: 5}, false},
		{"dead files past MaxDeletes", MaintReport{ChunksDeleted: 9, DeadDeferred: true}, true},
		{"dead files all pinned", MaintReport{DeadDeferred: true, RetainedPinned: 9}, false},
		{"no progress", MaintReport{PacksDeferred: 3, Placement: &PlacementReport{PendingPacks: 4, SpaceDeferred: 4}}, false},
		{"deferred", MaintReport{PacksRetired: 8, PacksDeferred: 3, Deferred: "a shared opener holds the reader lease"}, false},
		{"failed", MaintReport{PacksRetired: 8, PacksDeferred: 3, Error: "x"}, false},
		{"canceled", MaintReport{PacksRetired: 8, PacksDeferred: 3, Canceled: true}, false},
	}
	for _, c := range cases {
		if got := c.rep.continuation(); got != c.want {
			t.Errorf("%s: continuation %v, want %v", c.name, got, c.want)
		}
	}
	rep := MaintReport{Started: t0, Finished: t0.Add(4 * time.Second)}
	if g := r.continueGap(&rep); g != 4*time.Second {
		t.Fatalf("50%% default duty: gap %v", g)
	}
	r.opt.DutyPercent = 20
	if g := r.continueGap(&rep); g != 16*time.Second {
		t.Fatalf("20%% duty: gap %v", g)
	}
	r.every = 10 * time.Second
	if g := r.continueGap(&rep); g != 10*time.Second {
		t.Fatalf("gap past the interval: %v", g)
	}
	rep.Finished = t0
	if g := r.continueGap(&rep); g != maintContinueMinGap {
		t.Fatalf("minimum gap: %v", g)
	}
}

// TestDF37SealedPackKeyFNV: the allocation-free key is FNV-1a 64 of
// "<tier>/<id>" exactly as the previous fnv.New64a code computed it.
func TestDF37SealedPackKeyFNV(t *testing.T) {
	for _, id := range []string{"", "a", "seg-0000000000000001", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"} {
		for tr := range numTiers {
			f := fnv.New64a()
			f.Write([]byte(tr.String()))
			f.Write([]byte{'/'})
			f.Write([]byte(id))
			if got, want := sealedPackKey(tr, id), f.Sum64(); got != want {
				t.Fatalf("%v/%q: %x want %x", tr, id, got, want)
			}
		}
	}
}

// df37ClassifyOracle is classifyPack as it was before Dot MA19-002 (two
// locator walks, st.designated).
func df37ClassifyOracle(s *Store, st *packState, idx int32, tg *tierTargets) packClass {
	p := st.packs[idx]
	_, entries, err := loadPackFile(p.path)
	if err != nil {
		return packClass{records: -1}
	}
	c := packClass{records: len(entries)}
	var locs [4]packLoc
	for _, e := range entries {
		w, live := tg.of(e.sha)
		if !live {
			c.dead++
			c.deadStored += int64(e.stored)
			continue
		}
		other := false
		for _, loc := range st.appendLocs(locs[:0], e.sha) {
			if loc.tier == w.t && loc.pack != idx {
				other = true
			}
		}
		switch {
		case w.t == p.tier && st.designated(e.sha, idx):
			c.keep++
			c.keepStored += int64(e.stored)
			c.keepLogical += int64(e.logical)
		case other:
			c.redundant++
		default:
			c.moved++
			c.movedMask |= 1 << w.t
			c.movedStored += int64(e.stored)
			c.movedLogical += int64(e.logical)
		}
	}
	return c
}

// TestDF37ClassifyOneWalk: classifyPack equals the two-walk oracle on every
// sealed pack, before and after placement, including stores holding
// redundant copies of a chunk in several packs of one tier.
func TestDF37ClassifyOneWalk(t *testing.T) {
	dir, _ := df31Fixture(t, nil, 6)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	// Redundant copies: the same bodies again under new keys in fresh packs.
	for k := range 3 {
		_, err := s.PutObject("b", fmt.Sprintf("dup%d", k), df31Body(uint64(k*10+2), 400_000+k*1000), "", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	check := func(stage string) {
		t.Helper()
		pr := &PlacementReport{}
		tg, obs := s.maintPlacementTargets(pr)
		if tg == nil {
			t.Fatalf("targets: %+v", pr)
		}
		if _, err := s.reachabilityScanOpts(reachOpts{obs: obs}); err != nil {
			t.Fatal(err)
		}
		st := s.packSnap()
		n := 0
		for i, p := range st.packs {
			if p.open || st.isGone(uint32(i)) {
				continue
			}
			got, err := s.classifyPack(st, int32(i), tg, nil)
			mustOK(t, err)
			if want := df37ClassifyOracle(s, st, int32(i), tg); got != want {
				t.Fatalf("%s pack %s: %+v want %+v", stage, p.label(), got, want)
			}
			n++
		}
		t.Logf("%s: %d packs equal", stage, n)
	}
	check("fixture")
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait, opt.MaxSourcePacks = true, time.Minute, 2
	mustOK2(s.maintainOnline(context.Background(), opt))
	check("after one placement pass")
}

func mustOK2[T any](_ T, err error) {
	if err != nil {
		panic(err)
	}
}

// TestDF37RotateWaitsForQuiet: a segment first seen, or grown since the last
// pass, is not rotated below half its roll size; it is marked waiting (with
// one re-check continuation on first sight) and rotated once a pass finds it
// unchanged. A large eligible payload rotates even while growing.
func TestDF37RotateWaitsForQuiet(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	df37SetRotateMin(t, 1<<20)
	s, _ := df37Open(t, 8) // ~6.4 MB eligible of ~9.7 MB, below 16 MiB
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	pass := func() *PlacementReport {
		t.Helper()
		rep, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
		return rep.Placement
	}
	p := pass()
	if p.RotatedBytes != 0 || !p.RotateWaiting || !p.rotateRecheck {
		t.Fatalf("first sight: %+v", p)
	}
	if !(&MaintReport{Placement: p}).continuation() {
		t.Fatal("first sight should re-check after a gap")
	}
	_, err := s.PutObject("b", "grow", df31Body(77, 300_000), "", nil) // the writer is active
	mustOK(t, err)
	p = pass()
	if p.RotatedBytes != 0 || !p.RotateWaiting || p.rotateRecheck {
		t.Fatalf("growing: %+v", p)
	}
	if (&MaintReport{Placement: p}).continuation() {
		t.Fatal("a growing segment must not drive continuations")
	}
	p = pass() // unchanged since the last pass: quiet
	if p.RotatedBytes == 0 || p.RotateWaiting {
		t.Fatalf("quiet: %+v", p)
	}
	// Half a roll size of eligible payload rotates even while growing.
	oldTarget := segTargetBytes
	segTargetBytes = 11 << 20 // half is below the 6.4 MB of history written next; no roll
	t.Cleanup(func() { segTargetBytes = oldTarget })
	for v := range 3 {
		for k := range 8 {
			_, err := s.PutObject("b", fmt.Sprintf("k%02d", k), df31Body(uint64(500+k*10+v), 400_000), "", nil)
			mustOK(t, err)
		}
	}
	p = pass()
	if p.RotatedBytes == 0 {
		t.Fatalf("large eligible payload while growing: %+v", p)
	}
}

// FuzzDF37ContinueGap: the continuation gap stays within [min gap, interval]
// and, inside those bounds, equals the duty-scaled pass time, for any pass
// duration (including clock steps backwards), duty and interval.
func FuzzDF37ContinueGap(f *testing.F) {
	f.Add(int64(4e9), 0, int64(3600e9))
	f.Add(int64(0), 50, int64(0))
	f.Add(int64(-5e9), 1, int64(10e9))
	f.Add(int64(math.MaxInt64/2), 99, int64(1))
	f.Add(int64(math.MaxInt64/2), 1, int64(3600e9)) // overflow without saturation
	f.Fuzz(func(t *testing.T, took int64, duty int, every int64) {
		if duty < 0 || duty > 100 || every < 0 {
			t.Skip() // flag validation keeps duty in [0,100]; a negative interval disables the runner
		}
		r := &maintRunner{every: time.Duration(every)}
		r.opt.DutyPercent = duty
		t0 := time.Unix(0, 0)
		rep := MaintReport{Started: t0, Finished: t0.Add(time.Duration(took))}
		g := r.continueGap(&rep)
		if every > 0 && g > time.Duration(every) {
			t.Fatalf("gap %v past the interval %v", g, time.Duration(every))
		}
		if (every == 0 || time.Duration(every) >= maintContinueMinGap) && g < maintContinueMinGap {
			t.Fatalf("gap %v below the minimum", g)
		}
		// Independent model in float64: pass time / duty share, saturating.
		d := float64(cmp.Or(duty, 50))
		model := float64(time.Duration(took)/time.Duration(cmp.Or(duty, 50))) * (100 - d)
		if took >= 0 && every > 0 && model >= float64(every) && g != time.Duration(every) {
			t.Fatalf("a long pass (%v, duty %d) must wait the whole interval %v, got %v", time.Duration(took), duty, time.Duration(every), g)
		}
		if took >= 0 && model < float64(math.MaxInt64)/2 && (every == 0 || model < float64(every)) && model >= float64(maintContinueMinGap) {
			if diff := math.Abs(float64(g) - model); diff > model*1e-9+1 {
				t.Fatalf("gap %v, model %v", g, time.Duration(model))
			}
		}
	})
}

// TestDF37RotateQuarterRule: eligible payload above the minimum but under a
// quarter of a mostly current segment never rotates, quiet or not.
func TestDF37RotateQuarterRule(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	df37SetRotateMin(t, 100_000)
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for k := range 12 { // current content
		_, err := s.PutObject("b", fmt.Sprintf("cur%02d", k), df31Body(uint64(900+k), 300_000), "", nil)
		mustOK(t, err)
	}
	for v := range 2 { // one history version: ~300 KB eligible of ~4.2 MB
		_, err := s.PutObject("b", "hist", df31Body(uint64(990+v), 300_000), "", nil)
		mustOK(t, err)
	}
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	for i := range 3 {
		rep, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
		p := rep.Placement
		if p.ActiveEligibleBytes < 250_000 || p.RotatedBytes != 0 || p.RotateWaiting {
			t.Fatalf("pass %d: %+v", i, p)
		}
	}
}
