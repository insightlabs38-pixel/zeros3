package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA1350PrimaryProbeScale(t *testing.T) {
	for _, arm := range []struct {
		lane string
		dup  int
	}{{"text-duplicate", 51}, {"text-duplicate", 123}, {"text-duplicate", 205}, {"text-duplicate", 356}, {"random-control", 205}, {"text-primary", 205}} {
		lane := arm.lane
		for trial := range 4 {
			t.Run(fmt.Sprintf("%s-%d-%02d", lane, arm.dup, trial), func(t *testing.T) {
				_, s := mustCreateLocalStore(t)
				defer s.Close()
				want := map[string]bool{}
				keep := func(b []byte) []byte { sum := sha256.Sum256(b); want[hex.EncodeToString(sum[:])] = true; return b }
				var shared, primary [][]byte
				for i := range arm.dup {
					seed := trial*2048 + i
					b := b4Body(seed, 4096)
					if lane == "text-duplicate" {
						b = df72Text(seed, 4096)
					}
					shared = append(shared, keep(b))
				}
				for i := range 1024 - arm.dup {
					seed := trial*2048 + arm.dup + i
					b := b4Body(seed, 4096)
					if lane == "text-primary" {
						b = df72Text(seed, 4096)
					}
					primary = append(primary, keep(b))
				}
				first := append(append([][]byte(nil), shared...), keep(df72Text(trial+80000, 4096)))
				second := append(append([][]byte(nil), shared...), primary...)
				pa, _ := fb07AddRawPack(t, s, first...)
				pb, entries := fb07AddRawPack(t, s, second...)
				st := s.packSnap()
				live := liveSetFromMap(want)
				var u packUsage
				found := false
				for _, v := range s.packUsagesLive(live) {
					if v.ID == pb.id {
						u, found = v, true
						break
					}
				}
				if !found || pa.id == pb.id {
					t.Fatal("missing real overlapping packs")
				}
				if u.LiveRecords != len(primary) {
					t.Fatalf("wanted distinct ownership in second pack: %d", u.LiveRecords)
				}
				r := newRawSampler(st, live, 0)
				defer r.close()
				frac, e := r.saving(u, rawPassSampleBytes)
				mustOK(t, e)
				alt := newRawSampler(st, live, 0)
				corrected, e := alt.ma1347PrimarySaving(u, rawPassSampleBytes)
				mustOK(t, e)
				alt.close()
				for pair := range 5 {
					for slot := range 2 {
						mode := (pair + slot) % 2
						sampler := newRawSampler(st, live, 0)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var out float64
						var e error
						if mode == 0 {
							out, e = sampler.saving(u, rawPassSampleBytes)
						} else {
							out, e = sampler.ma1347PrimarySaving(u, rawPassSampleBytes)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						sampler.close()
						if mode == 0 && out != frac || mode == 1 && out != corrected {
							t.Fatal("repeat estimate changed")
						}
						t.Logf("MA1350-timing lane=%s dup=%d trial=%d pair=%d mode=%d alloc=%d ns=%d", lane, arm.dup, trial, pair, mode, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
					}
				}

				exact := newBlockCompressor(true, 0)
				var saved int64
				verified := 0
				for _, row := range entries {
					loc, ok := st.lookup(row.sha)
					if !ok || loc.pack != u.idx {
						continue
					}
					b, e := st.readPackedH(row.sha, loc, &r.handles)
					mustOK(t, e)
					if sha256.Sum256(b) != row.sha {
						t.Fatal("not verified original data")
					}
					enc, codec := exact.encode(b)
					if codec != packCodecRaw {
						saved += int64(len(b) - len(enc))
					}
					verified++
				}
				if verified != u.LiveRecords {
					t.Fatal("primary count mismatch", verified, u.LiveRecords)
				}
				observed := u.gainOf(frac)
				truth := u.Reclaimable + saved
				thresh := archiveMinBenefit * float64(u.Size)
				t.Logf("MA1350 lane=%s trial=%d primary=%d physical=%d sampled=%d estimate=%d exact=%d threshold=%.0f prediction=%t all_primary=%t corrected=%d new_prediction=%t dup=%d",
					lane, trial, u.LiveRecords, len(entries), r.read, observed, truth, thresh, float64(observed) >= thresh, float64(truth) >= thresh, u.gainOf(corrected), float64(u.gainOf(corrected)) >= thresh, arm.dup)
			})
		}
	}
}
