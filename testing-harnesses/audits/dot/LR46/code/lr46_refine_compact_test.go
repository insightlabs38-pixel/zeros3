package main

import (
	"encoding/binary"
)

type l46CompactRefine [l46RC]uint16

func (m *l46Refine) compact() l46CompactRefine {
	var out l46CompactRefine
	for i, t := range m.tab {
		out[i] = t.freq[0]
	}
	return out
}

// A binary rANS distribution needs just its zero frequency. The residue
// interval determines both the symbol and its start; no 4096-entry scan table.
func l46BinaryRead(d *ncNumcore_ransDec, lane int, zero uint32) (int, bool) {
	x, p, b := d.x[lane], d.pos[lane], d.buf[lane]
	slot := x & (ncNumcore_ransM - 1)
	f, start, sym := zero, uint32(0), 0
	if slot >= zero {
		f, start, sym = ncNumcore_ransM-zero, zero, 1
	}
	x = f*(x>>ncNumcore_ransBits) + slot - start
	for x < ncNumcore_ransL {
		if p >= len(b) {
			return 0, false
		}
		x = x<<8 | uint32(b[p])
		p++
	}
	d.x[lane], d.pos[lane] = x, p
	return sym, true
}

// Read the same experimental bits with the prepared native length tables,
// compact binary distributions, and no temporary predictor-exponent slice.
func (m *l46CompactRefine) unpack(dt ncNumcoreDType, pred []byte, ready l46Ready, p []byte) ([]byte, error) {
	w := dt.Width()
	rl, k := binary.Uvarint(p)
	if k <= 0 || rl > uint64(len(p)-k) {
		return nil, ncNumcoreErrCorrupt
	}
	length, kn, e := ncNumcore_newRansDec(p[k:])
	if e != nil {
		return nil, e
	}
	k += kn
	ref, kn, e := ncNumcore_newRansDec(p[k:])
	if e != nil {
		return nil, e
	}
	k += kn
	if rl != uint64(len(p)-k) {
		return nil, ncNumcoreErrCorrupt
	}
	raw := p[k:]
	var bp uint
	pos, emax := 0, 0
	residual := make([]byte, len(pred))
	sh, mk := ncNumcore_expShiftMask(dt)
	x0, x1 := length.x[0], length.x[1]
	b0, b1 := length.buf[0], length.buf[1]
	p0, p1 := length.pos[0], length.pos[1]
	for i := 0; i < len(pred)/w; i++ {
		element := ncNumcoreLE(pred, w, i)
		exp := int(element>>sh) & mk
		emax = max(emax, exp)
		er := max(0, exp-ready.eb)
		if er > 63 {
			return nil, ncNumcoreErrCorrupt
		}
		tab := &ready.flat[ncNumcore_nrcCtx(ready.c, uint8(er))]
		var entry uint32
		if i&1 == 0 {
			entry = tab[x0&(ncNumcore_ransM-1)]
			x0 = (entry>>19)*(x0>>ncNumcore_ransBits) + (entry>>7)&0xfff
			for x0 < ncNumcore_ransL {
				if p0 >= len(b0) {
					return nil, ncNumcoreErrCorrupt
				}
				x0 = x0<<8 | uint32(b0[p0])
				p0++
			}
		} else {
			entry = tab[x1&(ncNumcore_ransM-1)]
			x1 = (entry>>19)*(x1>>ncNumcore_ransBits) + (entry>>7)&0xfff
			for x1 < ncNumcore_ransL {
				if p1 >= len(b1) {
					return nil, ncNumcoreErrCorrupt
				}
				x1 = x1<<8 | uint32(b1[p1])
				p1++
			}
		}
		l := int(entry & 127)
		if ready.c.shift {
			l -= er
		}
		if l < 0 || l > 8*w {
			return nil, ncNumcoreErrCorrupt
		}
		if l == 0 {
			continue
		}
		x := uint32(1) << uint(l-1)
		n := min(2, l-1)
		if n > 0 {
			c := (er>>4)*8 + min((l-1)/4, 7)
			first, ok := l46BinaryRead(ref, pos&1, uint32(m[c]))
			if !ok {
				return nil, ncNumcoreErrCorrupt
			}
			x |= uint32(first) << uint(l-2)
			pos++
			if n > 1 {
				second, ok := l46BinaryRead(ref, pos&1, uint32(m[32+2*c+first]))
				if !ok {
					return nil, ncNumcoreErrCorrupt
				}
				x |= uint32(second) << uint(l-3)
				pos++
			}
		}
		keep := uint(l - 1 - n)
		if bp+keep > uint(len(raw))*8 {
			return nil, ncNumcoreErrCorrupt
		}
		if keep > 0 {
			i := int(bp >> 3)
			var v uint64
			if i+8 <= len(raw) {
				v = binary.LittleEndian.Uint64(raw[i:])
			} else {
				for j := 0; i+j < len(raw); j++ {
					v |= uint64(raw[i+j]) << (8 * uint(j))
				}
			}
			x |= uint32((v >> (bp & 7)) & ((1 << keep) - 1))
			bp += keep
		}
		ncNumcorePutLE(residual, w, i, x)
	}
	if max(0, emax-63) != ready.eb {
		return nil, ncNumcoreErrCorrupt
	}
	return residual, nil
}
