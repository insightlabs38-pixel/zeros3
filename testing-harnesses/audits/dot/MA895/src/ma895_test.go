package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma895CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA895NativeSSTPredictorGate(t *testing.T) {
	for _, name := range []string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384","dense_early","dense_delayed"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".sst")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("input.sst", data)
			man := l.man("input.sst")
			ma895Mode.Store(0)
			ref, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			mustOK(t, e)
			sr := l.s.newRepSource(ref.Descs, nil)
			base, e := (&repEnv{Src: sr, Limits: repProdLimits}).open(ref.Rep)
			mustOK(t, e)
			if base.Rep.Kind != repKindSST {
				t.Fatal("not native SST")
			}
			raw, e := repSCsstRecipe(base)
			mustOK(t, e)
			p, e := repSSParseRecipe(raw, repStructuredSSTLimits())
			mustOK(t, e)
			want := slices.Clone(p.Digests)
			sr.close()
			for r := range 7 {
				for j := range 3 {
					arm := (r + j) % 3
					ma895Mode.Store([3]int32{0,3,4}[arm])
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					ot, od := ma895GoEarly.Load(), ma895CPPEarly.Load()
 active0:=ma895ActiveBlocks.Load()
					w, c := time.Now(), ma895CPU()
					root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
					mustOK(t, e)
					dur, cpu := time.Since(w).Microseconds(), ma895CPU()-c
					runtime.ReadMemStats(&b)
					if root.Rep != ref.Rep || root.ObjSHA != ref.ObjSHA || root.ObjSize != ref.ObjSize {
						t.Fatal("recipe identity changed")
					}
					table, digest := ma895GoEarly.Load()-ot, ma895CPPEarly.Load()-od
					active:=ma895ActiveBlocks.Load()-active0
 if (arm==0 && (active!=0||table!=0||digest!=0)) || (arm==1 && active==0) {t.Fatal("wrong gate coverage")}
 src := l.s.newRepSource(root.Descs, nil)
					call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
					mustOK(t, e)
					bb, e := repSCsstRecipe(call)
					mustOK(t, e)
					parsed, e := repSSParseRecipe(bb, repStructuredSSTLimits())
					mustOK(t, e)
					if !bytes.Equal(bb, raw) || !slices.Equal(parsed.Digests, want) {
						t.Fatal("stored member order or recipe bytes differed")
					}
					off := int64((r * 16411) % (len(data) - 4096))
					got, _, e := repSCReadSSTRange(call, off, 4096)
					mustOK(t, e)
					if !bytes.Equal(got, data[off:off+4096]) {
						t.Fatal("source range differs")
					}
					src.close()
					t.Logf("MA895 name=%s rep=%x r=%d arm=%d blocks=%d members=%d cpu=%d wall=%d B=%d N=%d table=%d digest=%d gate=%d", name, root.Rep, r, arm, len(parsed.Blocks), len(want), cpu, dur, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, table,digest,active)
				}
			}
			ma895Mode.Store(0)
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: ref, Sketch: make([]uint64, 16)}))
			l.exact("constructed recipe exact")
		})
	}
}
