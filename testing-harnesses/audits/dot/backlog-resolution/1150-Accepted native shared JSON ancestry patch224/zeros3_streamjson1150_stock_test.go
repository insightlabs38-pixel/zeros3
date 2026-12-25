package main

import (
	"bytes"
	"crypto/sha256"
	"slices"
)

type streamIndex1150 streamIndexer

func (p *streamParser) line1150Stock(b []byte) (m streamMark, ok bool) {
	var ts []byte
	if p.re != nil {
		at := p.re.FindSubmatchIndex(b)
		if at == nil || at[2*p.time] < 0 {
			return m, false
		}
		ts = b[at[2*p.time]:at[2*p.time+1]]
		if p.series >= 0 && at[2*p.series] >= 0 {
			m.series = b[at[2*p.series]:at[2*p.series+1]]
		}
	} else {
		if ts = streamJSON(b, p.tpath); ts == nil {
			return m, false
		}
		if p.spath != nil {
			m.series = streamJSON(b, p.spath)
		}
	}
	m.series = m.series[:min(len(m.series), streamMaxSeries)]
	m.time, m.set = streamTime(ts, p.rule.TimeFormat)
	return m, m.set
}

func (x *streamIndex1150) note(m streamMark) {
	x.times = append(x.times, m.time)
	if x.p.hasSeries() {
		x.hashes[streamHash(m.series)] = struct{}{}
	}
}

// add takes the next bytes, which end with a line.
func (x *streamIndex1150) add(b []byte) {
	for len(b) > 0 {
		n := bytes.IndexByte(b, '\n') + 1
		if n == 0 {
			n = len(b)
		}
		line := b[:n]
		b = b[n:]
		m, ok := x.p.line1150Stock(bytes.TrimSuffix(line, []byte("\n")))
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

func (x *streamIndex1150) endBlock() {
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

func (x *streamIndex1150) endFrame() {
	if len(x.blocks) == 0 {
		return
	}
	b := streamAppendFrame(nil, x.done, x.blocks, x.mark, &x.chain)
	x.frames = append(x.frames, b)
	x.took(x.blocks)
	x.blocks = nil
}

func (x *streamIndex1150) took(blocks []streamBlock) {
	for _, k := range blocks {
		x.done += k.size
		x.records += k.records
		x.undated = x.undated || k.undated
		x.spans = append(x.spans, k.spans...)
	}
	x.spans = streamJoin(x.spans)
}

// finish ends the last block and frame of a closed segment.
func (x *streamIndex1150) finish() {
	x.endBlock()
	x.endFrame()
}
