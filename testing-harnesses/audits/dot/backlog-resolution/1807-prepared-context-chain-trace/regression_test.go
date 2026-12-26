package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type tracePD1807 struct {
	pdEncoder
	extra, streak, examined, exhausted, triggered, extraExamined, improved, matches int
	lenHist, distHist                                                               [32]int
}

func (e *tracePD1807) find(p, base int, h uint32) (int, int) {
	buf := e.buf
	maxLen := min(pdMaxMatch, len(buf)-p)
	if maxLen < pdMinMatch {
		return 0, 0
	}
	tgt := buf[p : p+maxLen]
	best, dist := pdMinMatch-1, 0
	nice := min(e.P.nice, maxLen)
	for c, n := e.head[h>>(pdHashBits-pdRecHashBits)], e.P.chain; c > 0 && n > 0; n-- {
		q := int(c - 1)
		if p-q > pdMaxDist {
			break
		}
		if buf[q+best] == tgt[best] {
			if l := pdMatchLen(buf[q:], tgt); l > best {
				best, dist = l, p-q
				if l >= nice {
					e.streak = 0
					e.matches++
					e.lenHist[bits.Len(uint(best))]++
					e.distHist[bits.Len(uint(dist))]++
					return best, dist
				}
			}
		}
		c = e.prev[q-base]
	}
	if e.ctx != nil && best < nice {
		c, n := e.ctx.head[h], e.P.dictChain
		for ; c > 0 && n > 0; n-- {
			e.examined++
			q := int(c - 1)
			if p-q > pdMaxDist {
				break
			}
			if q+best < len(buf) && buf[q+best] == tgt[best] {
				if l := pdMatchLen(buf[q:], tgt); l > best {
					best, dist = l, p-q
					if l >= nice {
						break
					}
				}
			}
			c = e.ctx.prev[q]
		}
		if n == 0 && c > 0 && best < nice {
			e.exhausted++
			if best < 24 {
				e.streak++
			} else {
				e.streak = 0
			}
			if e.extra > 0 && e.streak >= 2 && maxLen >= 6 {
				e.triggered++
				for k := 0; k < e.extra && c > 0; k++ {
					q := int(c - 1)
					if p-q > pdMaxDist {
						break
					}
					e.extraExamined++
					if q+6 <= len(buf) && bytes.Equal(buf[q:q+6], tgt[:6]) && buf[q+best] == tgt[best] {
						if l := pdMatchLen(buf[q:], tgt); l > best {
							best, dist = l, p-q
							e.improved++
							if l >= nice {
								break
							}
						}
					}
					c = e.ctx.prev[q]
				}
			}
		} else {
			e.streak = 0
		}
	} else {
		e.streak = 0
	}
	if dist > 0 {
		e.matches++
		e.lenHist[bits.Len(uint(best))]++
		e.distHist[bits.Len(uint(dist))]++
	}
	if dist == 0 {
		return 0, 0
	}
	return best, dist
}

// Encode appends the record's DEFLATE stream to dst; false when it would exceed limit bytes.
func (e *tracePD1807) Encode(dst []byte, ctx *pdContext, rec []byte, limit int) ([]byte, bool) {
	var dict []byte
	if ctx != nil {
		dict = ctx.data
	}
	if e.ctx != ctx || len(e.buf) < len(dict) {
		e.buf = append(e.buf[:0], dict...)
	}
	e.ctx = ctx
	if e.P == (pdParams{}) {
		e.P = pdDefault
	}
	base := len(dict)
	e.buf = append(e.buf[:base], rec...)
	buf := e.buf
	clear(e.head[:])
	e.prev = slices.Grow(e.prev[:0], len(rec))[:len(rec)]
	e.toks = e.toks[:0]
	clear(e.lf[:])
	clear(e.df[:])
	n := len(buf)
	insert := func(p int, h uint32) {
		hi := h >> (pdHashBits - pdRecHashBits)
		e.prev[p-base] = e.head[hi]
		e.head[hi] = int32(p + 1)
	}
	hash := func(p int) uint32 {
		if p+4 <= n {
			return pdHash(buf, p)
		}
		return 0
	}
	lit := func(p int) {
		e.toks = append(e.toks, uint32(buf[p]))
		e.lf[buf[p]]++
	}
	match := func(l, d int) {
		lc, _, _ := pdLenCode(l - 3)
		dc, _, _ := pdDistCode(d - 1)
		e.lf[257+lc]++
		e.df[dc]++
		e.toks = append(e.toks, pdMatchFlag|uint32(l-3)<<16|uint32(d-1))
	}
	p := base
	var hp uint32
	if p+4 <= n {
		hp = pdHash(buf, p)
	}
	pl, pd := e.find(p, base, hp)
	for p < n {
		l, d := pl, pd
		if p+4 <= n {
			insert(p, hp)
		}
		if l < pdMinMatch {
			lit(p)
			p++
			hp = hash(p)
			if p+4 <= n {
				pl, pd = e.find(p, base, hp)
			} else {
				pl = 0
			}
			continue
		}
		if l < e.P.lazy && p+1 < n {
			h1 := hash(p + 1)
			l1, d1 := 0, 0
			if p+5 <= n {
				l1, d1 = e.find(p+1, base, h1)
			}
			if l1 > l {
				lit(p)
				p++
				hp, pl, pd = h1, l1, d1
				continue
			}
		}
		match(l, d)
		for q := p + 1; q < p+l && q+4 <= n; q++ {
			insert(q, pdHash(buf, q))
		}
		p += l
		hp = hash(p)
		if p+4 <= n {
			pl, pd = e.find(p, base, hp)
		} else {
			pl = 0
		}
	}
	e.lf[256]++
	return e.write(dst, rec, limit)
}

func TestBacklogPDChainTrace1807(t *testing.T) {
	root := os.Getenv("ZS_DOT_CORPUS1807")
	if root == "" {
		root = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui"
	}
	cases := []struct {
		name, path string
		gz         bool
	}{
		{"engine-source", "/tmp/zs-base207/zeros3.go", false},
		{"go-tool", filepath.Join(root, "toolchain/go/bin/go"), false},
		{"nginx-tar", filepath.Join(root, "resume0216/lr621/corpus/nginx-1.28.3.tar.gz"), true},
		{"zstd-tar", filepath.Join(root, "resume0216/lr621/corpus/zstd-1.5.7.tar.gz"), true},
		{"wheel", filepath.Join(root, "resume0216/lr934/fixtures/pydantic-core.whl"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("source sha=%x bytes=%d", sha256.Sum256(raw), len(raw))
			if tc.gz {
				r, e := gzip.NewReader(bytes.NewReader(raw))
				if e != nil {
					t.Fatal(e)
				}
				raw, e = io.ReadAll(r)
				r.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, size := range []int{4096, 16384} {
				type row struct {
					tracePD1807
					stored, logical, records int
					ns                       int64
				}
				out := make([]row, 3)
				extras := []int{0, 48, 112}
				stock := new(pdEncoder)
				for i := range out {
					out[i].extra = extras[i]
				}
				// Adjacent preceding 16KiB is an explicit context proxy. Spread across complete corpus.
				sections := (len(raw) - 16384) / size
				for k := 0; k < min(sections, 128); k++ {
					start := 16384 + (k*sections/min(sections, 128))*size
					rec := raw[start : start+size]
					ctx := newPDContext(raw[start-16384 : start])
					gold, ok := stock.Encode(nil, ctx, rec, len(rec)-1)
					for z := range out {
						j := (z + k) % len(out)
						m := &out[j]
						m.streak = 0
						st := time.Now()
						got, good := m.Encode(nil, ctx, rec, len(rec)-1)
						m.ns += time.Since(st).Nanoseconds()
						m.records++
						m.logical += len(rec)
						if j == 0 && (ok != good || good && !bytes.Equal(gold, got)) {
							t.Fatal("stock trace changed bitstream")
						}
						if good {
							r := flate.NewReaderDict(bytes.NewReader(got), ctx.data)
							b, e := io.ReadAll(r)
							r.Close()
							if e != nil || !bytes.Equal(b, rec) {
								t.Fatal("bad verified inflate", e)
							}
							m.stored += len(got)
						} else {
							m.stored += len(rec)
						}
					}
				}
				for j, m := range out {
					t.Logf("size=%d extra=%d records=%d logical=%d stored=%d ns=%d examined=%d cap=%d triggers=%d extraWalk=%d improvements=%d matches=%d lenHist=%v distHist=%v", size, extras[j], m.records, m.logical, m.stored, m.ns, m.examined, m.exhausted, m.triggered, m.extraExamined, m.improved, m.matches, m.lenHist, m.distHist)
				}
			}
		})
	}
	_ = fmt.Sprint()
}
