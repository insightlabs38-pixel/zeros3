package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestMA1429WatermarkFairness(t *testing.T) {
	ma1428UseWatermark.Store(true)
	defer ma1428UseWatermark.Store(false)
	defer ma1429Rotate.Store(false)
	oldLayout := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldLayout }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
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
	var churn [2]int
	for mode := range 2 {
		ma1429Rotate.Store(mode == 1)
		s.maintRawSaving = nil
		s.rawProbeResume = [2]string{}
		seen := map[[2]string]bool{}
		for pass := range 6 {
			if pass < 4 {
				k := fmt.Sprintf("unrelated-%d-%d", mode, pass)
				_, e = s.PutObject("b", k, []byte(k), "text/plain", nil)
				mustOK(t, e)
				mustOK(t, s.DeleteObject("b", k))
				n := 0
				prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &n})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&prune))
				if prune.VersionsPruned == 0 {
					t.Fatal("need an actual committed unrelated prune")
				}
			}
			_, mark := s.journalEnd()
			var rep MaintReport
			accepted := s.maintScreenRaw(s.packSnap(), live, raw, 0, mark, &rep)
			for i := 1; i < len(accepted); i++ {
				if accepted[i-1].idx >= accepted[i].idx {
					t.Fatal("accepted order changed")
				}
			}
			for key := range s.maintRawSaving {
				seen[key] = true
			}
			t.Logf("MA1429 mode=%d pass=%d sampled_bytes=%d memo_now=%d ever_sampled=%d deferred=%d accepted=%d",
				mode, pass, rep.RawProbeBytes, len(s.maintRawSaving), len(seen), rep.PacksDeferred, len(accepted))
			if pass == 3 {
				churn[mode] = len(seen)
			}
			if pass == 5 && (len(s.maintRawSaving) != packs || rep.RawProbeBytes != 0) {
				t.Fatal("stationary watermark failed to converge")
			}
		}
	}
	if churn[0] >= packs || churn[1] != packs {
		t.Fatal("fixture did not distinguish fixed and rotated churn", churn)
	}
}
