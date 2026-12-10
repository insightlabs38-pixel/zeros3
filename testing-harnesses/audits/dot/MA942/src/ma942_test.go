package main

import (
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type ma942Counter struct {
	r          io.ReaderAt
	calls, got int64
}

func (c *ma942Counter) ReadAt(b []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(b, o)
	c.got += int64(n)
	return n, e
}

var ma942Mode atomic.Int64

func ma942CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA942GitParseWindows(t *testing.T) {
	for _, f := range []string{"curl-2-ordinary", "nginx-2-ordinary", "jq-2-ordinary"} {
		t.Run(f, func(t *testing.T) {
			file, e := os.Open("../../lr-git-path/data/" + f + ".pack")
			mustOK(t, e)
			defer file.Close()
			st, e := file.Stat()
			mustOK(t, e)
			var expected [32]byte
			var ep, eb, er, erb int64
			var got0 bool
			for pair := range 5 {
				for j := range 4 {
					arm := (pair + j) % 4
					ma942Mode.Store(int64(arm))
					raw := &ma942Counter{r: file}
					logical := raw

					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), ma942CPU()
					p, e := repGTParsePackAt(logical, st.Size(), repGTSHA1, repGitLimits())
					mustOK(t, e)
					parseWall, parseCPU := time.Since(t0).Microseconds(), ma942CPU()-c0
					pl, pb, back, backB := logical.calls, logical.got, raw.calls, raw.got
					t1, c1 := time.Now(), ma942CPU()
					stats, e := p.Resolve()
					mustOK(t, e)
					resWall, resCPU := time.Since(t1).Microseconds(), ma942CPU()-c1
					runtime.ReadMemStats(&b)
					rl, rb := logical.calls-pl, logical.got-pb
					h := sha256.New()
					_, _ = h.Write(p.Trailer)
					var slot [4]byte
					for _, v := range p.Entries {
						_, _ = h.Write(v.ID)
						binary.LittleEndian.PutUint32(slot[:], v.CRC)
						_, _ = h.Write(slot[:])
					}
					digest := [32]byte(h.Sum(nil))
					if !got0 {
						expected, ep, eb, er, erb, got0 = digest, pl, pb, rl, rb, true
					}
					if expected != digest || ep != pl || eb != pb || er != rl || erb != rb {
						t.Fatal("metadata or original logical request geometry changed")
					}
					t.Logf("MA942 shape=%s pair=%d arm=%d size=%d entries=%d parseCalls=%d parseBytes=%d backingParse=%d backingParseBytes=%d parseCPU=%d parseWall=%d resolveCalls=%d resolveBytes=%d backingResolve=%d backingResolveBytes=%d resolveCPU=%d resolveWall=%d B=%d N=%d inflated=%d digest=%x", f, pair, arm, st.Size(), len(p.Entries), pl, pb, back, backB, parseCPU, parseWall, rl, rb, raw.calls-back, raw.got-backB, resCPU, resWall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, stats.Inflated, digest)
				}
			}
		})
	}
}
