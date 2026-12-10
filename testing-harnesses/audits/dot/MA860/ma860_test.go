package main

import (
	"crypto/sha256"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma860CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA860NativeParquetWholeAndReachability(t *testing.T) {
	for _, name := range []string{"pa_rg500", "pa_zstd_v1", "wide_snappy", "wide_plain"} {
		t.Run(name, func(t *testing.T) {
			ma860Mode.Store(0)
			data, e := os.ReadFile("../data/" + name + ".parquet")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("shape.parquet", data)
			man := l.man("shape.parquet")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			mustOK(t, e)
			sig := sha256.Sum256(data)
			run := func(phase string) ([32]byte, int) {
				s := l.s.newRepSource(root.Descs, nil)
				defer s.close()
				c, e := (&repEnv{Src: s, Limits: repProdLimits}).open(root.Rep)
				mustOK(t, e)
				if c.Rep.Kind != repKindParquet {
					t.Fatal("native Parquet control did not build")
				}
				h := sha256.New()
				n := 0
				if phase == "whole" {
					c.W = h
					mustOK(t, (repSCparquetDecoder{}).Decode(c))
				} else {
					mustOK(t, (repSCparquetDecoder{}).Expand(c, func(id [32]byte) { n++; h.Write(id[:]) }))
				}
				var d [32]byte
				h.Sum(d[:0])
				return d, n
			}
			for _, phase := range []string{"whole", "expand"} {
				ma860Mode.Store(0)
				want, n := run(phase)
				if phase == "whole" && want != sig {
					t.Fatal("native whole did not reconstruct the proved object")
				}
				batch := 4
				if phase == "expand" {
					batch = 12
				}
				for r := range 7 {
					for j := range 2 {
						mode := (r + j) % 2
						ma860Mode.Store(int32(mode))
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						w, cpu0 := time.Now(), ma860CPU()
						for range batch {
							got, k := run(phase)
							if got != want || n != k {
								t.Fatal("exact output or reachability order changed")
							}
						}
						cpu, wall := ma860CPU()-cpu0, time.Since(w).Microseconds()
						runtime.ReadMemStats(&b)
						t.Logf("MA860 case=%s phase=%s r=%d mode=%d count=%d refs=%d digest=%x cpu=%d wall=%d B=%d N=%d", name, phase, r, mode, batch, n, want, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
}
