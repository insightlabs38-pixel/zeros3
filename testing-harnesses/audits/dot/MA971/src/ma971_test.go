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

var ma971Mode atomic.Bool

func ma971CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA971SQLiteRange(t *testing.T) {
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
				ma971Mode.Store(m)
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
						ma971Mode.Store(m)
						got := get(lane.off, lane.n)
						if !bytes.Equal(got, data[lane.off:lane.off+lane.n]) {
							t.Fatal("proof mismatch")
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c, w := ma971CPU(), time.Now()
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
						elapsed, cp := time.Since(w).Microseconds(), ma971CPU()-c
						runtime.ReadMemStats(&z)
						t.Logf("MA971 fixture=%s page=%d bytes=%d sha=%x lane=%s round=%d arm=%v cpu=%d wall=%d B=%d N=%d", f.name, f.ps, len(data), hash, lane.name, round, m, cp, elapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma971Mode.Store(false)
}

func TestMA971ShortStreamProof(t *testing.T) {
	sentinel := errors.New("local proof ended without success")
	for _, n := range []int{1, 4096, 64 << 10, repStreamPiece - 2} {
		for _, limit := range []int{repStreamPiece, n + 1} {
			for _, fail := range []bool{false, true} {
				b := bytes.Repeat([]byte{71}, n)
				q := startRepStreamSized(&storeRepSource{}, func(w io.Writer) error {
					if _, e := w.Write(b[:len(b)/2]); e != nil {
						return e
					}
					if _, e := w.Write(b[len(b)/2:]); e != nil {
						return e
					}
					if fail {
						return sentinel
					}
					return nil
				}, limit)
				got, e := q.next()
				q.close()
				if fail {
					if len(got) != 0 || !errors.Is(e, sentinel) {
						t.Fatal("unverified small result was visible", n, limit, len(got), e)
					}
				} else if e != nil || !bytes.Equal(got, b) {
					t.Fatal("exact small stream differed", n, limit, e)
				}
			}
		}
	}
}
