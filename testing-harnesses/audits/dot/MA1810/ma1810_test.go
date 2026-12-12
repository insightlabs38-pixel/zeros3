package main

import (
	"context"
	"maps"
	"slices"
	"testing"
)

func TestMA1810StageTightThenRelaxed(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := b4FixturePackBytes
	b4FixturePackBytes = 48 << 10
	base, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 24, 8<<10)
	}()
	s := b4OpenMaint(t, base)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	byPack := map[int32][]string{}
	for _, key := range slices.Sorted(maps.Keys(want)) {
		sums := fb03Chunks(t, s, "b", key)
		if len(sums) != 1 {
			t.Fatal("wrong fixture object layout")
		}
		v, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatal("expected native packed fixture")
		}
		byPack[v.pack] = append(byPack[v.pack], key)
	}
	var full []int32
	for _, i := range slices.Sorted(maps.Keys(byPack)) {
		if len(byPack[i]) > 1 {
			full = append(full, i)
		}
	}
	if len(full) < 3 {
		t.Fatal("not enough native source packs")
	}
	for _, key := range append(slices.Clone(byPack[full[0]]), byPack[full[1]][0], byPack[full[2]][0]) {
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	b4Prune(t, s)
	opt := b4Opts()
	opt.Compress = false
	opt.RecompressRaw = false
	opt.MaxLivePercent = 99
	opt.MaxRewriteBytes = 1 << 20
	opt.MaxStageBytes = 1 << 10
	first, e := s.maintainOnline(context.Background(), opt)
	mustOK(t, e)
	if first.Deferred != "" || first.PacksRetired != 1 || first.BytesWritten != 0 || first.PacksDeferred < 2 || first.DeadSourceBytes == 0 {
		t.Fatalf("fully dead should proceed while raw rewrites wait: %+v", first)
	}
	if s.maintIdle() {
		t.Fatal("constrained pass cannot be memoized as idle")
	}
	opt.MaxStageBytes = 256 << 10
	second, e := s.maintainOnline(context.Background(), opt)
	mustOK(t, e)
	if second.Deferred != "" || second.PacksRetired < 2 || second.BytesWritten <= 0 || second.BytesWritten > opt.MaxStageBytes {
		t.Fatalf("relaxed cap did not make progress: %+v", second)
	}
	t.Logf("MA1810 row tight_retired=%d tight_written=%d deferred=%d relaxed_retired=%d relaxed_written=%d", first.PacksRetired, first.BytesWritten, first.PacksDeferred, second.PacksRetired, second.BytesWritten)
	mustOK(t, s.Close())
	s = nil
	b4Verify(t, base, want)
}
