package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma972Mode atomic.Bool

func ma972CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA972SQLiteRange(t *testing.T) {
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
				ma972Mode.Store(m)
				whole := get(0, len(data))
				if sha256.Sum256(whole) != hash || !bytes.Equal(data, whole) {
					t.Fatal("whole exact replay differs", m)
				}
			}
			for _, lane := range []struct {
				name   string
				off, n int
			}{
				{"one-page", f.ps*117 + 45, 271}, {"node-crossing", f.ps*sqliteFanout - 14, 341},
				{"spread-4k", f.ps*257 + 451, 4096}, {"wide-64k", min(2001, (len(data)-(64<<10)-721)/f.ps)*f.ps + 721, 64 << 10},
			} {
				for round := range 4 {
					for j := range modes {
						m := modes[(round+j)%len(modes)]
						ma972Mode.Store(m)
						got := get(lane.off, lane.n)
						if !bytes.Equal(got, data[lane.off:lane.off+lane.n]) {
							t.Fatal("proof mismatch")
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c, w := ma972CPU(), time.Now()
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
						elapsed, cp := time.Since(w).Microseconds(), ma972CPU()-c
						runtime.ReadMemStats(&z)
						t.Logf("MA972 fixture=%s page=%d bytes=%d sha=%x lane=%s round=%d arm=%v cpu=%d wall=%d B=%d N=%d", f.name, f.ps, len(data), hash, lane.name, round, m, cp, elapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma972Mode.Store(false)
}

func TestMA972BoundedFinish(t *testing.T) {
	want := bytes.Repeat([]byte{71}, 4096)
	sentinel := errors.New("local proof error")
	for _, mode := range []string{"exact", "error", "short", "long"} {
		got, e := ma972Finish(len(want), func(w io.Writer) error {
			switch mode {
			case "error":
				_, _ = w.Write(want)
				return sentinel
			case "short":
				_, e := w.Write(want[:len(want)-1])
				return e
			case "long":
				_, e := w.Write(append(bytes.Clone(want), 0))
				return e
			default:
				_, e := w.Write(want)
				return e
			}
		})
		if mode == "exact" {
			mustOK(t, e)
			b, e := got.next()
			mustOK(t, e)
			if !bytes.Equal(want, b) {
				t.Fatal("incorrect accepted buffer")
			}
			_, e = got.next()
			if !errors.Is(e, io.EOF) {
				t.Fatal("expected terminal EOF")
			}
			got.close()
		} else if got != nil || e == nil {
			t.Fatal("inexact buffer was visible", mode)
		}
	}
}
