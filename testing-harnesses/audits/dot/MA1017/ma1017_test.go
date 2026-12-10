package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma1017Mode, ma1017Decoders, ma1017Work atomic.Int64

func TestMA1017TranslatedWindows(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	df44FlateSmallRecords(t)
	for _, name := range []string{"controlled", "jq-gzip"} {
		t.Run(name, func(t *testing.T) {
			raw := gf2TarFixture(t, false)
			if name == "jq-gzip" {
				a, e := os.ReadFile("../../ma849/archives/jq-1.6.tar.gz")
				mustOK(t, e)
				z, e := gzip.NewReader(bytes.NewReader(a))
				mustOK(t, e)
				raw, e = io.ReadAll(io.LimitReader(z, 3<<20))
				mustOK(t, e)
				mustOK(t, z.Close())
			}
			before := gf2GzipFixture(t, raw, 1, 65<<10, "base.tar")
			after := gf2GzipFixture(t, raw, 9, 83<<10, "next.tar")
			l := newAuthLab(t)
			l.put("base", before)
			l.put("target", after)
			mustOK(t, l.s.ensureFeature(agFeature))
			info := gf7Publish(t, l, before, after, l.man("base"), l.man("target"))
			if info.PlannedBlocks == 0 {
				t.Fatal("fixture has no translated block")
			}
			read := gf2SignedReader(t, l)
			arms := []int64{0, 1, 2, 4, 7, 8}
			for _, a := range arms {
				ma1017Mode.Store(a)
				if got := read("target", 0, 0); !bytes.Equal(got, after) {
					t.Fatal("translated full bytes changed")
				}
			}
			reference := map[string]int64{}
			for round := range 4 {
				for j := range arms {
					arm := arms[(round+j)%len(arms)]
					ma1017Mode.Store(arm)
					for _, cfg := range []struct {
						name string
						n    int
					}{{"small", min(4096, len(after))}, {"wide", min(len(after)/2, 256<<10)}, {"edge", 123}} {
						oldW, d := ma1017Work.Load(), ma1017Decoders.Load()
						var a, b runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&a)
						w := time.Now()
						for i := range 10 {
							off := (len(after) - cfg.n) * i / 9
							if got := read("target", off, cfg.n); !bytes.Equal(got, after[off:off+cfg.n]) {
								t.Fatal("translated signed bytes differ after bounded valid range")
							}
						}
						dur := time.Since(w)
						runtime.ReadMemStats(&b)
						work := ma1017Work.Load() - oldW
						if work == 0 {
							t.Fatal("not native deflate translation")
						}
						if arm == 0 {
							reference[cfg.name] = work
						} else if work != reference[cfg.name] {
							t.Fatal("verified source/program work changed")
						}
						t.Logf("MA1017 fixture=%s lane=%s round=%d arm=%d B=%d N=%d wall=%d builds=%d work=%d", name, cfg.name, round, arm, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, dur.Nanoseconds(), ma1017Decoders.Load()-d, work)
					}
				}
			}
		})
	}
	ma1017Mode.Store(0)
}
