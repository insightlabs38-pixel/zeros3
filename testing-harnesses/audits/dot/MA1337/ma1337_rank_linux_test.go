package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA1337ColdSampler(t *testing.T) {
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
			for _, limit := range []int64{rawPassSampleBytes} {
				for pair := range 7 {
					var f [2]float64
					var used [2]int64
					var errS [2]string
					for i := range 2 {
						mode := (pair + i) % 2
						r := newRawSampler(s.packSnap(), live, 0)
						runtime.GC()
						pf, e := os.Open(p.path)
						mustOK(t, e)
						if _, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, pf.Fd(), 0, 0, 4, 0, 0); e != 0 {
							t.Fatal(e)
						}
						mustOK(t, pf.Close())
						before, _ := df72IO()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var scanCount int
						for range 1 {
							var e error
							var scans int
							if mode == 0 {
								f[mode], e = r.saving(u, limit)
							} else {
								f[mode], scans, e = r.ma1337StreamSaving(u, limit)
							}
							errS[mode] = fmt.Sprint(e)
							scanCount += scans
						}
						elapsed := time.Since(start)
						after, _ := df72IO()
						runtime.ReadMemStats(&b)
						used[mode] = r.read
						r.close()
						t.Logf("MA1337 n=%d size=%d limit=%d pair=%d mode=%d read=%d alloc=%d ns=%d scans=%d device_read=%d", lane.n, lane.size, limit, pair, mode, r.read, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), scanCount, after-before)
					}
					if f[0] != f[1] || used[0] != used[1] || errS[0] != errS[1] {
						t.Fatal("sample comparison changed", f, used, errS)
					}
				}
			}
		})
	}
}
