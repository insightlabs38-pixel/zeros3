package main

import (
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma938Counter struct {
	r          io.ReaderAt
	calls, got int64
}

func (c *ma938Counter) ReadAt(b []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(b, o)
	c.got += int64(n)
	return n, e
}

type ma938Page struct {
	base int64
	data []byte
	ok   bool
}
type ma938Window struct {
	r     io.ReaderAt
	n     int64
	mode  int
	pages [2]ma938Page
	next  int
	exact ma938Page
}

const ma938PageSize = 32 << 10
const ma938ExactCap = 16 << 10

func (c *ma938Window) readPages(p []byte, off int64) (int, error) {
	total := 0
	for total < len(p) {
		base := off & ^int64(ma938PageSize-1)
		ps := -1
		for j := range c.pages {
			if c.pages[j].ok && c.pages[j].base == base {
				ps = j
			}
		}
		if ps < 0 {
			ps = c.next
			c.next = (c.next + 1) % len(c.pages)
			v := &c.pages[ps]
			v.base = base
			v.data = v.data[:min(c.n-base, ma938PageSize)]
			n, e := c.r.ReadAt(v.data, base)
			if n != len(v.data) {
				v.ok = false
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return total, e
			}
			v.ok = true
		} else {
			c.next = (ps + 1) % len(c.pages)
		}
		n := copy(p[total:], c.pages[ps].data[off-base:])
		off += int64(n)
		total += n
	}
	return total, nil
}
func (c *ma938Window) readExact(p []byte, off int64) (int, error) {
	last := &c.exact
	end := off + int64(len(p))
	lend := last.base + int64(len(last.data))
	lo, hi := max(off, last.base), min(end, lend)
	if !last.ok || hi <= lo {
		n, e := c.r.ReadAt(p, off)
		if n == len(p) {
			last.data = append(last.data[:0], p...)
			last.base = off
			last.ok = true
		}
		return n, e
	}
	cut := int(lo - off)
	if cut > 0 {
		n, e := c.r.ReadAt(p[:cut], off)
		if n != cut {
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return n, e
		}
	}
	total := cut + copy(p[cut:hi-off], last.data[lo-last.base:hi-last.base])
	if total < len(p) {
		n, e := c.r.ReadAt(p[total:], off+int64(total))
		total += n
		if total != len(p) {
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return total, e
		}
	}
	if off < last.base || end > lend {
		last.data = append(last.data[:0], p...)
		last.base = off
		last.ok = true
	}
	return total, nil
}
func (c *ma938Window) ReadAt(p []byte, off int64) (int, error) {
	if c.mode == 0 || off < 0 || len(p) == 0 || len(p) > ma938ExactCap || off >= c.n || int64(len(p)) > c.n-off {
		return c.r.ReadAt(p, off)
	}
	if c.mode == 1 {
		return c.readExact(p, off)
	}
	return c.readPages(p, off)
}
func ma938CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA938GitParseWindows(t *testing.T) {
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
					raw := &ma938Counter{r: file}
					w := &ma938Window{r: raw, n: st.Size(), mode: arm}
					if arm == 1 || arm == 3 {
						w.exact.data = make([]byte, 0, ma938ExactCap)
					}
					if arm >= 2 {
						for k := range w.pages {
							w.pages[k].data = make([]byte, 0, ma938PageSize)
						}
					}

					logical := &ma938Counter{r: w}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), ma938CPU()
					p, e := repGTParsePackAt(logical, st.Size(), repGTSHA1, repGitLimits())
					mustOK(t, e)
					parseWall, parseCPU := time.Since(t0).Microseconds(), ma938CPU()-c0
					pl, pb, back, backB := logical.calls, logical.got, raw.calls, raw.got
					w.mode = 0
					if arm == 3 {
						w.mode = 1
					}
					t1, c1 := time.Now(), ma938CPU()
					stats, e := p.Resolve()
					mustOK(t, e)
					resWall, resCPU := time.Since(t1).Microseconds(), ma938CPU()-c1
					runtime.ReadMemStats(&b)
					rl, rb := logical.calls-pl, logical.got-pb
					h := sha256.New()
					_, _ = h.Write(p.Trailer)
					var slot [8]byte
					for _, v := range p.Entries {
						_, _ = h.Write(v.ID)
						binary.LittleEndian.PutUint32(slot[:4], v.CRC)
						_, _ = h.Write(slot[:4])
						for _, x := range []int64{v.Off, v.ZOff, v.ZEnd} {
							binary.LittleEndian.PutUint64(slot[:], uint64(x))
							_, _ = h.Write(slot[:])
						}
					}
					digest := [32]byte(h.Sum(nil))
					if !got0 {
						expected, ep, eb, er, erb, got0 = digest, pl, pb, rl, rb, true
					}
					if expected != digest || ep != pl || eb != pb || er != rl || erb != rb {
						t.Fatal("metadata or original logical request geometry changed")
					}
					t.Logf("MA938 shape=%s pair=%d arm=%d size=%d entries=%d parseCalls=%d parseBytes=%d backingParse=%d backingParseBytes=%d parseCPU=%d parseWall=%d resolveCalls=%d resolveBytes=%d backingResolve=%d backingResolveBytes=%d resolveCPU=%d resolveWall=%d B=%d N=%d inflated=%d digest=%x", f, pair, arm, st.Size(), len(p.Entries), pl, pb, back, backB, parseCPU, parseWall, rl, rb, raw.calls-back, raw.got-backB, resCPU, resWall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, stats.Inflated, digest)
				}
			}
		})
	}
}
