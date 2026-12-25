package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"slices"
)

type streamIndex1148 streamIndexer

func streamCover1148Stock(in []streamSpan) []streamSpan {
	if len(in) == 0 {
		return nil
	}
	var gaps []int // i: between in[i-1] and in[i]
	hi := in[0].hi
	reach := make([]int64, len(in)) // the highest time before span i
	for i := 1; i < len(in); i++ {
		reach[i] = hi
		if in[i].lo > hi {
			gaps = append(gaps, i)
		}
		hi = max(hi, in[i].hi)
	}
	gap := func(i int) uint64 { return uint64(in[i].lo - reach[i]) }
	least := uint64(hi-in[0].lo) / 8
	gaps = slices.DeleteFunc(gaps, func(i int) bool { return gap(i) <= least })
	slices.SortStableFunc(gaps, func(a, b int) int { return cmp.Compare(gap(b), gap(a)) })
	gaps = gaps[:min(len(gaps), streamIntervals-1)]
	slices.Sort(gaps)
	var out []streamSpan
	lo := in[0].lo
	for _, i := range gaps {
		out = append(out, streamSpan{lo, reach[i]})
		lo = in[i].lo
	}
	return append(out, streamSpan{lo, hi})
}

func (x *streamIndex1148) note(m streamMark) {
	x.times = append(x.times, m.time)
	if x.p.hasSeries() {
		x.hashes[streamHash(m.series)] = struct{}{}
	}
}

// add takes the next bytes, which end with a line.
func (x *streamIndex1148) add(b []byte) {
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

func (x *streamIndex1148) endBlock() {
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
	k.spans = streamCover1148Stock(at)
	if x.p.hasSeries() {
		hs := make([]uint64, 0, len(x.hashes))
		for h := range x.hashes {
			hs = append(hs, h)
		}
		slices.Sort(hs)
		set, ok := newStreamSet(hs, len(x.buf)/32+8)
		k.set, k.any = set, !ok
	}
	x.blocks = append(x.blocks, k)
	x.buf, x.times, x.cur = x.buf[:0], x.times[:0], streamBlock{}
	clear(x.hashes)
	if len(x.blocks) == streamFrameBlocks {
		x.endFrame()
	}
}

func (x *streamIndex1148) endFrame() {
	if len(x.blocks) == 0 {
		return
	}
	b := streamAppendFrame(nil, x.done, x.blocks, x.mark, &x.chain)
	x.frames = append(x.frames, b)
	x.took(x.blocks)
	x.blocks = nil
}

func (x *streamIndex1148) took(blocks []streamBlock) {
	for _, k := range blocks {
		x.done += k.size
		x.records += k.records
		x.undated = x.undated || k.undated
		x.spans = append(x.spans, k.spans...)
	}
	x.spans = streamJoin1148Stock(x.spans)
}

// finish ends the last block and frame of a closed segment.
func (x *streamIndex1148) finish() {
	x.endBlock()
	x.endFrame()
}

func streamJoin1148Stock(spans []streamSpan) []streamSpan {
	slices.SortFunc(spans, func(a, b streamSpan) int { return cmp.Or(cmp.Compare(a.lo, b.lo), cmp.Compare(a.hi, b.hi)) })
	return streamCover1148Stock(spans)
}
