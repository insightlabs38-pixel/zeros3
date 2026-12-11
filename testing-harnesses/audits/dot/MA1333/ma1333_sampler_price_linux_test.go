package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
)

func TestMA1333SamplerBudgets(t *testing.T) {
	for _, size := range []int{4 << 10, 32 << 10, 128 << 10, 256 << 10} {
		for _, text := range []bool{false, true} {
			t.Run(fmt.Sprintf("bytes-%d-text-%t", size, text), func(t *testing.T) {
				_, s := mustCreateLocalStore(t)
				defer s.Close()
				keep := map[string]bool{}
				var bodies [][]byte
				for i := range 12 {
					b := b4Body(i, size)
					if text {
						b = df72Text(i, size)
					}
					sum := sha256.Sum256(b)
					bodies = append(bodies, b)
					keep[hex.EncodeToString(sum[:])] = true
				}
				pack, entries := fb07AddRawPack(t, s, bodies...)
				if len(entries) != len(bodies) || len(keep) != len(bodies) {
					t.Fatal("unexpected candidate deduplication")
				}
				live := liveSetFromMap(keep)
				all := s.packUsagesLive(live)
				if len(all) != 1 || all[0].ID != pack.id || all[0].LiveRecords != len(bodies) || all[0].CompressedRecs != 0 {
					t.Fatal("not an isolated raw candidate", len(all))
				}
				u := all[0]
				for _, limit := range []int64{127 << 10, 128 << 10, 256 << 10, rawPassSampleBytes} {
					r := newRawSampler(s.packSnap(), live, 0)
					f, e := r.saving(u, limit)
					r.close()
					if e != nil && !errors.Is(e, errRawSampleBudget) {
						t.Fatal(e)
					}
					if r.read > limit || f < 0 || f > 1 {
						t.Fatal("invalid global result", r.read, limit, f)
					}
					t.Logf("MA1333 size=%d text=%t global_limit=%d advertised_pack=%d read=%d estimate=%.6f defer=%t", size, text, limit, rawSamplePackBytes, r.read, f, errors.Is(e, errRawSampleBudget))
				}
				var rep MaintReport
				pass := s.maintScreenRaw(s.packSnap(), live, all, 0, &rep)
				if rep.RawProbeBytes > rawPassSampleBytes {
					t.Fatal("pass cap exceeded")
				}
				t.Logf("MA1333-pass size=%d text=%t probe=%d admitted=%d deferred=%d", size, text, rep.RawProbeBytes, len(pass), rep.PacksDeferred)
			})
		}
	}
}
