package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA1343IndexOnePass(t *testing.T) {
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
					var f [3]float64
					var used [3]int64
					var errS [3]string
					for i := range 3 {
						mode := (pair + i) % 3
						r := newRawSampler(s.packSnap(), live, 0)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var scanCount int
						for range 3 {
							var e error
							var scans int
							if mode == 0 {
								f[mode], e = r.saving(u, limit)
							} else if mode == 1 {
								f[mode], scans, e = r.ma1343StreamSaving(u, limit)
							} else {
								f[mode], scans, e = r.ma1343OnePassSaving(u, limit)
							}
							errS[mode] = fmt.Sprint(e)
							scanCount += scans
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						used[mode] = r.read
						r.close()
						t.Logf("MA1343 n=%d size=%d limit=%d pair=%d mode=%d read=%d alloc=%d ns=%d scans=%d", lane.n, lane.size, limit, pair, mode, r.read, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), scanCount)
					}
					if f[0] != f[1] || f[0] != f[2] || used[0] != used[1] || used[0] != used[2] || errS[0] != errS[1] || errS[0] != errS[2] {
						t.Fatal("sample comparison changed", f, used, errS)
					}
				}
			}
		})
	}
}
