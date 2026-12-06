package main

import (
	"bytes"
	"crypto/sha256"
	"time"
)

// Fixed-offset, or end-aligned, long islands. A prefix/suffix prelude
// captures the cheap single-splice case; all copies are verified equal.
func lr111Fast(src xdSrc, tgt []byte) ([]byte, []xdBaseRef, error) {
	b := src.data
	pre := dwDcore_commonPrefix(b, tgt)
	suf := dwDcore_commonSuffix(b[pre:], tgt[pre:])
	end := len(tgt) - suf
	var ops []xdOp
	addLit := func(lo, hi int) {
		if hi <= lo {
			return
		}
		if n := len(ops); n > 0 && ops[n-1].base < 0 {
			p := &ops[n-1]
			p.n = int64(hi) - p.tpos
			p.lit = tgt[p.tpos:hi]
			return
		}
		ops = append(ops, xdOp{base: -1, tpos: int64(lo), n: int64(hi - lo), lit: tgt[lo:hi]})
	}
	addCopy := func(lo, hi, off int) {
		if hi <= lo {
			return
		}
		if n := len(ops); n > 0 && ops[n-1].base == 0 {
			p := &ops[n-1]
			if p.off+p.n == int64(off) {
				p.n += int64(hi - lo)
				return
			}
		}
		ops = append(ops, xdOp{base: 0, tpos: int64(lo), off: int64(off), n: int64(hi - lo)})
	}
	addCopy(0, pre, 0)
	const stride = 256
	d := len(b) - len(tgt)
	for start := pre; start < end; {
		stop := min(end, start+stride)
		extent := func(off int) int {
			if off < 0 || off+(stop-start) > len(b) || !bytes.Equal(tgt[start:stop], b[off:off+stop-start]) {
				return start
			}
			return stop + dwDcore_commonPrefix(tgt[stop:end], b[off+(stop-start):])
		}
		head, tail := extent(start), extent(start+d)
		hi, off := head, start
		if tail > head {
			hi, off = tail, start+d
		}
		if hi == start {
			addLit(start, stop)
			start = stop
		} else {
			addCopy(start, hi, off)
			start = hi
		}
	}
	addCopy(end, len(tgt), len(b)-suf)
	return xdEncodeOpsSum([]xdSrc{src}, ops, tgt, sha256.Sum256(tgt), 128<<10)
}

func lr111Timed(src xdSrc, tgt []byte, incumbent int, fast bool) ([]byte, int64) {
	begin := time.Now()
	var blob []byte
	var refs []xdBaseRef
	var err error
	if fast {
		blob, refs, err = lr111Fast(src, tgt)
	} else {
		blob, refs, err = xdEncode([]xdSrc{src}, tgt, 128<<10)
	}
	ns := time.Since(begin).Nanoseconds()
	if err != nil || len(refs) != 1 || len(blob)+16 >= incumbent {
		return nil, ns
	}
	return blob, ns
}
