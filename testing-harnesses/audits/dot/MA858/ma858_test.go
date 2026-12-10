package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma858CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA858NativeParquetRecipeHoldouts(t *testing.T) {
	for _, name := range []string{"pa_rg500", "pa_zstd_v1", "wide_snappy", "wide_zstd", "wide_plain"} {
		t.Run(name, func(t *testing.T) {
			ma858Mode.Store(0)
			b, e := os.ReadFile("../data/" + name + ".parquet")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("wide.parquet", b)
			man := l.man("wide.parquet")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			if name == "wide_zstd" {
				if !errors.Is(e, errRepLimit) || !strings.Contains(e.Error(), "synchronous Parquet Zstd frame budget") {
					t.Fatalf("expected unchanged synchronous Zstd frame limit, got %v", e)
				}
				t.Log("MA858 expected rejection: wide_zstd exceeded the existing synchronous frame budget")
				return
			}
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet {
				t.Fatal("native Parquet not exercised")
			}
			raw, plan, e := ma858PrepareParquet(c)
			mustOK(t, e)
			segments, members, columns := len(plan.Segs), len(c.Rep.Members), len(plan.Cols)
			src.close()
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			ranges := make([]byteRange, 16)
			width := min(4096, len(b)-1)
			for i := range ranges {
				p := i * (len(b) - width) / 15
				ranges[i] = byteRange{int64(p), int64(p + width - 1)}
			}
			for r := range 11 {
				for j := range 2 {
					m := 2 * ((r + j) % 2)
					ma858Mode.Store(int32(m))
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					count, w, cpu0 := ma858Calls.Load(), time.Now(), ma858CPU()
					for _, rg := range ranges {
						got := l.read("wide.parquet", rg)
						if !bytes.Equal(got, b[rg.start:rg.end+1]) {
							t.Fatal("native Parquet output differs")
						}
					}
					wall, cpu := time.Since(w).Microseconds(), ma858CPU()-cpu0
					runtime.ReadMemStats(&z)
					if ma858Calls.Load()-count != int64(len(ranges)) {
						t.Fatalf("unexpected range route: %d", ma858Calls.Load()-count)
					}
					t.Logf("MA858 name=%s rep=%x r=%d arm=%d recipe=%d seg=%d cols=%d members=%d calls=%d cpu=%d wall=%d B=%d N=%d", name, root.Rep, r, m, len(raw), segments, columns, members, len(ranges), cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
