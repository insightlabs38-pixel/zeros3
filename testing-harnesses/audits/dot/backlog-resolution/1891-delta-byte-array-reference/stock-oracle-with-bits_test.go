package main

import (
	"bytes"
	"encoding/binary"
	"math/bits"
)

func refPQdecodePage1891(pg *repPQPage, c repPQcolSpec, d *repPQdict, levels, values []byte, lim repPQLimits) (pc repPQpageContent, lay repPQlayout, err error) {
	n := int(pg.NumValues)
	if n > repPQMaxPageValues {
		return pc, lay, repPQlimitErr("page of %d values", n)
	}
	pc.n = n
	pc.present = n
	if c.MaxDef > 0 {
		var hb, rb []byte
		if pg.Type == repPQPageDataV2 {
			hb = levels
			if c.MaxRep > 0 {
				if int(pg.RepLen) > len(levels) || pg.RepLen < 0 {
					return pc, lay, repPQcorrupt("repetition level bytes %d of %d", pg.RepLen, len(levels))
				}
				rb, hb = levels[:pg.RepLen], levels[pg.RepLen:]
			}
		} else {
			if len(levels) < 4 {
				return pc, lay, repPQcorrupt("level length prefix")
			}
			hb = levels[4:]
			if c.MaxRep > 0 {
				l := int64(binary.LittleEndian.Uint32(levels))
				if l > int64(len(hb))-4 {
					return pc, lay, repPQcorrupt("repetition level stream of %d bytes", l)
				}
				rb, hb = hb[:l], hb[l+4:]
			}
		}
		var reps []uint32
		if c.MaxRep > 0 {
			rv, rh, rp, used, err := repPQhybridDecode(rb, bits.Len(uint(c.MaxRep)), n)
			if err != nil {
				return pc, lay, err
			}
			if used != len(rb) {
				return pc, lay, repPQcorrupt("%d trailing repetition level bytes", len(rb)-used)
			}
			lay.RepHdrs, lay.RepPad, reps = rh, rp, rv
		}
		dv, hdrs, pad, used, err := repPQhybridDecode(hb, c.levelBW(), n)
		if err != nil {
			return pc, lay, err
		}
		if used != len(hb) {
			return pc, lay, repPQcorrupt("%d trailing level bytes", len(hb)-used)
		}
		lay.LvlHdrs, lay.LvlPad = hdrs, pad
		pc.defs = make([]uint8, n)
		pc.present = 0
		for i, v := range dv {
			if int(v) > c.MaxDef {
				return pc, lay, repPQcorrupt("definition level %d above %d", v, c.MaxDef)
			}
			pc.defs[i] = uint8(v)
			if int(v) == c.MaxDef {
				pc.present++
			}
			if reps != nil {
				if int(reps[i]) > c.MaxRep {
					return pc, lay, repPQcorrupt("repetition level %d above %d", reps[i], c.MaxRep)
				}
				pc.defs[i] += uint8(int(reps[i]) * (c.MaxDef + 1)) // the level symbol
			}
		}
	}
	switch {
	case pg.Enc == repPQEncDeltaBA && c.Phys == repPQTByteArr:
		pc.vals, lay.Delta, err = refDeltaBA1891(values, pc.present, lim)
		if err != nil {
			return pc, lay, err
		}
	case pg.Enc == repPQEncDeltaLenBA:
		pc.vals, lay.Delta, err = repPQdecodeDeltaLength(values, pc.present, lim)
		if err != nil {
			return pc, lay, err
		}
	case pg.Enc == repPQEncPlain:
		r, used, err := repPQdecodePlain(c, values, pc.present, lim)
		if err != nil {
			return pc, lay, err
		}
		if used != len(values) {
			return pc, lay, repPQcorrupt("%d trailing value bytes", len(values)-used)
		}
		pc.vals = r
	case repPQdictEnc(pg.Enc):
		if d == nil {
			return pc, lay, repPQcorrupt("dictionary-encoded page without a dictionary")
		}
		if len(values) < 1 {
			return pc, lay, repPQcorrupt("dictionary index width")
		}
		bw := int(values[0])
		idx, hdrs, pad, used, err := repPQhybridDecode(values[1:], bw, pc.present)
		if err != nil {
			return pc, lay, err
		}
		if used+1 != len(values) {
			return pc, lay, repPQcorrupt("%d trailing index bytes", len(values)-1-used)
		}
		lay.ValBW, lay.ValHdrs, lay.ValPad = bw, hdrs, pad
		pc.vals = repPQnewRecs(c)
		for _, ix := range idx {
			if int(ix) >= d.vals.n {
				return pc, lay, repPQcorrupt("dictionary index %d of %d", ix, d.vals.n)
			}
			value := d.vals.at(int(ix))
			if int64(len(pc.vals.buf))+int64(len(value)) > lim.MaxPage {
				return pc, lay, repPQlimitErr("canonical dictionary page bytes")
			}
			pc.vals.add(d.vals.at(int(ix)))
		}
	case pg.Enc == repPQEncRLE && c.Phys == repPQTBoolean:
		if len(values) < 4 {
			return pc, lay, repPQcorrupt("RLE boolean length")
		}
		l := int(binary.LittleEndian.Uint32(values))
		if l < 0 || l > len(values)-4 || l != len(values)-4 {
			return pc, lay, repPQcorrupt("RLE boolean length %d in %d bytes", l, len(values)-4)
		}
		idx, hdrs, pad, used, err := repPQhybridDecode(values[4:], 1, pc.present)
		if err != nil {
			return pc, lay, err
		}
		if used != l {
			return pc, lay, repPQcorrupt("%d trailing RLE boolean bytes", l-used)
		}
		lay.ValBW, lay.ValHdrs, lay.ValPad = 1, hdrs, pad
		pc.vals = repPQnewRecs(c)
		pc.vals.buf = make([]byte, len(idx))
		for i, v := range idx {
			pc.vals.buf[i] = byte(v)
		}
		pc.vals.n = len(idx)
	case pg.Enc == repPQEncByteStrSplt:
		w := c.width()
		if w == 0 || c.Phys == repPQTBoolean || len(values) != w*pc.present {
			return pc, lay, repPQcorrupt("byte-stream-split page of %d bytes for %d values", len(values), pc.present)
		}
		pc.vals = repPQnewRecs(c)
		pc.vals.buf = make([]byte, len(values))
		for i := 0; i < pc.present; i++ {
			for j := 0; j < w; j++ {
				pc.vals.buf[i*w+j] = values[j*pc.present+i]
			}
		}
		pc.vals.n = pc.present
	default:
		return pc, lay, repPQunsupported("page encoding %d for physical type %d", pg.Enc, c.Phys)
	}
	return pc, lay, nil
}

// Decode two exact existing integer-length streams; cap expanded canonical
// bytes with the native page budget, preserving fallback for larger expansion.
func refDeltaBA1891(b []byte, count int, lim repPQLimits) (repPQrecs, []byte, error) {
	lim = lim.norm()
	r := repPQnewRecs(repPQcolSpec{Phys: repPQTByteArr})
	pref, k, e := repPQdeltaLengths(b, count)
	if e != nil {
		return r, nil, e
	}
	lens, m, e := repPQdeltaLengths(b[k:], count)
	if e != nil {
		return r, nil, e
	}
	pos := k + m
	var prev []byte
	for i, n := range lens {
		p := pref[i]
		if p < 0 || n < 0 || p > len(prev) || n > len(b)-pos || int64(p)+int64(n) > int64(lim.MaxValue) || int64(len(r.buf))+int64(p)+int64(n)+4 > lim.MaxPage {
			return r, nil, repPQlimitErr("delta byte array canonical value")
		}
		at := len(r.buf)
		r.buf = binary.LittleEndian.AppendUint32(r.buf, uint32(p+n))
		r.buf = append(r.buf, prev[:p]...)
		r.buf = append(r.buf, b[pos:pos+n]...)
		r.ends = append(r.ends, len(r.buf))
		r.n++
		pos += n
		prev = r.buf[at+4:]
	}
	if pos != len(b) {
		return r, nil, repPQcorrupt("delta byte array trailing bytes")
	}
	return r, bytes.Clone(b[:k+m]), nil
}
func refEncodeDeltaBA1891(r *repPQrecs, header []byte) ([]byte, bool) {
	pref, k, e := repPQdeltaLengths(header, r.n)
	if e != nil {
		return nil, false
	}
	lens, m, e := repPQdeltaLengths(header[k:], r.n)
	if e != nil || k+m != len(header) {
		return nil, false
	}
	out := bytes.Clone(header)
	var prev []byte
	for i, n := range lens {
		v := r.at(i)
		p := pref[i]
		if len(v) < 4 || p < 0 || n < 0 || p > len(prev) || int64(p)+int64(n) != int64(len(v))-4 || int64(binary.LittleEndian.Uint32(v)) != int64(len(v))-4 || !bytes.Equal(prev[:p], v[4:4+p]) {
			return nil, false
		}
		out = append(out, v[4+p:]...)
		prev = v[4:]
	}
	return out, true
}
