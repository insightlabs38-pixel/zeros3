//go:build df102lab

package main

import (
	"encoding/binary"
	"math/bits"
)

// bdEncoder (lab): DEFLATE with a bucketed 4-byte hash (newest first, W ways
// per 64-byte line) plus a 2-entry 8-byte hash, one-step lazy matching,
// literal-run skipping and token-count block splits with a fixed / dynamic /
// stored choice per block.
const (
	bdBits = 15
	bdWays = 4
	bdLBits = 15
)

type bdParams struct {
	ways, lazy, nice, good int
	skip                   uint // literal-run skip log (0: none)
	long                   bool
	blockToks              int
	insertMax              int // insert every position of a match up to this length, else only its ends
	tooFar                 int // 4-byte matches farther than this are ignored (0: none)
	stride                 int // in-match insertion stride (0/1: every position)
	mask                   bool // branch-free candidate filter (step2)
}

var bdDefault = bdParams{ways: 4, lazy: 32, nice: 128, good: 258, skip: 7, long: true, blockToks: 1 << 14, insertMax: 1 << 30, tooFar: 0}

type bdEncoder struct {
	P    bdParams
	tab  [(1 << bdBits) * bdWays]int32
	ltab [1 << bdLBits][2]int32
	gen  int32
	toks []uint32
	lf   [286]int32
	df   [30]int32
	w    pdEncoder // Huffman scratch and the bit writer
}

func bdLoad32(b []byte, i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }
func bdLoad64(b []byte, i int) uint64 { return binary.LittleEndian.Uint64(b[i:]) }

func bdH4(v uint64) uint32 { return (uint32(v) * 0x9E3779B1) >> (32 - bdBits) }
func bdH8(v uint64) uint32 { return uint32((v * 0xcf1bbcdcb7a56463) >> (64 - bdLBits)) }

// ins records position p in both tables.
func (e *bdEncoder) ins(src []byte, p int) {
	v := bdLoad64(src, p)
	i := int(bdH4(v)) * bdWays
	b := (*[bdWays]int32)(e.tab[i : i+bdWays])
	b[3], b[2], b[1] = b[2], b[1], b[0]
	b[0] = int32(p) + e.gen
	if e.P.long {
		l := &e.ltab[bdH8(v)]
		l[1], l[0] = l[0], int32(p)+e.gen
	}
}

// step searches position p's candidates, then records p.
func (e *bdEncoder) step(src []byte, p int) (int, int) {
	v := bdLoad64(src, p)
	i := int(bdH4(v)) * bdWays
	b := (*[bdWays]int32)(e.tab[i : i+bdWays])
	old := *b
	b[3], b[2], b[1] = old[2], old[1], old[0]
	b[0] = int32(p) + e.gen
	var lo [2]int32
	if e.P.long {
		l := &e.ltab[bdH8(v)]
		lo = *l
		l[1], l[0] = lo[0], int32(p)+e.gen
	}
	maxLen := min(pdMaxMatch, len(src)-p)
	tgt := src[p : p+maxLen]
	best, dist := pdMinMatch-1, 0
	nice := min(e.P.nice, maxLen)
	minPos := int32(p-pdMaxDist) + e.gen
	if e.P.long {
		for k := 0; k < 2; k++ {
			c := lo[k]
			if c < minPos {
				break
			}
			q := int(c - e.gen)
			if bdLoad64(src, q) != v || src[q+best] != tgt[best] {
				continue
			}
			if m := pdMatchLen(src[q:], tgt); m > best {
				best, dist = m, p-q
				if m >= nice || m >= e.P.good {
					return best, dist
				}
			}
		}
	}
	for w := 0; w < e.P.ways; w++ {
		c := old[w]
		if c < minPos {
			break
		}
		q := int(c - e.gen)
		if bdLoad32(src, q) != uint32(v) || src[q+best] != tgt[best] {
			continue
		}
		if l := pdMatchLen(src[q:], tgt); l > best {
			best, dist = l, p-q
			if l >= nice {
				break
			}
		}
	}
	if dist == 0 || (best == pdMinMatch && e.P.tooFar > 0 && dist > e.P.tooFar) {
		return 0, 0
	}
	return best, dist
}

func (e *bdEncoder) lits(b []byte) {
	for _, c := range b {
		e.toks = append(e.toks, uint32(c))
		e.lf[c]++
	}
}

func (e *bdEncoder) match(l, d int) {
	lc, _, _ := pdLenCode(l - 3)
	dc, _, _ := pdDistCode(d - 1)
	e.lf[257+lc]++
	e.df[dc]++
	e.toks = append(e.toks, pdMatchFlag|uint32(l-3)<<16|uint32(d-1))
}

// step2 is step with a branch-free candidate filter: all six candidates are
// tested at once into a bit mask, and only set bits reach a branch.
func (e *bdEncoder) step2(src []byte, p int) (int, int) {
	v := bdLoad64(src, p)
	i := int(bdH4(v)) * bdWays
	b := (*[bdWays]int32)(e.tab[i : i+bdWays])
	l := &e.ltab[bdH8(v)]
	old := *b
	lo := *l
	pg := int32(p) + e.gen
	b[3], b[2], b[1], b[0] = old[2], old[1], old[0], pg
	l[1], l[0] = lo[0], pg
	minPos := pg - pdMaxDist
	cand := [6]int32{lo[0], lo[1], old[0], old[1], old[2], old[3]}
	var qs [6]int
	m := uint(0)
	v4 := uint32(v)
	for k := range cand {
		q := int(cand[k] - e.gen)
		ok := cand[k] >= minPos
		if !ok {
			q = 0
		}
		qs[k] = q
		hit := ok && bdLoad32(src, q) == v4
		if hit {
			m |= 1 << k
		}
	}
	if m == 0 {
		return 0, 0
	}
	maxLen := min(pdMaxMatch, len(src)-p)
	tgt := src[p : p+maxLen]
	best, dist := pdMinMatch-1, 0
	nice := min(e.P.nice, maxLen)
	for ; m != 0; m &= m - 1 {
		q := qs[bits.TrailingZeros(m)]
		if src[q+best] != tgt[best] {
			continue
		}
		if l := pdMatchLen(src[q:], tgt); l > best {
			best, dist = l, p-q
			if l >= nice {
				break
			}
		}
	}
	if dist == 0 {
		return 0, 0
	}
	return best, dist
}

func (e *bdEncoder) stepx(src []byte, p int) (int, int) {
	if e.P.mask {
		return e.step2(src, p)
	}
	return e.step(src, p)
}

// Encode appends src's DEFLATE stream to dst; false when it exceeds limit bytes.
func (e *bdEncoder) Encode(dst, src []byte, limit int) ([]byte, bool) {
	if e.P == (bdParams{}) {
		e.P = bdDefault
	}
	if e.gen == 0 || int64(e.gen)+int64(len(src))+2*pdMaxDist > 1<<31-1 {
		clear(e.tab[:])
		clear(e.ltab[:])
		e.gen = pdMaxDist + 1
	}
	defer func() { e.gen += int32(len(src)) + pdMaxDist + 1 }()
	e.w.bw.reset(dst)
	e.toks = e.toks[:0]
	clear(e.lf[:])
	clear(e.df[:])
	n := len(src)
	end := n - 8 // positions with an 8-byte load
	blockStart, nextEmit, matches := 0, 0, 0
	flush := func(p int, final bool) bool {
		e.lf[256]++
		if !e.writeBlock(src[blockStart:p], final) {
			return false
		}
		blockStart = p
		e.toks = e.toks[:0]
		clear(e.lf[:])
		clear(e.df[:])
		return len(e.w.bw.out)-len(dst) <= limit
	}
	p := 0
	var l, d int
	if p < end {
		l, d = e.stepx(src, p)
	}
	for p < end {
		if l < pdMinMatch {
			p += 1
			if e.P.skip > 0 {
				p += (p - nextEmit) >> e.P.skip
			}
			if p >= end {
				break
			}
			l, d = e.stepx(src, p)
			continue
		}
		from := p + 1
		if l < e.P.lazy && p+1 < end {
			l1, d1 := e.stepx(src, p+1)
			if l1 > l {
				p++
				l, d = l1, d1
				continue
			}
			from = p + 2
		}
		for l < pdMaxMatch && p > nextEmit && p-d > 0 && src[p-1] == src[p-d-1] {
			p--
			l++
		}
		e.lits(src[nextEmit:p])
		e.match(l, d)
		matches++
		mEnd := min(p+l, end)
		if l > e.P.insertMax {
			mEnd = min(from+4, mEnd)
		}
		st := max(1, e.P.stride)
		for q := from; q < mEnd; q += st {
			e.ins(src, q)
		}
		p += l
		nextEmit = p
		if len(e.toks) >= e.P.blockToks {
			if !flush(p, false) {
				return e.w.bw.out, false
			}
		}
		if p < end {
			l, d = e.stepx(src, p)
		}
	}
	if matches == 0 && limit < n {
		return dst, false
	}
	e.lits(src[nextEmit:])
	if !flush(n, true) {
		return e.w.bw.out, false
	}
	out := e.w.bw.flush()
	return out, len(out)-len(dst) <= limit
}

// writeBlock appends one block of e.toks (raw is the input it covers).
func (e *bdEncoder) writeBlock(raw []byte, final bool) bool {
	w := &e.w
	fin := uint64(0)
	if final {
		fin = 1
	}
	extra := 0
	for i := 0; i < 29; i++ {
		if e.lf[257+i] > 0 {
			_, x, _ := pdLenCode(pdLenBase(i))
			extra += int(e.lf[257+i]) * x
		}
	}
	for i := 4; i < 30; i++ {
		extra += int(e.df[i]) * ((i >> 1) - 1)
	}
	fixed := 3 + extra
	for i, f := range e.lf {
		fixed += int(f) * int(pdFixedLL[i])
	}
	for _, f := range e.df {
		fixed += int(f) * 5
	}
	pdHuffLens(e.lf[:], 15, w.ll[:], &w.scr)
	pdHuffLens(e.df[:], 15, w.dl[:], &w.scr)
	nd := 0
	for _, l := range w.dl {
		if l > 0 {
			nd++
		}
	}
	if nd < 2 {
		used := -1
		for i, l := range w.dl {
			if l > 0 {
				used = i
			}
		}
		clear(w.dl[:])
		w.dl[0], w.dl[1] = 1, 1
		if used > 1 {
			w.dl[used], w.dl[1] = 1, 0
		}
	}
	hlit := 286
	for hlit > 257 && w.ll[hlit-1] == 0 {
		hlit--
	}
	hdist := 30
	for hdist > 1 && w.dl[hdist-1] == 0 {
		hdist--
	}
	var seq [286 + 30]uint8
	all := append(append(seq[:0], w.ll[:hlit]...), w.dl[:hdist]...)
	var rle [286 + 30]uint16
	rs := rle[:0]
	var cf [19]int32
	for i := 0; i < len(all); {
		v := all[i]
		r := 1
		for i+r < len(all) && all[i+r] == v {
			r++
		}
		i += r
		if v == 0 {
			for r >= 11 {
				k := min(r, 138)
				rs = append(rs, 18|uint16(k-11)<<8)
				cf[18]++
				r -= k
			}
			if r >= 3 {
				rs = append(rs, 17|uint16(r-3)<<8)
				cf[17]++
				r = 0
			}
		} else {
			rs = append(rs, uint16(v))
			cf[v]++
			r--
			for r >= 3 {
				k := min(r, 6)
				rs = append(rs, 16|uint16(k-3)<<8)
				cf[16]++
				r -= k
			}
		}
		for ; r > 0; r-- {
			rs = append(rs, uint16(v))
			cf[v]++
		}
	}
	pdHuffLens(cf[:], 7, w.cl[:], &w.scr)
	hclen := 19
	for hclen > 4 && w.cl[pdCLOrder[hclen-1]] == 0 {
		hclen--
	}
	dyn := 3 + 14 + 3*hclen + extra
	for _, s := range rs {
		sym := s & 0xff
		dyn += int(w.cl[sym])
		switch sym {
		case 16:
			dyn += 2
		case 17:
			dyn += 3
		case 18:
			dyn += 7
		}
	}
	for i, f := range e.lf {
		dyn += int(f) * int(w.ll[i])
	}
	for i, f := range e.df {
		dyn += int(f) * int(w.dl[i])
	}
	// Stored: header bits, alignment, then 4 bytes + data per 65535-byte piece.
	pieces := max(1, (len(raw)+65534)/65535)
	stored := 3 + (8-int((w.bw.n+3)%8))%8 + 8*(4*pieces+len(raw)) + 3*8*(pieces-1)
	switch {
	case stored < fixed && stored < dyn:
		for k := 0; k < pieces; k++ {
			pc := raw[min(len(raw), k*65535):min(len(raw), (k+1)*65535)]
			f := uint64(0)
			if final && k == pieces-1 {
				f = 1
			}
			w.bw.put(f, 3)
			w.bw.flush()
			w.bw.acc, w.bw.n = 0, 0
			w.bw.out = binary.LittleEndian.AppendUint16(w.bw.out, uint16(len(pc)))
			w.bw.out = binary.LittleEndian.AppendUint16(w.bw.out, ^uint16(len(pc)))
			w.bw.out = append(w.bw.out, pc...)
		}
		return true
	case fixed <= dyn:
		w.bw.put(fin|1<<1, 3)
		var fc [288]uint16
		pdCanon(pdFixedLL[:], fc[:])
		copy(w.lc[:], fc[:286])
		var fd [30]uint8
		for i := range fd {
			fd[i] = 5
		}
		pdCanon(fd[:], w.dc[:])
		w.ll = [286]uint8(pdFixedLL[:286])
		w.dl = fd
	default:
		w.bw.put(fin|2<<1, 3)
		w.bw.put(uint64(hlit-257), 5)
		w.bw.put(uint64(hdist-1), 5)
		w.bw.put(uint64(hclen-4), 4)
		for i := 0; i < hclen; i++ {
			w.bw.put(uint64(w.cl[pdCLOrder[i]]), 3)
		}
		var cc [19]uint16
		pdCanon(w.cl[:], cc[:])
		for _, s := range rs {
			sym := s & 0xff
			w.bw.put(uint64(cc[sym]), uint(w.cl[sym]))
			switch sym {
			case 16:
				w.bw.put(uint64(s>>8), 2)
			case 17:
				w.bw.put(uint64(s>>8), 3)
			case 18:
				w.bw.put(uint64(s>>8), 7)
			}
		}
		pdCanon(w.ll[:], w.lc[:])
		pdCanon(w.dl[:], w.dc[:])
	}
	for _, t := range e.toks {
		if t&pdMatchFlag == 0 {
			w.bw.put(uint64(w.lc[t]), uint(w.ll[t]))
			continue
		}
		l, d := int(t>>16&0xff), int(t&0xffff)
		c, x, v := pdLenCode(l)
		w.bw.put(uint64(w.lc[257+c])|uint64(v)<<w.ll[257+c], uint(w.ll[257+c])+uint(x))
		c, x, v = pdDistCode(d)
		w.bw.put(uint64(w.dc[c])|uint64(v)<<w.dl[c], uint(w.dl[c])+uint(x))
	}
	w.bw.put(uint64(w.lc[256]), uint(w.ll[256]))
	return true
}
