package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
)

func TestMA3152ScrubWorkerAlloc(t *testing.T) {
	for lane, packs := range []int{40, 36, 16} {
		t.Run(fmt.Sprintf("shape%d", lane), func(t *testing.T) {
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			defer s.Close()
			f := s.formatSnapshot().StoreFormatVersion
			var expected int64
			sawCompressed := false
			for p := 0; p < packs; p++ {
				var b *packBuilder
				var err error
				n := 5
				if lane == 1 {
					b, err = s.newPackBuilder(tierHot, newBlockCompressor(true, 0), n)
				} else {
					b, err = s.newPackBuilder(tierHot, nil, n)
				}
				mustOK(t, err)
				for j := 0; j < n; j++ {
					nbytes := 4096 + p*17 + j*71
					if lane == 2 {
						nbytes = (244 << 10) + p + j
					}
					data := b4Body(315200+p*20+j, nbytes)
					if lane == 1 && j%2 == 0 {
						data = bytes.Repeat([]byte{byte(p), byte(j), byte(p + j), 0x32}, (nbytes+3)/4)[:nbytes]
					}
					b.Add(sha256.Sum256(data), data)
				}
				path, rows, err := b.Finish()
				mustOK(t, err)
				for _, record := range rows {
					sawCompressed = sawCompressed || record.codec != packCodecRaw
				}
				pack, err := s.publishPackExact(tierHot, path, rows, &b.sum)
				mustOK(t, err)
				expected += pack.size
			}
			if sawCompressed != (lane == 1) {
				t.Fatal("wrong codec lane")
			}
			stock, err := ma3152StockScrub(dir, f, 0, 2, "")
			mustOK(t, err)
			if stock.Packs != packs || stock.IndexedRecords != 5*packs || stock.IssueCount != 0 || stock.AssignedBytes != expected {
				t.Fatal("unexercised healthy inventory")
			}
			candidate, err := scrubSealedPacks(dir, f, 0, 2, "")
			mustOK(t, err)
			if !reflect.DeepEqual(stock, candidate) {
				t.Fatal("candidate warmup differs")
			}
			for _, w := range []int{1, 4} {
				for pair := 0; pair < 3; pair++ {
					order := []int{0, 1, 2}
					if pair%2 == 1 {
						order = []int{2, 1, 0}
					}
					var delta [3]uint64
					for _, arm := range order {
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						var got packScrubReport
						var scanerr error
						if arm == 1 {
							got, scanerr = scrubSealedPacks(dir, f, 0, w, "")
						} else {
							got, scanerr = ma3152StockScrub(dir, f, 0, w, "")
						}
						runtime.ReadMemStats(&after)
						mustOK(t, scanerr)
						if !reflect.DeepEqual(got, stock) {
							t.Fatalf("coverage changed: workers=%d pair=%d arm=%d", w, pair, arm)
						}
						delta[arm] = after.TotalAlloc - before.TotalAlloc
					}
					limitPercent := uint64(80)
					if lane == 2 {
						limitPercent = 103
					} // I/O reader remains the largest wide cost.
					if !raceEnabledMA3152() && (delta[1]*100 > delta[0]*limitPercent || delta[1]*100 > delta[2]*limitPercent) {
						t.Fatalf("allocation threshold not met: %v", delta)
					}
					t.Logf("MA3152_LANE shape=%d workers=%d pair=%d stock=%d candidate=%d reference=%d", lane, w, pair, delta[0], delta[1], delta[2])
				}
			}
		})
	}
	t.Log("MA3152 exact native allocation captures=54")
}
