package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"runtime"
	"testing"
)

func TestMA1424LazyRawSampler(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	const n = 128
	b, e := s.newPackBuilder(tierHot, nil, n)
	mustOK(t, e)
	mark := make(map[string]bool, n)
	for i := range n {
		x := df72Text(7710+i, 4096)
		if i%3 == 0 {
			x = b4Body(7710+i, 4096)
		}
		d := sha256.Sum256(x)
		mark[hex.EncodeToString(d[:])] = true
		b.Add(d, x)
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	pi, e := s.publishPack(tierHot, path, entries)
	mustOK(t, e)
	live := liveSetFromMap(mark)
	var u packUsage
	for _, p := range s.packUsagesLive(live) {
		if p.ID == pi.id {
			u = p
		}
	}
	if u.LiveRecords != n || !u.rawCandidate() {
		t.Fatal("no valid fully live raw source")
	}
	st := s.packSnap()
	for _, block := range []uint8{0, 13, 16} {
		cold := newRawSampler(st, live, block)
		if cold.comp != nil {
			t.Fatal("eager compression construction")
		}
		_, e := cold.saving(u, 0)
		if !errors.Is(e, errRawSampleBudget) || cold.comp != nil || cold.read != 0 {
			t.Fatal("budget-only probe created a compressor", e)
		}
		a, e := cold.saving(u, rawPassSampleBytes)
		mustOK(t, e)
		if cold.comp == nil || cold.read <= 0 {
			t.Fatal("actual probe did not construct compressor")
		}
		eager := newRawSampler(st, live, block)
		eager.comp = newBlockCompressor(true, block)
		x, e := eager.saving(u, rawPassSampleBytes)
		mustOK(t, e)
		if math.Float64bits(a) != math.Float64bits(x) || eager.read != cold.read {
			t.Fatal("fresh sampling diverged", block, a, x, eager.read, cold.read)
		}
		cold.close()
		eager.close()
		first := MaintReport{}
		_ = s.maintScreenRaw(st, live, []packUsage{u}, block, &first)
		if first.RawProbeBytes == 0 {
			t.Fatal("expected fresh real sample")
		}
		for i := range 4 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			memo := MaintReport{}
			_ = s.maintScreenRaw(st, live, []packUsage{u}, block, &memo)
			runtime.ReadMemStats(&after)
			if memo.RawProbeBytes != 0 {
				t.Fatal("memo unexpectedly reread payload")
			}
			t.Logf("MA1424 block=%d pair=%d memo_alloc=%d", block, i, after.TotalAlloc-before.TotalAlloc)
		}
	}
}
