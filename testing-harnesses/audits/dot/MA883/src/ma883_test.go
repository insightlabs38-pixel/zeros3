package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma883CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA883NativeSSTStreakResidency(t *testing.T) {
	names := []string{"wide_plain", "wide_snappy", "curl_curl-8_10_1_4096", "curl_curl-8_15_0_4096", "curl_curl-8_17_0_4096", "nginx_release-1.26.3_4096", "nginx_release-1.28.0_4096", "nginx_release-1.29.4_4096"}
	l := newAuthLab(t)
	for _, name := range names {
		b, e := os.ReadFile("../data/" + name + ".sst")
		mustOK(t, e)
		l.put(name, b)
		root, _, e := l.s.repConstructAt(l.man(name), nil, nil, 0, true)
		mustOK(t, e)
		src := l.s.newRepSource(root.Descs, nil)
		call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if call.Rep.Kind != repKindSST {
			t.Fatalf("%s not SST", name)
		}
		src.close()
		d := sha256.Sum256(b)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
	}
	read := func(key string, i int) {
		want := l.want[key]
		off := i * (len(want) - 4096) / 63
		if got := l.read(key, byteRange{int64(off), int64(off + 4095)}); !bytes.Equal(got, want[off:off+4096]) {
			t.Fatalf("range differs %s/%d", key, i)
		}
	}
	for _, capMiB := range []int{2, 8, 96} {
		for _, lane := range []string{"solo","mixed","skew","rotate","burst"} {
			t.Run(fmt.Sprintf("%dMiB/%s", capMiB, lane), func(t *testing.T) {
				for round := range 9 {
					for step := range 4 {
						arm := (round + step) % 4
						c := newRepReadCache(int64(capMiB) << 20)
						l.s.rep.rc.Store(c)
						ma883Mode.Store(int32(arm))
						for i := range 8 {
							if lane == "solo" {
								read(names[1], i)
							} else {
								read(names[i], i)
							}
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						rd, h, m := l.s.rep.rangeReads.Load(), ma883Hits.Load(), ma883Misses.Load()
						cpu, wall := ma883CPU(), time.Now()
 priorSwaps:=ma883Swaps.Load()
						for i := range 64 {
							key := names[1]
							if lane == "mixed" {
								key = names[(i*3+round)%len(names)]
							}
							if lane == "skew" && i%4 == 3 {
								key = names[(i/4+round)%len(names)]
							}
							if lane == "rotate" && i >= 32 {
								key = names[0]
							}
							if lane=="burst" {key=names[(i/4+round)%len(names)]}
 read(key,i)
						}
						used, elapsed := ma883CPU()-cpu, time.Since(wall).Microseconds()
						runtime.ReadMemStats(&b)
						if l.s.rep.rangeReads.Load()-rd != 64 {
							t.Fatal("not native ranges")
						}
						c.mu.Lock()
						var plan int64
						for _, e := range c.derived {
							plan += e.cost
						}
						total, objects, roots, plans := c.cost, len(c.reps), len(c.roots), len(c.derived)
						c.mu.Unlock()
						if total > int64(capMiB)<<20 || (arm == 0 && plans != 0) || (arm >= 2 && plan > int64(capMiB)<<18) {
							t.Fatal("read cache budget or control failed")
						}
						t.Logf("MA883 cap=%d lane=%s r=%d arm=%d hits=%d misses=%d cpu=%d wall=%d B=%d N=%d plan=%d cost=%d objects=%d roots=%d plans=%d swaps=%d", capMiB, lane, round, arm, ma883Hits.Load()-h, ma883Misses.Load()-m, used, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, plan, total, objects, roots, plans,ma883Swaps.Load()-priorSwaps)
					}
				}
			})
		}
	}
	ma883Mode.Store(0)
}
