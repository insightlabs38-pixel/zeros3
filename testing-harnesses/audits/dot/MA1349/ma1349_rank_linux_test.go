package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA1349SharedRawProbe(t *testing.T) {
	for _, lane := range []struct{ n, size int }{{65536, 128}, {2048, 4096}, {128, 65536}} {
		t.Run(fmt.Sprintf("records-%d-bytes-%d", lane.n, lane.size), func(t *testing.T) {
			_, s := mustCreateLocalStore(t)
			defer s.Close()
			var bodies [][]byte
			keep := map[string]bool{}
			for i := range lane.n {
				b := b4Body(i, lane.size)
				if i%2 == 0 {
					b = df72Text(i, lane.size)
				}
				bodies = append(bodies, b)
				if i%7 != 0 {
					sha := sha256.Sum256(b)
					keep[hex.EncodeToString(sha[:])] = true
				}
			}
			p, _ := fb07AddRawPack(t, s, bodies...)
			live := liveSetFromMap(keep)
			us := s.packUsagesLive(live)
			if len(us) != 1 || us[0].ID != p.id || us[0].LiveRecords != len(keep) {
				t.Fatal("unexpected records")
			}
			u := us[0]
			for _, limit := range []int64{0, 127 << 10, 128 << 10, rawPassSampleBytes} {
				for pair := range 7 {
					var f [4]float64
					var used [4]int64
					var errS [4]string
					for i := range 4 {
						mode := (pair + i) % 4
						r := newRawSampler(s.packSnap(), live, 0)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for range 3 {
							var e error
							if mode == 0 {
								f[mode], e = r.saving(u, limit)
							} else {
								switch mode {
								case 1:
									f[mode], e = r.ma1349Indexed(u, limit)
								case 2:
									f[mode], e = r.ma1349BaselineDense(u, limit)
								case 3:
									f[mode], e = r.ma1349Dense(u, limit)
								}
							}
							errS[mode] = fmt.Sprint(e)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						used[mode] = r.read
						r.close()
						t.Logf("MA1349 n=%d size=%d limit=%d pair=%d mode=%d read=%d alloc=%d ns=%d", lane.n, lane.size, limit, pair, mode, r.read, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
					}
					for mode := 1; mode < 4; mode++ {
						if f[0] != f[mode] || used[0] != used[mode] || errS[0] != errS[mode] {
							t.Fatal("sample comparison changed", f, used, errS)
						}
					}
				}
			}
		})
	}
}
