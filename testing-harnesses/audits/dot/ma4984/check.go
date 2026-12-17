package main

import (
	"context"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA4984FreshEpochPreservesRevivedPack(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := b4FixturePackBytes
	b4FixturePackBytes = 48 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 48, 8<<10)
	}()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	byPack := map[int32][]string{}
	for _, key := range slices.Sorted(maps.Keys(want)) {
		sums := fb03Chunks(t, s, "b", key)
		if len(sums) != 1 {
			t.Fatalf("not a single-chunk body %s", key)
		}
		loc, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatalf("body %s not packed", key)
		}
		byPack[loc.pack] = append(byPack[loc.pack], key)
	}
	var idx []int32
	for _, i := range slices.Sorted(maps.Keys(byPack)) {
		if len(byPack[i]) > 1 {
			idx = append(idx, i)
		}
	}
	if len(idx) < 2 {
		t.Fatal("missing two distinct dead-pack geometries")
	}
	st := s.packSnap()
	a, b := st.packs[idx[0]], st.packs[idx[1]]
	reused := want[byPack[idx[0]][0]]
	for _, i := range idx[:2] {
		for _, k := range byPack[i] {
			mustOK(t, s.DeleteObject("b", k))
			delete(want, k)
		}
	}
	b4Prune(t, s)
	var once sync.Once
	var wrote bool
	var writeErr error
	testHook = func(h string) {
		if h == hookMaintReconciled {
			once.Do(func() {
				_, writeErr = s.PutObject("b", "revived", reused, "application/octet-stream", nil)
				wrote = true
			})
		}
	}
	defer func() { testHook = nil }()
	time.Sleep(10 * time.Millisecond)
	opt := b4Opts()
	opt.Repack, opt.Placement, opt.RecompressRaw = false, false, false
	opt.MaxStageBytes = 256
	first, e := s.maintainOnline(context.Background(), opt)
	testHook = nil
	mustOK(t, e)
	if !wrote {
		t.Fatal("reuse never acknowledged")
	}
	mustOK(t, writeErr)
	if first.CandidatePacks != 2 || first.LateRecords != 1 || first.PacksRetired != 0 || !strings.Contains(first.Deferred, "staging byte budget") {
		t.Fatalf("did not observe the single late-reuse stall of two sources: %+v", first)
	}
	for _, v := range []packInfo{a, b} {
		if _, e := os.Stat(v.path); e != nil {
			t.Fatalf("first epoch touched an original source: %v", e)
		}
	}
	want["revived"] = reused
	again, e := s.maintainOnline(context.Background(), opt)
	mustOK(t, e)
	if again.Placement != nil || again.CandidatePacks != 1 || again.Deferred != "" || again.PacksRetired != 1 || again.PacksWritten != 0 || again.PackBytesReclaimed != b.size {
		t.Fatalf("fresh GC-only epoch did not independently retire the unrelated pack: %+v", again)
	}
	if _, e := os.Stat(a.path); e != nil {
		t.Fatalf("source for the revived key not retained: %v", e)
	}
	if _, e := os.Stat(b.path); !os.IsNotExist(e) {
		t.Fatalf("still present unrelated dead source: %v", e)
	}
	b4Check(t, s, want)
	t.Logf("MA4984 stage_cap=%d interrupted_candidates=%d late=%d fresh_retired=%d reclaimed=%d newly_written=%d exact=%d", opt.MaxStageBytes, first.CandidatePacks, first.LateRecords, again.PacksRetired, again.PackBytesReclaimed, again.PacksWritten, len(want))
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}
