package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type dd886Phase struct {
	name         string
	cpu, wall    time.Duration
	bytes, calls uint64
}

var dd886On bool
var dd886LastCPU, dd886LastWall time.Duration
var dd886Start time.Time
var dd886Mem runtime.MemStats
var dd886Rows []dd886Phase

func dd886CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func dexDecode886Mark(name string) {
	if !dd886On {
		return
	}
	if name == "start" {
		dd886Start = time.Now()
		dd886LastCPU = dd886CPU()
		dd886LastWall = 0
		runtime.ReadMemStats(&dd886Mem)
		dd886Rows = dd886Rows[:0]
		return
	}
	cpu, wall := dd886CPU(), time.Since(dd886Start)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	dd886Rows = append(dd886Rows, dd886Phase{name, cpu - dd886LastCPU, wall - dd886LastWall, m.TotalAlloc - dd886Mem.TotalAlloc, m.Mallocs - dd886Mem.Mallocs})
	dd886LastCPU = cpu
	dd886LastWall = wall
	dd886Mem = m
}
func TestBacklogDEXDecodePhase886(t *testing.T) {
	dir := os.Getenv("ZEROS3_BACKLOG_886_ROOT")
	names := []string{"kiss-228.dex", "kiss-229.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(dir, "dex111-corpus", name))
			if e != nil {
				t.Fatal(e)
			}
			r := bytes.NewReader(raw)
			f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
			if e != nil {
				t.Fatal(e)
			}
			var comps [][]byte
			rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			for _, b := range comps {
				q := sha256.Sum256(b)
				h.Write(q[:])
			}
			t.Logf("native886 source=%x meta=%x ordered_components=%x groups=%d bytes=%d", sha256.Sum256(raw), sha256.Sum256(rep.Meta), h.Sum(nil), len(comps), len(raw))
			for repID := 0; repID < 4; repID++ {
				for j := 0; j < 2; j++ {
					mode := (j + repID) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu := time.Now(), dd886CPU()
					dd886On = mode == 1
					out, e := repDXDecode(rep.Meta, comps)
					dd886On = false
					elapsed, used := time.Since(start), dd886CPU()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, out) {
						t.Fatal("native exact complete decode", e)
					}
					t.Logf("total886 name=%s pair=%d mode=%d cpu=%s wall=%s bytes=%d alloc=%d calls=%d", name, repID, mode, used, elapsed, len(raw), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					if mode == 1 {
						var total time.Duration
						for _, x := range dd886Rows {
							total += x.cpu
							t.Logf("phase886 name=%s pair=%d phase=%s cpu=%s wall=%s alloc=%d calls=%d", name, repID, x.name, x.cpu, x.wall, x.bytes, x.calls)
						}
						if len(dd886Rows) != 15 {
							t.Fatal("phase count", len(dd886Rows), fmt.Sprint(dd886Rows))
						}
					}
				}
			}
		})
	}
}
