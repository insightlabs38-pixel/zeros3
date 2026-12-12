//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

func TestLR599CompressionForecastAgainstStaging(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, true)
	for lane := range 3 {
		for seed := range 2 {
			t.Run(fmt.Sprintf("lane=%d/seed=%d", lane, seed), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer s.Close()
				const groups = 5
				for g := range groups {
					b := fmt.Sprintf("b%d", g)
					mustOK(t, s.CreateBucket(b))
					for i := range 24 {
						p := make([]byte, (128+i%5*64)<<10)
						r := rand.NewChaCha8([32]byte{byte(g), byte(i), byte(seed), 84})
						if lane == 0 || lane == 2 && (i+g+seed)%3 != 0 {
							_, e := r.Read(p)
							mustOK(t, e)
						} else {
							pos := (i*710353 + g*482071 + seed*2296287) % (len(source) - len(p))
							copy(p, source[pos:pos+len(p)])
							at := 2048 + g*1024
							_, e := r.Read(p[at : at+1024])
							mustOK(t, e)
						}
						_, e := s.PutObject(b, fmt.Sprintf("o%d", i), p, "application/octet-stream", nil)
						mustOK(t, e)
					}
					_, e := s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
					mustOK(t, e)
				}
				for g := range groups {
					b := fmt.Sprintf("b%d", g)
					for i := g + 9; i < 24; i++ {
						mustOK(t, s.DeleteObject(b, fmt.Sprintf("o%d", i)))
					}
					zero := 0
					pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: b, KeepLast: &zero})
					mustOK(t, e)
					mustOK(t, s.ApplyHistoryPrune(&pp))
				}
				_, e = s.gcOffline(true)
				mustOK(t, e)
				rr, e := s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !rr.OK() || rr.CurrentRootCount != 55 {
					t.Fatal("unexpected native live set")
				}
				live := rr.liveSet()
				st := s.packSnap()
				use := s.packUsagesLive(live)
				var ran int
				for _, u := range use {
					// Exclude tiny metadata-only packs; sample plenty of live data.
					if u.LogicalBytes < 1<<20 || u.LiveLogicalBytes < 1<<20 {
						continue
					}
					sampler := newRawSampler(st, live, 0)
					start := time.Now()
					frac, e := sampler.saving(u, 4<<20)
					sampleNS := time.Since(start).Nanoseconds()
					sampler.close()
					mustOK(t, e)
					_, entries, e := loadPackFile(st.packs[u.idx].path)
					mustOK(t, e)
					var liveRows []compactCandidate
					var actualLogical int64
					for _, entry := range entries {
						if live.has(entry.sha) && !isPackDict(entry.codec) {
							liveRows = append(liveRows, compactCandidate{sum: entry.sha, size: int64(entry.logical)})
							actualLogical += int64(entry.logical)
						}
					}
					comp := newBlockCompressor(true, 0)
					start = time.Now()
					p, rows, e := s.stagePack(tierHot, liveRows, s.casRead, func(_ compactCandidate, e error) error { return e }, comp)
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					if p == "" || len(rows) < len(liveRows) {
						t.Fatal("empty or different staging output")
					}
					info, _, e := verifyPackFile(p)
					mustOK(t, e)
					mustOK(t, os.Remove(p))
					predict := int64(float64(actualLogical)*(1-frac)) + int64(len(liveRows))*s.newPackRecordBytes() + packFixedBytes
					t.Logf("LR599 row lane=%d seed=%d source_live=%d rows=%d sample=%d prediction=%d actual=%d sample_ns=%d stage_ns=%d", lane, seed, actualLogical, len(liveRows), sampler.read, predict, info.size, sampleNS, ns)
					ran++
				}
				if ran != groups {
					t.Fatal("not all cohorts held live data", ran)
				}
			})
		}
	}
}
