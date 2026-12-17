package main

import (
	"context"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestMA4968CarryDeferralKeepsDeadWork(t *testing.T) {
	g1CDCSpecific(t, "layout")
	keepPackBytes := b4FixturePackBytes
	b4FixturePackBytes = 48 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = keepPackBytes }()
		return b4Fixture(t, 36, 8<<10)
	}()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	byPack := map[int32][]string{}
	for _, key := range slices.Sorted(maps.Keys(want)) {
		chunks := fb03Chunks(t, s, "b", key)
		if len(chunks) != 1 {
			t.Fatalf("body %q has %d chunks", key, len(chunks))
		}
		loc, ok := s.packLookup(chunks[0])
		if !ok {
			t.Fatalf("body %q was not packed", key)
		}
		byPack[loc.pack] = append(byPack[loc.pack], key)
	}
	var full []int32
	for _, idx := range slices.Sorted(maps.Keys(byPack)) {
		if len(byPack[idx]) > 1 {
			full = append(full, idx)
		}
	}
	if len(full) < 3 {
		t.Fatalf("need three multi-body actual packs, have %d", len(full))
	}
	for _, key := range append(slices.Clone(byPack[full[0]]), byPack[full[1]][0]) {
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	b4Prune(t, s)
	orig := s.packSnap()
	dead := orig.packs[full[0]]
	part := orig.packs[full[1]]
	headroom := b4Opts()
	headroom.MaxStageBytes = 256
	headroom.RecompressRaw = false
	first, e := s.maintainOnline(context.Background(), headroom)
	mustOK(t, e)
	if !strings.Contains(first.Deferred, "staging byte budget") || first.CandidatePacks < 2 || first.PacksRetired != 0 {
		t.Fatalf("carry did not hit stage cap after selecting both kinds: %+v", first)
	}
	for _, p := range []packInfo{dead, part} {
		if _, e := os.Stat(p.path); e != nil {
			t.Fatalf("failed carry changed source %s: %v", p.id, e)
		}
	}
	b4Check(t, s, want)
	headroom.Repack = false
	second, e := s.maintainOnline(context.Background(), headroom)
	mustOK(t, e)
	if second.Deferred != "" || second.PacksRetired != 1 || second.PackBytesReclaimed != dead.size || second.PacksWritten != 0 {
		t.Fatalf("same-cap dead-only recovery did not independently reclaim: %+v", second)
	}
	if _, e := os.Stat(dead.path); !os.IsNotExist(e) {
		t.Fatalf("fully dead pack still exists: %v", e)
	}
	if _, e := os.Stat(part.path); e != nil {
		t.Fatalf("mixed source changed: %v", e)
	}
	t.Logf("MA4968 stage_cap=%d first_candidates=%d first_retired=%d second_retired=%d dead_source=%d exact_survivors=%d", headroom.MaxStageBytes, first.CandidatePacks, first.PacksRetired, second.PacksRetired, second.PackBytesReclaimed, len(want))
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}
