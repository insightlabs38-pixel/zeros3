package main

import (
	"bytes"
	"crypto/sha256"
	"math/bits"
	"slices"
)

type streamIndex1152 streamIndexer

func newStreamSet1152Stock(hashes []uint64, limit int) (s streamSet, ok bool) {
	n := uint64(len(hashes))
	for p := uint(10); p >= 3; p-- {
		if n*uint64(p+1)/8 > uint64(limit) {
			continue
		}
		var out []byte
		var acc uint64
		var have uint
		put := func(v uint64, k uint) {
			for ; k > 0; k-- {
				acc = acc<<1 | v>>(k-1)&1
				if have++; have == 8 {
					out, acc, have = append(out, byte(acc)), 0, 0
				}
			}
		}
		last := uint64(0)
		for _, h := range hashes {
			v, _ := bits.Mul64(h, n<<p)
			d := v - last
			last = v
			for q := d >> p; q > 0; q-- {
				put(1, 1)
			}
			put(0, 1)
			put(d, p)
		}
		if have > 0 {
			put(0, 8-have)
		}
		if len(out) <= limit {
			return streamSet{len(hashes), p, out}, true
		}
	}
	return s, false
}

func (x *streamIndex1152) note(m streamMark) {
	x.times = append(x.times, m.time)
	if x.p.hasSeries() {
		x.hashes[streamHash(m.series)] = struct{}{}
	}
}

// add takes the next bytes, which end with a line.
func (x *streamIndex1152) add(b []byte) {
	for len(b) > 0 {
		n := bytes.IndexByte(b, '\n') + 1
		if n == 0 {
			n = len(b)
		}
		line := b[:n]
		b = b[n:]
		m, ok := x.p.line(bytes.TrimSuffix(line, []byte("\n")))
		switch {
		case ok:
			m.series = bytes.Clone(m.series)
			x.mark = m
			x.cur.records++
			x.note(m)
		case !x.mark.set:
			x.cur.undated = true
		case len(x.buf) == 0:
			x.cur.begin = x.mark
			x.note(x.mark)
		}
		if x.buf = append(x.buf, line...); int64(len(x.buf)) >= x.blockSize {
			x.endBlock()
		}
	}
}

func (x *streamIndex1152) endBlock() {
	if len(x.buf) == 0 {
		return
	}
	k := x.cur
	k.off, k.size, k.sum = x.done, int64(len(x.buf)), sha256.Sum256(x.buf)
	for _, b := range x.blocks {
		k.off += b.size
	}
	slices.Sort(x.times)
	x.times = slices.Compact(x.times)
	at := make([]streamSpan, len(x.times))
	for i, t := range x.times {
		at[i] = streamSpan{t, t}
	}
	k.spans = streamCover(at)
	if x.p.hasSeries() {
		hs := make([]uint64, 0, len(x.hashes))
		for h := range x.hashes {
			hs = append(hs, h)
		}
		slices.Sort(hs)
		set, ok := newStreamSet1152Stock(hs, len(x.buf)/32+8)
		k.set, k.any = set, !ok
	}
	x.blocks = append(x.blocks, k)
	x.buf, x.times, x.cur = x.buf[:0], x.times[:0], streamBlock{}
	clear(x.hashes)
	if len(x.blocks) == streamFrameBlocks {
		x.endFrame()
	}
}

func (x *streamIndex1152) endFrame() {
	if len(x.blocks) == 0 {
		return
	}
	b := streamAppendFrame(nil, x.done, x.blocks, x.mark, &x.chain)
	x.frames = append(x.frames, b)
	x.took(x.blocks)
	x.blocks = nil
}

func (x *streamIndex1152) took(blocks []streamBlock) {
	for _, k := range blocks {
		x.done += k.size
		x.records += k.records
		x.undated = x.undated || k.undated
		x.spans = append(x.spans, k.spans...)
	}
	x.spans = streamJoin(x.spans)
}

// finish ends the last block and frame of a closed segment.
func (x *streamIndex1152) finish() {
	x.endBlock()
	x.endFrame()
}
