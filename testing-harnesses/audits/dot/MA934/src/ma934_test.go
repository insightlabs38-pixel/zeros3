package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma934Counter struct {
	r          io.ReaderAt
	calls, got int64
}

func (c *ma934Counter) ReadAt(b []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(b, o)
	c.got += int64(n)
	return n, e
}

type ma934Window struct {
	r       io.ReaderAt
	n, base int64
	cap     int
	buf     []byte
	valid   bool
	enabled bool
}

func (c *ma934Window) ReadAt(p []byte, off int64) (int, error) {
	if !c.enabled || off < 0 || len(p) == 0 || len(p) > c.cap/2 || off >= c.n || int64(len(p)) > c.n-off {
		return c.r.ReadAt(p, off)
	}
	read := 0
	for read < len(p) {
		if !c.valid || off < c.base || off >= c.base+int64(len(c.buf)) {
			base := off & ^(int64(c.cap) - 1)
			c.base = base
			c.buf = c.buf[:min(int64(c.cap), c.n-base)]
			n, e := c.r.ReadAt(c.buf, base)
			if n != len(c.buf) {
				c.valid = false
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return read, e
			}
			c.valid = true
		}
		n := copy(p[read:], c.buf[off-c.base:])
		read += n
		off += int64(n)
	}
	return read, nil
}
func ma934CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA934GitParseWindows(t *testing.T) {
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
					raw := &ma934Counter{r: file}
					w := &ma934Window{r: raw, n: st.Size(), cap: [4]int{0, 8192, 32768, 32768}[arm], enabled: arm > 0}
					w.buf = make([]byte, 0, w.cap)
					logical := &ma934Counter{r: w}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), ma934CPU()
					p, e := repGTParsePackAt(logical, st.Size(), repGTSHA1, repGitLimits())
					mustOK(t, e)
					parseWall, parseCPU := time.Since(t0).Microseconds(), ma934CPU()-c0
					pl, pb, back, backB := logical.calls, logical.got, raw.calls, raw.got
					w.enabled = arm == 3
					t1, c1 := time.Now(), ma934CPU()
					stats, e := p.Resolve()
					mustOK(t, e)
					resWall, resCPU := time.Since(t1).Microseconds(), ma934CPU()-c1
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
					t.Logf("MA934 shape=%s pair=%d arm=%d size=%d entries=%d parseCalls=%d parseBytes=%d backingParse=%d backingParseBytes=%d parseCPU=%d parseWall=%d resolveCalls=%d resolveBytes=%d backingResolve=%d backingResolveBytes=%d resolveCPU=%d resolveWall=%d B=%d N=%d inflated=%d digest=%x", f, pair, arm, st.Size(), len(p.Entries), pl, pb, back, backB, parseCPU, parseWall, rl, rb, raw.calls-back, raw.got-backB, resCPU, resWall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, stats.Inflated, digest)
				}
			}
		})
	}
}
