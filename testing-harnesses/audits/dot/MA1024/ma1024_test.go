package main

import (
	"bytes"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma1024Mode, ma1024Built, ma1024Sourced atomic.Int64

func TestMA1024TranslationSizes(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	df44FlateSmallRecords(t)
	for _, q := range []struct{ family, base, next string }{
		{"jq", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"},
		{"nginx", "release-1.26.3.tar.gz", "release-1.29.4.tar.gz"},
	} {
		t.Run(q.family, func(t *testing.T) {
			dir := "../../ma849/archives/"
			base, e := os.ReadFile(dir + q.base)
			mustOK(t, e)
			next, e := os.ReadFile(dir + q.next)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("base", base)
			l.put("target", next)
			mustOK(t, l.s.ensureFeature(agFeature))
			z := gf7Publish(t, l, base, next, l.man("base"), l.man("target"))
			if z.PlannedBlocks == 0 {
				t.Fatal("no native translated program selected")
			}
			read := gf2SignedReader(t, l)
			modes := []int64{0, 1, 2, 8}
			for _, a := range modes {
				ma1024Mode.Store(a)
				l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
				if got := read("target", 0, 0); !bytes.Equal(got, next) {
					t.Fatal("exact whole translation differs")
				}
			}
			for round := range 4 {
				for j := range modes {
					arm := modes[(j+round)%len(modes)]
					ma1024Mode.Store(arm)
					for _, fresh := range []bool{false, true} {
						for _, n := range []int{100, 4096, 65536} {
							l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
							if !fresh {
								if got := read("target", 0, n); !bytes.Equal(got, next[:n]) {
									t.Fatal("warm prime differs")
								}
							}
							var a, b runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&a)
							c, w := ma1024Built.Load(), ma1024Sourced.Load()
							r := l.s.rep.rangeReads.Load()
							start := time.Now()
							for i := range 16 {
								off := (len(next) - n) * i / 15
								if fresh {
									l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
								}
								if got := read("target", off, n); !bytes.Equal(got, next[off:off+n]) {
									t.Fatal("exact native range changed")
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							if l.s.rep.rangeReads.Load() != r+16 {
								t.Fatal("native route not used")
							}
							t.Logf("MA1024 fixture=%s fresh=%v size=%d round=%d arm=%d B=%d N=%d wall=%d built=%d sourced=%d", q.family, fresh, n, round, arm, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed.Nanoseconds(), ma1024Built.Load()-c, ma1024Sourced.Load()-w)
						}
					}
				}
			}
		})
	}
	ma1024Mode.Store(0)
}
