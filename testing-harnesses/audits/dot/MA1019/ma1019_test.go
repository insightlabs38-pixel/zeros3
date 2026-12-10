package main

import (
	"bytes"
	"maps"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1019FullCandidate(t *testing.T) {
	for _, c := range []struct{ name, base, target string }{
		{"jq", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"},
		{"curl", "curl-8_10_1.tar.gz", "curl-8_17_0.tar.gz"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := "../../ma849/archives/"
			base, e := os.ReadFile(path + c.base)
			mustOK(t, e)
			target, e := os.ReadFile(path + c.target)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("base", base)
			l.put("target", target)
			bm, tm := l.man("base"), l.man("target")
			var ref *compiledAuthCandidate
			arms := []int64{0, 18, 16}
			for round := range 4 {
				for j := range arms {
					arm := arms[(round+j)%len(arms)]
					ma1009Mode.Store(arm)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := ma1009CPU(), time.Now()
					q, e := prepareCompiledAuthority(t.Context(), bm, tm, base, target, "bitpatch")
					duration, spent := time.Since(start), ma1009CPU()-cpu
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if round == 0 && arm == 0 {
						ref = q
					}
					if q == nil || q.kind != repKindBitPatch || q.root.Rep != ref.root.Rep || q.basis != ref.basis || !maps.EqualFunc(q.records, ref.records, bytes.Equal) || len(q.frames) != len(ref.frames) {
						t.Fatal("candidate representation or closure differs")
					}
					var profileUS float64
					for i, p := range q.frames {
						profileUS += p.replayUS
						x := ref.frames[i]
						if p.start != x.start || p.end != x.end || !slices.Equal(p.components, x.components) {
							t.Fatal("candidate frame dependencies differ")
						}
					}
					t.Logf("MA1019 fixture=%s round=%d arm=%d cpu=%d wall=%d B=%d N=%d keys=%d frames=%d records=%d profile_us=%.3f rep=%x", c.name, round, arm, spent, duration.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma1009Keys.Load(), len(q.frames), len(q.records), profileUS, q.root.Rep)
				}
			}
		})
	}
	ma1009Mode.Store(0)
}
