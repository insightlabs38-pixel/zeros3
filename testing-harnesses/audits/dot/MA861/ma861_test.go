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

func ma861CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA861NativeParquetMembersNoAssembly(t *testing.T) {
	for _, name := range []string{"pa_rg500", "pa_zstd_v1", "wide_snappy", "wide_plain"} {
		t.Run(name, func(t *testing.T) {
			ma861Mode.Store(0)
			b, e := os.ReadFile("../data/" + name + ".parquet")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("wide.parquet", b)
			man := l.man("wide.parquet")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet {
				t.Fatal("native Parquet not exercised")
			}
			raw, plan, e := repSCparseParquetRecipe(c)
			mustOK(t, e)
			segments, members, columns := len(plan.Segs), len(c.Rep.Members), len(plan.Cols)
			orig := sha256.Sum256(c.Rep.Recipe)
			ma861Mode.Store(1)
			for k := 0; k < 8; k++ {
				var out bytes.Buffer
				pos := int64((len(b) - 4096) * k / 8)
				_, e := repSCParquetRangeTo(c, &out, pos, 4096)
				mustOK(t, e)
				if !bytes.Equal(out.Bytes(), b[pos:pos+4096]) || sha256.Sum256(c.Rep.Recipe) != orig {
					t.Fatal("member-backed parse changed immutable recipe or output")
				}
			}
			ma861Mode.Store(0)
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
					m := (r + j) % 2
					ma861Mode.Store(int32(m))
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					count, w, cpu0 := ma861Calls.Load(), time.Now(), ma861CPU()
					for _, rg := range ranges {
						got := l.read("wide.parquet", rg)
						if !bytes.Equal(got, b[rg.start:rg.end+1]) {
							t.Fatal("native Parquet output differs")
						}
					}
					wall, cpu := time.Since(w).Microseconds(), ma861CPU()-cpu0
					runtime.ReadMemStats(&z)
					if ma861Calls.Load()-count != int64(len(ranges)) {
						t.Fatalf("unexpected range route: %d", ma861Calls.Load()-count)
					}
					t.Logf("MA861 name=%s rep=%x r=%d arm=%d recipe=%d seg=%d cols=%d members=%d calls=%d cpu=%d wall=%d B=%d N=%d", name, root.Rep, r, m, len(raw), segments, columns, members, len(ranges), cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
