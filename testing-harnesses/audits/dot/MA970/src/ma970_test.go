package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma970Mode atomic.Bool

func ma970CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA970SQLiteRange(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "discovery screen for native SQLite ranges")
	for _, f := range []struct {
		name string
		ps   int
	}{{"dense-512", 512}, {"overflow-4096", 4096}} {
		t.Run(f.name, func(t *testing.T) {
			data, e := os.ReadFile("../../ma967/data/" + f.name + ".db")
			mustOK(t, e)
			hash := sha256.Sum256(data)
			s := repOpenStore(t, repModePrefer)
			_, e = s.PutObject("b", "db", data, "application/x-sqlite3", nil)
			mustOK(t, e)
			ent, man := repManifestOf(t, s, "b", "db")
			if !repHasRoot(s, ent.manifestUUID) {
				t.Fatal("fixture did not publish native representation")
			}
			get := func(off, n int) []byte {
				rd, e := s.repOpenReader(man, byteRange{int64(off), int64(off + n - 1)})
				mustOK(t, e)
				if rd == nil {
					t.Fatal("native reader unavailable")
				}
				return repCollectReader(t, rd)
			}
			modes := []bool{false, true}
			for _, m := range modes {
				ma970Mode.Store(m)
				whole := get(0, len(data))
				if sha256.Sum256(whole) != hash || !bytes.Equal(data, whole) {
					t.Fatal("whole exact replay differs", m)
				}
			}
			var split, full int
			for i := 1; i < len(data)/f.ps; i++ {
				if data[i*f.ps] == 0 && split == 0 {
					split = i
				}
				if data[i*f.ps] != 0 && full == 0 {
					full = i
				}
				if split != 0 && full != 0 {
					break
				}
			}
			if split == 0 || full == 0 {
				t.Fatal("need split and whole page fixtures")
			}
			t.Logf("MA970 fixture=%s split=%d full=%d", f.name, split, full)
			for _, lane := range []struct {
				name   string
				off, n int
			}{
				{"split-body", split*f.ps + 49, 197},
				{"split-cross-head", split*f.ps + 2, 177},
				{"split-tail", split*f.ps + f.ps - 111, 110},
				{"full-control", full*f.ps + 37, 198},
				{"wide-control", f.ps*713 + 39, 64 << 10},
			} {
				for round := range 4 {
					for j := range modes {
						m := modes[(round+j)%len(modes)]
						ma970Mode.Store(m)
						got := get(lane.off, lane.n)
						if !bytes.Equal(got, data[lane.off:lane.off+lane.n]) {
							t.Fatal("proof mismatch")
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c, w := ma970CPU(), time.Now()
						const repeat = 20
						for k := range repeat {
							off := lane.off
							if lane.name == "spread-4k" {
								off += k * f.ps * 31
							}
							b := get(off, lane.n)
							if !bytes.Equal(b, data[off:off+lane.n]) {
								t.Fatal(fmt.Sprintf("wrong native SQLite bytes mode=%v lane=%s", m, lane.name))
							}
						}
						elapsed, cp := time.Since(w).Microseconds(), ma970CPU()-c
						runtime.ReadMemStats(&z)
						t.Logf("MA970 fixture=%s page=%d bytes=%d sha=%x lane=%s round=%d arm=%v cpu=%d wall=%d B=%d N=%d", f.name, f.ps, len(data), hash, lane.name, round, m, cp, elapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma970Mode.Store(false)
}
