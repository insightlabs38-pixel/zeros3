package main

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"
)

func TestMA1427RawBudgetFairness(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	const packs = 48
	const records = 40
	liveIDs := map[string]bool{}
	for p := range packs {
		b, e := s.newPackBuilder(tierHot, nil, records)
		mustOK(t, e)
		for i := range records {
			seed := 24000 + p*records + i
			data := b4Body(seed, 8192)
			if p%3 == 0 && i%2 == 0 {
				data = df72Text(seed, 8192)
			}
			d := sha256.Sum256(data)
			if i%4 != 0 {
				liveIDs[hex.EncodeToString(d[:])] = true
			}
			b.Add(d, data)
		}
		path, entries, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPack(tierHot, path, entries)
		mustOK(t, e)
	}
	live := liveSetFromMap(liveIDs)
	raw := s.packUsagesLive(live)
	if len(raw) != packs {
		t.Fatal("unexpected pack count", len(raw))
	}
	for _, p := range raw {
		if !p.rawCandidate() || !p.partiallyDead() || p.Utilization < 0.50 {
			t.Fatal("wrong candidate shape")
		}
	}
	var coverage [3]int
	for mode := range 3 {
		s.maintRawSaving = nil
		seen := map[[2]string]bool{}
		for pass := range 4 {
			order := raw
			if mode != 0 {
				s.maintRawSaving = nil
			}
			if mode == 2 {
				shift := pass * 17 % len(raw)
				order = append(slices.Clone(raw[shift:]), raw[:shift]...)
			}
			var rep MaintReport
			_ = s.maintScreenRaw(s.packSnap(), live, order, 0, &rep)
			for key := range s.maintRawSaving {
				seen[key] = true
			}
			t.Logf("MA1427 mode=%d pass=%d sampled_bytes=%d memo_now=%d ever_sampled=%d deferred=%d",
				mode, pass, rep.RawProbeBytes, len(s.maintRawSaving), len(seen), rep.PacksDeferred)
		}
		coverage[mode] = len(seen)
	}
	if coverage[0] != packs || coverage[1] >= packs || coverage[2] != packs {
		t.Fatal("fixture did not distinguish retained cache, blanket clearing, and rotated clearing", coverage)
	}
}
