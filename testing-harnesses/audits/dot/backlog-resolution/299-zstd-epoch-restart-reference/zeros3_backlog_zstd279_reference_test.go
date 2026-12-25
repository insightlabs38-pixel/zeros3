package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"
	"sort"
)

// Reference one-owner scratch only; no global retention or native change.
// mode 1 clears both existing arrays, 2 clears only heads. New links are
// always initialized on advance before becoming reachable through a head.
type zs279Pool struct {
	model              *repZSmatchModel
	mode, hits, misses int
	peak               int64
	next               uint64
	clears             int
}

func (p *zs279Pool) acquire(window, span, origin int64) *repZSmatchModel {
	if window <= 0 || window > repZSmodelMaxWindow {
		return nil
	}
	slots := min(window, max(span, 0)) + 2*repZSmaxBlock
	size := uint32(1)
	for int64(size) < slots {
		size <<= 1
	}
	if m := p.model; m != nil && m.window == window && len(m.prev) == int(size) && m.sparse == nil {
		p.hits++
		if p.mode != 3 {
			clear(m.head)
		}
		if p.mode == 1 {
			clear(m.prev)
		}
		m.ins = 0
		m.lo = math.MaxInt64
		p.startEpoch(m, span, origin)
		return m
	}
	p.misses++
	p.model = nil
	p.next = 0
	m := repZSnewMatchModelSpan(window, span)
	if m != nil {
		retained := int64(len(m.head)+len(m.prev)) * 4
		if retained <= 64<<20 {
			p.model = m
			p.peak = max(p.peak, retained)
		}
	}
	p.startEpoch(m, span, origin)
	return m
}
func (p *zs279Pool) startEpoch(m *repZSmatchModel, span, origin int64) {
	if p.mode != 3 || m == nil || m.sparse != nil {
		return
	}
	if span <= 0 || span >= 1<<31 {
		clear(m.head)
		m.epoch = 0
		p.next = 0
		p.clears++
		return
	}
	if p.next+uint64(span)+1 >= 1<<32 {
		clear(m.head)
		p.next = 0
		p.clears++
	}
	m.epoch = uint32(p.next + 1)
	m.origin = origin
	m.epochSpan = span
	p.next += uint64(span) + 1
}
func (z *zsSeek) readRange279(c *repCall, off, n int64, w io.Writer, p *zs279Pool) error {
	end := off + n
	if off < 0 || n < 0 || end > z.segs[len(z.segs)-1].off+z.segs[len(z.segs)-1].n {
		return repCorrupt("range %d+%d outside the zstd stream", off, n)
	}
	i := sort.Search(len(z.segs), func(i int) bool { return z.segs[i].off+z.segs[i].n > off })
	if i == len(z.segs) {
		return nil
	}
	last := sort.Search(len(z.segs), func(i int) bool { return z.segs[i].off >= end }) // first segment past the range
	tr := c.codecTrace()
	clip := &repClip{w: w, pos: z.segs[i].off, a: off, b: end}
	var pw *repPlainWin
	var rf *repZSreplayFrame
	var units *bufio.Reader
	for ; i < len(z.segs) && clip.pos < end; i++ {
		sg := z.segs[i]
		f := &z.s.Frames[sg.frame]
		var err error
		switch sg.block {
		case -3:
			var h [8]byte
			binary.LittleEndian.PutUint32(h[:], repZSmagicSkip|uint32(f.SkipLow))
			binary.LittleEndian.PutUint32(h[4:], uint32(len(f.Skip)))
			_, err = clip.Write(append(h[:], f.Skip...))
		case -2:
			_, err = clip.Write(binary.LittleEndian.AppendUint32(nil, f.Checksum))
		case -1:
			rf = nil
			_, err = clip.Write(append(binary.LittleEndian.AppendUint32(nil, repZSmagicStd), f.Header...))
		default:
			if pw == nil {
				pw, err = c.plainWin(z.nTable, z.plain, tr)
				if err != nil {
					return err
				}
			}
			if rf == nil {
				if rf, err = z.enter279(c, pw, sg, i, last, p); err != nil {
					return err
				}
				units = bufio.NewReaderSize(&unitReader{c: c, units: z.units, next: sg.unit, tr: tr}, 1<<12)
				tr.Restarts++
			}
			err = z.block(rf, pw, units, sg, clip)
		}
		if err != nil {
			return err
		}
	}
	tr.OutBytes += clip.pos - z.segs[sort.Search(len(z.segs), func(i int) bool { return z.segs[i].off+z.segs[i].n > off })].off
	return nil
}
func (z *zsSeek) enter279(c *repCall, pw *repPlainWin, sg zsSeg, at, last int, p *zs279Pool) (*repZSreplayFrame, error) {
	f, fh := &z.s.Frames[sg.frame], z.hdrs[sg.frame]
	rf := &repZSreplayFrame{bmax: min(fh.blockMax(), repZSmaxBlock), hist: repZShistory{window: fh.window}}
	fplain := z.segs[z.first[sg.frame]].plain
	if sg.block > 0 {
		var err error
		if rf.st, err = z.state(c, sg); err != nil {
			return nil, err
		}
	}
	model := false
	for j := sg.block; j < len(f.Blocks); j++ {
		if f.Blocks[j].Model {
			model = true
			break
		}
	}
	rf.hist.total = sg.plain - fplain
	if !model {
		return rf, nil
	}
	from := sg.plain
	if sg.plain > fplain {
		from = z.windowStart(f, fh, sg, at, last, fplain)
		wb, err := pw.at(from, sg.plain)
		if err != nil {
			return nil, err
		}
		rf.hist.buf = append([]byte(nil), wb...)
	}
	// DF107: the replay indexes only positions in [from, the end of the requested segments), so the model's
	// position ring need only span those (same hash width: identical chains); a frame-window ring cost a 64 MiB
	// zeroed allocation per restart of an 8 MiB-window frame
	lastSeg := z.segs[min(last, len(z.segs))-1]
	rf.model = p.acquire(fh.window, lastSeg.plain+repZSsegPlain(z.s, lastSeg)-from, from-fplain)
	return rf, nil
}
