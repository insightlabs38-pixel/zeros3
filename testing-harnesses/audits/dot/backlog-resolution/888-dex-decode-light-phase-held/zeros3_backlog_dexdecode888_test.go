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

type dd888Phase struct {
	name         string
	cpu, wall    time.Duration
	bytes, calls uint64
}

var dd888On bool
var dd888LastCPU, dd888LastWall time.Duration
var dd888Start time.Time
var dd888Mem runtime.MemStats
var dd888Rows []dd888Phase

func dd888CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func dexDecode888Mark(name string) {
	if !dd888On {
		return
	}
	if name == "start" {
		dd888Start = time.Now()
		dd888LastCPU = dd888CPU()
		dd888LastWall = 0
		dd888Rows = dd888Rows[:0]
		return
	}
	cpu, wall := dd888CPU(), time.Since(dd888Start)
	dd888Rows = append(dd888Rows, dd888Phase{name, cpu - dd888LastCPU, wall - dd888LastWall, 0, 0})
	dd888LastCPU = cpu
	dd888LastWall = wall
}

func TestBacklogDEXDecodePhase888(t *testing.T) {
	dir := os.Getenv("ZEROS3_BACKLOG_888_ROOT")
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
			t.Logf("native888 source=%x meta=%x ordered_components=%x groups=%d bytes=%d", sha256.Sum256(raw), sha256.Sum256(rep.Meta), h.Sum(nil), len(comps), len(raw))
			for repID := 0; repID < 6; repID++ {
				for j := 0; j < 2; j++ {
					mode := (j + repID) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu := time.Now(), dd888CPU()
					dd888On = mode == 1
					out, e := repDXDecode(rep.Meta, comps)
					dd888On = false
					elapsed, used := time.Since(start), dd888CPU()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, out) {
						t.Fatal("native exact complete decode", e)
					}
					t.Logf("total888 name=%s pair=%d mode=%d cpu=%s wall=%s bytes=%d alloc=%d calls=%d", name, repID, mode, used, elapsed, len(raw), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					if mode == 1 {
						var total time.Duration
						for _, x := range dd888Rows {
							total += x.cpu
							t.Logf("phase888 name=%s pair=%d phase=%s cpu=%s wall=%s alloc=%d calls=%d", name, repID, x.name, x.cpu, x.wall, x.bytes, x.calls)
						}
						if len(dd888Rows) != 15 {
							t.Fatal("phase count", len(dd888Rows), fmt.Sprint(dd888Rows))
						}
					}
				}
			}
		})
	}
}
