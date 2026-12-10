package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma862CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA862NativeSSTPreparedRangeCost(t *testing.T) {
	for _, name := range []string{"pebble-v7", "pebble-zstd", "rocksdb-zstd", "rocksdb_lz4_small", "rocksdb_lz4hc_small"} {
		t.Run(name, func(t *testing.T) {
			ma862Mode.Store(0)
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
			raw, plan, e := ma862PrepareSST(c)
			mustOK(t, e)
			segments, members, columns := len(plan.Blocks), len(c.Rep.Members), len(plan.Groups)
			src.close()
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			ranges := make([]byteRange, 16)
			width := min(4096, len(b)-1)
			for i := range ranges {
				p := i * (len(b) - width) / 15
				ranges[i] = byteRange{int64(p), int64(p + width - 1)}
			}
			for r := range 7 {
				for j := range 4 {
					m := (r + j) % 4
					ma862Mode.Store(int32(m))
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					count, w, cpu0 := ma862Calls.Load(), time.Now(), ma862CPU()
					for _, rg := range ranges {
						got := l.read("wide.sst", rg)
						if !bytes.Equal(got, b[rg.start:rg.end+1]) {
							t.Fatal("native SST output differs")
						}
					}
					wall, cpu := time.Since(w).Microseconds(), ma862CPU()-cpu0
					runtime.ReadMemStats(&z)
					if ma862Calls.Load()-count != int64(len(ranges)) {
						t.Fatalf("unexpected range route: %d", ma862Calls.Load()-count)
					}
					t.Logf("MA862 name=%s rep=%x r=%d arm=%d recipe=%d blocks=%d groups=%d members=%d calls=%d cpu=%d wall=%d B=%d N=%d", name, root.Rep, r, m, len(raw), segments, columns, members, len(ranges), cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
