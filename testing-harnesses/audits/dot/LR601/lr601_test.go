//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"
)

func TestLR601AdaptiveWindowForecastHoldout(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, true)
	for lane := range 4 {
		for seed := range 2 {
			seed += 2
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
						if lane == 0 || lane >= 2 && (i*13+g*7+seed)%10 < []int{0, 0, 3, 7}[lane] {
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
					path := st.packs[u.idx].path
					_, entries, e := loadPackFile(path)
					mustOK(t, e)
					var liveRows []compactCandidate
					var liveEntries []packEntry
					var ends []int64
					var actualLogical int64
					for _, entry := range entries {
						if live.has(entry.sha) && !isPackDict(entry.codec) {
							if entry.codec != packCodecRaw {
								t.Fatal("expected healthy raw source fixture")
							}
							liveRows = append(liveRows, compactCandidate{sum: entry.sha, size: int64(entry.logical)})
							liveEntries = append(liveEntries, entry)
							actualLogical += int64(entry.logical)
							ends = append(ends, actualLogical)
						}
					}
					startWindow := time.Now()
					f, e := os.Open(path)
					mustOK(t, e)
					var win [32 << 10]byte
					sample := func(stratum, span, width int) (int64, int64) {
						at := (2*int64(stratum) + 1) * actualLogical / int64(2*span)
						j, _ := slices.BinarySearch(ends, at+1)
						entry := liveEntries[j]
						position := at
						if j > 0 {
							position -= ends[j-1]
						}
						size := min(int64(entry.logical), int64(width))
						off := max(int64(0), min(position-size/2, int64(entry.logical)-size))
						_, e := f.ReadAt(win[:size], int64(entry.off)+off)
						mustOK(t, e)
						return size, packPriceLen(win[:size])
					}
					var loaded, compressed int64
					lo, hi := 1.0, 0.0
					for k := 0; k < 16; k += 2 {
						n, z := sample(k, 16, 8<<10)
						loaded += n
						compressed += z
						lo = min(lo, float64(z)/float64(n))
						hi = max(hi, float64(z)/float64(n))
					}
					earlyN, earlyZ := loaded, compressed
					for k := 1; k < 16; k += 2 {
						n, z := sample(k, 16, 8<<10)
						loaded += n
						compressed += z
					}
					framing := int64(len(liveRows))*s.newPackRecordBytes() + packFixedBytes
					window := actualLogical*compressed/loaded + framing
					adaptive, adaptiveBytes := window, loaded
					wide := hi < 0.65 && hi-lo < 0.30
					if wide {
						var ln, lz int64
						for _, k := range []int{4, 12} {
							n, z := sample(k, 16, 32<<10)
							ln += n
							lz += z
						}
						adaptive = int64(float64(actualLogical)*(0.9*float64(lz)/float64(ln)+0.1*float64(earlyZ)/float64(earlyN))) + framing
						adaptiveBytes = earlyN + ln
					}
					mustOK(t, f.Close())
					windowNS := time.Since(startWindow).Nanoseconds()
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
					t.Logf("LR601 row lane=%d seed=%d source_live=%d rows=%d full_sample=%d window_sample=%d adaptive_sample=%d wide=%v prediction=%d window_prediction=%d adaptive_prediction=%d actual=%d sample_ns=%d combined_window_ns=%d stage_ns=%d", lane, seed, actualLogical, len(liveRows), sampler.read, loaded, adaptiveBytes, wide, predict, window, adaptive, info.size, sampleNS, windowNS, ns)
					ran++
				}
				if ran != groups {
					t.Fatal("not all cohorts held live data", ran)
				}
			})
		}
	}
}
