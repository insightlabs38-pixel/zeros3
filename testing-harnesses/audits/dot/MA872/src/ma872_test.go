package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
	"time"
)

func ma872CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA872NativeWideSSTStreamingWholeCost(t *testing.T) {
	for _, name := range []string{"rocksdb_lz4hc_small", "wide_plain", "wide_snappy"} {
		t.Run(name, func(t *testing.T) {
			ma872Mode.Store(0)
			b, e := os.ReadFile("../data/" + name + ".sst")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("wide.sst", b)
			man := l.man("wide.sst")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindSST {
				t.Fatal("native SST not exercised")
			}
			raw, plan, e := ma872PrepareSST(c)
			mustOK(t, e)
			segments, members, columns := len(plan.Blocks), len(c.Rep.Members), len(plan.Groups)
			src.close()
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			rng := byteRange{0, int64(len(b)) - 1}
			got := l.read("wide.sst", rng)
			if !bytes.Equal(got, b) || ma872WholeCalls.Load() == 0 {
				t.Fatalf("full baseline did not hit SST Decode: %d", ma872WholeCalls.Load())
			}
			for _, gc := range []int{72, -1} {
				prev := debug.SetGCPercent(gc)
				for r := range 9 {
					for j := range 4 {
						m := (r + j) % 4
						ma872Mode.Store(int32(m))
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						count, short, w, cpu0 := ma872WholeCalls.Load(), ma872RangeCalls.Load(), time.Now(), ma872CPU()
						rd := l.s.openObjectReader(l.man("wide.sst"), rng)
						h := sha256.New()
						var got int
						for {
							chunk, e := rd.next()
							if e == io.EOF {
								break
							}
							mustOK(t, e)
							got += len(chunk)
							_, _ = h.Write(chunk)
						}
						rd.close()
						if got != len(b) || !bytes.Equal(h.Sum(nil), d[:]) {
							t.Fatal("whole hash or length differs")
						}
						wall, cpu := time.Since(w).Microseconds(), ma872CPU()-cpu0
						runtime.ReadMemStats(&z)
						if ma872WholeCalls.Load()-count != 1 || ma872RangeCalls.Load() != short {
							t.Fatalf("whole route count=%d; range count=%d", ma872WholeCalls.Load()-count, ma872RangeCalls.Load()-short)
						}
						t.Logf("MA872 name=%s rep=%x r=%d arm=%d recipe=%d blocks=%d groups=%d members=%d calls=%d cpu=%d wall=%d B=%d N=%d gc=%d numgc=%d", name, root.Rep, r, m, len(raw), segments, columns, members, 1, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, gc, z.NumGC-a.NumGC)
					}
				}
				debug.SetGCPercent(prev)
			}
		})
	}
}
